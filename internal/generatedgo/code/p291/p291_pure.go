package p291

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p290"
	"sync/atomic"
	p "unsafe"
)

func Fn95(m *base.Module, l0 int32) {
	a := m.M
	var g, d, b, h, c, j, e, k, f, l, n, o, q, r i
	_ = n
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 276, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(d))) = h
d:
	if b == 0 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if j == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if e == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if k == f {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	Fn915(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn125(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
e:
	return
b:
	return
}
func Fn105(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, k, l, n i
	var d, e, c, f, g j
	_ = l
	h = m.G0
	a = h - 16
	m.G0 = a
	d = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 360, 8)))
	e = d + 999
	if v(e) < v(d) {
		c = -1
	} else {
		c = e
	}
	f = 1000000000
	g = base.I64_div_u_s(c, f)
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	k = base.I32_div_u_s(base.I32_wrap_i64(c-g*f), i(1000))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.I64_extend_i32_u(k)
	l = Fn1277(m, l0, 45, 0, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	b = d*28 + l0 + 52
	c = d
a:
	if u(c) <= u(l1) {
		goto b
	}
	e = b + -20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	b = b + -28
	c = c + -1
	goto a
b:
	return
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn3734(m, g, 525115, 136)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
	return
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, d, a, b i
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 2440, 4)))
	switch e + -240 {
	case 0:
		a = 236475
		b = 889949
	case 1:
		a = 30887
		b = 1006192
	default:
		d = 258350
		a = d
		b = d
	}
	if l1 == 0 {
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	}
	if l2 == 0 {
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = a
	}
	return
}
func Fn721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, j, k, l, c, h, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 3 {
		d = e
	} else {
		g = f + -3
		b = *I(p.Add(a, u(l0)))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		k = i(*B(p.Add(a, u(b))))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		c = j<<8 | k<<16 | l
		if u(g) < u(c) {
			d = e
		} else {
			*I(p.Add(a, v(u(l0))+4)) = g - c
			h = b + 3
			*I(p.Add(a, u(l0))) = h + c
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
			*I(p.Add(a, u(l1))) = h
			d = 1
		}
	}
	return d
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, b, q, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2164, 4)))
	if e == 0 {
		c = d
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+32))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2168, 4)))
	k = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, f, g, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 523925, 269, 94043)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b
b:
	return c
a:
	return 0
}
func Fn991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, k, l, n, o, b, q, d i
	var r j
	c = 1
	r = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2072, 4))))
	e = Fn3788(m, l1, r, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2096, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2100, 4)))
	k = Fn3793(m, l1, g, h, 3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = c
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 523954, 4400, 30696)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = b
c:
	return d
a:
	return 0
}
func Fn1231(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, c, g, h, j, k, l, n i
	_ = l
	d = *I(p.Add(a, base.MemoryEA(m, 17636700, 0, 4)))
	b = Fn9536(m, d)
	a = m.M
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 530688, 140, 533151)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 51, 786691, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, h, 530688, 143)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn4792(m, k, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
}
func Fn1326(m *base.Module, l0 int32) {
	a := m.M
	var j, b, c, d, k, e, f, g, h, l, n i
	if l0 == 0 {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if j == 0 {
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
			if b == 0 {
			} else {
				c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				k = *I(p.Add(a, u(b)))
				e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
				if d == e {
				} else {
					f = *I(p.Add(a, u(c)))
					if f == 0 {
					} else {
						base.MemoryCopy(m, e, d, f)
					}
					g = *I(p.Add(a, u(b)))
					h = *I(p.Add(a, v(u(b))+4))
					l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l
					n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = n
				}
			}
		}
	}
	return
}
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, f, l, n, b, d, o, g, q, c, r, h, s, t, w, j i
	var x, y, e i
	if l1 == 0 {
		goto b
	}
	k = m.G4
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	d = Fn9128(m, l, b+8, 1, b+4)
	a = m.M
	if d == f {
		goto c
	}
	o = m.G1
	if d == 76 {
		goto d
	}
	g = d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = g
	c = -1
f:
	m.G0 = b + 16
	r = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = r & -16
	if 0 < c {
		e = c
		goto a
	}
	h = 1
	if u(h) < u(c+h) {
		j = 0
		goto g
	}
	s = m.G4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = Fn1344(m, t)
	a = m.M
	j = w
g:
	if j == 0 {
		goto h
	}
	x = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = x | 9
	return c
a:
	return e
b:
	e = 0
	goto a
c:
	q = *I(p.Add(a, v(u(b))+4))
	c = q
	goto f
d:
	g = 8
	goto e
h:
	if c != 0 {
		e = c
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = y | 2048
	goto b
}
func Fn1357(m *base.Module, l0 int32) int32 {
	var k, d, e, a, l, f, b, n, g, c, o, h, j i
	_, _, _, _ = k, l, n, o
	k = base.B2i32(65535 < u(l0))
	if 65535 < u(l0) {
		d = 16
	} else {
		d = 0
	}
	e = 0
	if 65535 < u(l0) {
		a = i(u(l0) >> 16)
	} else {
		a = l0
	}
	l = base.B2i32(255 < u(a))
	if 255 < u(a) {
		f = 8
	} else {
		f = e
	}
	if 255 < u(a) {
		b = i(u(a) >> 8)
	} else {
		b = a
	}
	n = base.B2i32(15 < u(b))
	if 15 < u(b) {
		g = 4
	} else {
		g = 0
	}
	if 15 < u(b) {
		c = i(u(b) >> 4)
	} else {
		c = b
	}
	o = base.B2i32(3 < u(c))
	if 3 < u(c) {
		h = 2
	} else {
		h = 0
	}
	if 3 < u(c) {
		j = i(u(c) >> 2)
	} else {
		j = c
	}
	return d | base.B2i32(l0 != e) | f | g | h + base.B2i32(1 < u(j))
}
func Fn1501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == e {
		goto a
	}
	f = Fn9471(m, d, e)
	a = m.M
	if f != 0 {
		k = f
		goto b
	}
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		goto c
	}
	g = b
	h = -1
d:
	if c == g {
		goto e
	}
	j = h
f:
	k = j
b:
	return k
g:
	l = Fn9471(m, c, b)
	a = m.M
	return l
c:
	if b != 0 {
		goto g
	}
	g = 0
	h = 1
	goto d
e:
	j = 0
	goto f
}
func Fn1562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, b, q, r, c, e, f, h, s, t, w, x, j, l, y i
	var n, g, z i
	if l1 != -1 {
		d = l1
		goto c
	}
	o = Fn9478(m, l0)
	a = m.M
	d = o
c:
	b = -588
d:
	if b == 0 {
		return -1
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	if d != q {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	c = r
	e = l0
	f = d
e:
	h = 0
	if f == h {
		g = h
		goto a
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	t = Fn3556(m, s)
	a = m.M
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	x = Fn3556(m, w)
	a = m.M
	j = t - x
	if j != 0 {
		g = j
		goto a
	}
	l = 0
	y = i(*B(p.Add(a, u(c))))
	if y == l {
		g = l
		goto a
	}
	n = 1
	c = c + n
	e = e + n
	f = f + -1
	goto e
b:
	b = b + 12
	goto d
f:
	if g != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	return z
a:
	goto f
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, k, e, l, n, o, b i
	switch l1 + -9 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = -2
	}
a:
	return b
d:
	e = Fn3253(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 0 {
		goto e
	}
	return 0
c:
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == c {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if g != 0 {
		b = c
		goto a
	}
	d = Fn3252(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	j = Fn1712(m, d, l3, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
b:
	return 0
e:
	n = Fn1713(m, e, l3, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = n
	goto a
}
func Fn2135(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, c, j, k, l, n, o, q i
	d = Fn1365(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	f = Fn1365(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = f
	b = Fn1365(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = b
	c = *I(p.Add(a, v(u(l0))+40))
	if c == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+68))
	if j == 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
b:
	Fn1363(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+68))
	Fn1363(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+72))
	Fn1363(m, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = 0
	return 1
}
func Fn2206(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var Y, b, c, f, w, x, g, y, z, h, A, C, d, D, e, E i
	var l i
	var Z, F, aa, ab, ac, G, ad, ae, af, H, ag, ah, I, ai, aj, ak j
	var al, K, am, an, ao, L, n, N, ap, o, O, P, Q, R, S, q j
	var T, aq, r, ar, s, U, V, t, as, W, X j
	Y = m.G0
	b = Y - 64
	m.G0 = b
	c = 0
	for {
		if c == 64 {
			break
		}
		Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8)))
		if c == 32 {
			F = 144115188075855868
		} else {
			F = 144115188075855870
		}
		aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = Z + F - aa
		c = c + 8
		continue
		break
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	G = j(v(ac) >> 56)
	*J(p.Add(a, v(u(b))+32)) = ab + G
	f = 0
	for {
		if f == -56 {
			break
		}
		w = b + f
		x = w + 56
		ad = j(*B(p.Add(a, base.MemoryEA(m, v(u(w+55)), 0, 1))))
		ae = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		*J(p.Add(a, u(x))) = ad + ae&72057594037927935
		f = f + -8
		continue
		break
	}
	af = *J(p.Add(a, u(b)))
	H = af&72057594037927935 + G
	*J(p.Add(a, u(b))) = H
	ag = *J(p.Add(a, v(u(b))+32))
	ah = *J(p.Add(a, v(u(b))+56))
	I = j(v(ah) >> 56)
	*J(p.Add(a, v(u(b))+32)) = ag + I
	g = 0
	for {
		if g == -56 {
			break
		}
		y = b + g
		z = y + 56
		ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(y+55)), 0, 1))))
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		*J(p.Add(a, u(z))) = ai + aj&72057594037927935
		g = g + -8
		continue
		break
	}
	*J(p.Add(a, u(b))) = H&72057594037927935 + I
	ak = *J(p.Add(a, v(u(b))+32))
	al = *J(p.Add(a, v(u(b))+56))
	K = j(v(al) >> 56)
	*J(p.Add(a, v(u(b))+32)) = ak + K
	h = 0
	for {
		if h == -56 {
			break
		}
		A = b + h
		C = A + 56
		am = j(*B(p.Add(a, base.MemoryEA(m, v(u(A+55)), 0, 1))))
		an = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		*J(p.Add(a, u(C))) = am + an&72057594037927935
		h = h + -8
		continue
		break
	}
	ao = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = ao&72057594037927935 + K
	L = 0
	n = L
	d = 0
	N = L
	for {
		if d == 64 {
			break
		}
		D = b + d
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
		o = n + ap
		O = *J(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 8)))
		P = o - O
		*J(p.Add(a, u(D))) = P & 72057594037927935
		Q = 56
		R = N + base.I64_extend_i32_u(base.B2i32(v(o) < v(n))) - base.I64_extend_i32_u(base.B2i32(v(o) < v(O)))
		n = j(v(P)>>(uint(Q)%64)) | R<<8
		d = d + 8
		N = R >> (uint(Q) % 64)
		continue
		break
	}
	S = 0
	e = 0
	q = S
	T = S
	for {
		if e == 64 {
			break
		}
		E = b + e
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		r = q + aq
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 8)))
		s = r + ar&n
		*J(p.Add(a, u(E))) = s & 72057594037927935
		U = 56
		V = T + base.I64_extend_i32_u(base.B2i32(v(r) < v(q))) + base.I64_extend_i32_u(base.B2i32(v(s) < v(r)))
		e = e + 8
		q = j(v(s)>>(uint(U)%64)) | V<<8
		T = j(v(V) >> (uint(U) % 64))
		continue
		break
	}
	l = 0
	t = 0
	for {
		if l == 64 {
			break
		}
		as = *J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8)))
		l = l + 8
		t = as | t
		continue
		break
	}
	m.G0 = b + 64
	W = 0
	if t == W {
		X = -1
	} else {
		X = W
	}
	return X
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var k, c, b, d, e i
	var f, g, l, h j
	k = m.G0
	c = k - 16
	b = 0
	for {
		if b == 64 {
			break
		}
		d = l1 + b
		f = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		e = l0 + b
		g = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l2
		l = *J(p.Add(a, v(u(c))+8))
		h = l & (f ^ g)
		*J(p.Add(a, u(d))) = f ^ h
		*J(p.Add(a, u(e))) = h ^ g
		b = b + 8
		continue
		break
	}
	return
}
func Fn2534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	Fn2535(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = l0 + l1<<2
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 448, 4))) = -1
	e = *I(p.Add(a, v(u(b))+384))
	Fn3734(m, e, 339693, 92)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+384)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 512, 4)))
	Fn3734(m, g, 339693, 94)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, v(u(b))+512)) = 0
		return
	}
a:
	return
}
func Fn2539(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, l, n i
	_, _ = h, n
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17636840, 4)))
	e = Fn9564(m, d)
	a = m.M
	if base.B2i32(e == c) == 0 {
		goto a
	}
	b = l0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17636844, 4)))
	h = Fn3455(m, g, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = b + 8
	goto b
a:
	return
c:
	l = *I(p.Add(a, k[4]))
	n = Fn9562(m, l)
	a = m.M
	goto a
d:
	return
}
func Fn2566(m *base.Module) int32 {
	a := m.M
	var c, f, g, h, j, d, l, n, o, e, q, r, b i
	_, _ = o, r
	c = 0
	f = Fn4030(m, 17636848, 777)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f == 0 {
		b = c
	} else {
		h = 0
		j = *I(p.Add(a, base.MemoryEA(m, 0, 17636852, 4)))
		if j == h {
			b = c
		} else {
			d = 0
			l = *I(p.Add(a, k[4]))
			n = Fn9564(m, l)
			a = m.M
			if base.B2i32(n == d) == 0 {
				b = d
			} else {
				o = 0
				e = *I(p.Add(a, k[5]))
				*I(p.Add(a, k[5])) = e + 1
				q = *I(p.Add(a, k[4]))
				r = Fn9562(m, q)
				a = m.M
				b = e
			}
		}
	}
	return b
}
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j, k, l, n i
	_ = l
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
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	Fn4070(m, l2, l1, l3, c, l0+32, b+12, g, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+12))
	l = Fn2812(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 16
		return 1
	}
a:
	return 0
}
func Fn2686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j, k, l, n i
	_ = l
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
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	Fn4073(m, l2, l1, l3, c, l0+32, b+12, g, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+12))
	l = Fn2812(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 16
		return 1
	}
a:
	return 0
}
func Fn3256(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, o, c, d, q, e, r, g, h, s, j, t, w, x, l i
	var y, z, A, C, D, n i
	b = -104
b:
	f = b + 8
	if f == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[6]))), 0, 4)))
	c = l0
	d = o
d:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = Fn3556(m, q)
	a = m.M
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = Fn3556(m, r)
	a = m.M
	if e != g {
		j = g
		goto e
	}
	h = 1
	s = i(*B(p.Add(a, u(c))))
	if s != 0 {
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[7]))), 0, 4)))
	return t
c:
	w = Fn4143(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = Fn3239(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto f
	}
	z = Fn4144(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn3239(m, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = C
f:
	return n
a:
	return 0
}
func Fn3266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, c, n i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if b == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	e = Fn2997(m, b, d, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return base.B2i32(0 < e)
b:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531237, 2466, 133600)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 163, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		goto b
	}
	h = Fn3153(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return base.B2i32(0 < h)
	}
a:
	return 0
}
func Fn3346(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, b, j, c, n, e, f, o, q, r, d, g i
	h = 0
	l = m.G0
	b = l - 144
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17637220, 4)))
	if j == h {
		g = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = Fn4789(m, j, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if c < 0 {
		g = 0
		goto b
	}
	e = 0
	f = *I(p.Add(a, k[8]))
	if f == e {
		d = e
		goto a
	}
	if c < 0 {
		d = e
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o <= c {
		d = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+c<<2)), 0, 4)))
	d = r
a:
	g = d
b:
	m.G0 = b + 144
	return g
c:
	return 0
}
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, c, f, d, g i
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == b {
		goto b
	}
	Fn1363(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = l1
b:
	if l2 == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l2 == c {
		goto c
	}
	Fn1363(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
c:
	if l3 == 0 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l3 == d {
		goto d
	}
	Fn1363(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = l3
d:
	return
a:
	return
}
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, d, a, f, g, h, j, l, k, n i
	e = 0
	d = l2 - base.B2i32(l2 != e)
	a = e
a:
	f = l1 + a
	g = l0 + a
	if d == a {
		goto b
	}
	h = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
	if h != 0 {
		goto c
	}
	j = a
d:
	l = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))) = b(l)
	k = j
e:
	n = Fn9478(m, f)
	c = m.M
	return n + k
b:
	if l2 == 0 {
		k = d
		goto e
	}
	j = d
	goto d
c:
	*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
	a = a + 1
	goto a
}
func Fn4009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, k, r, b, s, c, t, d, e, w, f, x, y, z, A, l i
	var n, g, o, B, C, D, E, F, h i
	var G, H, K, L, N, O, P, Q j
	_ = E
	if l0 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q == 0 {
		goto a
	}
	if l1 == 1 {
		goto b
	}
	k = 310325
c:
	*I(p.Add(a, u(l0))) = k
	r = m.G0
	b = r - 32
	m.G0 = b
	s = *I(p.Add(a, v(u(l0))+12))
	if s != 0 {
		goto d
	}
	l = 0
e:
	Fn3875(m, b+12)
	a = m.M
	n = 20
	g = l0 + l*n
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = P
	o = 32
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 4))) = B
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = Q
	m.G0 = b + o
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	D = *I(p.Add(a, v(u(l0))+12))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l0+16, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	h = 393945
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = h
a:
	return
b:
	k = 117161
	goto c
d:
	c = b + 12
	t = *I(p.Add(a, u(l0)))
	d = 0
	Fn3862(m, c, 383724, t, d)
	a = m.M
	e = b + 28
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = w
	f = b + 20
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = H
	x = *I(p.Add(a, v(u(l0))+4))
	Fn3862(m, c, 389974, x, d)
	a = m.M
	y = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = y
	K = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = K
	L = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = L
	z = *I(p.Add(a, v(u(l0))+8))
	Fn3862(m, c, 498058, z, d)
	a = m.M
	A = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4))) = A
	N = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = N
	O = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = O
	l = 3
	goto e
f:
	return
}
func Fn4352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, e, h, j, k, f, l, n, o, q, c i
	_ = n
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	e = Fn3499(m, l0, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	j = Fn3483(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	f = Fn3458(m, e, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn3484(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = q
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn4684(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, e i
	b = Fn3731(m, 56, 527191, 64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if b != 0 {
		c = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
		*I(p.Add(a, u(b))) = 2048
		d = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = d
		*J(p.Add(a, v(u(b))+32)) = -2
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = b
		*I(p.Add(a, v(u(l0))+56)) = c
		*I(p.Add(a, v(u(l0))+52)) = b + 12
		g = *I(p.Add(a, v(u(l0))+64))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		if h == 912 {
			e = 6
		} else {
			e = d
		}
		*I(p.Add(a, v(u(b))+20)) = e
		return 1
	}
	return 0
}
func Fn4877(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	if l0 == 0 {
		goto b
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if b&2 == 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = *I(p.Add(a, v(u(l0))+4))
	Fn4796(m, g, 1391)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3576(m, 11, l0, l0+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn4029(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3734(m, l0, 531401, 81)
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
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, h, j, c, f, d, g, n, o, q, e, r, s, k i
	if l1 != 0 {
		goto b
	}
	b = -1
c:
	h = 0
	if h < b {
		goto d
	}
	j = h
e:
	c = 0
	f = b + -1
f:
	if j == c {
		k = 1
		goto g
	}
	if l2&2 != 0 {
		goto h
	}
	d = c
i:
	g = 0
	if l1 == g {
		e = g
		goto a
	}
	if d < 0 {
		e = g
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n <= d {
		e = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+d<<2)), 0, 4)))
	e = q
a:
	r = Fn5345(m, l0, e, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto j
	}
	if r != 0 {
		c = c + 1
		f = f + -1
		goto f
	}
	k = 0
g:
	return k
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l
	goto c
d:
	j = b
	goto e
h:
	d = f
	goto i
j:
	return 0
}
func Fn5591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, k, l, e, f, g, h, n, c, o, q, j, r, s, t i
	var w, x i
	b = l0 + 44
	d = l0 + 4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = Fn4167(m, k, l)
	a = m.M
	if e != 0 {
		c = e
		goto b
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if g|h == f {
		c = f
		goto b
	}
	n = Fn1096(m, g, h)
	a = m.M
	c = n
b:
	if c == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 526274, 408, 26406)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 11, 147, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	w = Fn5559(m, 9603372, b, l0+52, l0, 0, l1, s, t)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
}
func Fn5682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, c, h, j, k, l, d, e, f i
	b = Fn7847(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	if b == 0 {
		goto b
	}
	c = Fn3493(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	Fn3491(m, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l3)))
	Fn5683(m, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		*I(p.Add(a, u(l3))) = d
		return d
	}
a:
	return 0
c:
	e = *I(p.Add(a, u(l3)))
	if e == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
d:
	f = *I(p.Add(a, u(l3)))
	if f == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 9613184
	return 1
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var e, f, b, c, g, h, a, j, d i
	if u(l5) <= u(l3) {
		goto b
	}
	b = 223
	c = 106
c:
	Fn2571(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 523201, b, 376959)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, c, a, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = a
d:
	return d
b:
	e = Fn5961(m, l0, l1, l2, l5, l4, l5)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		d = 1
		goto d
	}
	b = 228
	c = 102
	goto c
a:
	return 0
}
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var e, f, b, c, g, h, a, j, d i
	if u(l5) <= u(l3) {
		goto b
	}
	b = 277
	c = 106
c:
	Fn2571(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 525907, b, 377004)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, c, a, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = a
d:
	return d
b:
	e = Fn6073(m, l0, l1, l2, l4, l5)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		d = 1
		goto d
	}
	b = 282
	c = 102
	goto c
a:
	return 0
}
func Fn7060(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, d, g, h i
	var k j
	b = Fn3731(m, 12, 525695, 117)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	c = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = f
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
		goto b
	}
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(88), 4))), base.Ui32(i(1))))
	if 0 < g {
		goto b
	}
	Fn3734(m, b, 525695, 123)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	return 0
b:
	return b
a:
	return 0
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+204))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, l3, l4, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = 16
	n = *I(p.Add(a, v(u(l0))+204))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = base.B2i32(q != 0)
b:
	return b
a:
	return 0
}
func Fn8680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, c, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, u(l0)))
	if u(l1) < u((e-c)>>2) {
		m.G0 = a + 16
		return c + l1<<2
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 1503053
	*I(p.Add(b, v(u(a))+4)) = 148
	*I(p.Add(b, u(a))) = 340370
	Fn8984(m, 196563, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, c, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, u(l0)))
	if u(l1) < u((e-c)>>2) {
		m.G0 = a + 16
		return c + l1<<2
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 1503053
	*I(p.Add(b, v(u(a))+4)) = 148
	*I(p.Add(b, u(a))) = 340370
	Fn8984(m, 196563, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, c, d, e, b, l, f, n, o, q, r, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if h == -1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, v(u(l1))+12))
	e = j
	b = k
b:
	if u(e) <= u(b) {
		g = l0
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+b<<2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	g = q
c:
	return g
a:
	c = 0
	*I(p.Add(a, v(u(l1))+12)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l1))+16)) = d
	e = d
	b = c
	goto b
d:
	return 0
}
func Fn9101(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	c := m.M
	var f, a, b, g, d i
	var h, e j
	f = m.G0
	a = f - 16
	m.G0 = a
	b = Fn9131(m, l0, l1, l2&255, a+8)
	c = m.M
	if b == 0 {
		h = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8)))
		e = h
	} else {
		g = m.G1
		if b == 76 {
			d = 70
		} else {
			d = b
		}
		*I(p.Add(c, base.MemoryEA(m, v(u(g+28)), 0, 4))) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9208(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, h, j, c, k, f i
	g = m.G0
	a = g - 32
	m.G0 = a
	d = Fn9120(m, l0, a+8)
	b = m.M
	if d != 0 {
		c = d
		goto a
	}
	e = 59
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 1))))
	if h != 2 {
		c = e
		goto a
	}
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 1))))
	if j&36 != 0 {
		c = e
		goto a
	}
	f = 1
b:
	m.G0 = a + 32
	return f
a:
	k = m.G1
	*I(p.Add(b, base.MemoryEA(m, v(u(k+28)), 0, 4))) = c
	f = 0
	goto b
}
func Fn9380(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b < 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if b&1073741823 != f {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if c == g {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	return h
a:
	l = Fn9381(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return l
c:
	j = Fn9379(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
d:
	return 0
}
func Fn9385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, C, D, E, F, e, f, d, o, G, q, r, H, s i
	var b, J, t, K, g, L, h, N, j, k, w, l, O, x, P, y i
	var Q, n i
	_ = J
	z = 535674
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, 535674, 0, 1))))
	if A != c&255 {
		goto d
	}
	e = z
	f = 4
a:
	d = e
	o = f
e:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if G != c&255 {
		goto f
	}
	r = d
g:
	if r != 0 {
		goto h
	}
	H = m.G1
	s = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(H+s)), 0, 4))) = s
i:
	n = 0
b:
	return n
h:
	b = i(*B(p.Add(a, u(l1))))
	J = base.B2i32(b == 114)
	if b == 114 {
		goto j
	}
	t = 268435456
k:
	K = Fn9469(m, l1, 43)
	a = m.M
	if K != 0 {
		goto l
	}
	g = t
m:
	L = Fn9469(m, l1, 120)
	a = m.M
	if L != 0 {
		goto n
	}
	h = g
o:
	N = Fn9469(m, l1, 101)
	a = m.M
	if N != 0 {
		goto p
	}
	j = h
q:
	if b == 114 {
		goto r
	}
	k = j | 4096
s:
	if b == 119 {
		goto t
	}
	w = k
u:
	l = Fn9210(m, l0, w|base.B2i32(b == 97))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if l < 0 {
		n = 0
		goto b
	}
	x = Fn9358(m, l, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if x != 0 {
		n = x
		goto b
	}
	y = Fn9118(m, l)
	a = m.M
	if y != 0 {
		goto v
	}
w:
	goto i
x:
	r = 0
	goto g
y:
	F = i(*B(p.Add(a, base.MemoryEA(m, 535676, 0, 1))))
	if F != c&255 {
	}
	e = E
	f = 2
	goto a
d:
	C = 535675
	D = i(*B(p.Add(a, base.MemoryEA(m, 535675, 0, 1))))
	if D == c&255 {
		e = C
		f = 3
		goto a
	}
	E = 535676
	goto y
f:
	q = o + -1
	if q != 0 {
		d = d + 1
		o = q
		goto e
	}
	goto x
j:
	t = 67108864
	goto k
l:
	g = 335544320
	goto m
n:
	h = g | 16384
	goto o
p:
	j = h | 1073741824
	goto q
r:
	k = j
	goto s
t:
	w = k | 32768
	goto u
c:
	return 0
v:
	Q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+28)), 0, 4))) = y
	goto w
}
func Fn9406(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b < 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if b&1073741823 != f {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if c == g {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	return h
a:
	l = Fn9407(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return l
c:
	j = Fn9379(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
d:
	return 0
}
func Fn9475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, l, r, s, c, n, d, t, o, q i
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if e != 0 {
		g = e
		goto b
	}
	f = 17643464
	*I(p.Add(a, k[9])) = f
	g = f
b:
	h = l0 >> 31
	j = l0 ^ h - h
	if 79 < u(j) {
		goto c
	}
	l = j
d:
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l<<1)), 9714976, 2))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	c = Fn9264(m, r+9713392, s)
	a = m.M
	n = Fn9478(m, c)
	a = m.M
	if u(n) < u(l2) {
		goto e
	}
	if l2 == 0 {
		q = 68
		goto a
	}
	d = l2 + -1
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, l1, c, d)
f:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))) = b(t)
	return 68
a:
	return q
e:
	o = n + 1
	if o == 0 {
		goto g
	}
	base.MemoryCopy(m, l1, c, o)
g:
	q = 0
	goto a
c:
	l = 0
	goto d
}
func Fn9492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, e, V, f, n, W, o, q, H, X, K, L, N, r, s, Y i
	var t, O, w, g, Z, x, c, aa, P, ab, d, y, ac, ad, z, A i
	var Q, ae, R, S, T, C, D, af, E, U, h, F, ag, ah i
	var k, l j
	if l0 != 0 {
		e = l0
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if G != 0 {
		e = G
		goto b
	}
	return 0
b:
	V = m.G0
	f = V - 32
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = k
	*J(p.Add(a, u(f))) = k
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if n != 0 {
		goto e
	}
	x = 0
c:
	c = e + x
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aa == 0 {
		P = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = P
		return P
	}
	ab = m.G0
	d = ab - 32
	m.G0 = d
	y = i(*B(p.Add(a, u(l1))))
	if y == 0 {
		goto f
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if ac != 0 {
		goto g
	}
f:
	ad = Fn9470(m, c, base.I32_extend8_s(y))
	a = m.M
	h = ad
a:
	m.G0 = d + 32
	F = c + (h - c)
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ag == 0 {
		goto h
	}
	ah = 0
	*B(p.Add(a, u(F))) = b(ah)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = F + 1
	return c
e:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if W == 0 {
		goto i
	}
	o = l1 + 1
	q = n
j:
	H = f + i(u(q)>>3)&28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = 1
	*I(p.Add(a, u(H))) = i(j(X) | j(K<<(uint(q)%32)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if L != 0 {
		o = o + K
		q = L
		goto j
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if N == 0 {
		w = e
		goto d
	}
	r = e
	s = N
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(s)>>3)&28)), 0, 4)))
	if i(u(Y)>>(uint(s)%32))&1 == 0 {
		w = r
		goto d
	}
	t = r + 1
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if O != 0 {
		r = t
		s = O
		goto k
	}
	w = t
d:
	x = w - e
	goto c
i:
	g = 0
l:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 1))))
	if Z == n {
		g = g + 1
		goto l
	}
	x = g + 0
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	return c
g:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = l
	*J(p.Add(a, u(d))) = l
	z = l1 + 1
	A = y
m:
	Q = d + i(u(A)>>3)&28
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = 1
	*I(p.Add(a, u(Q))) = i(j(ae) | j(R<<(uint(A)%32)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if S != 0 {
		z = z + R
		A = S
		goto m
	}
	T = i(*B(p.Add(a, u(c))))
	if T == 0 {
		h = c
		goto a
	}
	C = c
	D = T
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(D)>>3)&28)), 0, 4)))
	if i(u(af)>>(uint(D)%32))&1 != 0 {
		h = C
		goto a
	}
	E = C + 1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if U != 0 {
		C = E
		D = U
		goto n
	}
	h = E
	goto a
}
func Fn9684(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n i
	_, _, _ = c, f, j
	b = *I(p.Add(a, base.MemoryEA(m, 0, 14776256, 4)))
	if b == -1 {
		goto b
	}
	c = Fn9639(m, 17902020, 1020277, 46)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, k[10]))
	if e == -1 {
		goto b
	}
	f = Fn8117(m, 17902020, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, k[10]))
	if h == -1 {
		goto b
	}
	j = Fn9639(m, 17902020, 9359890, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn22860(m)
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
func Fn9704(m *base.Module, l0 int32) {
	a := m.M
	var h, d, e, j, f, c, g, b, k, l, n, o, q, r i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		d = *I(p.Add(a, v(u(l0))+4))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		j = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = e
		if d == l0 {
		} else {
			c = d
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				b = c + 8
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+12))
					n = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, u(b)))
					r = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				Fn9018(m, c, 32)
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
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 59652324 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 72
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
func Fn9861(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, d, j, e, k, l, n, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4)))
	d = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if n != 1 {
		switch e {
		case 0, 4:
			b = d
		case 1, 3:
			b = d ^ 1
		default:
			b = 0
		}
	} else {
		b = base.B2i32(u(e+-3) < 2)
	}
	return base.I64_extend_i32_u(b)
}
func Fn9868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l, n, o, q, r, s i
	_, _, _, _ = c, e, n, r
	c = Fn28764(m, l2, 1017215, 14)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9813(m, l2, 40)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 164, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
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
	Fn12017(m, l0, l1, l2, 0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9813(m, l2, 41)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn10026(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, c, e i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if u(g-d) < 32 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = d + 32
	c = d
b:
	if c == 0 {
		goto c
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(e)
	*B(p.Add(a, v(u(c))+4)) = b(e)
	*I(p.Add(a, u(c))) = 0
c:
	return c
a:
	h = Fn52150(m, l0, 32)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = h
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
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
	return 0
}
func Fn10069(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var n, o, q, d, e, f, c, r, g, s, t i
	var k, l j
	n = l4
	o = l5
	q = l7
	d = l8
	e = l9
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = k
	f = 0
	*H(p.Add(a, v(u(l0))+16)) = h(f)
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l6
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = f
	base.MemoryFill(m, l0+56, i(0), i(40))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	r = 1
	*B(p.Add(a, v(u(l0))+136)) = b(r)
	*J(p.Add(a, v(u(l0))+128)) = 0
	l = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = l
	*J(p.Add(a, v(u(l0))+112)) = l
	*H(p.Add(a, v(u(l0))+108)) = h(c)
	*B(p.Add(a, v(u(l0))+107)) = b(o)
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	*I(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+96)) = l2
	if l3 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	g = 0
	*H(p.Add(a, v(u(l0))+104)) = h(g)
	*I(p.Add(a, v(u(l0))+48)) = g
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+145)) = b(q)
	*B(p.Add(a, v(u(l0))+144)) = b(e)
	*I(p.Add(a, u(l0))) = 9766520
	if d == 0 {
	} else {
		s = *I(p.Add(a, v(u(l0))+100))
		*I(p.Add(a, v(u(l0))+100)) = s | 64
	}
	if e == 0 {
	} else {
		t = *I(p.Add(a, v(u(l0))+100))
		*I(p.Add(a, v(u(l0))+100)) = t | 32
	}
	return l0
}
func Fn10624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, c, e, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = d - f
	if b < 1 {
		goto a
	}
	g = Fn28751(m, l1, d, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l1))+4))
	if c == 0 {
		goto c
	}
	e = *I(p.Add(a, u(l1)))
	j = *I(p.Add(a, v(u(l0))+96))
	base.MemoryCopy(m, e+j-c, e, c)
c:
	if b == 0 {
		goto d
	}
	k = *I(p.Add(a, u(l1)))
	base.MemoryFill(m, k, i(48), b)
d:
	l = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l1))+4)) = l
a:
	return
b:
	return
}
func Fn10664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, g, e, f, h, j i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = 0
	for {
		d = b + 1
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+b)), 0, 1))))
		if g == 32 {
			b = d
			continue
		}
		break
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = 15078284
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	f = b + 0
	if u(f) <= u(e) {
		h = Fn28761(m, l2, f+c, e-d+1)
		a = m.M
		j = m.ExcPending
		if j != 0 {
			return 0
		}
		return l2
	}
	*I(p.Add(a, v(u(l2))+4)) = 0
	return l2
}
func Fn10720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, h, d i
	var e, k, l j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = Fn10627(m, l0, l3, l1, l2, c+8, 16777215, -8388608, 8388607)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	k = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(k)
	l = j(v(e) >> 8)
	*B(p.Add(a, v(u(d))+1)) = b(l)
	m.G0 = c + 16
	return g
}
func Fn10807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, j i
	c = m.G0
	a = c - 48
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 412, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, a+8, i(0), i(40))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 4))) = 1
b:
	h = Fn28816(m, a+8, l1)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 48
		return h
	}
a:
	return 0
}
func Fn10831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, s, t, w, x, d, e, y j
	var z, c, b, f, h, k, A, C, l, n, o, q, D, E, F, G i
	g = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	r = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	s = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	t = j(*B(p.Add(a, v(u(b))+1)))
	w = j(*B(p.Add(a, u(b))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r<<8 | s | t<<16 | w<<24
	if 6 < u(f) {
		d = g
		goto a
	}
	h = i(1) << (uint(f) % 32)
	if h&6 != 0 {
		goto b
	}
	if h&24 != 0 {
		goto c
	}
	if i(1)<<(uint(f)%32)&96 == 0 {
		d = g
		goto a
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	C = i(*B(p.Add(a, v(u(b))+5)))
	l = k&255<<16 | A | C<<8
	if k < 0 {
		goto d
	}
	n = l
e:
	d = base.I64_extend_i32_s(n)
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = d
	e = *J(p.Add(a, u(c)))
	D = base.B2i32(e == 0)
	if e == 0 {
		goto f
	}
	y = *J(p.Add(a, v(u(c))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i, i, j))(m, l1, l2, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = u(y)
f:
	m.G0 = c + 16
	return D
c:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	q = 8
	d = base.I64_extend16_s(base.I64_extend_i32_u(o<<(uint(q)%32)|i(u(o)>>(uint(q)%32)))) * 100
	goto a
b:
	x = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	d = x * 10000
	goto a
d:
	n = l | -16777216
	goto e
g:
	return 0
}
func Fn10875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 412, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	if l2&32 == 0 {
		goto c
	}
	return 1
a:
	b = 1
	if l2&b == 0 {
		goto d
	}
	return 0
b:
	return 0
c:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
	goto a
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 0 {
		c = b
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = base.B2i32(j == 0)
e:
	return c
}
func Fn10891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 412, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	if l2&32 == 0 {
		goto c
	}
	return 1
a:
	b = 1
	if l2&b == 0 {
		goto d
	}
	return 0
b:
	return 0
c:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
	goto a
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 0 {
		c = b
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = base.B2i32(j == 0)
e:
	return c
}
func Fn10898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 412, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	if l2&32 == 0 {
		goto c
	}
	return 1
a:
	b = 1
	if l2&b == 0 {
		goto d
	}
	return 0
b:
	return 0
c:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
	goto a
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 0 {
		c = b
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = base.B2i32(j == 0)
e:
	return c
}
func Fn10942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, j, k, l, c, d, e, f, g, n, o, q, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if b != 1 {
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
		c = k
		d = l
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		c = h
		d = j
	}
	e = *I(p.Add(a, v(u(l0))+144))
	if u(l3) < u(d) {
		f = l3
	} else {
		f = d
	}
	if u(l3) < u(c) {
		g = l3
	} else {
		g = c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i, i, i) i)(m, e, l1+b, f, l2+b, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	return q
}
func Fn11062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var l, d, n, e, c, o, f, q i
	var g, k j
	l = l4
	d = l6
	n = l7
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = g
	e = 0
	*H(p.Add(a, v(u(l0))+16)) = h(e)
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = e
	base.MemoryFill(m, l0+56, i(0), i(40))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	o = 1
	*B(p.Add(a, v(u(l0))+136)) = b(o)
	*J(p.Add(a, v(u(l0))+128)) = 0
	k = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = k
	*J(p.Add(a, v(u(l0))+112)) = k
	*H(p.Add(a, v(u(l0))+108)) = h(c)
	*B(p.Add(a, v(u(l0))+107)) = b(n)
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	*I(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+96)) = l2
	if l3 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	f = 0
	*H(p.Add(a, v(u(l0))+104)) = h(f)
	*I(p.Add(a, v(u(l0))+48)) = f
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = i(u(l2) >> 3)
	*I(p.Add(a, v(u(l0))+152)) = l2 & 7
	*B(p.Add(a, v(u(l0))+148)) = b(d)
	*I(p.Add(a, v(u(l0))+144)) = l5
	*I(p.Add(a, u(l0))) = 9769000
	q = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = q | 32
	if l3 != 0 {
	} else {
		*B(p.Add(a, v(u(l0))+106)) = b(d)
	}
	return l0
}
func Fn11504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, e, d, h, f, j, g i
	c = 0
	a = -40
c:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[11]))), 0, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[12]))), 0, 4)))
	if l1 < d {
		goto a
	}
	if e+d <= l1 {
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = 2
	j = *I(p.Add(b, base.MemoryEA(m, v(u(h+(l1-d)<<(uint(f)%32)+c<<(uint(f)%32))), 0, 4)))
	return j
b:
	return 433701
a:
	g = a + 4
	if g != 0 {
		c = e + c
		a = g
		goto c
	}
	goto b
	goto b
}
func Fn11513(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j i
	d = m.G0
	b = d - 16
	m.G0 = b
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if u(c) < 7 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 664, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 6
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(b))) = c
	Fn52178(m, 1426, 0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(6 < u(c))
a:
	return 0
}
func Fn12169(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, b, d, e, k, l, f, n, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 1 < u((h+9)&255) {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if c == 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+116))
	b = j
	d = c << 2
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	f = m.T0[l].(func(*base.Module, i) i)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	g = d + -4
	if g != 0 {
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
func Fn12183(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, k, l, c, n, o, q, r, s, e, f i
	var t, g, h d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = *I(p.Add(a, v(u(l0))+160))
	if k < j {
		goto a
	}
	h = d(0)
	f = 1
b:
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	return h
a:
	l = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 4)))
	t = m.T0[o].(func(*base.Module, i) d)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	if e != 0 {
		goto d
	}
	g = t
e:
	h = g
	f = e
	goto b
c:
	return d(0)
d:
	g = d(0)
	goto e
}
func Fn12272(m *base.Module, l0 int32) {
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
func Fn12334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, b, k, l, d, n, o, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != f {
		b = c
		goto a
	}
	g = Fn12336(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		e = 1
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+8))
	b = j
a:
	*I(p.Add(a, v(u(l0))+8)) = b + 1
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(d)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<(uint(d)%32))), 0, 4))) = o
	e = 0
c:
	return e
b:
	return 0
}
func Fn12335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, b, k, l, d, n, o, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != f {
		b = c
		goto a
	}
	g = Fn12336(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		e = 1
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+8))
	b = j
a:
	*I(p.Add(a, v(u(l0))+8)) = b + 1
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(d)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<(uint(d)%32))), 0, 4))) = o
	e = 0
c:
	return e
b:
	return 0
}
func Fn12371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, d, r, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 245 {
		goto c
	}
	j = Fn12363(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l == 0 {
		goto d
	}
	return 0
b:
	return 1
c:
	d = 0
	Fn52178(m, 3147, d, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(s)
		goto b
	}
a:
	return 0
d:
	n = *I(p.Add(a, v(u(l0))+172))
	o = Fn11016(m, n, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
}
func Fn12441(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, h, j, e, k, l i
	var c d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	c = m.T0[g].(func(*base.Module, i) d)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_lt(c, d(-9.223372036854776e+18)) != 0 {
		goto b
	}
	if base.F64_gt(c, d(9.223372036854775e+18)) == 0 {
		goto c
	}
b:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if j != 0 {
		goto d
	}
	e = 774777
e:
	Fn13471(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return 0
c:
	return base.I64_trunc_sat_f64_s(base.F64_nearest(c))
a:
	return 0
d:
	e = 984066
	goto e
}
func Fn13079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g i
	var c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6244, 4)))
	*I(p.Add(a, v(u(b))+v(k[13]))) = 0
	c = *J(p.Add(a, v(u(b))+1432))
	*J(p.Add(a, v(u(b))+1432)) = c & -31457281
	f = Fn13080(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*J(p.Add(a, v(u(b))+1432)) = c
	*I(p.Add(a, v(u(b))+v(k[13]))) = e
	return f
}
func Fn13112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, j, k, c, l, n, o, q, r i
	_, _, _ = d, j, q
	d = Fn28764(m, l2, 1476028, 11)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9813(m, l2, 44)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+112))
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
func Fn13352(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, h, j, k, e, l, n, o, q, r, s, f i
	var t, g d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1690, 1))))
	if j == 0 {
		goto a
	}
	f = 1
	g = d(0)
b:
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	return g
a:
	k = *I(p.Add(a, v(u(l0))+160))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	t = m.T0[n].(func(*base.Module, i) d)(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		q = *I(p.Add(a, v(u(l0))+160))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
		f = s
		g = t
		goto b
	}
	return d(0)
}
func Fn13935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn13957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, e, C, n, D, o, E j
	var q, f, r, s, b, c, d, F, t, G, H, w, x, y, K, z i
	var g, h, k, A, L, B i
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if l&1 == 0 {
		s = 64
		b = base.I32_div_s(l1, s)
		c = l1 - b<<6
		d = base.I32_div_s(l2, s)
		if b != d {
			if c == 0 {
				x = l1
			} else {
				H = *I(p.Add(a, u(l0)))
				w = H + b<<3 + 8
				D = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				o = -1
				*J(p.Add(a, u(w))) = D & (o<<(uint(base.I64_extend_i32_u(c))%64) ^ o)
				x = l1 - c + 64
			}
			y = l2 - d<<6
			if y == 0 {
				g = d
			} else {
				K = *I(p.Add(a, u(l0)))
				z = K + d<<3 + 8
				E = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
				*J(p.Add(a, u(z))) = E & (j(-1) << (uint(base.I64_extend_i32_u(y)) % 64))
				g = l2 >> 6
			}
			h = base.I32_div_s(x, i(64))
			if g <= h {
			} else {
				k = h<<3 + 8
				A = g - h
				for {
					L = *I(p.Add(a, u(l0)))
					*J(p.Add(a, base.MemoryEA(m, v(u(L+k)), 0, 8))) = 0
					B = A + -1
					if B != 0 {
						k = k + 8
						A = B
						continue
					}
					break
					break
				}
			}
		} else {
			F = *I(p.Add(a, u(l0)))
			t = F + b<<3 + 8
			C = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			G = base.I32_rem_s(l2, i(64))
			n = -1
			*J(p.Add(a, u(t))) = C & (j(1)<<(uint(base.I64_extend_i32_u(G))%64) + n<<(uint(base.I64_extend_i32_u(c))%64) ^ n)
		}
		return
	}
	q = 1
	f = l1 + q
	r = l2 + q
	if r != 64 {
		e = j(1)<<(uint(base.I64_extend_i32_u(r))%64) + j(-1)<<(uint(base.I64_extend_i32_u(f))%64)
	} else {
		if f == 64 {
			e = 0
		} else {
			e = j(-1) << (uint(base.I64_extend_i32_u(f)) % 64)
		}
	}
	*J(p.Add(a, u(l0))) = l & (e ^ -1)
	return
}
func Fn14326(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 88)
	a = m.M
	return
a:
	return
}
func Fn14338(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 96)
	a = m.M
	return
a:
	return
}
func Fn14766(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, k, l, n, o, q, r, d i
	var s, t, w j
	_, _ = h, l
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e != 1 {
		d = 0
		goto b
	}
	b = 17820852
	f = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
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
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1208, 8)))
	t = *J(p.Add(a, v(u(l0))+1200))
	w = *J(p.Add(a, v(u(l0))+1192))
	k = *I(p.Add(a, v(u(l0))+1184))
	l = Fn9550(m, 17820852)
	a = m.M
	n = Fn60877(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn52096(m, l0, n, w, k, t, s)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = base.B2i32(q == 0)
b:
	return d
a:
	return 0
}
func Fn14963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn15015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, G, c, d, l, e, f, n, o, g, q, r, s, h, k i
	var t, K, w, L, x, N, y, z, A, C, D, E, O, P, Q i
	var R, S j
	F = m.G0
	b = Fn9012(m, 20)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = R
	c = 0
	*I(p.Add(a, u(b))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = d
	l = d + 6
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	f = e & -4
	if f == c {
		h = c
		goto d
	}
	n = c
	o = f
	g = l
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = base.I32_rotl((i(u(q*-862048943)>>17)|q*380141568)*461845907^n, i(13))*5 + -430675100
	s = o + -4
	if s != 0 {
		n = r
		o = s
		g = g + 4
		goto e
	}
	h = r
d:
	k = l + f
	t = 0
	switch e & 3 {
	default:
		z = h
	case 1:
		x = t
		goto b
	case 2:
		w = t
		goto c
	case 3:
		goto f
	}
g:
	A = z ^ e
	C = 16
	D = (i(u(A)>>(uint(C)%32)) ^ A) * -2048144789
	E = (i(u(D)>>13) ^ D) * -1028477387
	*I(p.Add(a, v(u(b))+4)) = i(u(E)>>(uint(C)%32)) ^ E
	O = Fn15052(m, l0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	return O
a:
	return 0
b:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	y = x ^ N
	z = (i(u(y*-862048943)>>17)|y*380141568)*461845907 ^ h
	goto g
c:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	x = L<<8 | w
	goto b
f:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	w = K << 16
	goto c
h:
	Q = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = F
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
}
func Fn15103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn15117(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, h, f, j, k, c, l, n, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if l0 != d {
			k = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
			if d == k {
				g = b
			} else {
				c = d
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if l != 0 {
						c = l
						continue
					}
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					if n != 0 {
						c = n
						continue
					}
					break
					break
				}
				g = c
			}
		} else {
			*I(p.Add(a, u(b))) = 0
			e = b
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				if h == 0 {
					g = e
					break
				}
				f = h
				for {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if j != 0 {
						f = j
						continue
					}
					break
					break
				}
				e = f
				continue
				break
			}
		}
		return g
	}
	return 0
}
func Fn15125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn15129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, d, h, j, c, k, l, n, o, q, r i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, u(l0))))
	if f != 1 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+4))
	c = g
c:
	if c == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, c, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
d:
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	return r
b:
	d = Fn15747(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		j = 1
		*B(p.Add(a, u(l0))) = b(j)
		*I(p.Add(a, v(u(l0))+4)) = d
		c = d
		goto c
	}
e:
	return 0
}
func Fn15159(m *base.Module, l0 int32) {
	a := m.M
	var h, d, e, j, f, c, g, b, k, l, n, o, q, r, s, t i
	var w i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		d = *I(p.Add(a, v(u(l0))+4))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		j = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = e
		if d == l0 {
		} else {
			c = d
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				b = c + 8
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+24))
					n = *I(p.Add(a, v(u(b))+32))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+12))
					r = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, u(b)))
					w = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				Fn9018(m, c, 48)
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
func Fn15183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn15187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn15296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, j, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if e != 0 {
		goto b
	}
	b = l0 + 100
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = Fn9471(m, d, b)
	a = m.M
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, c, g, l0+564)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		goto a
	}
	return 1
b:
	f = *I(p.Add(a, u(l0)))
	b = f
	goto c
a:
	return 0
d:
	return 0
}
func Fn15339(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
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
	h = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, u(l0)))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return
}
func Fn15341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn15719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, d, j, c, k, l, e, f i
	g = Fn15676(m, l1, l0+104)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if b&d == b {
		f = b
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+80))
	c = j & (d ^ -1) & b
	if c == 0 {
		e = b
		goto c
	}
	Fn15679(m, g, l0+132, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+84))
	e = l
c:
	f = e ^ c
b:
	*I(p.Add(a, v(u(l0))+88)) = 3
	*I(p.Add(a, v(u(l0))+92)) = f
	return
a:
	return
}
func Fn15859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, H, q, g, c, h, J, e, y, z, K, f, A, j, L i
	var r, C, k, N, s, D, t, l, O, n, P, w, Q, R, o, E i
	var T, x, F, U, V, W i
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto h
	}
	e = (c + -1) & g
a:
	y = *I(p.Add(a, u(l0)))
	z = y + e<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f = K
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A != l1 {
		f = A
		goto i
	}
	if f == l0+12 {
		goto j
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(h) {
		goto k
	}
	r = j & (c + -1)
b:
	if r == e {
		goto c
	}
j:
	C = *I(p.Add(a, u(l1)))
	if C == 0 {
		goto l
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	s = k & (c + -1)
d:
	if s == e {
		goto c
	}
l:
	*I(p.Add(a, u(z))) = 0
c:
	D = 0
	t = *I(p.Add(a, u(l1)))
	if t == D {
		w = D
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(h) {
		goto n
	}
	n = l & (c + -1)
f:
	if n == e {
		w = t
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y+n<<2)), 0, 4))) = f
	P = *I(p.Add(a, u(l1)))
	w = P
e:
	*I(p.Add(a, u(f))) = w
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(Q)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = R + -1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	E = 0
	*I(p.Add(a, v(u(d))+4)) = E
	if o == E {
		goto o
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if T != 1 {
		goto g
	}
	x = o + 8
	F = o + 20
	Fn15673(m, F)
	a = m.M
	Fn15673(m, F)
	a = m.M
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < U {
		goto g
	}
	V = *I(p.Add(a, u(x)))
	W = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
g:
	Fn9058(m, o)
	a = m.M
o:
	m.G0 = d + 16
	return H
h:
	if u(g) < u(c) {
		e = g
		goto a
	}
	J = base.I32_rem_u_s(g, c)
	e = J
	goto a
k:
	if u(j) < u(c) {
		r = j
		goto b
	}
	L = base.I32_rem_u_s(j, c)
	r = L
	goto b
m:
	if u(k) < u(c) {
		s = k
		goto d
	}
	N = base.I32_rem_u_s(k, c)
	s = N
	goto d
n:
	if u(l) < u(c) {
		n = l
		goto f
	}
	O = base.I32_rem_u_s(l, c)
	n = O
	goto f
}
func Fn16110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn16141(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, h, s, e, j, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -24
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+12))
					n = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, u(b)))
					r = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = s
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, t-e)
		a = m.M
	}
	return
}
func Fn16153(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, h, s, e, j, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -24
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+12))
					n = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, u(b)))
					r = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = s
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, t-e)
		a = m.M
	}
	return
}
func Fn16161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, o, g, c, h, G, e, x, y, H, f, z, j, J i
	var q, A, k, K, r, C, s, l, L, n, N, t, O, P, w, D i
	var Q, R i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = d + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	e = (c + -1) & g
a:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto h
	}
	if f == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == e {
		goto c
	}
i:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == e {
		goto c
	}
k:
	*I(p.Add(a, u(y))) = 0
c:
	C = 0
	s = *I(p.Add(a, u(l1)))
	if s == C {
		t = C
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == e {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+n<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(f))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(o))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if w == D {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if Q != 1 {
		goto o
	}
	Fn15382(m, w+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
o:
	Fn9058(m, w)
	a = m.M
n:
	m.G0 = d + 16
	return F
g:
	if u(g) < u(c) {
		e = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	e = G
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
p:
	return 0
}
func Fn16162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, o, g, c, h, G, e, x, y, H, f, z, j, J i
	var q, A, k, K, r, C, s, l, L, n, N, t, O, P, w, D i
	var Q, R i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = d + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	e = (c + -1) & g
a:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto h
	}
	if f == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == e {
		goto c
	}
i:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == e {
		goto c
	}
k:
	*I(p.Add(a, u(y))) = 0
c:
	C = 0
	s = *I(p.Add(a, u(l1)))
	if s == C {
		t = C
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == e {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+n<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(f))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(o))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if w == D {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if Q != 1 {
		goto o
	}
	Fn15392(m, w+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
o:
	Fn9058(m, w)
	a = m.M
n:
	m.G0 = d + 16
	return F
g:
	if u(g) < u(c) {
		e = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	e = G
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
p:
	return 0
}
func Fn16252(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, b, g, h, j, k, l, n, o, d, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == e {
			d = c
		} else {
			f = e
			for {
				b = f + -24
				g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
				if -1 < g {
				} else {
					h = *I(p.Add(a, v(u(b))+12))
					j = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, h, j&2147483647)
					a = m.M
				}
				k = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < k {
				} else {
					l = *I(p.Add(a, u(b)))
					n = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				if b != c {
					f = b
					continue
				}
				break
				break
			}
			o = *I(p.Add(a, u(l0)))
			d = o
		}
		*I(p.Add(a, v(u(l0))+4)) = c
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, d, q-d)
		a = m.M
		*I(p.Add(a, v(u(l0))+8)) = 0
		*J(p.Add(a, u(l0))) = 0
	}
	return
}
func Fn16339(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, b, g, h, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c == d {
	} else {
		b = c + -12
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
				b = b + -12
				continue
			}
			break
			break
		}
	}
	return
}
func Fn16508(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 28)
	a = m.M
	return
a:
	return
}
func Fn16548(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 36)
	a = m.M
	return
a:
	return
}
func Fn16576(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d, g, f, h, b, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	c = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, v(u(l0))+4))
	if c == e {
		b = c
	} else {
		d = c
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9018(m, g, 4096)
			a = m.M
			f = d + 4
			if f != e {
				d = f
				continue
			}
			break
			break
		}
		h = *I(p.Add(a, u(l0)))
		b = h
	}
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = b
		j = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, b, j-b)
		a = m.M
	}
	return l0
}
func Fn16640(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 128)
	a = m.M
	return
a:
	return
}
func Fn16650(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 40)
	a = m.M
	return
a:
	return
}
func Fn16769(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, h, j, c, e, k, l i
	_ = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if d == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+160)) = 0
b:
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+208)) = b(c)
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+84)) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if e == c {
		goto c
	}
	Fn9848(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 1))) = b(l)
	return
a:
	return
}
func Fn16971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn17037(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, h, j, e, k, l i
	var c d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	c = m.T0[g].(func(*base.Module, i) d)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_lt(c, d(-9.223372036854776e+18)) != 0 {
		goto b
	}
	if base.F64_gt(c, d(9.223372036854775e+18)) == 0 {
		goto c
	}
b:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if j != 0 {
		goto d
	}
	e = 774777
e:
	Fn13471(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return 0
c:
	return base.I64_trunc_sat_f64_s(base.F64_nearest(c))
a:
	return 0
d:
	e = 984066
	goto e
}
func Fn17224(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, h, j, e, k, l i
	var c d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	c = m.T0[g].(func(*base.Module, i) d)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_lt(c, d(-9.223372036854776e+18)) != 0 {
		goto b
	}
	if base.F64_gt(c, d(9.223372036854775e+18)) == 0 {
		goto c
	}
b:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if j != 0 {
		goto d
	}
	e = 774777
e:
	Fn13471(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return 0
c:
	return base.I64_trunc_sat_f64_s(base.F64_nearest(c))
a:
	return 0
d:
	e = 984066
	goto e
}
func Fn17592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k i
	var l j
	_ = g
	if l0 == l1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9058(m, d)
	a = m.M
b:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	f = *I(p.Add(a, v(u(l1))+8))
	if f == 0 {
		goto c
	}
	b = 0
	g = Fn17730(m, l0, l1, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	return l0
a:
	return l0
c:
	*I(p.Add(a, v(u(l0))+8)) = 0
	k = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = k
	goto a
d:
	return 0
}
func Fn17647(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, d, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(e) < 2 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = e + -1
	return l0
a:
	return l0
b:
	f = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(f))) = g
	Fn9058(m, c)
	a = m.M
	goto b
d:
	d = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if j != 1 {
		goto e
	}
	Fn9058(m, d)
	a = m.M
e:
	if h == 0 {
		goto a
	}
	Fn9018(m, h, 1)
	a = m.M
	goto a
c:
	*I(p.Add(a, v(u(c))+4)) = 0
	goto d
}
func Fn17700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, k, l, n i
	var c j
	_, _ = f, k
	d = m.G0
	a = d - 32
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	e = 3
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(e)
	f = Fn17672(m, l0+168, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	k = Fn17561(m, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn17709(m, l0, l1, l2)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn17803(m *base.Module, l0 int32) {
	a := m.M
	var d, c, h, j, b, e, n, f, o, k, q, g, l, r i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == h {
			g = c
			l = d
		} else {
			j = h
			for {
				b = j + -52
				e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
				if e == 0 {
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = e
					n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
					Fn9018(m, e, n-e)
					a = m.M
				}
				f = *I(p.Add(a, v(u(b))+16))
				if f == 0 {
				} else {
					*I(p.Add(a, v(u(b))+20)) = f
					o = *I(p.Add(a, v(u(b))+24))
					Fn9018(m, f, o-f)
					a = m.M
				}
				if b != c {
					j = b
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(l0)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			g = q
			l = k
		}
		*I(p.Add(a, v(u(d))+4)) = c
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		Fn9018(m, g, r-g)
		a = m.M
	}
	return
}
func Fn17815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn17817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn18112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn18232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q i
	_, _, _ = c, k, o
	c = Fn28764(m, l2, 1475775, 9)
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
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(j) < 2 {
		goto b
	}
	k = Fn9813(m, l2, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn12017(m, l0, l1, l2, 1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = Fn9813(m, l2, 41)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn18298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, c, g, h, j i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 4294967300
	e = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = f * 36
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
func Fn18651(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, g, h, a, k, b, l, n i
	var e, f j
	_ = l
	d = l1 + 1
	g = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if -1 < g {
		b = d
		goto a
	}
	h = i(*S(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	if -1 < h {
		goto b
	}
	a = l1 + 3
	e = 8
c:
	k = i(*S(p.Add(c, base.MemoryEA(m, v(u(a+-1)), 0, 1))))
	if 0 <= k {
		b = a
		goto a
	}
	f = e + -1
	if base.B2i32(f == 0) == 0 {
		a = a + 1
		e = f
		goto c
	}
	b = 0
a:
	l = Fn20686(m, l0, b)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
b:
	b = l1 + 2
	goto a
d:
	return
}
func Fn18763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, e, f, g, h, k, l, n, o, q i
	var r j
	d = m.G0
	c = Fn18759(m, l1, 1, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	Fn18764(m, l1, c+16, l2, l3)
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
func Fn19143(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, r, s, t, d, e, f, w, h, x, c i
	var g i
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 684, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		goto d
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 680, 4)))
	m.T0[s].(func(*base.Module, i))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return 0
d:
	d = l0 + 106
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 190, 1))))
	f = *I(p.Add(a, v(u(l0))+184))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if w != 1 {
		goto e
	}
	switch f {
	case 0, 1:
		goto f
	default:
		c = 0
	case 3, 4:
		goto g
	}
a:
	g = c
c:
	return g
b:
	return 0
e:
	if 7 < u(f) {
		c = e
		goto a
	}
	if i(1)<<(uint(f)%32)&138 == 0 {
		c = e
		goto a
	}
	c = e ^ 1
	goto a
g:
	x = 0
	*B(p.Add(a, u(d))) = b(x)
	g = 1
	goto c
f:
	h = 0
	*B(p.Add(a, u(d))) = b(h)
	g = h
	goto c
}
func Fn19278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn19387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, f j
	var c, d, g, q, h, r, s, t, l, n i
	e = 0
	c = Fn12992(m, l0, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = e
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	g = 0
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, v(u(c))+120)) = l2
	q = 8
	*B(p.Add(a, v(u(c))+98)) = b(q)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = e
	o = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	f = o * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		h = -1
	} else {
		h = base.I32_wrap_i64(f)
	}
	*I(p.Add(a, v(u(c))+80)) = h
	r = 13
	*B(p.Add(a, v(u(c))+98)) = b(r)
	*I(p.Add(a, u(c))) = 9793008
	s = 0
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	t = 1
	*B(p.Add(a, v(u(c))+107)) = b(t)
	l = *I(p.Add(a, k[14]))
	if 1073741823 < u(l) {
		n = -1
	} else {
		n = l << 2
	}
	*I(p.Add(a, v(u(c))+80)) = n
	return c
}
func Fn19421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, c, f j
	var o, g, d, q, r, e, s, k, t, w, x i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = l
	o = 12
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = n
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
	q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	r = 256
	*H(p.Add(a, v(u(l0))+96)) = h(r)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = f
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = base.I64_extend_i32_u(l2)
	*I(p.Add(a, u(l0))) = 9948728
	t = 8
	*B(p.Add(a, v(u(l0))+98)) = b(t)
	*I(p.Add(a, v(u(l0))+80)) = l3
	w = i(*B(p.Add(a, v(u(l0))+107)))
	if w != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = l3 + 1
	}
	x = 1
	*B(p.Add(a, v(u(l0))+103)) = b(x)
	return l0
}
func Fn20162(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, g, e, h i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10179196
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	*I(p.Add(a, v(u(l0))+160)) = c
	if d == c {
		goto a
	}
	Fn20145(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+36)) = e
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	h = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, h)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return
b:
	return
}
func Fn20173(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, g, e, h i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10179196
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	*I(p.Add(a, v(u(l0))+160)) = c
	if d == c {
		goto a
	}
	Fn20145(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+36)) = e
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	h = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, h)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return
b:
	return
}
func Fn20184(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, g, e, h i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10179196
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	*I(p.Add(a, v(u(l0))+160)) = c
	if d == c {
		goto a
	}
	Fn20145(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+36)) = e
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	h = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, h)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return
b:
	return
}
func Fn20197(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, g, e, h i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10179196
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	*I(p.Add(a, v(u(l0))+160)) = c
	if d == c {
		goto a
	}
	Fn20145(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+36)) = e
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	h = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, h)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return
b:
	return
}
func Fn20306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, d, k, s, c, e, l, t, w, n, o, f i
	var q, x, r j
	g = 0
	if l2 != 0 {
		goto b
	}
	h = l0 + 56
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if d == 0 {
		f = g
		goto a
	}
	k = Fn9798(m, 184)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if k == 0 {
		f = g
		goto a
	}
	q = 0
	c = Fn12990(m, k)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = q
	e = 1
	*I(p.Add(a, v(u(c))+136)) = e
	*B(p.Add(a, v(u(c))+132)) = b(e)
	*I(p.Add(a, v(u(c))+128)) = e
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = d
	t = 8
	*B(p.Add(a, v(u(c))+98)) = b(t)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(l)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(w)
	x = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	r = x * 21
	if base.I32_wrap_i64(j(v(r)>>32)) != 0 {
		goto e
	}
	n = base.I32_wrap_i64(r)
f:
	*I(p.Add(a, v(u(c))+80)) = n
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(o)
	*I(p.Add(a, v(u(c))+172)) = o
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9858840
	f = c
a:
	return f
b:
	h = l1
	goto c
d:
	return 0
e:
	n = -1
	goto f
}
func Fn20481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, j, V, k, W, x, X, l, Y, y, Z, b i
	var aa, c, z, A, B, C, D, E, F, G, d, H, n, o, ab, q i
	var ac, J, ad, r, ae, K, af, e, ag, f, L, N, O, P, Q, R i
	var T, U i
	_, _, _, _ = W, Y, ac, ae
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	j = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	W = base.B2i32(k < j)
	if k < j {
		goto e
	}
	x = h
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	Y = base.B2i32(l < 0)
	if l < 0 {
		goto g
	}
	y = l1
h:
	Z = *I(p.Add(a, v(u(l1))+4))
	if l < 0 {
		goto i
	}
	b = l
j:
	aa = *I(p.Add(a, v(u(h))+4))
	if k < j {
		goto k
	}
	c = k
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		goto o
	}
	if c == b {
		E = j
		goto b
	}
	if u(c) < u(b) {
		goto p
	}
	B = 1
q:
	F = B
r:
	G = base.I32_extend8_s(F)
	if G < 0 {
		goto s
	}
	d = g
t:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(G)>>29)&4)), 0, 4)))
	if H != 0 {
		g = H
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	o = 0
	ab = *I(p.Add(a, u(l1)))
	q = i(*S(p.Add(a, v(u(l1))+11)))
	ac = base.B2i32(q < o)
	if q < o {
		goto u
	}
	J = l1
v:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	ae = base.B2i32(r < 0)
	if r < 0 {
		goto w
	}
	K = n
x:
	af = *I(p.Add(a, v(u(n))+4))
	if r < 0 {
		goto y
	}
	e = r
z:
	ag = *I(p.Add(a, v(u(l1))+4))
	if q < o {
		goto A
	}
	f = q
B:
	if u(e) < u(f) {
		goto C
	}
	L = f
D:
	N = Fn9463(m, J, K, L)
	a = m.M
	if N != 0 {
		goto E
	}
	if f == e {
		R = o
		goto c
	}
	if u(f) < u(e) {
		goto F
	}
	O = 1
G:
	T = O
H:
	if -1 < base.I32_extend8_s(T) {
		U = d
		goto I
	}
a:
	U = s
I:
	return U
b:
	F = E
	goto r
o:
	C = -1
	if C < A {
		goto J
	}
	D = C
K:
	E = D
	goto b
e:
	x = V
	goto f
g:
	y = X
	goto h
i:
	b = Z
	goto j
k:
	c = aa
	goto l
m:
	z = b
	goto n
p:
	B = -1
	goto q
J:
	D = 1
	goto K
s:
	d = w
	goto t
c:
	T = R
	goto H
E:
	P = -1
	if P < N {
		goto L
	}
	Q = P
M:
	R = Q
	goto c
u:
	J = ab
	goto v
w:
	K = ad
	goto x
y:
	e = af
	goto z
A:
	f = ag
	goto B
C:
	L = e
	goto D
F:
	O = -1
	goto G
L:
	Q = 1
	goto M
}
func Fn20542(m *base.Module) int32 {
	b := m.M
	var d, e, f, a, g, h, l, n, o, c i
	var q j
	_ = h
	d = 0
	e = m.G0
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17901396, 4)))
	if f != 0 {
		c = d
		goto b
	}
	a = Fn9013(m, 6904, 9685386)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	h = Fn20536(m, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	o = 0
	*I(p.Add(b, k[15])) = a
	c = base.B2i32(a == o)
b:
	return c
a:
	return 0
d:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9016(m, a)
	b = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn20571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, j, d, k, l, e, f, b, n, g, o, q, r, s i
	_, _ = l, s
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	*I(p.Add(a, v(u(l1))+124)) = h + 1
	c = l0 + 8
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j&15 != 0 {
		goto b
	}
	d = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if k == d {
		goto c
	}
b:
	l = Fn9547(m, c, 0)
	a = m.M
c:
	if l2 != 0 {
		goto d
	}
	e = 0
e:
	f = l0 + e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	g = n + -1
	*I(p.Add(a, v(u(b))+124)) = g
	if g != 0 {
		goto a
	}
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	m.T0[q].(func(*base.Module, i))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
a:
	*I(p.Add(a, u(f))) = l1
	s = Fn9550(m, c)
	a = m.M
	return
d:
	e = 4
	goto e
f:
	return
}
func Fn20605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, c, h, j i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	f = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	c = Fn20596(m, l0, b+8, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = l0
	if c == 0 {
		goto b
	}
	Fn20606(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn20742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, b, k, l, d, n, o, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != f {
		b = c
		goto a
	}
	g = Fn21305(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		e = 1
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+8))
	b = j
a:
	*I(p.Add(a, v(u(l0))+8)) = b + 1
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(d)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<(uint(d)%32))), 0, 4))) = o
	e = 0
c:
	return e
b:
	return 0
}
func Fn21219(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21359(m *base.Module, l0 int32) {
	a := m.M
	var c, b, f, g, d, k, h, l, e, j, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == f {
		e = b
		j = c
		goto b
	}
	g = f
c:
	d = g + -24
	Fn21360(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if d != b {
		g = d
		goto c
	}
	h = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	e = l
	j = h
b:
	*I(p.Add(a, v(u(c))+4)) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	Fn9018(m, e, n-e)
	a = m.M
a:
	return
d:
	return
}
func Fn21921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, c i
	var e, b, h, k, l, f j
	d = 1
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	b = j(1) << (uint(base.I64_extend_i32_u(l2)) % 64)
	if e&b != 0 {
		c = d
	} else {
		g = *I(p.Add(a, v(u(l0))+8))
		h = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
		if h&b != 0 {
			c = d
		} else {
			if l1 == 0 {
				l = *J(p.Add(a, v(u(l0))+16))
				f = l & (b ^ -1)
			} else {
				k = *J(p.Add(a, v(u(l0))+16))
				f = k | b
			}
			*J(p.Add(a, v(u(l0))+16)) = f
			*J(p.Add(a, v(u(l0))+24)) = e | b
			c = 0
		}
	}
	return c
}
func Fn22071(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10265196
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	b = i(u(c) >> 1)
	*I(p.Add(a, v(u(l0))+312)) = b
	*I(p.Add(a, v(u(l0))+308)) = b
	d = *I(p.Add(a, v(u(l0))+204))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+208))
		Fn9058(m, e)
		a = m.M
	}
	f = *I(p.Add(a, v(u(l0))+180))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+184))
		Fn9058(m, g)
		a = m.M
	}
	Fn9018(m, l0, 600)
	a = m.M
	return
}
func Fn22269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, j, d, k, l i
	_ = k
	b = 0
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = f
	if c == b {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, l0+4, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	d = 4
	k = Fn22277(m, l0+d, l1+d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return l0
c:
	m.ExcPending = 0
	m.G0 = e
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
func Fn22425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, l, n, o, q, r, s, t i
	var w j
	b = Fn24176(m, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn24165(m, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	m.T0[n].(func(*base.Module, i))(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 1
	}
a:
	return 0
b:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6072, 8)))
	*J(p.Add(a, v(u(l1))+v(k[16]))) = w + 1
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 92, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
}
func Fn22630(m *base.Module, l0 int32) {
	a := m.M
	var r, h, s, t, f, j, c, b, w, x, l, y, z, g, n, d i
	var e, A, o, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r != 0 {
	} else {
		h = *I(p.Add(a, v(u(l0))+4))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		if s == 0 {
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
			f = h
			for {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
				if j != t {
					f = j
					continue
				}
				break
				break
			}
			c = f
			for {
				b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
				if b == 0 {
				} else {
					*I(p.Add(a, v(u(c))+40)) = 0
					w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
					*I(p.Add(a, v(u(b))+8)) = w + -1
					x = *I(p.Add(a, v(u(b))+8))
					if x != 0 {
					} else {
						l = *I(p.Add(a, v(u(b))+4))
						y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
						if y == 0 {
						} else {
							z = *I(p.Add(a, k[17]))
							g = l
							for {
								n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
								if n != z {
									g = n
									continue
								}
								break
								break
							}
							d = g
							for {
								e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
								if e == 0 {
								} else {
									*I(p.Add(a, v(u(d))+40)) = 0
									A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
									*I(p.Add(a, v(u(e))+8)) = A + -1
									Fn22630(m, e)
									a = m.M
								}
								o = *I(p.Add(a, v(u(d))+28))
								if o != 0 {
									d = o
									continue
								}
								break
								break
							}
						}
					}
				}
				q = *I(p.Add(a, v(u(c))+28))
				if q != 0 {
					c = q
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d i
	var e j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*J(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+8)) = l1
	*B(p.Add(a, v(u(l0))+4)) = b(c)
	*I(p.Add(a, u(l0))) = 1
	Fn22571(m, l0+8, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	e = 0
	*J(p.Add(a, v(u(l0))+24)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = d
	*J(p.Add(a, v(u(l0))+48)) = e
	*I(p.Add(a, v(u(l0))+36)) = l0 + 32
	*I(p.Add(a, v(u(l0))+32)) = 14814388
	return l0
}
func Fn22648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d i
	var e j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*J(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+8)) = l1
	*B(p.Add(a, v(u(l0))+4)) = b(c)
	*I(p.Add(a, u(l0))) = 2
	Fn22571(m, l0+8, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	e = 0
	*J(p.Add(a, v(u(l0))+24)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = d
	*J(p.Add(a, v(u(l0))+48)) = e
	*I(p.Add(a, v(u(l0))+36)) = l0 + 32
	*I(p.Add(a, v(u(l0))+32)) = 14814388
	return l0
}
func Fn22665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, f, d, l, g, n, h, b, o, q, r i
	_ = q
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l0 + 8
	e = Fn59105(m, j, base.I64_extend_i32_s(l1), c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = base.B2i32(e != 0)
	if l2 < 2 {
		b = f
		goto a
	}
	if e == 0 {
		b = f
		goto a
	}
	d = 2
c:
	l = *I(p.Add(a, v(u(l0))+4))
	g = Fn59106(m, l, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = base.B2i32(g != 0)
	if l2 <= d {
		b = h
		goto a
	}
	if g != 0 {
		d = d + 1
		goto c
	}
	b = h
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = Fn22681(m, o, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return b
	}
b:
	return 0
}
func Fn22705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn22731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, o, g, c, h, G, e, x, y, H, f, z, j, J i
	var q, A, k, K, r, C, s, l, L, n, N, t, O, P, w, D i
	var Q, R i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = d + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	e = (c + -1) & g
a:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto h
	}
	if f == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == e {
		goto c
	}
i:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == e {
		goto c
	}
k:
	*I(p.Add(a, u(y))) = 0
c:
	C = 0
	s = *I(p.Add(a, u(l1)))
	if s == C {
		t = C
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == e {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+n<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(f))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(o))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if w == D {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if Q != 1 {
		goto o
	}
	Fn22728(m, w+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
o:
	Fn9058(m, w)
	a = m.M
n:
	m.G0 = d + 16
	return F
g:
	if u(g) < u(c) {
		e = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	e = G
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
p:
	return 0
}
func Fn22825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn22832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn22852(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, h, f, j, k, c, l, n, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if l0 != d {
			k = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
			if d == k {
				g = b
			} else {
				c = d
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if l != 0 {
						c = l
						continue
					}
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					if n != 0 {
						c = n
						continue
					}
					break
					break
				}
				g = c
			}
		} else {
			*I(p.Add(a, u(b))) = 0
			e = b
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				if h == 0 {
					g = e
					break
				}
				f = h
				for {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if j != 0 {
						f = j
						continue
					}
					break
					break
				}
				e = f
				continue
				break
			}
		}
		return g
	}
	return 0
}
func Fn22880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, e, j, k, l, n, o, q, d, h, r, s i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = Fn22881(m, c, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if k&1 == 0 {
		d = e
		goto b
	}
	l = Fn22870(m, c, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn22881(m, c, f, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
b:
	if d == 0 {
		goto c
	}
	h = 1
	*B(p.Add(a, v(u(l0))+5)) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(h)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1040, 1))) = b(s)
c:
	return
a:
	return
}
func Fn22990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn23138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, c, j, e, k, f, l, n, g, o, q, r, s, t, h i
	b = l1
	d = l2
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1680, 4)))
	if j == 2 {
		goto b
	}
	e = 2
	*I(p.Add(a, v(u(c))+1680)) = e
	k = *I(p.Add(a, v(u(c))+4))
	f = Fn14789(m, k, l0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	n = *I(p.Add(a, u(b)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 324, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23136(m, f, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	h = d + -1
	if h != 0 {
		b = b + 4
		d = h
		goto c
	}
	return
a:
	return
}
func Fn23139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, h, j, f, g, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if h == 0 {
		goto d
	}
	Fn52302(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	f = b + 4
	if u(f) < u(d+c<<2) {
		b = f
		goto c
	}
b:
	g = *I(p.Add(a, v(u(l1))+4))
	if g == 0 {
		goto e
	}
	k = *I(p.Add(a, u(l1)))
	Fn23138(m, l0, k, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	Fn9058(m, l1)
	a = m.M
	return
a:
	return
}
func Fn23181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, d, f, g, h, k, b, l, n i
	var o, q j
	_ = l
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		b = c
		goto b
	}
	d = Fn9012(m, 44)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn23182(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	b = g
b:
	q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, i(0), i(17902208), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1416, 8))) = q
	l = Fn23183(m, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	return
c:
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 44)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn23197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, o, g, c, h, G, e, x, y, H, f, z, j, J i
	var q, A, k, K, r, C, s, l, L, n, N, t, O, P, w, D i
	var Q, R i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = d + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	e = (c + -1) & g
a:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto h
	}
	if f == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == e {
		goto c
	}
i:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == e {
		goto c
	}
k:
	*I(p.Add(a, u(y))) = 0
c:
	C = 0
	s = *I(p.Add(a, u(l1)))
	if s == C {
		t = C
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == e {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+n<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(f))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(o))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if w == D {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if Q != 1 {
		goto o
	}
	Fn23193(m, w+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
o:
	Fn9058(m, w)
	a = m.M
n:
	m.G0 = d + 16
	return F
g:
	if u(g) < u(c) {
		e = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	e = G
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
p:
	return 0
}
func Fn23246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, g, h, j, k, f, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == 0 {
		f = d
		goto b
	}
	b = e
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+8)) = c
	if c != 0 {
		b = c
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+60))
	f = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(l1))+8)) = l
	*J(p.Add(a, v(u(l0))+60)) = 0
a:
	return
d:
	return
}
func Fn23277(m *base.Module, l0 int32, l1 int32) {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 0
	return
c:
	return
}
func Fn23464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = Fn9013(m, 8, 9685386)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn23847(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 1
c:
	m.G0 = b + 16
	return d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	*I(p.Add(a, u(c))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = Fn23465(m, l0+36, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = h
		goto c
	}
a:
	return 0
}
func Fn23514(m *base.Module, l0 int32, l1 int32) float64 {
	k := m.M
	var l d
	var a, b, c, e, f, g, h, i j
	if l1 != 1 {
		a = *J(p.Add(k, base.MemoryEA(m, v(u(l0)), 0, 8)))
		b = 56
		c = 65280
		e = 40
		f = 16711680
		g = 24
		h = 4278190080
		i = 8
		return base.F64_reinterpret_i64(a<<(uint(b)%64) | a&c<<(uint(e)%64) | (a&f<<(uint(g)%64) | a&h<<(uint(i)%64)) | (j(v(a)>>(uint(i)%64))&h | j(v(a)>>(uint(g)%64))&f | (j(v(a)>>(uint(e)%64))&c | j(v(a)>>(uint(b)%64)))))
	}
	l = *D(p.Add(k, base.MemoryEA(m, v(u(l0)), 0, 8)))
	return l
}
func Fn23770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, c i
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
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	n = Fn15167(m, l1, j, k, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto c
	}
a:
	return 0
}
func Fn24034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, o, g, c, h, G, e, x, y, H, f, z, j, J i
	var q, A, k, K, r, C, s, l, L, n, N, t, O, P, w, D i
	var Q, R i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = d + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	e = (c + -1) & g
a:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto h
	}
	if f == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == e {
		goto c
	}
i:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == e {
		goto c
	}
k:
	*I(p.Add(a, u(y))) = 0
c:
	C = 0
	s = *I(p.Add(a, u(l1)))
	if s == C {
		t = C
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == e {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+n<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(f))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(o))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if w == D {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if Q != 1 {
		goto o
	}
	Fn23906(m, w+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
o:
	Fn9058(m, w)
	a = m.M
n:
	m.G0 = d + 16
	return F
g:
	if u(g) < u(c) {
		e = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	e = G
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
p:
	return 0
}
func Fn24177(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, j, c, l, n, o, q i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4288, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = d
	*I(p.Add(a, v(u(l0))+v(k[18]))) = b
	if b == d {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.AtomicStore32_8(m, l0, i(3296), h)
	c = *I(p.Add(a, v(u(l0))+v(k[18])))
	if c == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(o))
a:
	return
b:
	return
}
func Fn24189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn24261(m *base.Module, l0 int32) int32 {
	a := m.M
	var c j
	var d, e, f i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = c
	d = 0
	*I(p.Add(a, v(u(l0))+104)) = d
	e = 1
	*B(p.Add(a, v(u(l0))+98)) = b(e)
	f = 257
	*H(p.Add(a, v(u(l0))+96)) = h(f)
	*I(p.Add(a, v(u(l0))+68)) = d
	*J(p.Add(a, v(u(l0))+60)) = c
	*H(p.Add(a, v(u(l0))+24)) = h(d)
	*B(p.Add(a, v(u(l0))+8)) = b(d)
	*J(p.Add(a, u(l0))) = 4294967296
	*J(p.Add(a, v(u(l0))+72)) = c
	*J(p.Add(a, v(u(l0))+52)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = c
	return l0
}
func Fn24322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var e, o, f, g j
	var a, h, k, q, l, d, n i
	e = 0
	a = Fn12992(m, l0, l1)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = e
	h = 1
	*I(p.Add(c, v(u(a))+136)) = h
	*B(p.Add(c, v(u(a))+132)) = b(h)
	*I(p.Add(c, v(u(a))+128)) = 2
	k = 0
	*I(p.Add(c, v(u(a))+112)) = k
	*I(p.Add(c, v(u(a))+124)) = l3
	*I(p.Add(c, v(u(a))+120)) = l2
	q = 8
	*B(p.Add(c, v(u(a))+98)) = b(q)
	*I(p.Add(c, u(a))) = 9918340
	*B(p.Add(c, v(u(a))+104)) = b(k)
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
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 196, 1))) = b(d)
	*I(p.Add(c, v(u(a))+192)) = d
	n = 15060140
	*I(p.Add(c, v(u(a))+188)) = n
	g = 0
	*J(p.Add(c, v(u(a))+180)) = g
	*B(p.Add(c, v(u(a))+176)) = b(d)
	*I(p.Add(c, v(u(a))+172)) = d
	*I(p.Add(c, v(u(a))+168)) = n
	*J(p.Add(c, v(u(a))+160)) = g
	*I(p.Add(c, u(a))) = 9860396
	return a
}
func Fn24330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f, x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	r = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = e
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	x = 12
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	*I(p.Add(a, u(l0))) = 9820644
	y = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 2))) = h(y)
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f, x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	r = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = e
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	x = 11
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	*I(p.Add(a, u(l0))) = 9822124
	y = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 2))) = h(y)
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, f, g, r j
	var s, k, d, t, w, e, x, l, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	s = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		l = e
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = f
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = g
	n = 1
	*I(p.Add(a, v(u(l0))+136)) = n
	*B(p.Add(a, v(u(l0))+132)) = b(n)
	*I(p.Add(a, v(u(l0))+112)) = 0
	*J(p.Add(a, v(u(l0))+124)) = 8589934592
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, u(l0))) = 10080324
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = g
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = r
	return l0
}
func Fn24398(m *base.Module, l0 int32) {
	a := m.M
	var e, b, d, c, f, g, h, k, l i
	var n j
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	*I(p.Add(a, v(u(c))+204)) = f + 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1352, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, 0, 10703688, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	k = Fn23438(m, g, l0, b+8, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn24691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, j, k, l, n, e, o, q, b i
	f = m.G0
	c = f - 16
	m.G0 = c
	d = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, c+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = Fn10178(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e != 0 {
		goto c
	}
	b = 0
b:
	m.G0 = c + 16
	return b
a:
	return 0
c:
	o = Fn10178(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = o
	goto b
}
func Fn24715(m *base.Module, l0 int32, l1 int32) int32 {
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
		*J(p.Add(a, v(u(c))+112)) = l | 32
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, v(u(c))+80)) = n
	}
	m.G0 = b + 16
	return d
}
func Fn24717(m *base.Module, l0 int32, l1 int32) int32 {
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
		*J(p.Add(a, v(u(c))+112)) = l | 16
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, v(u(c))+88)) = n
	}
	m.G0 = b + 16
	return d
}
func Fn24729(m *base.Module, l0 int32, l1 int32) int32 {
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
		*J(p.Add(a, v(u(c))+112)) = l | 1
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, v(u(c))+96)) = n
	}
	m.G0 = b + 16
	return d
}
func Fn24839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn25008(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, b, j, k, l, n, o, q, r, s, t, w i
	var e i
	_, _ = l, o
	c = 1
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if f == c {
		goto b
	}
	d = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	b = 0
	j = Fn43746(m, l0, d, g, h, d, b, b, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn28317(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn28314(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 1
b:
	r = Fn28316(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = c
		goto c
	}
	t = Fn28312(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = t
c:
	return e
a:
	return 0
}
func Fn25078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, q, r, d, b, f, e, s, g, t, h, j, w, x, y, z i
	var A, l, B, c, n, C, D i
	_, _, _ = w, z, D
	if l1 == 0 {
		goto d
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	d = o
	b = -40
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[12]))), 0, 4)))
	if l1 < e {
		goto b
	}
	if f+e <= l1 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	g = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(l1-e)<<(uint(g)%32)+d<<(uint(g)%32))), 0, 4)))
	j = t
f:
	w = Fn22349(m, l0, l1, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	Fn24132(m, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	z = Fn29153(m, l0, 2, 786938, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4)))))
	if l == 0 {
		goto c
	}
	Fn62421(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 848, 4)))
	if n == 0 {
		goto g
	}
	C = 0
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+848)) = C
	Fn15633(m, c)
	a = m.M
g:
	Fn15673(m, c+860)
	a = m.M
	return
h:
	j = 433701
	goto f
b:
	h = b + 4
	if h != 0 {
		d = f + d
		b = h
		goto e
	}
	goto h
a:
	return
}
func Fn25082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, J, q, h, c, j, K, e, y, z, L, f, A, k, N i
	var r, C, l, O, s, D, t, n, P, o, Q, w, R, T, x, E i
	var U, g, F, G, V, W, X i
	H = m.G0
	d = H - 16
	m.G0 = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto h
	}
	e = (c + -1) & h
a:
	y = *I(p.Add(a, u(l0)))
	z = y + e<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f = L
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A != l1 {
		f = A
		goto i
	}
	if f == l0+12 {
		goto j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto k
	}
	r = k & (c + -1)
b:
	if r == e {
		goto c
	}
j:
	C = *I(p.Add(a, u(l1)))
	if C == 0 {
		goto l
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 1 < u(j) {
		goto m
	}
	s = l & (c + -1)
d:
	if s == e {
		goto c
	}
l:
	*I(p.Add(a, u(z))) = 0
c:
	D = 0
	t = *I(p.Add(a, u(l1)))
	if t == D {
		w = D
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	o = n & (c + -1)
f:
	if o == e {
		w = t
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y+o<<2)), 0, 4))) = f
	Q = *I(p.Add(a, u(l1)))
	w = Q
e:
	*I(p.Add(a, u(f))) = w
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(R)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = T + -1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	E = 0
	*I(p.Add(a, v(u(d))+4)) = E
	if x == E {
		goto o
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if U != 1 {
		goto g
	}
	g = x + 8
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(g))+12)) = F
	if G == F {
		goto p
	}
	Fn9058(m, G)
	a = m.M
p:
	V = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < V {
		goto g
	}
	W = *I(p.Add(a, u(g)))
	X = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
g:
	Fn9058(m, x)
	a = m.M
o:
	m.G0 = d + 16
	return J
h:
	if u(h) < u(c) {
		e = h
		goto a
	}
	K = base.I32_rem_u_s(h, c)
	e = K
	goto a
k:
	if u(k) < u(c) {
		r = k
		goto b
	}
	N = base.I32_rem_u_s(k, c)
	r = N
	goto b
m:
	if u(l) < u(c) {
		s = l
		goto d
	}
	O = base.I32_rem_u_s(l, c)
	s = O
	goto d
n:
	if u(n) < u(c) {
		o = n
		goto f
	}
	P = base.I32_rem_u_s(n, c)
	o = P
	goto f
}
func Fn25150(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 112)
	a = m.M
	return
a:
	return
}
func Fn25220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, b, g, c, d, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if f == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1508, 4)))
	b = f
b:
	if u(l2+b) <= u(h) {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 240, 4)))
	d = *I(p.Add(a, v(u(g))+236))
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	e = b + -1
	*I(p.Add(a, v(u(l0))+44)) = e
	if e != 0 {
		b = e
		goto b
	}
a:
	return
c:
	*I(p.Add(a, v(u(l0))+48)) = c
	goto d
}
func Fn25359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, J, q, h, c, j, K, e, y, z, L, f, A, k, N i
	var r, C, l, O, s, D, t, n, P, o, Q, w, R, T, x, E i
	var U, g, F, G, V, W, X i
	H = m.G0
	d = H - 16
	m.G0 = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto h
	}
	e = (c + -1) & h
a:
	y = *I(p.Add(a, u(l0)))
	z = y + e<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f = L
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A != l1 {
		f = A
		goto i
	}
	if f == l0+12 {
		goto j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto k
	}
	r = k & (c + -1)
b:
	if r == e {
		goto c
	}
j:
	C = *I(p.Add(a, u(l1)))
	if C == 0 {
		goto l
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 1 < u(j) {
		goto m
	}
	s = l & (c + -1)
d:
	if s == e {
		goto c
	}
l:
	*I(p.Add(a, u(z))) = 0
c:
	D = 0
	t = *I(p.Add(a, u(l1)))
	if t == D {
		w = D
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	o = n & (c + -1)
f:
	if o == e {
		w = t
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y+o<<2)), 0, 4))) = f
	Q = *I(p.Add(a, u(l1)))
	w = Q
e:
	*I(p.Add(a, u(f))) = w
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(R)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = T + -1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	E = 0
	*I(p.Add(a, v(u(d))+4)) = E
	if x == E {
		goto o
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if U != 1 {
		goto g
	}
	g = x + 8
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(g))+12)) = F
	if G == F {
		goto p
	}
	Fn9058(m, G)
	a = m.M
p:
	V = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < V {
		goto g
	}
	W = *I(p.Add(a, u(g)))
	X = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
g:
	Fn9058(m, x)
	a = m.M
o:
	m.G0 = d + 16
	return J
h:
	if u(h) < u(c) {
		e = h
		goto a
	}
	K = base.I32_rem_u_s(h, c)
	e = K
	goto a
k:
	if u(k) < u(c) {
		r = k
		goto b
	}
	N = base.I32_rem_u_s(k, c)
	r = N
	goto b
m:
	if u(l) < u(c) {
		s = l
		goto d
	}
	O = base.I32_rem_u_s(l, c)
	s = O
	goto d
n:
	if u(n) < u(c) {
		o = n
		goto f
	}
	P = base.I32_rem_u_s(n, c)
	o = P
	goto f
}
func Fn25384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn25493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(l1))+32)) = c + -1
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 1))))
	if d != 1 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
		*I(p.Add(a, v(u(l1))+64)) = e + -1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, v(u(l1))+8)) = l3
	f = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	h = *I(p.Add(a, v(u(l1))+36))
	j = Fn52155(m, g, h+l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	b = l + l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = b + l3
	return
}
func Fn25523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_, _, _ = d, f, k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 436, 4)))
	switch c + -10 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1042, 1))))
	if j != 1 {
		goto e
	}
	k = Fn28764(m, l1, 1521735, 7)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
e:
	return
d:
	f = Fn28764(m, l1, 1509851, 14)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
c:
	d = Fn28764(m, l1, 1509837, 13)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
b:
	return
}
func Fn25685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, b, k, l, d, n, o, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != f {
		b = c
		goto a
	}
	g = Fn20733(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		e = 1
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+8))
	b = j
a:
	*I(p.Add(a, v(u(l0))+8)) = b + 1
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(d)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<(uint(d)%32))), 0, 4))) = o
	e = 0
c:
	return e
b:
	return 0
}
func Fn25767(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, f, a, g, h, j, k, l, n, d i
	e = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 1564, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = g
	*B(p.Add(c, v(u(a))+11)) = b(e)
	h = Fn25768(m, l0, l1, a+11, a+12)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(c, v(u(a))+11)))
	if k != 1 {
		d = h
		goto b
	}
	l = Fn25768(m, l0, l1, a+11, a+12)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	m.G0 = a + 16
	return d
a:
	return 0
}
func Fn25785(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, e, n, o, f i
	var c, g, h j
	k = m.G0
	b = k - 16
	m.G0 = b
	c = -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 292, 4))))
	if g == 64 {
		h = c
	} else {
		h = c<<(uint(g)%64) ^ c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	d = 8
	e = Fn25816(m, l0+d, b+d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if e != 0 {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))))
		f = o
	} else {
		f = 0
	}
	m.G0 = b + 16
	return f & 1
}
func Fn25786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, k, d, e, l i
	var c, f, g, n j
	h = m.G0
	b = h - 16
	m.G0 = b
	c = -1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 292, 4))))
	if f == 64 {
		g = c
	} else {
		g = c<<(uint(f)%64) ^ c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	d = 8
	e = Fn25816(m, l1+d, b+d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	if e != 0 {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	}
	m.G0 = b + 16
	return
}
func Fn26127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, g, r, e, s, k, t, l, w, f, x i
	var c, n, o j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	q = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	t = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = w
	*I(p.Add(a, v(u(l))+8)) = l0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = o
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l1
	*I(p.Add(a, u(l0))) = 9795360
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(x)
	return l0
}
func Fn26238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, n, f, g, h, j, o, b, k, q, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	d = 1
	if u(d) < u(c) {
		e = c
	} else {
		e = d
	}
	n = *I(p.Add(a, v(u(l0))+248))
	f = l0
	g = 0
	for {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(j)), 72, 4))) = l1
		if n == 0 {
		} else {
			o = *I(p.Add(a, u(j)))
			b = o
			for {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if k == 0 {
					break
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4))) = l1
				q = *I(p.Add(a, u(b)))
				b = q
				continue
				break
			}
		}
		l = g + 1
		if l != e {
			f = h
			g = l
			continue
		}
		break
		break
	}
	return
}
func Fn26388(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b i
	a = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch a + -1 {
	case 0:
		b = 15
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5, 6:
		goto f
	case 7:
		goto g
	default:
	}
	switch a + -130 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	b = 0
a:
	return b
g:
	return 9
f:
	return 5
e:
	return 6
j:
	return 4
d:
	return 23
i:
	return 3
c:
	return 22
h:
	return 2
b:
	return 21
}
func Fn26486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, k, b, e, f, l, n, c, g, o, h, q i
	j = m.G0
	d = j - 16
	m.G0 = d
	k = m.G0
	b = k - 432
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 416, 8))) = 0
	base.MemoryFill(m, b, i(0), i(413))
	Fn12245(m, b+20, 4, l1, l2)
	a = m.M
	*I(p.Add(a, v(u(b))+420)) = 4414
	*I(p.Add(a, v(u(b))+416)) = 512374
	e = 0
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+4)) = 1
	*I(p.Add(a, u(b))) = 9
	Fn15005(m, b+424, l0+860, b)
	a = m.M
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 428, 4)))
	m.G0 = b + 432
	l = base.B2i32(f != e)
	if f != e {
		goto a
	}
	n = m.G0
	c = n - 432
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
	Fn12245(m, c+20, 4, l1, l2)
	a = m.M
	*I(p.Add(a, v(u(c))+420)) = 4414
	*I(p.Add(a, v(u(c))+416)) = 512374
	g = 0
	*I(p.Add(a, v(u(c))+16)) = g
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 7
	Fn15005(m, c+424, l0+860, c)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4)))
	m.G0 = c + 432
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l2
	if o != g {
		goto b
	}
	h = 1100
c:
	Fn52178(m, h, 0, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
a:
	m.G0 = d + 16
	return l ^ 1
b:
	h = 1099
	goto c
d:
	return 0
}
func Fn26742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, c, d, l, n, h, o, q, j, e, f, k i
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	g = 0
	a = l0
	c = g
	d = g
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	h = 0
	o = Fn26743(m, l1, n, h, h)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		e = c
		f = d
		goto d
	}
	if d != 0 {
		goto e
	}
	j = a
f:
	if c == 0 {
		goto g
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = a
g:
	e = a
	f = j
d:
	k = *I(p.Add(b, u(a)))
	if k != 0 {
		a = k
		c = e
		d = f
		goto b
	}
	if e == 0 {
		goto h
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
h:
	return f
a:
	return l0
c:
	return 0
e:
	j = d
	goto f
}
func Fn26882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn27007(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, f, g, q, h, j, a, k, l, r, n, o i
	d = l0 + 4
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	c = e
	f = d
b:
	g = Fn25398(m, c+16, l1)
	b = m.M
	if g&255 != 0 {
		h = g
		goto c
	}
	q = Fn25398(m, c+28, l1+12)
	b = m.M
	h = q
c:
	j = base.I32_extend8_s(h)
	if j < 0 {
		goto d
	}
	a = c
e:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c+i(u(j)>>29)&4)), 0, 4)))
	if k != 0 {
		c = k
		f = a
		goto b
	}
	if a == d {
		goto a
	}
	l = Fn25398(m, l1, a+16)
	b = m.M
	if l&255 != 0 {
		n = l
		goto f
	}
	r = Fn25398(m, l1+12, a+28)
	b = m.M
	n = r
f:
	if -1 < base.I32_extend8_s(n) {
		o = a
		goto g
	}
a:
	o = d
g:
	return o
d:
	a = f
	goto e
}
func Fn27031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	switch c + -247 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if c != 16 {
		goto b
	}
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 83, 1))) = b(h)
b:
	j = Fn27034(m, l0, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	l = Fn27028(m, l0, l1, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
c:
	return 1
d:
	f = Fn27033(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	goto b
e:
	d = Fn27032(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	goto c
a:
	return 0
}
func Fn27218(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, h, q, e, j, r i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -48
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+32))
					Fn9058(m, l)
					a = m.M
				}
				n = i(*S(p.Add(a, v(u(b))+19)))
				if -1 < n {
				} else {
					o = *I(p.Add(a, v(u(b))+8))
					Fn9058(m, o)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = q
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, r-e)
		a = m.M
	}
	return
}
func Fn27400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, b, j, k, l, n, o, q, r, g, h, e i
	c = 0
	if l1 == c {
		e = c
		goto a
	}
	d = l1
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if f == 0 {
		goto b
	}
	b = f
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if k == 0 {
		goto g
	}
	l = Fn24006(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l != 0 {
		goto d
	}
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 4)))
	q = Fn27400(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(b))+520))
	if g == 0 {
		goto b
	}
	b = g
	goto f
a:
	return e
h:
	e = c
	goto a
b:
	h = *I(p.Add(a, u(d)))
	if h != 0 {
		d = h
		goto e
	}
	goto h
d:
	e = 1
	goto a
c:
	return 0
}
func Fn27507(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, s, t, w, h, x i
	var e, j, y i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -36
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+24))
					n = *I(p.Add(a, v(u(b))+32))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+12))
					r = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, u(b)))
					w = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = x
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, y-e)
		a = m.M
	}
	return
}
func Fn27515(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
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
	h = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, u(l0)))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return
}
func Fn27605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, J, K, o, d, f, q, r, s, t, L, e, w, b, g i
	var x, h, y, j, N, O, P, Q, z, A, C, R, k, l, D, E i
	var F, G, n i
	if u(l2) <= u(l1) {
		d = l1
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	c = l1
b:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+1+J)), 0, 1))))
	if K&3 == 0 {
		d = c
		goto a
	}
	o = c + 1
	if o != l2 {
		c = o
		goto b
	}
	d = l2
a:
	f = d - l1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r != 0 {
		goto c
	}
	s = 0
	E = s
	F = s
d:
	if E != 0 {
		goto e
	}
	G = 0
f:
	n = G
g:
	if n < 1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
h:
	return n
c:
	t = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	e = r
	w = t
	b = 1
	g = t
i:
	if f == 0 {
		C = e
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	h = e
	y = f
	j = l1
k:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 1))))
	if O != Q {
		k = w
		l = g
		goto l
	}
	z = 1
	A = y + -1
	if A != 0 {
		h = h + z
		y = A
		j = j + z
		goto k
	}
	C = e + f
j:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if R == 0 {
		n = b
		goto g
	}
	k = b
	l = g + 1
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q+b<<2)), 0, 4)))
	if D != 0 {
		e = D
		w = k
		b = b + 1
		g = l
		goto i
	}
	E = base.B2i32(l == 1)
	F = k
	goto d
e:
	G = F
	goto f
}
func Fn27892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, n, o, g, h, q, r, s i
	var b, j, c, e, k d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	b = m.T0[n].(func(*base.Module, i) d)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	g = base.F64_ne(c, d(0)) & base.F64_gt(b, c)
	if g != 0 {
		goto b
	}
	e = b
c:
	h = base.F64_lt(e, j)
	if h != 0 {
		goto d
	}
	k = e
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	q = *I(p.Add(a, v(u(l0))+8))
	r = Fn22963(m, l1, q, g|h, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
a:
	return 0
b:
	e = c
	goto c
d:
	k = j
	goto e
}
func Fn27958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, g, d, h, j, e, k, l, n, f, o, q i
	_, _ = j, o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == l1 {
		goto a
	}
	c = 17906692
	g = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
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
	e = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if k&12 == e {
		f = e
		goto d
	}
	l = *I(p.Add(a, v(u(l1))+12))
	if l == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = n + 1
e:
	f = l1
d:
	o = Fn9550(m, 17906692)
	a = m.M
	*I(p.Add(a, u(l0))) = f
	Fn26325(m, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
a:
	return
f:
	return
}
func Fn28116(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, f, b j
	var g, h, k, d, l, n, e, o, q, r, s i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 9 {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	if h == 4 {
		b = c
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 479, 1))))
	if k != 1 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	if d == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+-148)), 0, 4)))
	e = d + n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 3 {
		b = c
		goto a
	}
b:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 8)))
	b = f
a:
	return b
c:
	return 0
}
func Fn28198(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, d, h, j, k, b, l, n i
	e = 0
	f = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1672, 1))))
	if g&1 == e {
		b = e
	} else {
		d = 0
		h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(18379848), 4)))))
		if h == 1 {
			b = d
		} else {
			j = i(*B(p.Add(a, v(u(c))+1442)))
			if j&4 == 0 {
				b = d
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5180, 4)))
				b = base.B2i32(k == 2)
			}
		}
	}
	l = Fn28194(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	return l
}
func Fn28250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, f, g, c, h, y, z, j, k, d, l, A, C, D, E, F i
	var n, o, G, H, J, e, q, r, s, K, L, N, O, P, Q, R i
	var S, t, w i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		c = g
		h = f
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
			y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
			if y != 3 {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
				H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
				J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4)))
				e = *I(p.Add(a, base.MemoryEA(m, v(u(H+J<<2)), 0, 4)))
				q = 0
				r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
				if r == q {
					O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
					if O != 1 {
					} else {
						P = 1
						*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(P)
						Q = m.G1
						R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
						S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 6244, 4)))
						*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = S
					}
				} else {
					s = r + q
					K = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
					L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
					N = K | L
					*B(p.Add(a, u(s))) = b(N)
				}
			} else {
				z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4)))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
				if k == 0 {
				} else {
					d = k
					l = j
					for {
						*I(p.Add(a, u(l2))) = d
						A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4)))
						if A != 3 {
							C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
							D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
							E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 332, 4)))
							F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<2)), 0, 4)))
							Fn10633(m, F, 0)
							a = m.M
						} else {
							Fn28250(m, l0, d, l2)
							a = m.M
						}
						n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
						o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
						if o != 0 {
							d = o
							l = n
							continue
						}
						break
						break
					}
				}
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
			if w != 0 {
				c = w
				h = t
				continue
			}
			break
			break
		}
	}
	return
}
func Fn28381(m *base.Module, l0 int32) {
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
func Fn28424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, y, d, k, e, l, n, o, f, g, h, q, r, s, t i
	var w, j, b i
	c = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x < y {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d < k {
		b = c
		goto a
	}
	if d <= k {
		goto c
	}
	return 0
a:
	return b
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e < l {
		b = c
		goto a
	}
	if l < e {
		b = 0
		goto a
	}
	n = 12
	o = e + d
	f = 0
	if o == f {
		j = f
		goto b
	}
	g = l0 + n
	h = l1 + n
	q = o
d:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != s {
		goto e
	}
	t = 1
	w = q + -1
	if w != 0 {
		g = g + t
		h = h + t
		q = w
		goto d
	}
	j = f
b:
	b = i(u(j) >> 31)
	goto a
e:
	j = r - s
	goto b
}
func Fn28512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, o, g, c, h, G, e, x, y, H, f, z, j, J i
	var q, A, k, K, r, C, s, l, L, n, N, t, O, P, w, D i
	var Q, R i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = d + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	e = (c + -1) & g
a:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto h
	}
	if f == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == e {
		goto c
	}
i:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == e {
		goto c
	}
k:
	*I(p.Add(a, u(y))) = 0
c:
	C = 0
	s = *I(p.Add(a, u(l1)))
	if s == C {
		t = C
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == e {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+n<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(f))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(o))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if w == D {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if Q != 1 {
		goto o
	}
	Fn28533(m, w+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
o:
	Fn9058(m, w)
	a = m.M
n:
	m.G0 = d + 16
	return F
g:
	if u(g) < u(c) {
		e = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	e = G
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
p:
	return 0
}
func Fn28527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 30678338 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*140)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 140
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
func Fn28746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, e, h, j i
	_ = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = l1
	b = *I(p.Add(a, u(l0)))
	if b == 0 {
		goto a
	}
	if 2147483 < l1 {
		goto b
	}
	c = l1 * 1000
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if -1 < f {
		d = 0
		goto d
	}
	g = *I(p.Add(a, v(u(b))+16))
	d = i(u(g) >> 31)
d:
	*I(p.Add(a, v(u(b))+16)) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	if e == 0 {
		goto a
	}
	h = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, 0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
a:
	return
b:
	c = -1
	goto c
e:
	return
}
func Fn28747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, e, h, j i
	_ = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = l1
	b = *I(p.Add(a, u(l0)))
	if b == 0 {
		goto a
	}
	if 2147483 < l1 {
		goto b
	}
	c = l1 * 1000
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if -1 < f {
		d = 0
		goto d
	}
	g = *I(p.Add(a, v(u(b))+16))
	d = i(u(g) >> 31)
d:
	*I(p.Add(a, v(u(b))+20)) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	if e == 0 {
		goto a
	}
	h = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, 1, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
a:
	return
b:
	c = -1
	goto c
e:
	return
}
func Fn28762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, j, k, d, e, l, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) <= u(l1) {
		j = Fn28751(m, l0, l1, 0)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		if j != 0 {
			f = 1
		} else {
			d = *I(p.Add(a, v(u(l0))+4))
			e = l1 - d
			if e == 0 {
			} else {
				l = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, l+d, l2, e)
			}
			*I(p.Add(a, v(u(l0))+4)) = l1
			f = 0
		}
		return f
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	h = *I(p.Add(a, u(l0)))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+l1)), 0, 1))) = b(c)
	return c
}
func Fn28796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, y, c, k, z, A, C, D, l, E, d, n, F, G, J i
	var K, o, L, e, q, N, O, r, s, P, f, t, Q, R i
	var w, x j
	switch l1 {
	case 0:
		g = 0
		h = 4
		if u(h) <= u(l3) {
			c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))))
			k = i(*H(p.Add(a, u(l2))))
			if u(c) <= u(l3) {
				w = base.I64_extend_i32_u(k)
				if v(3*w+base.I64_extend_i32_u(h)+4*w) <= v(base.I64_extend_i32_u(c)) {
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(g)
					*B(p.Add(a, v(u(l0))+20)) = b(g)
					*I(p.Add(a, v(u(l0))+12)) = c
					*I(p.Add(a, v(u(l0))+8)) = k
					*I(p.Add(a, u(l0))) = l2
				} else {
					A = 10
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(A)
					*I(p.Add(a, u(l0))) = 0
				}
			} else {
				z = 10
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(z)
				*I(p.Add(a, u(l0))) = 0
			}
		} else {
			y = 10
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(y)
			*I(p.Add(a, u(l0))) = 0
		}
		return
	case 1:
		C = 0
		D = 1
		l = 8
		if u(l) <= u(l3) {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
			n = *I(p.Add(a, u(l2)))
			if u(d) <= u(l3) {
				x = base.I64_extend_i32_u(n)
				if v(5*x+base.I64_extend_i32_u(l)+6*x) <= v(base.I64_extend_i32_u(d)) {
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(D)
					*B(p.Add(a, v(u(l0))+20)) = b(C)
					*I(p.Add(a, v(u(l0))+12)) = d
					*I(p.Add(a, v(u(l0))+8)) = n
					*I(p.Add(a, u(l0))) = l2
				} else {
					G = 10
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(G)
					*I(p.Add(a, u(l0))) = 0
				}
			} else {
				F = 10
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(F)
				*I(p.Add(a, u(l0))) = 0
			}
		} else {
			E = 10
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(E)
			*I(p.Add(a, u(l0))) = 0
		}
		return
	case 2:
		J = 1
		K = 0
		o = 4
		if u(o) <= u(l3) {
			e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))))
			q = i(*H(p.Add(a, u(l2))))
			if u(e) <= u(l3) {
				if v(3*base.I64_extend_i32_u(q)+base.I64_extend_i32_u(o)+0) <= v(base.I64_extend_i32_u(e)) {
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(K)
					*B(p.Add(a, v(u(l0))+20)) = b(J)
					*I(p.Add(a, v(u(l0))+12)) = e
					*I(p.Add(a, v(u(l0))+8)) = q
					*I(p.Add(a, u(l0))) = l2
				} else {
					O = 10
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(O)
					*I(p.Add(a, u(l0))) = 0
				}
			} else {
				N = 10
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(N)
				*I(p.Add(a, u(l0))) = 0
			}
		} else {
			L = 10
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(L)
			*I(p.Add(a, u(l0))) = 0
		}
		return
	case 3:
		r = 1
		s = 8
		if u(s) <= u(l3) {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
			t = *I(p.Add(a, u(l2)))
			if u(f) <= u(l3) {
				if v(5*base.I64_extend_i32_u(t)+base.I64_extend_i32_u(s)+0) <= v(base.I64_extend_i32_u(f)) {
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(r)
					*B(p.Add(a, v(u(l0))+20)) = b(r)
					*I(p.Add(a, v(u(l0))+12)) = f
					*I(p.Add(a, v(u(l0))+8)) = t
					*I(p.Add(a, u(l0))) = l2
				} else {
					R = 10
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(R)
					*I(p.Add(a, u(l0))) = 0
				}
			} else {
				Q = 10
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(Q)
				*I(p.Add(a, u(l0))) = 0
			}
		} else {
			P = 10
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(P)
			*I(p.Add(a, u(l0))) = 0
		}
		return
	default:
		Fn28795(m, l0, l1, l2, l3)
		a = m.M
		return
	}
}
func Fn28881(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, c i
	d = m.G0
	a = Fn52206(m, 52, 16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = d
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
		if a == 0 {
		} else {
			*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 0
			*I(p.Add(b, u(a))) = 10838068
			g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 48, 4)))
			c = 8
			base.MemoryCopy(m, a+c, l0+c, i(40))
			*I(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 4))) = g
		}
		return a
	}
}
func Fn29122(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4320, 4))) = 349723
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	c = Fn24124(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn28731(m, e+5216)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 5216, 4))) = 0
	Fn24123(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn20548(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(6884), 4))), base.Ui32(i(1))))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn29200(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, c, j, k, l i
	_, _ = h, l
	b = l0 + 4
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
	e = l0 + 36
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn29179(m, e, j)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn29179(m, e, k)
	a = m.M
	Fn9018(m, c, 24)
	a = m.M
c:
	*I(p.Add(a, v(u(l0))+36)) = l0 + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = 0
	l = Fn9550(m, b)
	a = m.M
	return 0
}
func Fn29230(m *base.Module) {
	a := m.M
	var c, d, e, b, f, g i
	_, _ = d, f
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18367312, 4))) = 18367316
	*J(p.Add(a, base.MemoryEA(m, 0, 18367316, 8))) = 0
	d = Fn9255(m, 16132, c, 1024)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18367408, 8))) = 0
	*I(p.Add(a, k[19])) = 18367408
	*I(p.Add(a, k[20])) = b
	f = Fn9255(m, 16133, b, 1024)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn29632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	if l1 != 0 {
		goto a
	}
	if l2 == l3 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 17179869188
		return
	}
a:
	if l3*l2 == -1 {
		goto b
	}
	if l1 == -1 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 8589934593
	return
b:
	if l2 == -1 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 8589934593
	return
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 4294967298
	return
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 4294967298
	return
}
func Fn29636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	if l1 != 0 {
		goto a
	}
	if l2 == l3 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 17179869188
		return
	}
a:
	if l3*l2 == -1 {
		goto b
	}
	if l1 == -1 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 8589934593
	return
b:
	if l2 == -1 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 8589934593
	return
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 4294967298
	return
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 4294967298
	return
}
func Fn30700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var b, a, c d
	var f, g, h, j, k i
	b = *D(p.Add(e, base.MemoryEA(m, v(u(l2)), 8, 8)))
	a = *D(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if l3 == 0 {
		goto a
	}
	if base.F64_gt(b, a) != 0 {
		goto b
	}
	f = -1
c:
	return f
a:
	c = *D(p.Add(e, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if l4 == 0 {
		goto d
	}
	if base.F64_gt(c, a) != 0 {
		goto e
	}
	g = 1
f:
	return g
b:
	f = 1
	goto c
d:
	if base.F64_lt(c, a) == 0 {
		goto g
	}
	if base.F64_gt(b, a) != 0 {
		k = 2
		goto h
	}
g:
	if base.F64_lt(b, a) != 0 {
		goto i
	}
	h = 0
j:
	if base.F64_gt(c, a) != 0 {
		goto k
	}
	j = 0
l:
	k = j
h:
	return k
e:
	g = -1
	goto f
i:
	h = -2
	goto j
k:
	j = h
	goto l
}
func Fn30772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l, n, o, q i
	Fn30775(m, l1, l2, l3, l6, l7, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn30774(m, l0, l4, l6)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) < 2 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn30796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l, n, o, q i
	Fn30775(m, l1, l2, l3, l6, l7, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn30776(m, l0, l4, l6)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) < 2 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn30933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, d, f, g, h, e, k, o, l i
	var q, r, s, t, w, x, y, z, A, C, D, E j
	n = m.G0
	c = n - 224
	m.G0 = c
	d = Fn30940(m, c+56)
	a = m.M
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(f)
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(d))+16)) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(d))+56)) = s
	g = 64
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = t
	h = 72
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, v(u(d))+80)) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = z
	Fn29608(m, c+12, l1, l1, l1, l1)
	a = m.M
	e = c + 56
	k = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = k
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(l0))) = o
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = k
	l = 10841320
	*I(p.Add(a, v(u(l0))+8)) = l
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = E
	*I(p.Add(a, v(u(l0))+32)) = l
	base.MemoryCopy(m, l0+56, c+112, i(49))
	base.MemoryCopy(m, l0+112, c+168, i(49))
	base.MemoryCopy(m, l0+168, c+12, i(44))
	m.G0 = c + 224
	return
}
func Fn31200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, f, c, l, n, j, k, o, q, r, s, t, w, x i
	var g i
	var y, z, A, C, E, F, G, H d
	b = 1
	h = 24
	e = l1 + h
	f = l2 + h
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, C) != 0 {
		c = b
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	F = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(E, F) != 0 {
		c = b
		goto a
	}
	G = *D(p.Add(a, v(u(e))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(G, H) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		g = b
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if l&1 != 0 {
		g = b
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if n&1 != 0 {
		g = b
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn31204(m, j, k, l1, j, k, l2, 0, o, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	g = w
b:
	return g
c:
	return 0
}
func Fn31206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn31200(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn31250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, f, c, l, n, j, k, o, q, r, s, t, w, x i
	var g i
	var y, z, A, C, E, F, G, H d
	b = 1
	h = 24
	e = l1 + h
	f = l2 + h
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, C) != 0 {
		c = b
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	F = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(E, F) != 0 {
		c = b
		goto a
	}
	G = *D(p.Add(a, v(u(e))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(G, H) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		g = b
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if l&1 != 0 {
		g = b
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if n&1 != 0 {
		g = b
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn31253(m, j, k, l1, j, k, l2, 0, o, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	g = w
b:
	return g
c:
	return 0
}
func Fn31255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn31250(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn31456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n i
	var o j
	_ = l
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(b))+8)) = d
	o = *J(p.Add(a, v(u(l2))+4))
	*J(p.Add(a, u(b))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn31457(m, e, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = Fn31458(m, f, h, b+12, l2, k+(1-l1)*104+44)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn31617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, o, j, q, r, s, t, w, x, y, z, A, C, c, D, E i
	var F, e, d, f, g, G, k, l, h, H, J i
	_, _ = q, s
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 1, 1))))
	if o != 0 {
		goto d
	}
	j = 1
	*B(p.Add(a, v(u(l11))+1)) = b(j)
	q = Fn31624(m, l7, l9, l10, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn31624(m, l8, l9, l10, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn31625(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 100, 1))) = b(A)
	*I(p.Add(a, v(u(l5))+96)) = 4
	C = m.G0
	c = C - 16
	m.G0 = c
	Fn31068(m, c+8, l3)
	a = m.M
	Fn31069(m, c, l3)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	e = D
	d = E
b:
	if d == F {
		goto e
	}
	f = 0
f:
	if f != 208 {
		goto g
	}
	g = d + 248
	*I(p.Add(a, v(u(c))+12)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g-G != 3968 {
		d = g
		goto b
	}
	k = e + 4
	*I(p.Add(a, v(u(c))+8)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l
	e = k
	d = l
	goto b
a:
	return
h:
	return
e:
	m.G0 = c + 16
	goto h
g:
	h = d + f
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 1))))
	if H != 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+141)), 0, 1))))
	if J&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 4))) = 0
c:
	f = f + 104
	goto f
}
func Fn31664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, u(l1)))
	b = f
b:
	if b == e {
		return -1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if j == 1 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		return k
	}
a:
	b = b + 80
	goto b
}
func Fn31714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, f, c, l, n, j, k, o, q, r, s, t, w, x i
	var g i
	var y, z, A, C, E, F, G, H d
	b = 1
	h = 24
	e = l1 + h
	f = l2 + h
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, C) != 0 {
		c = b
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	F = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(E, F) != 0 {
		c = b
		goto a
	}
	G = *D(p.Add(a, v(u(e))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(G, H) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		g = b
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if l&1 != 0 {
		g = b
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if n&1 != 0 {
		g = b
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn31717(m, j, k, l1, j, k, l2, 0, o, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	g = w
b:
	return g
c:
	return 0
}
func Fn31719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn31714(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn31962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, f, c, l, n, j, k, o, q, r, s, t, w, x i
	var g i
	var y, z, A, C, E, F, G, H d
	b = 1
	h = 24
	e = l1 + h
	f = l2 + h
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, C) != 0 {
		c = b
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	F = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(E, F) != 0 {
		c = b
		goto a
	}
	G = *D(p.Add(a, v(u(e))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(G, H) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		g = b
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if l&1 != 0 {
		g = b
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if n&1 != 0 {
		g = b
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn31965(m, j, k, l1, j, k, l2, 0, o, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	g = w
b:
	return g
c:
	return 0
}
func Fn31967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn31962(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn32067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, o, j, q, r, s, t, w, x, y, z, A, C, c, D, E i
	var F, e, d, f, g, G, k, l, h, H, J i
	_, _ = q, s
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 1, 1))))
	if o != 0 {
		goto d
	}
	j = 1
	*B(p.Add(a, v(u(l11))+1)) = b(j)
	q = Fn31624(m, l7, l9, l10, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn32069(m, l8, l9, l10, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn31625(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 100, 1))) = b(A)
	*I(p.Add(a, v(u(l5))+96)) = 4
	C = m.G0
	c = C - 16
	m.G0 = c
	Fn31068(m, c+8, l3)
	a = m.M
	Fn31069(m, c, l3)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	e = D
	d = E
b:
	if d == F {
		goto e
	}
	f = 0
f:
	if f != 208 {
		goto g
	}
	g = d + 248
	*I(p.Add(a, v(u(c))+12)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g-G != 3968 {
		d = g
		goto b
	}
	k = e + 4
	*I(p.Add(a, v(u(c))+8)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l
	e = k
	d = l
	goto b
a:
	return
h:
	return
e:
	m.G0 = c + 16
	goto h
g:
	h = d + f
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 1))))
	if H != 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+141)), 0, 1))))
	if J&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 4))) = 0
c:
	f = f + 104
	goto f
}
func Fn32090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, f, c, l, n, j, k, o, q, r, s, t, w, x i
	var g i
	var y, z, A, C, E, F, G, H d
	b = 1
	h = 24
	e = l1 + h
	f = l2 + h
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, C) != 0 {
		c = b
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	F = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(E, F) != 0 {
		c = b
		goto a
	}
	G = *D(p.Add(a, v(u(e))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(G, H) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		g = b
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if l&1 != 0 {
		g = b
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if n&1 != 0 {
		g = b
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn32093(m, j, k, l1, j, k, l2, 0, o, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	g = w
b:
	return g
c:
	return 0
}
func Fn32095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn32090(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn32455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, f, c, l, n, j, k, o, q, r, s, t, w, x i
	var g i
	var y, z, A, C, E, F, G, H d
	b = 1
	h = 24
	e = l1 + h
	f = l2 + h
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, C) != 0 {
		c = b
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	F = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(E, F) != 0 {
		c = b
		goto a
	}
	G = *D(p.Add(a, v(u(e))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(G, H) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		g = b
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if l&1 != 0 {
		g = b
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if n&1 != 0 {
		g = b
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn32458(m, j, k, l1, j, k, l2, 0, o, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	g = w
b:
	return g
c:
	return 0
}
func Fn32460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn32455(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn32558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, o, j, q, r, s, t, w, x, y, z, A, C, c, D, E i
	var F, e, d, f, g, G, k, l, h, H, J i
	_, _ = q, s
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 1, 1))))
	if o != 0 {
		goto d
	}
	j = 1
	*B(p.Add(a, v(u(l11))+1)) = b(j)
	q = Fn32069(m, l7, l9, l10, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn31624(m, l8, l9, l10, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn31625(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 100, 1))) = b(A)
	*I(p.Add(a, v(u(l5))+96)) = 4
	C = m.G0
	c = C - 16
	m.G0 = c
	Fn31068(m, c+8, l3)
	a = m.M
	Fn31069(m, c, l3)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	e = D
	d = E
b:
	if d == F {
		goto e
	}
	f = 0
f:
	if f != 208 {
		goto g
	}
	g = d + 248
	*I(p.Add(a, v(u(c))+12)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g-G != 3968 {
		d = g
		goto b
	}
	k = e + 4
	*I(p.Add(a, v(u(c))+8)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l
	e = k
	d = l
	goto b
a:
	return
h:
	return
e:
	m.G0 = c + 16
	goto h
g:
	h = d + f
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 1))))
	if H != 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+141)), 0, 1))))
	if J&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 4))) = 0
c:
	f = f + 104
	goto f
}
func Fn32704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, o, j, q, r, s, t, w, x, y, z, A, C, c, D, E i
	var F, e, d, f, g, G, k, l, h, H, J i
	_, _ = q, s
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 1, 1))))
	if o != 0 {
		goto d
	}
	j = 1
	*B(p.Add(a, v(u(l11))+1)) = b(j)
	q = Fn32069(m, l7, l9, l10, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn32069(m, l8, l9, l10, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn31625(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 100, 1))) = b(A)
	*I(p.Add(a, v(u(l5))+96)) = 4
	C = m.G0
	c = C - 16
	m.G0 = c
	Fn31068(m, c+8, l3)
	a = m.M
	Fn31069(m, c, l3)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	e = D
	d = E
b:
	if d == F {
		goto e
	}
	f = 0
f:
	if f != 208 {
		goto g
	}
	g = d + 248
	*I(p.Add(a, v(u(c))+12)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g-G != 3968 {
		d = g
		goto b
	}
	k = e + 4
	*I(p.Add(a, v(u(c))+8)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l
	e = k
	d = l
	goto b
a:
	return
h:
	return
e:
	m.G0 = c + 16
	goto h
g:
	h = d + f
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 1))))
	if H != 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+141)), 0, 1))))
	if J&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 4))) = 0
c:
	f = f + 104
	goto f
}
func Fn32809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l, n, o, q i
	Fn32812(m, l1, l2, l3, l6, l7, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn32811(m, l0, l4, l6)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) < 2 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn32833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l, n, o, q i
	Fn32812(m, l1, l2, l3, l6, l7, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn32813(m, l0, l4, l6)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) < 2 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn33227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, c, e, A, b, l, f, C, E, n, o, F, G, H, J i
	var K, L, N, g i
	var q, r, s, j, t, O, w, x, y, z, P, Q, R, S d
	h = 1
	k = 24
	c = l1 + k
	e = l2 + k
	A = m.G0
	b = A - 16
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = s
	if base.F64_lt(base.F64_sub(r, q), d(6.283185307179586)) == 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	t = base.F64_sub(j, s)
	if base.F64_lt(t, d(6.283185307179586)) == 0 {
		goto a
	}
	O = Fn29993(m, b+8, b)
	a = m.M
	w = *D(p.Add(a, v(u(b))+8))
	x = base.F64_add(O, w)
	if base.F64_gt(x, r) == 0 {
		goto a
	}
	y = base.F64_add(t, base.F64_add(x, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(y, j)), d(3.141592653589793)) != 0 {
		goto d
	}
	z = y
e:
	if base.F64_lt(z, w) != 0 {
		f = 1
		goto b
	}
a:
	l = 1
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(P, Q) != 0 {
		f = l
		goto b
	}
	R = *D(p.Add(a, v(u(c))+16))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(R, S) != 0 {
		f = l
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		g = h
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if C&1 != 0 {
		g = h
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if E&1 != 0 {
		g = h
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, u(l0)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+16))
	L = Fn33231(m, n, o, l1, n, o, l2, 0, F, G, H, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	g = L
c:
	return g
d:
	z = j
	goto e
f:
	return 0
}
func Fn33233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn33227(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn33274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, c, e, A, b, l, f, C, E, n, o, F, G, H, J i
	var K, L, N, g i
	var q, r, s, j, t, O, w, x, y, z, P, Q, R, S d
	h = 1
	k = 24
	c = l1 + k
	e = l2 + k
	A = m.G0
	b = A - 16
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = s
	if base.F64_lt(base.F64_sub(r, q), d(6.283185307179586)) == 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	t = base.F64_sub(j, s)
	if base.F64_lt(t, d(6.283185307179586)) == 0 {
		goto a
	}
	O = Fn29993(m, b+8, b)
	a = m.M
	w = *D(p.Add(a, v(u(b))+8))
	x = base.F64_add(O, w)
	if base.F64_gt(x, r) == 0 {
		goto a
	}
	y = base.F64_add(t, base.F64_add(x, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(y, j)), d(3.141592653589793)) != 0 {
		goto d
	}
	z = y
e:
	if base.F64_lt(z, w) != 0 {
		f = 1
		goto b
	}
a:
	l = 1
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(P, Q) != 0 {
		f = l
		goto b
	}
	R = *D(p.Add(a, v(u(c))+16))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(R, S) != 0 {
		f = l
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		g = h
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if C&1 != 0 {
		g = h
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if E&1 != 0 {
		g = h
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, u(l0)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+16))
	L = Fn33277(m, n, o, l1, n, o, l2, 0, F, G, H, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	g = L
c:
	return g
d:
	z = j
	goto e
f:
	return 0
}
func Fn33279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn33274(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn33398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n i
	var o j
	_ = l
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(b))+8)) = d
	o = *J(p.Add(a, v(u(l2))+4))
	*J(p.Add(a, u(b))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn33399(m, e, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = Fn33400(m, f, h, b+12, l2, k+(1-l1)*104+44)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn33552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, o, j, q, r, s, t, w, x, y, z, A, C, c, D, E i
	var F, e, d, f, g, G, k, l, h, H, J i
	_, _ = q, s
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 1, 1))))
	if o != 0 {
		goto d
	}
	j = 1
	*B(p.Add(a, v(u(l11))+1)) = b(j)
	q = Fn33559(m, l7, l9, l10, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn33559(m, l8, l9, l10, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn33560(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 100, 1))) = b(A)
	*I(p.Add(a, v(u(l5))+96)) = 4
	C = m.G0
	c = C - 16
	m.G0 = c
	Fn33102(m, c+8, l3)
	a = m.M
	Fn33103(m, c, l3)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	e = D
	d = E
b:
	if d == F {
		goto e
	}
	f = 0
f:
	if f != 208 {
		goto g
	}
	g = d + 248
	*I(p.Add(a, v(u(c))+12)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g-G != 3968 {
		d = g
		goto b
	}
	k = e + 4
	*I(p.Add(a, v(u(c))+8)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l
	e = k
	d = l
	goto b
a:
	return
h:
	return
e:
	m.G0 = c + 16
	goto h
g:
	h = d + f
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 1))))
	if H != 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+141)), 0, 1))))
	if J&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 4))) = 0
c:
	f = f + 104
	goto f
}
func Fn33599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, u(l1)))
	b = f
b:
	if b == e {
		return -1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if j == 1 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		return k
	}
a:
	b = b + 80
	goto b
}
func Fn33640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, c, e, A, b, l, f, C, E, n, o, F, G, H, J i
	var K, L, N, g i
	var q, r, s, j, t, O, w, x, y, z, P, Q, R, S d
	h = 1
	k = 24
	c = l1 + k
	e = l2 + k
	A = m.G0
	b = A - 16
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = s
	if base.F64_lt(base.F64_sub(r, q), d(6.283185307179586)) == 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	t = base.F64_sub(j, s)
	if base.F64_lt(t, d(6.283185307179586)) == 0 {
		goto a
	}
	O = Fn29993(m, b+8, b)
	a = m.M
	w = *D(p.Add(a, v(u(b))+8))
	x = base.F64_add(O, w)
	if base.F64_gt(x, r) == 0 {
		goto a
	}
	y = base.F64_add(t, base.F64_add(x, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(y, j)), d(3.141592653589793)) != 0 {
		goto d
	}
	z = y
e:
	if base.F64_lt(z, w) != 0 {
		f = 1
		goto b
	}
a:
	l = 1
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(P, Q) != 0 {
		f = l
		goto b
	}
	R = *D(p.Add(a, v(u(c))+16))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(R, S) != 0 {
		f = l
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		g = h
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if C&1 != 0 {
		g = h
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if E&1 != 0 {
		g = h
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, u(l0)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+16))
	L = Fn33643(m, n, o, l1, n, o, l2, 0, F, G, H, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	g = L
c:
	return g
d:
	z = j
	goto e
f:
	return 0
}
func Fn33645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn33640(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn33912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, c, e, A, b, l, f, C, E, n, o, F, G, H, J i
	var K, L, N, g i
	var q, r, s, j, t, O, w, x, y, z, P, Q, R, S d
	h = 1
	k = 24
	c = l1 + k
	e = l2 + k
	A = m.G0
	b = A - 16
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = s
	if base.F64_lt(base.F64_sub(r, q), d(6.283185307179586)) == 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	t = base.F64_sub(j, s)
	if base.F64_lt(t, d(6.283185307179586)) == 0 {
		goto a
	}
	O = Fn29993(m, b+8, b)
	a = m.M
	w = *D(p.Add(a, v(u(b))+8))
	x = base.F64_add(O, w)
	if base.F64_gt(x, r) == 0 {
		goto a
	}
	y = base.F64_add(t, base.F64_add(x, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(y, j)), d(3.141592653589793)) != 0 {
		goto d
	}
	z = y
e:
	if base.F64_lt(z, w) != 0 {
		f = 1
		goto b
	}
a:
	l = 1
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(P, Q) != 0 {
		f = l
		goto b
	}
	R = *D(p.Add(a, v(u(c))+16))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(R, S) != 0 {
		f = l
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		g = h
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if C&1 != 0 {
		g = h
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if E&1 != 0 {
		g = h
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, u(l0)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+16))
	L = Fn33915(m, n, o, l1, n, o, l2, 0, F, G, H, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	g = L
c:
	return g
d:
	z = j
	goto e
f:
	return 0
}
func Fn33917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn33912(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn34017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, o, j, q, r, s, t, w, x, y, z, A, C, c, D, E i
	var F, e, d, f, g, G, k, l, h, H, J i
	_, _ = q, s
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 1, 1))))
	if o != 0 {
		goto d
	}
	j = 1
	*B(p.Add(a, v(u(l11))+1)) = b(j)
	q = Fn33559(m, l7, l9, l10, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn34019(m, l8, l9, l10, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn33560(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 100, 1))) = b(A)
	*I(p.Add(a, v(u(l5))+96)) = 4
	C = m.G0
	c = C - 16
	m.G0 = c
	Fn33102(m, c+8, l3)
	a = m.M
	Fn33103(m, c, l3)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	e = D
	d = E
b:
	if d == F {
		goto e
	}
	f = 0
f:
	if f != 208 {
		goto g
	}
	g = d + 248
	*I(p.Add(a, v(u(c))+12)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g-G != 3968 {
		d = g
		goto b
	}
	k = e + 4
	*I(p.Add(a, v(u(c))+8)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l
	e = k
	d = l
	goto b
a:
	return
h:
	return
e:
	m.G0 = c + 16
	goto h
g:
	h = d + f
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 1))))
	if H != 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+141)), 0, 1))))
	if J&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 4))) = 0
c:
	f = f + 104
	goto f
}
func Fn34040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, c, e, A, b, l, f, C, E, n, o, F, G, H, J i
	var K, L, N, g i
	var q, r, s, j, t, O, w, x, y, z, P, Q, R, S d
	h = 1
	k = 24
	c = l1 + k
	e = l2 + k
	A = m.G0
	b = A - 16
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = s
	if base.F64_lt(base.F64_sub(r, q), d(6.283185307179586)) == 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	t = base.F64_sub(j, s)
	if base.F64_lt(t, d(6.283185307179586)) == 0 {
		goto a
	}
	O = Fn29993(m, b+8, b)
	a = m.M
	w = *D(p.Add(a, v(u(b))+8))
	x = base.F64_add(O, w)
	if base.F64_gt(x, r) == 0 {
		goto a
	}
	y = base.F64_add(t, base.F64_add(x, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(y, j)), d(3.141592653589793)) != 0 {
		goto d
	}
	z = y
e:
	if base.F64_lt(z, w) != 0 {
		f = 1
		goto b
	}
a:
	l = 1
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(P, Q) != 0 {
		f = l
		goto b
	}
	R = *D(p.Add(a, v(u(c))+16))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(R, S) != 0 {
		f = l
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		g = h
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if C&1 != 0 {
		g = h
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if E&1 != 0 {
		g = h
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, u(l0)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+16))
	L = Fn34043(m, n, o, l1, n, o, l2, 0, F, G, H, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	g = L
c:
	return g
d:
	z = j
	goto e
f:
	return 0
}
func Fn34045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn34040(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn34150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	a := m.M
	var b, c, aa, A, B, ab, ac, ad, ae, h, af, C, E, ag, ah, ai d
	var aj, k, o, ak, F, G, al, am, an, ao, g, ap, H, I, aq, ar d
	var as, at, l, au, J, K, av, aw, ax, ay, n, W, az, f, aA, q d
	var aB, aC, aD, r, aE, O, e d
	var aF, s, P, aG, aH, t, Q, aI, aJ, w, R, aK, aL, x, S, aM i
	var aN, y, T, aO, U, X, Y, L, z, N i
	var Z, V j
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aF = m.G0
	s = aF - 16
	m.G0 = s
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto h
	}
	if u(P) < 1044816030 {
		h = d(1)
		goto b
	}
	aa = Fn11982(m, c, d(0))
	a = m.M
	h = aa
b:
	m.G0 = s + 16
	aH = m.G0
	t = aH - 16
	m.G0 = t
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto i
	}
	if u(Q) < 1045430272 {
		k = b
		goto c
	}
	af = Fn11985(m, b, d(0), 0)
	a = m.M
	k = af
c:
	m.G0 = t + 16
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aJ = m.G0
	w = aJ - 16
	m.G0 = w
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto j
	}
	if u(R) < 1044816030 {
		g = d(1)
		goto d
	}
	ak = Fn11982(m, o, d(0))
	a = m.M
	g = ak
d:
	m.G0 = w + 16
	aL = m.G0
	x = aL - 16
	m.G0 = x
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto k
	}
	if u(S) < 1045430272 {
		l = c
		goto e
	}
	ap = Fn11985(m, c, d(0), 0)
	a = m.M
	l = ap
e:
	m.G0 = x + 16
	aN = m.G0
	y = aN - 16
	m.G0 = y
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto l
	}
	if u(T) < 1044816030 {
		n = d(1)
		goto f
	}
	au = Fn11982(m, b, d(0))
	a = m.M
	n = au
f:
	m.G0 = y + 16
	W = base.F64_mul(g, base.F64_mul(l, n))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	f = base.F64_sub(base.F64_mul(W, az), base.F64_mul(g, base.F64_mul(h, k)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	q = base.F64_mul(aA, W)
	if base.F64_eq(q, q)&base.F64_eq(f, f) != 0 {
		goto m
	}
	e = base.F64_add(f, q)
a:
	return base.F64_add(e, d(3.141592653589793))
h:
	if !(u(P) < 2146435072) {
		h = base.F64_sub(c, c)
		goto b
	}
	aG = Fn11984(m, c, s)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	B = *D(p.Add(a, u(s)))
	switch aG & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	ab = Fn11982(m, B, A)
	a = m.M
	h = ab
	goto b
p:
	ae = Fn11985(m, B, A, 1)
	a = m.M
	h = ae
	goto b
o:
	ad = Fn11982(m, B, A)
	a = m.M
	h = base.F64_neg(ad)
	goto b
n:
	ac = Fn11985(m, B, A, 1)
	a = m.M
	h = base.F64_neg(ac)
	goto b
i:
	if !(u(Q) < 2146435072) {
		k = base.F64_sub(b, b)
		goto c
	}
	aI = Fn11984(m, b, t)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	E = *D(p.Add(a, u(t)))
	switch aI & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ag = Fn11985(m, E, C, 1)
	a = m.M
	k = ag
	goto c
s:
	aj = Fn11982(m, E, C)
	a = m.M
	k = base.F64_neg(aj)
	goto c
r:
	ai = Fn11985(m, E, C, 1)
	a = m.M
	k = base.F64_neg(ai)
	goto c
q:
	ah = Fn11982(m, E, C)
	a = m.M
	k = ah
	goto c
j:
	if !(u(R) < 2146435072) {
		g = base.F64_sub(o, o)
		goto d
	}
	aK = Fn11984(m, o, w)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	G = *D(p.Add(a, u(w)))
	switch aK & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	al = Fn11982(m, G, F)
	a = m.M
	g = al
	goto d
v:
	ao = Fn11985(m, G, F, 1)
	a = m.M
	g = ao
	goto d
u:
	an = Fn11982(m, G, F)
	a = m.M
	g = base.F64_neg(an)
	goto d
t:
	am = Fn11985(m, G, F, 1)
	a = m.M
	g = base.F64_neg(am)
	goto d
k:
	if !(u(S) < 2146435072) {
		l = base.F64_sub(c, c)
		goto e
	}
	aM = Fn11984(m, c, x)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	I = *D(p.Add(a, u(x)))
	switch aM & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aq = Fn11985(m, I, H, 1)
	a = m.M
	l = aq
	goto e
y:
	at = Fn11982(m, I, H)
	a = m.M
	l = base.F64_neg(at)
	goto e
x:
	as = Fn11985(m, I, H, 1)
	a = m.M
	l = base.F64_neg(as)
	goto e
w:
	ar = Fn11982(m, I, H)
	a = m.M
	l = ar
	goto e
l:
	if !(u(T) < 2146435072) {
		n = base.F64_sub(b, b)
		goto f
	}
	aO = Fn11984(m, b, y)
	a = m.M
	J = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	K = *D(p.Add(a, u(y)))
	switch aO & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	av = Fn11982(m, K, J)
	a = m.M
	n = av
	goto f
B:
	ay = Fn11985(m, K, J, 1)
	a = m.M
	n = ay
	goto f
A:
	ax = Fn11982(m, K, J)
	a = m.M
	n = base.F64_neg(ax)
	goto f
z:
	aw = Fn11985(m, K, J, 1)
	a = m.M
	n = base.F64_neg(aw)
	goto f
m:
	Z = base.I64_reinterpret_f64(q)
	U = base.I32_wrap_i64(j(v(Z) >> 32))
	X = base.I32_wrap_i64(Z)
	if U+-1072693248|X == 0 {
		aB = Fn11980(m, f)
		a = m.M
		e = aB
		goto a
	}
	Y = i(u(U)>>30) & 2
	V = base.I64_reinterpret_f64(f)
	L = Y | base.I32_wrap_i64(j(v(V)>>63))
	z = base.I32_wrap_i64(j(v(V)>>32)) & 2147483647
	if z|base.I32_wrap_i64(V) != 0 {
		goto C
	}
	switch L {
	default:
		O = f
	case 2:
		goto D
	case 3:
		goto E
	}
g:
	e = O
	goto a
C:
	N = U & 2147483647
	if N|X != 0 {
		goto F
	}
	e = base.F64_copysign(d(1.5707963267948966), f)
	goto a
E:
	e = d(-3.141592653589793)
	goto a
D:
	e = d(3.141592653589793)
	goto a
F:
	if N != 2146435072 {
		goto G
	}
	if z == 2146435072 {
		aC = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826144, 8)))
		e = aC
		goto a
	}
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826176, 8)))
	O = aE
	goto g
G:
	if z == 2146435072 {
		goto H
	}
	if u(z) <= u(N+67108864) {
		goto I
	}
H:
	e = base.F64_copysign(d(1.5707963267948966), f)
	goto a
I:
	if Y == 0 {
		goto J
	}
	if u(z+67108864) < u(N) {
		r = d(0)
		goto K
	}
J:
	aD = Fn11980(m, base.F64_abs(base.F64_div(f, q)))
	a = m.M
	r = aD
K:
	switch L {
	default:
		O = r
		goto g
	case 1:
		goto L
	case 2:
		goto M
	case 3:
	}
	e = base.F64_add(base.F64_add(r, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
M:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(r, d(-1.2246467991473532e-16)))
	goto a
L:
	e = base.F64_neg(r)
	goto a
}
func Fn34439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, c, e, A, b, l, f, C, E, n, o, F, G, H, J i
	var K, L, N, g i
	var q, r, s, j, t, O, w, x, y, z, P, Q, R, S d
	h = 1
	k = 24
	c = l1 + k
	e = l2 + k
	A = m.G0
	b = A - 16
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = s
	if base.F64_lt(base.F64_sub(r, q), d(6.283185307179586)) == 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	t = base.F64_sub(j, s)
	if base.F64_lt(t, d(6.283185307179586)) == 0 {
		goto a
	}
	O = Fn29993(m, b+8, b)
	a = m.M
	w = *D(p.Add(a, v(u(b))+8))
	x = base.F64_add(O, w)
	if base.F64_gt(x, r) == 0 {
		goto a
	}
	y = base.F64_add(t, base.F64_add(x, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(y, j)), d(3.141592653589793)) != 0 {
		goto d
	}
	z = y
e:
	if base.F64_lt(z, w) != 0 {
		f = 1
		goto b
	}
a:
	l = 1
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(P, Q) != 0 {
		f = l
		goto b
	}
	R = *D(p.Add(a, v(u(c))+16))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(R, S) != 0 {
		f = l
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		g = h
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if C&1 != 0 {
		g = h
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if E&1 != 0 {
		g = h
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, u(l0)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+16))
	L = Fn34442(m, n, o, l1, n, o, l2, 0, F, G, H, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	g = L
c:
	return g
d:
	z = j
	goto e
f:
	return 0
}
func Fn34444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn34439(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn34542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, o, j, q, r, s, t, w, x, y, z, A, C, c, D, E i
	var F, e, d, f, g, G, k, l, h, H, J i
	_, _ = q, s
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 1, 1))))
	if o != 0 {
		goto d
	}
	j = 1
	*B(p.Add(a, v(u(l11))+1)) = b(j)
	q = Fn34019(m, l7, l9, l10, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn33559(m, l8, l9, l10, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn33560(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 100, 1))) = b(A)
	*I(p.Add(a, v(u(l5))+96)) = 4
	C = m.G0
	c = C - 16
	m.G0 = c
	Fn33102(m, c+8, l3)
	a = m.M
	Fn33103(m, c, l3)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	e = D
	d = E
b:
	if d == F {
		goto e
	}
	f = 0
f:
	if f != 208 {
		goto g
	}
	g = d + 248
	*I(p.Add(a, v(u(c))+12)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g-G != 3968 {
		d = g
		goto b
	}
	k = e + 4
	*I(p.Add(a, v(u(c))+8)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l
	e = k
	d = l
	goto b
a:
	return
h:
	return
e:
	m.G0 = c + 16
	goto h
g:
	h = d + f
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 1))))
	if H != 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+141)), 0, 1))))
	if J&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 4))) = 0
c:
	f = f + 104
	goto f
}
func Fn34688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, o, j, q, r, s, t, w, x, y, z, A, C, c, D, E i
	var F, e, d, f, g, G, k, l, h, H, J i
	_, _ = q, s
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 1, 1))))
	if o != 0 {
		goto d
	}
	j = 1
	*B(p.Add(a, v(u(l11))+1)) = b(j)
	q = Fn34019(m, l7, l9, l10, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn34019(m, l8, l9, l10, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn33560(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 100, 1))) = b(A)
	*I(p.Add(a, v(u(l5))+96)) = 4
	C = m.G0
	c = C - 16
	m.G0 = c
	Fn33102(m, c+8, l3)
	a = m.M
	Fn33103(m, c, l3)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	e = D
	d = E
b:
	if d == F {
		goto e
	}
	f = 0
f:
	if f != 208 {
		goto g
	}
	g = d + 248
	*I(p.Add(a, v(u(c))+12)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g-G != 3968 {
		d = g
		goto b
	}
	k = e + 4
	*I(p.Add(a, v(u(c))+8)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l
	e = k
	d = l
	goto b
a:
	return
h:
	return
e:
	m.G0 = c + 16
	goto h
g:
	h = d + f
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 1))))
	if H != 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+141)), 0, 1))))
	if J&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 4))) = 0
c:
	f = f + 104
	goto f
}
func Fn35139(m *base.Module, l0 int32) int32 {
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
	if base.F64_eq(x, y) == 0 {
		return 0
	}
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
		return base.F64_eq(z, A)
	}
a:
	return 0
}
func Fn35457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var b, a, c d
	var f, g, h, j, k i
	b = *D(p.Add(e, base.MemoryEA(m, v(u(l2)), 8, 8)))
	a = *D(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if l3 == 0 {
		goto a
	}
	if base.F64_gt(b, a) != 0 {
		goto b
	}
	f = -1
c:
	return f
a:
	c = *D(p.Add(e, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if l4 == 0 {
		goto d
	}
	if base.F64_gt(c, a) != 0 {
		goto e
	}
	g = 1
f:
	return g
b:
	f = 1
	goto c
d:
	if base.F64_lt(c, a) == 0 {
		goto g
	}
	if base.F64_gt(b, a) != 0 {
		k = 2
		goto h
	}
g:
	if base.F64_lt(b, a) != 0 {
		goto i
	}
	h = 0
j:
	if base.F64_gt(c, a) != 0 {
		goto k
	}
	j = 0
l:
	k = j
h:
	return k
e:
	g = -1
	goto f
i:
	h = -2
	goto j
k:
	j = h
	goto l
}
func Fn36264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, u(l1)))
	b = f
b:
	if b == e {
		return -1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if j == 1 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		return k
	}
a:
	b = b + 80
	goto b
}
func Fn36438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, u(l1)))
	b = f
b:
	if b == e {
		return -1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if j == 1 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		return k
	}
a:
	b = b + 80
	goto b
}
func Fn37093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h, j, c, k i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(b, v(u(a))+8)) = l2
	Fn37433(m, a, f+e*12, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(b, v(u(l0))+20))
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = 12
	Fn37433(m, a, h+j*c, a+c)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn37123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h, j, c, k i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(b, v(u(a))+8)) = l2
	Fn37277(m, a, f+e*12, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(b, v(u(l0))+20))
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = 12
	Fn37277(m, a, h+j*c, a+c)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn37148(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, j, k, f, l, g, b, n, s, c, t, w, o, q, r i
	var x, y d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	j = base.I32_div_s(h-e, i(24))
	if u(j) < 2 {
		r = j
		goto a
	}
	k = e
	f = e
	l = 0
c:
	g = l + 1
	b = k
d:
	if b != h {
		goto e
	}
	return g
a:
	return r
f:
	r = q
	goto a
b:
	q = 5
	if g != q {
		k = b
		f = b
		l = g
		goto c
	}
	goto f
e:
	n = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	x = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(c))) = y
	t = Fn29370(m, c+8, c)
	a = m.M
	if t == n {
		o = n
		goto g
	}
	w = Fn29440(m, b, f)
	a = m.M
	o = w
g:
	m.G0 = c + 16
	if o == 0 {
		goto b
	}
	b = b + 24
	goto d
	goto b
}
func Fn37160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37068(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, j, k, l, n, c, o, q, r, d, e, f, g, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = h
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == j {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn37172(m, k)
	a = m.M
	n = Fn30848(m, l, l0)
	a = m.M
	c = n ^ 1
	o = *I(p.Add(a, u(b)))
	q = Fn37172(m, o)
	a = m.M
	r = Fn30848(m, q, l1)
	a = m.M
	d = r ^ 1
	if c != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
c:
	if d != 0 {
		goto e
	}
	e = l3
f:
	if c != 0 {
		goto g
	}
	f = l3
h:
	if c != 0 {
		goto i
	}
	g = l4
j:
	Fn37132(m, g, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto k
	}
d:
	b = b + 4
	goto a
b:
	return
e:
	e = l5
	goto f
g:
	f = e
	goto h
i:
	g = f
	goto j
k:
	return
}
func Fn37178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37135(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37070(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, j, k, l, n, c, o, q, r, d, e, f, g, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = h
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == j {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn37312(m, k)
	a = m.M
	n = Fn30848(m, l, l0)
	a = m.M
	c = n ^ 1
	o = *I(p.Add(a, u(b)))
	q = Fn37312(m, o)
	a = m.M
	r = Fn30848(m, q, l1)
	a = m.M
	d = r ^ 1
	if c != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
c:
	if d != 0 {
		goto e
	}
	e = l3
f:
	if c != 0 {
		goto g
	}
	f = l3
h:
	if c != 0 {
		goto i
	}
	g = l4
j:
	Fn37112(m, g, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto k
	}
d:
	b = b + 4
	goto a
b:
	return
e:
	e = l5
	goto f
g:
	f = e
	goto h
i:
	g = f
	goto j
k:
	return
}
func Fn37317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37115(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, j, k, l, n, c, o, q, r, d, e, f, g, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = h
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == j {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn37341(m, k)
	a = m.M
	n = Fn30848(m, l, l0)
	a = m.M
	c = n ^ 1
	o = *I(p.Add(a, u(b)))
	q = Fn37341(m, o)
	a = m.M
	r = Fn30848(m, q, l1)
	a = m.M
	d = r ^ 1
	if c != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
c:
	if d != 0 {
		goto e
	}
	e = l3
f:
	if c != 0 {
		goto g
	}
	f = l3
h:
	if c != 0 {
		goto i
	}
	g = l4
j:
	Fn37125(m, g, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto k
	}
d:
	b = b + 4
	goto a
b:
	return
e:
	e = l5
	goto f
g:
	f = e
	goto h
i:
	g = f
	goto j
k:
	return
}
func Fn37348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37128(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37369(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, d, g, h, j, k, e, a, r, l, b, n, s, o, q i
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(c, u(l0)))
	g = base.I32_div_s(f-d, i(24))
	if u(g) < 2 {
		q = g
		goto a
	}
	h = d
	j = d
	k = 0
c:
	e = k + 1
	a = h
d:
	if a != f {
		goto e
	}
	return e
a:
	return q
f:
	q = o
	goto a
b:
	o = 5
	if e != o {
		h = a
		j = a
		k = e
		goto c
	}
	goto f
e:
	r = m.G0
	l = 32
	b = r - l
	m.G0 = b
	n = b + 16
	Fn29839(m, a, n)
	c = m.M
	Fn29839(m, j, b)
	c = m.M
	s = Fn29840(m, n, b)
	c = m.M
	m.G0 = b + l
	if s == 0 {
		goto b
	}
	a = a + 24
	goto d
	goto b
}
func Fn37383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37075(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, j, k, c, l, n, d, o, e, f, g, q i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == j {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = Fn37398(m, l6, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(b)))
	d = Fn37398(m, l6, l1, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
d:
	if d != 0 {
		goto f
	}
	e = l3
g:
	if c != 0 {
		goto h
	}
	f = l3
i:
	if c != 0 {
		goto j
	}
	g = l4
k:
	Fn37102(m, g, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	b = b + 4
	goto b
c:
	return
a:
	return
f:
	e = l5
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
}
func Fn37401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37105(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37077(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, j, k, c, l, n, d, o, e, f, g, q i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == j {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = Fn37465(m, l6, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(b)))
	d = Fn37465(m, l6, l1, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
d:
	if d != 0 {
		goto f
	}
	e = l3
g:
	if c != 0 {
		goto h
	}
	f = l3
i:
	if c != 0 {
		goto j
	}
	g = l4
k:
	Fn37082(m, g, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	b = b + 4
	goto b
c:
	return
a:
	return
f:
	e = l5
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
}
func Fn37468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37085(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, j, k, c, l, n, d, o, e, f, g, q i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == j {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = Fn37496(m, l6, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(b)))
	d = Fn37496(m, l6, l1, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
d:
	if d != 0 {
		goto f
	}
	e = l3
g:
	if c != 0 {
		goto h
	}
	f = l3
i:
	if c != 0 {
		goto j
	}
	g = l4
k:
	Fn37095(m, g, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	b = b + 4
	goto b
c:
	return
a:
	return
f:
	e = l5
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
}
func Fn37499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37098(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37594(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37648(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37669(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn37731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn37722(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn38099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, j, c, k, l, f, g, n, h, o, q, r, s, b, t i
	var w, x, y i
	_, _ = t, x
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
	t = Fn38093(m, l4, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	x = Fn38093(m, l4, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
func Fn38407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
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
	e = Fn38401(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	g = Fn38401(m, l4, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
func Fn38694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, j, c, k, l, f, g, n, h, o, q, r, s, b, t i
	var w, x, y i
	_, _ = t, x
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
	t = Fn38688(m, l4, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	x = Fn38688(m, l4, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
func Fn38807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, j, c, k, l, f, g, n, h, o, q, r, s, b, t i
	var w, x, y i
	_, _ = t, x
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
	t = Fn29517(m, l4, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	x = Fn29517(m, l4, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
func Fn38937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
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
	e = Fn38931(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	g = Fn38931(m, l4, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
func Fn39057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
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
	e = Fn30000(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	g = Fn30000(m, l4, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
func Fn39879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, k, b, l, n, e, f, g, h, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	b = k + l3*280
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if l != 2 {
		c = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	if n != 2 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	g = *I(p.Add(a, v(u(b))+128))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g != h {
		goto b
	}
	if f == e {
		c = 1
		goto a
	}
b:
	c = base.B2i32(f == h) & base.B2i32(g == e)
a:
	return c
}
func Fn39937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn39856(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn39999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	b = f
b:
	if b == e {
		return -1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if j == 1 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		return k
	}
a:
	b = b + 80
	goto b
}
func Fn40014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn39887(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn40071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if f == g {
		} else {
			b = d
			for {
				if b == e {
					break
				}
				h = *I(p.Add(a, v(u(l1))+4))
				j = *I(p.Add(a, u(l1)))
				c = j
				for {
					if c == h {
						break
					}
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					Fn40059(m, l2, k, l)
					a = m.M
					c = c + 4
					continue
					break
				}
				b = b + 4
				continue
				break
			}
		}
	}
	return
}
func Fn40120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, k, b, l, n, e, f, g, h, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	b = k + l3*280
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if l != 2 {
		c = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	if n != 2 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	g = *I(p.Add(a, v(u(b))+128))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g != h {
		goto b
	}
	if f == e {
		c = 1
		goto a
	}
b:
	c = base.B2i32(f == h) & base.B2i32(g == e)
a:
	return c
}
func Fn40188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn40098(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn40255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	b = f
b:
	if b == e {
		return -1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if j == 1 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		return k
	}
a:
	b = b + 80
	goto b
}
func Fn40271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn40126(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn40483(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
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
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = w
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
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
			H = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = H
			I = *D(p.Add(a, v(u(l2))+16))
			*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = I
		}
	} else {
		F = *D(p.Add(a, v(u(l1))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = F
		G = *D(p.Add(a, v(u(l1))+16))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = G
	}
	m.G0 = b + 64
	K = *D(p.Add(a, v(u(l0))+8))
	L = *D(p.Add(a, u(c)))
	N = *D(p.Add(a, v(u(l0))+16))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	m.G0 = c + 16
	q = base.F64_sub(N, O)
	r = base.F64_sub(K, L)
	return base.F64_sqrt(base.F64_add(base.F64_mul(q, q), base.F64_add(base.F64_mul(r, r), d(0))))
}
func Fn41085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l, n, o, q i
	Fn41083(m, l1, l2, l3, l5, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn32811(m, l0, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) < 2 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn41170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l, n, o, q i
	Fn41168(m, l1, l2, l3, l5, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn30774(m, l0, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) < 2 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn41188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41174(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41183(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41178(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41176(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	b = f
b:
	if b == e {
		return -1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if j == 1 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		return k
	}
a:
	b = b + 80
	goto b
}
func Fn41255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41167(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41263(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41157(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41155(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41135(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41125(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41127(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41120(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41359(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41089(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41098(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41093(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41091(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	b = f
b:
	if b == e {
		return -1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if j == 1 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		return k
	}
a:
	b = b + 80
	goto b
}
func Fn41462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41082(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41470(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41072(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41516(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41070(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41051(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41041(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41043(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41036(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41621(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41651(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn41680(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn41699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41643(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41710(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41740(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn41775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	b = f
	h = g
b:
	if b == h {
		d = e
		goto a
	}
	j = b + 4
	c = j
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if c != k {
		goto d
	}
	b = j
	h = k
	goto b
a:
	return d
e:
	d = 0
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = Fn41769(m, l1, n, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn41788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == g {
		goto a
	}
	b = d
b:
	if b == e {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, u(l1)))
	c = j
c:
	if c == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41732(m, l2, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = c + 4
	goto c
a:
	return
d:
	b = b + 4
	goto b
e:
	return
}
func Fn42109(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, e d
	a = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = base.F64_mul(a, a)
	e = base.F64_mul(a, c)
	*D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8))) = base.F64_mul(e, d(0.016415012942191543))
	*D(p.Add(b, v(u(l0))+8)) = base.F64_add(base.F64_mul(e, d(0.0664021164021164)), base.F64_mul(c, d(0.06388888888888888)))
	*D(p.Add(b, u(l0))) = base.F64_add(base.F64_mul(e, d(0.10257936507936508)), base.F64_add(base.F64_mul(c, d(0.17222222222222222)), base.F64_mul(a, d(0.3333333333333333))))
	return
}
func Fn42133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, n, f, g, o, q, r, s, b, l, h, t, w d
	var x, e, k, y i
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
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
				o = Fn11985(m, g, f, 1)
				a = m.M
				b = o
			case 1:
				q = Fn11982(m, g, f)
				a = m.M
				b = q
			case 2:
				r = Fn11985(m, g, f, 1)
				a = m.M
				b = base.F64_neg(r)
			case 3:
				s = Fn11982(m, g, f)
				a = m.M
				b = base.F64_neg(s)
			}
		} else {
			b = base.F64_sub(c, c)
		}
	} else {
		if u(k) < 1045430272 {
			b = c
		} else {
			n = Fn11985(m, c, d(0), 0)
			a = m.M
			b = n
		}
	}
	m.G0 = e + 16
	l = base.F64_sub(d(1), b)
	if base.F64_le(l, d(0)) != 0 {
		h = d(0)
	} else {
		h = base.F64_sqrt(l)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = h
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(t, d(1.1283791670955126)), h)
	w = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(base.F64_sub(d(1), w), d(1.772453850905516))
	return
}
func Fn42225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	g := m.M
	var z, a, e, b, l, c, o, q, A, B, r, s, n, k, t, C d
	var w d
	var x j
	var f, h, y i
	z = *D(p.Add(g, base.MemoryEA(m, v(u(l3)), 0, 8)))
	a = base.F64_div(z, d(1.819152))
	x = base.I64_reinterpret_f64(a)
	f = base.I32_wrap_i64(j(v(x)>>32)) & 2147483647
	if u(f) < 1141899264 {
		goto d
	}
	if base.F64_ne(a, a) != 0 {
		n = a
		goto b
	}
	k = base.F64_copysign(d(1.5707963267948966), a)
c:
	*D(p.Add(g, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(k, k)
	t = base.F64_sub(d(1), base.F64_mul(a, a))
	if base.F64_lt(base.F64_abs(t), d(1e-06)) != 0 {
		w = d(0)
		goto e
	}
	C = *D(p.Add(g, base.MemoryEA(m, v(u(l2)), 0, 8)))
	w = base.F64_div(C, base.F64_mul(base.F64_sqrt(t), d(0.819152)))
e:
	*D(p.Add(g, base.MemoryEA(m, v(u(l4)), 0, 8))) = w
	return
b:
	k = n
	goto c
d:
	if 1071382527 < u(f) {
		goto f
	}
	if 1044381696 <= u(f) {
		b = a
		h = -1
		goto a
	}
	n = a
	goto b
a:
	l = base.F64_mul(b, b)
	c = base.F64_mul(l, l)
	o = base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	q = base.F64_mul(l, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(f) {
		goto g
	}
	k = base.F64_sub(b, base.F64_mul(b, base.F64_add(o, q)))
	goto c
f:
	e = base.F64_abs(a)
	if 1072889855 < u(f) {
		goto h
	}
	if 1072037887 < u(f) {
		goto i
	}
	b = base.F64_div(base.F64_add(base.F64_add(e, e), d(-1)), base.F64_add(e, d(2)))
	h = 0
	goto a
h:
	if 1073971199 < u(f) {
		goto j
	}
	b = base.F64_div(base.F64_add(e, d(-1.5)), base.F64_add(base.F64_mul(e, d(1.5)), d(1)))
	h = 2
	goto a
i:
	b = base.F64_div(base.F64_add(e, d(-1)), base.F64_add(e, d(1)))
	h = 1
	goto a
j:
	b = base.F64_div(d(-1), e)
	h = 3
	goto a
g:
	y = h << 3
	A = *D(p.Add(g, base.MemoryEA(m, v(u(y)), 9826080, 8)))
	B = *D(p.Add(g, base.MemoryEA(m, v(u(y)), 9826112, 8)))
	r = base.F64_sub(A, base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_add(o, q)), B), b))
	if x < 0 {
		goto k
	}
	s = r
l:
	n = s
	goto b
k:
	s = base.F64_neg(r)
	goto l
}
func Fn43616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, b i
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn44033(m, l0, l1, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = c
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = c
		goto b
	}
	w = Fn44032(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = w
b:
	return b
a:
	return 0
}
func Fn43799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn44006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn44111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, b, f, c, h, k, l, n, o, q, d i
	var r, s j
	g = m.G0
	e = 16
	b = g - e
	m.G0 = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	f = 1
	c = l0 + 112
	h = Fn44033(m, c, l1, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		d = f
		goto b
	}
	l = Fn44031(m, c, l1, b, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = f
		goto b
	}
	o = Fn44032(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn44300(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 11010516
	*I(p.Add(a, u(l0))) = 11010472
	b = *I(p.Add(a, v(u(l0))+96))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+104)) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if c == 0 {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
		if d != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+108)) = 0
	}
	return l0
}
func Fn44632(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = l0 + -104
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if e != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11010180
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4)))
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	return b
}
func Fn44810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn44818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 134217728 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 5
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
func Fn44876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, f, g, h, k, l i
	var e j
	d = l1 + 16
	c = Fn44879(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = g
	k = Fn44880(m, l1, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(c))+4)) = k
		return
	}
a:
	return
}
func Fn45158(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 36)
	a = m.M
	return
}
func Fn45197(m *base.Module, l0 int32) {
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
func Fn45259(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, h, f, j, k, c, l, n, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if l0 != d {
			k = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
			if d == k {
				g = b
			} else {
				c = d
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if l != 0 {
						c = l
						continue
					}
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					if n != 0 {
						c = n
						continue
					}
					break
					break
				}
				g = c
			}
		} else {
			*I(p.Add(a, u(b))) = 0
			e = b
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				if h == 0 {
					g = e
					break
				}
				f = h
				for {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if j != 0 {
						f = j
						continue
					}
					break
					break
				}
				e = f
				continue
				break
			}
		}
		return g
	}
	return 0
}
func Fn45315(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, b, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, d, y i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == e {
			d = c
		} else {
			f = e
			for {
				b = f + -56
				g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
				if -1 < g {
				} else {
					h = *I(p.Add(a, v(u(b))+44))
					j = *I(p.Add(a, v(u(b))+52))
					Fn9018(m, h, j&2147483647)
					a = m.M
				}
				k = i(*S(p.Add(a, v(u(b))+39)))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+28))
					n = *I(p.Add(a, v(u(b))+36))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+12))
					r = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, u(b)))
					w = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				if b != c {
					f = b
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, u(l0)))
			d = x
		}
		*I(p.Add(a, v(u(l0))+4)) = c
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, d, y-d)
		a = m.M
		*I(p.Add(a, v(u(l0))+8)) = 0
		*J(p.Add(a, u(l0))) = 0
	}
	return
}
func Fn45316(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, s, t, w, x, y i
	var z, h, A, e, j, B i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -56
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+44))
					n = *I(p.Add(a, v(u(b))+52))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+39)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+28))
					r = *I(p.Add(a, v(u(b))+36))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, v(u(b))+12))
					w = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				x = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < x {
				} else {
					y = *I(p.Add(a, u(b)))
					z = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, y, z&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = A
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, B-e)
		a = m.M
	}
	return
}
func Fn45372(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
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
	h = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, u(l0)))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return
}
func Fn45378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 59652324 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 72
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
func Fn45393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn45480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, g, h, j, d, k, l, n, o, q, e, f i
	b = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(u(l1)>>3))), 0, 1))))
	if i(u(h)>>(uint(l1&7)%32))&b != 0 {
		e = b
		goto a
	}
	j = *I(p.Add(a, v(u(c))+4))
	d = j + l1*20
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
		goto c
	}
	l = Fn11009(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn9460(m, l, 0, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = o
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	return 0
a:
	return e
c:
	if l3 != 0 {
		f = l3
		goto d
	}
	e = 2
	goto a
b:
	return 0
}
func Fn45516(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, b, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, d, y i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == e {
			d = c
		} else {
			f = e
			for {
				b = f + -64
				g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
				if -1 < g {
				} else {
					h = *I(p.Add(a, v(u(b))+44))
					j = *I(p.Add(a, v(u(b))+52))
					Fn9018(m, h, j&2147483647)
					a = m.M
				}
				k = i(*S(p.Add(a, v(u(b))+39)))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+28))
					n = *I(p.Add(a, v(u(b))+36))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+12))
					r = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, u(b)))
					w = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				if b != c {
					f = b
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, u(l0)))
			d = x
		}
		*I(p.Add(a, v(u(l0))+4)) = c
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, d, y-d)
		a = m.M
		*I(p.Add(a, v(u(l0))+8)) = 0
		*J(p.Add(a, u(l0))) = 0
	}
	return
}
func Fn45517(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, s, t, w, x, y i
	var z, h, A, e, j, B i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -64
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+44))
					n = *I(p.Add(a, v(u(b))+52))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+39)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+28))
					r = *I(p.Add(a, v(u(b))+36))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, v(u(b))+12))
					w = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				x = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < x {
				} else {
					y = *I(p.Add(a, u(b)))
					z = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, y, z&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = A
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, B-e)
		a = m.M
	}
	return
}
func Fn45541(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, s, t, w, h, x i
	var e, j, y i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -44
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+24))
					n = *I(p.Add(a, v(u(b))+32))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+12))
					r = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, u(b)))
					w = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = x
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, y-e)
		a = m.M
	}
	return
}
func Fn45595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn45598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn45905(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, f, g, c, h, k i
	var b, l, n, o j
	_ = e
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = 0
	b = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(0), 8)))))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(0), 8)))))
	if b == 1 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+36))
	n = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, g, i(0), 8))), base.Ui64(b), base.Ui64(j(0))))
	if n == b {
		goto c
	}
b:
	c = Fn9143(m)
	a = m.M
	if c != 0 {
		goto d
	}
e:
	goto a
c:
	k = *I(p.Add(a, v(u(l0))+52))
	o = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), v(o))
	return l
d:
	h = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(h+28)), 0, 4))) = c
	goto e
}
func Fn46006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn46171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var r, j, c, k, s, l, e, a, n, f, d, o, t, g, q, h i
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = (l1 - l0) >> 2
	if j == 0 {
		goto a
	}
	c = l0
	k = j
c:
	s = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s != r {
		goto d
	}
	e = c
e:
	if e != 0 {
		goto f
	}
	a = l1
g:
	if a == l1 {
		h = a
		goto b
	}
	n = a + 4
	if n == l1 {
		h = a
		goto b
	}
	f = n
	d = a
h:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(b, u(l2)))
	if o == t {
		g = d
		goto i
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	g = d + 4
i:
	q = f + 4
	if q != l1 {
		f = q
		d = g
		goto h
	}
	h = g
b:
	return h
a:
	e = 0
	goto e
d:
	l = k + -1
	if l != 0 {
		c = c + 4
		k = l
		goto c
	}
	goto a
f:
	a = e
	goto g
}
func Fn46195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var r, j, c, k, s, l, e, a, n, f, d, o, t, g, q, h i
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = (l1 - l0) >> 2
	if j == 0 {
		goto a
	}
	c = l0
	k = j
c:
	s = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s != r {
		goto d
	}
	e = c
e:
	if e != 0 {
		goto f
	}
	a = l1
g:
	if a == l1 {
		h = a
		goto b
	}
	n = a + 4
	if n == l1 {
		h = a
		goto b
	}
	f = n
	d = a
h:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(b, u(l2)))
	if o == t {
		g = d
		goto i
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	g = d + 4
i:
	q = f + 4
	if q != l1 {
		f = q
		d = g
		goto h
	}
	h = g
b:
	return h
a:
	e = 0
	goto e
d:
	l = k + -1
	if l != 0 {
		c = c + 4
		k = l
		goto c
	}
	goto a
f:
	a = e
	goto g
}
func Fn46206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var r, j, c, k, s, l, e, a, n, f, d, o, t, g, q, h i
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = (l1 - l0) >> 2
	if j == 0 {
		goto a
	}
	c = l0
	k = j
c:
	s = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s != r {
		goto d
	}
	e = c
e:
	if e != 0 {
		goto f
	}
	a = l1
g:
	if a == l1 {
		h = a
		goto b
	}
	n = a + 4
	if n == l1 {
		h = a
		goto b
	}
	f = n
	d = a
h:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(b, u(l2)))
	if o == t {
		g = d
		goto i
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	g = d + 4
i:
	q = f + 4
	if q != l1 {
		f = q
		d = g
		goto h
	}
	h = g
b:
	return h
a:
	e = 0
	goto e
d:
	l = k + -1
	if l != 0 {
		c = c + 4
		k = l
		goto c
	}
	goto a
f:
	a = e
	goto g
}
func Fn46353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, k, b, g, c, l, n, o, q, h, j i
	_ = o
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == d {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = k + -1
	g = e
	c = f
c:
	l = Fn9478(m, c)
	a = m.M
	Fn26873(m, l0, l2, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	o = Fn28764(m, l2, 1409934, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j != 0 {
		b = b + -1
		g = h
		c = j
		goto c
	}
b:
	return
a:
	return
}
func Fn46381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, f, g, q, h, j, a, k, l, r, n, o i
	d = l0 + 4
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	c = e
	f = d
b:
	g = Fn25398(m, c+16, l1)
	b = m.M
	if g&255 != 0 {
		h = g
		goto c
	}
	q = Fn25398(m, c+28, l1+12)
	b = m.M
	h = q
c:
	j = base.I32_extend8_s(h)
	if j < 0 {
		goto d
	}
	a = c
e:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c+i(u(j)>>29)&4)), 0, 4)))
	if k != 0 {
		c = k
		f = a
		goto b
	}
	if a == d {
		goto a
	}
	l = Fn25398(m, l1, a+16)
	b = m.M
	if l&255 != 0 {
		n = l
		goto f
	}
	r = Fn25398(m, l1+12, a+28)
	b = m.M
	n = r
f:
	if -1 < base.I32_extend8_s(n) {
		o = a
		goto g
	}
a:
	o = d
g:
	return o
d:
	a = f
	goto e
}
func Fn46544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, f, g, q, h, j, a, k, l, r, n, o i
	d = l0 + 4
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	c = e
	f = d
b:
	g = Fn25398(m, c+16, l1)
	b = m.M
	if g&255 != 0 {
		h = g
		goto c
	}
	q = Fn25398(m, c+28, l1+12)
	b = m.M
	h = q
c:
	j = base.I32_extend8_s(h)
	if j < 0 {
		goto d
	}
	a = c
e:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c+i(u(j)>>29)&4)), 0, 4)))
	if k != 0 {
		c = k
		f = a
		goto b
	}
	if a == d {
		goto a
	}
	l = Fn25398(m, l1, a+16)
	b = m.M
	if l&255 != 0 {
		n = l
		goto f
	}
	r = Fn25398(m, l1+12, a+28)
	b = m.M
	n = r
f:
	if -1 < base.I32_extend8_s(n) {
		o = a
		goto g
	}
a:
	o = d
g:
	return o
d:
	a = f
	goto e
}
func Fn46551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn46566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn46569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn46617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn46675(m *base.Module, l0 int32, l1 int32) int32 {
	var e, f, a, g, h, j, k, l, n, b, o, c, d, q, r i
	_, _ = e, l
	if l1 == 0 {
		goto c
	}
	e = Fn28317(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	l = Fn28314(m, l0)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 1
d:
	Fn23920(m, l0)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = l0 + 776
	d = 0
	Fn15023(m, c, d, d)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15023(m, c, 1, 0)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return b
c:
	a = 0
	g = Fn28316(m, l0, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	j = Fn28312(m, l0, 0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = a
		goto d
	}
	goto b
a:
	return 0
}
func Fn46698(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 215, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(l0))+116))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+120))
		Fn9058(m, e)
		a = m.M
	}
	f = *I(p.Add(a, v(u(l0))+44))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+48))
		Fn9058(m, g)
		a = m.M
	}
	h = *I(p.Add(a, v(u(l0))+4))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, j)
		a = m.M
	}
	return l0
}
func Fn46901(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, c, h, j i
	_ = e
	d = m.G0
	a = d - 32
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = l1
	*I(p.Add(b, v(u(a))+16)) = 11027292
	*I(p.Add(b, v(u(a))+12)) = 0
	e = Fn47833(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = Fn47905(m, g, a+16, 1, 0, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	j = *I(p.Add(b, v(u(a))+12))
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
b:
	m.G0 = a + 32
	return c
a:
	return 0
}
func Fn46966(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, c, h, j i
	_ = e
	d = m.G0
	a = d - 32
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = l1
	*I(p.Add(b, v(u(a))+16)) = 11027292
	*I(p.Add(b, v(u(a))+12)) = 0
	e = Fn47833(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = Fn47914(m, g, a+16, 1, 0, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	j = *I(p.Add(b, v(u(a))+12))
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
b:
	m.G0 = a + 32
	return c
a:
	return 0
}
func Fn47123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn47147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn47823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 1440
	g = Fn47650(m, c, l2, l3)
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
	j = Fn47896(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47657(m, c, l2, l, l3)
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
func Fn47824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 1680
	g = Fn47677(m, c, l2, l3)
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
	j = Fn47905(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47682(m, c, l2, l, l3)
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
func Fn47825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 1680
	g = Fn47680(m, c, l2, l3)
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
	j = Fn47848(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47684(m, c, l2, l, l3)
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
func Fn47828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 720
	g = Fn47596(m, c, l2, l3)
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
	j = Fn47878(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47600(m, c, l2, l, l3)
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
func Fn47829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 2160
	g = Fn47730(m, c, l2, l3)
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
	j = Fn47914(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47736(m, c, l2, l, l3)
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
func Fn47831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 1200
	g = Fn47758(m, c, l2, l3)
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
	j = Fn47889(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47763(m, c, l2, l, l3)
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
func Fn47832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 1200
	g = Fn47761(m, c, l2, l3)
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
	j = Fn47890(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47765(m, c, l2, l, l3)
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
func Fn48027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn48403(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, h, f, j, k, c, l, n, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if l0 != d {
			k = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
			if d == k {
				g = b
			} else {
				c = d
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if l != 0 {
						c = l
						continue
					}
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					if n != 0 {
						c = n
						continue
					}
					break
					break
				}
				g = c
			}
		} else {
			*I(p.Add(a, u(b))) = 0
			e = b
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				if h == 0 {
					g = e
					break
				}
				f = h
				for {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if j != 0 {
						f = j
						continue
					}
					break
					break
				}
				e = f
				continue
				break
			}
		}
		return g
	}
	return 0
}
func Fn48855(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, h, f, j, k, c, l, n, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if l0 != d {
			k = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
			if d == k {
				g = b
			} else {
				c = d
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if l != 0 {
						c = l
						continue
					}
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					if n != 0 {
						c = n
						continue
					}
					break
					break
				}
				g = c
			}
		} else {
			*I(p.Add(a, u(b))) = 0
			e = b
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				if h == 0 {
					g = e
					break
				}
				f = h
				for {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if j != 0 {
						f = j
						continue
					}
					break
					break
				}
				e = f
				continue
				break
			}
		}
		return g
	}
	return 0
}
func Fn48871(m *base.Module, l0 int32) {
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
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn49296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, k, l, n, o, q i
	var r j
	_ = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	r = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-48)), 0, 4)))
	b = l0 + g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = r
	*J(p.Add(a, v(u(l1))+4)) = 8589934593
	o = Fn12400(m, l1+24, l)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 16043876
		return 0
	}
a:
	return 0
}
func Fn49713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, k, l, n, d, o, q, r, s, t, w i
	var x, y i
	var z j
	c = l0 + 216
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-220)), 0, 4)))
	b = c + f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	z = m.T0[h].(func(*base.Module, i) j)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+216))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+-48)), 0, 4)))
	d = c + n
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
func Fn49795(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g i
	var h, k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	h = m.T0[e].(func(*base.Module, i) j)(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = j(*I(p.Add(a, v(u(l0))+8)))
	b = Fn9013(m, 40, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = k
	*I(p.Add(a, v(u(b))+24)) = 1
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = 11027600
b:
	return b
a:
	return 0
}
func Fn50093(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g i
	var h, k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	h = m.T0[e].(func(*base.Module, i) j)(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = j(*I(p.Add(a, v(u(l0))+20)))
	b = Fn9013(m, 40, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = k
	*I(p.Add(a, v(u(b))+24)) = 1
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = 11027600
b:
	return b
a:
	return 0
}
func Fn50146(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, j, k, c, l, n, o, q, r, s, d, t i
	var w, x, y, z, A i
	b = Fn48523(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn47144(m, l0, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn48542(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn47144(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = Fn48450(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn47144(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
}
func Fn50436(m *base.Module, l0 int32) {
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
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn50492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, n, e, f, F, o, G, J, q, K, L, g, j, c, k, r i
	var s, N, t, w, x, y, O, l, d, z, A, C, P, Q, R, D i
	E = m.G0
	n = 128
	e = E - n
	m.G0 = e
	f = Fn46400(m, 16043876, l2, e, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l0 == 1 {
		goto b
	}
	o = 6
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if J < 0 {
		goto d
	}
	q = l1
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if L < 0 {
		goto f
	}
	g = l2
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 6, 1))) = b(o)
	j = f + 3
	c = 0
h:
	k = l3 + c
	if c == 192 {
		goto i
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(r)
	s = 1
	if r != 0 {
		j = j + s
		c = c + s
		goto h
	}
j:
	*H(p.Add(a, v(u(l3))+2)) = h(c)
	t = f + c + 3
	*H(p.Add(a, u(l3))) = h(t)
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, k+8, e, f)
k:
	w = 0
	x = t & 65535
	y = l3 + 6 + x
	*B(p.Add(a, base.MemoryEA(m, v(u(y+-1)), 0, 1))) = b(w)
	O = Fn9478(m, g)
	a = m.M
	if u(387-x) <= u(O) {
		goto l
	}
	l = g
	d = j & 65535
m:
	z = l3 + d
	if d == 386 {
		goto n
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z+6)), 0, 1))) = b(A)
	C = 1
	if A != 0 {
		l = l + C
		d = d + C
		goto m
	}
o:
	Q = i(*H(p.Add(a, u(l3))))
	D = d - Q
p:
	*H(p.Add(a, v(u(l3))+4)) = h(D)
	m.G0 = e + 128
	return
a:
	return
b:
	o = 5
	goto c
d:
	q = G
	goto e
f:
	g = K
	goto g
i:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(N)
	goto j
l:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(R)
	D = w
	goto p
n:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+6)), 0, 1))) = b(P)
	goto o
}
func Fn50578(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, c, j, k, l, n, d, o, q, r, s, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = 0
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 1 {
		b = 1
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+92))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = base.B2i32(r == 2)
b:
	return b
a:
	return 0
}
func Fn51114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var e, a, f, d, g, c, h i
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+12)) = l5
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn51253(m, f, l0, a+28, a+12, a+27, l5)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if l4 != 0 {
	} else {
		if d == 0 {
		} else {
			for {
				c = 11089750
				h = Fn51155(m, a+27, l0, a+28, c, c, c)
				b = m.M
				if h != 0 {
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = a + 32
	return d
}
func Fn51509(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g i
	var h, k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	h = m.T0[e].(func(*base.Module, i) j)(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = j(*I(p.Add(a, v(u(l0))+8)))
	b = Fn9013(m, 40, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = k
	*I(p.Add(a, v(u(b))+24)) = 1
	*J(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = 11027600
b:
	return b
a:
	return 0
}
func Fn52020(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f i
	if 99999 < u(l1) {
		if 99999999 < u(l1) {
			if u(l1) < 1000000000 {
				f = 9
			} else {
				f = 10
			}
			return f
		}
		if u(l1) < 1000000 {
			d = 6
		} else {
			d = 7
		}
		if u(l1) < 10000000 {
			e = d
		} else {
			e = 8
		}
		return e
	}
	if 999 < u(l1) {
		if u(l1) < 10000 {
			c = 4
		} else {
			c = 5
		}
		return c
	}
	if u(l1) < 10 {
		a = 1
	} else {
		a = 2
	}
	if u(l1) < 100 {
		b = a
	} else {
		b = 3
	}
	return b
}
func Fn52131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, J, q, h, c, j, K, e, y, z, L, f, A, k, N i
	var r, C, l, O, s, D, t, n, P, o, Q, w, R, T, x, E i
	var U, g, F, G, V, W, X i
	H = m.G0
	d = H - 16
	m.G0 = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto h
	}
	e = (c + -1) & h
a:
	y = *I(p.Add(a, u(l0)))
	z = y + e<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f = L
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A != l1 {
		f = A
		goto i
	}
	if f == l0+12 {
		goto j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto k
	}
	r = k & (c + -1)
b:
	if r == e {
		goto c
	}
j:
	C = *I(p.Add(a, u(l1)))
	if C == 0 {
		goto l
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 1 < u(j) {
		goto m
	}
	s = l & (c + -1)
d:
	if s == e {
		goto c
	}
l:
	*I(p.Add(a, u(z))) = 0
c:
	D = 0
	t = *I(p.Add(a, u(l1)))
	if t == D {
		w = D
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	o = n & (c + -1)
f:
	if o == e {
		w = t
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y+o<<2)), 0, 4))) = f
	Q = *I(p.Add(a, u(l1)))
	w = Q
e:
	*I(p.Add(a, u(f))) = w
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(R)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = T + -1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	E = 0
	*I(p.Add(a, v(u(d))+4)) = E
	if x == E {
		goto o
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if U != 1 {
		goto g
	}
	g = x + 8
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(g))+12)) = F
	if G == F {
		goto p
	}
	Fn9058(m, G)
	a = m.M
p:
	V = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < V {
		goto g
	}
	W = *I(p.Add(a, u(g)))
	X = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
g:
	Fn9058(m, x)
	a = m.M
o:
	m.G0 = d + 16
	return J
h:
	if u(h) < u(c) {
		e = h
		goto a
	}
	K = base.I32_rem_u_s(h, c)
	e = K
	goto a
k:
	if u(k) < u(c) {
		r = k
		goto b
	}
	N = base.I32_rem_u_s(k, c)
	r = N
	goto b
m:
	if u(l) < u(c) {
		s = l
		goto d
	}
	O = base.I32_rem_u_s(l, c)
	s = O
	goto d
n:
	if u(n) < u(c) {
		o = n
		goto f
	}
	P = base.I32_rem_u_s(n, c)
	o = P
	goto f
}
func Fn52136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, d, e, l, w, j, x, y, f, k, n, o, z, g i
	var A, q, r, C, D, E i
	s = m.G0
	c = s - 512
	m.G0 = c
	t = m.G0
	d = t - 528
	m.G0 = d
	if l1 != c {
		j = l1
		goto b
	}
	e = 0
c:
	if e == 512 {
		goto d
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(l)
	if l != 0 {
		e = e + 1
		goto c
	}
d:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 511, 1))) = b(w)
	j = d
b:
	x = Fn52067(m, c, j, d+524)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4)))
	f = y
	k = j + x
e:
	if f == 511 {
		goto f
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(n)
	o = 1
	if n != 0 {
		f = f + o
		k = k + o
		goto e
	}
f:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 511, 1))) = b(z)
	m.G0 = d + 528
	g = Fn9478(m, c)
	a = m.M
	if g == 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+c+-1)), 0, 1))))
	if A == 47 {
		goto a
	}
	q = 510
	if u(g) < u(q) {
		goto g
	}
	r = q
h:
	C = 47
	*H(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 2))) = h(C)
a:
	D = Fn52135(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	m.G0 = c + 512
	return D
g:
	r = g
	goto h
i:
	return 0
}
func Fn52161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, c, d, k, l, f, g, n, o, h, q, r, s i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(b) <= u(e) {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = e
	d = j
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k&(l^-1) == 0 {
		goto c
	}
	return 0
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	h = -1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	return base.B2i32(n&(o^h)&(q|(s^h)) == 0)
c:
	f = 4
	g = c + f
	if u(g) < u(b) {
		c = g
		d = d + f
		goto b
	}
	goto a
	goto a
}
func Fn52162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, c, d, k, l, f, g, n, o, h, q, r, s i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(b) <= u(e) {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = e
	d = j
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k&l == 0 {
		goto c
	}
	return 1
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	h = -1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, v(u(l1))+8))
	return base.B2i32(n&(o^h)&r&(s^h) != 0)
c:
	f = 4
	g = c + f
	if u(g) < u(b) {
		c = g
		d = d + f
		goto b
	}
	goto a
	goto a
}
func Fn52228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, b, e, c, g i
	if l1 != 0 {
		f = Fn9478(m, l1)
		a = m.M
		d = f
	} else {
		d = 0
	}
	b = d + 1
	if u(b) < u(l2) {
		e = l2
	} else {
		e = b
	}
	c = Fn52206(m, e, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
		if l1 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryCopy(m, c, l1, b)
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	}
	return base.B2i32(c == 0)
}
func Fn52296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, e, o, c, d, f, h, j, k, l, g, q i
	n = m.G0
	e = n - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l2
	if l1 == 0 {
		g = l0
	} else {
		o = *I(p.Add(a, v(u(e))+12))
		c = l0
		d = l1
		f = o
		for {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(h)
			if h == 0 {
			} else {
				j = 1
				c = c + j
				d = d + j
				continue
			}
			k = f + 4
			*I(p.Add(a, v(u(e))+12)) = k
			l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if l != 0 {
				d = l
				f = k
				continue
			}
			break
			break
		}
		g = c
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	return g
}
func Fn52299(m *base.Module, l0 int32) {
	a := m.M
	var d, g, e, h, j, b, c, k, f, l, n i
	_, _, _ = j, l, n
	d = 18400844
	g = i(*B(p.Add(a, base.MemoryEA(m, 18400844, 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	j = Fn9547(m, d, 0)
	a = m.M
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		f = b
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18400988, 4)))
	f = k
c:
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
d:
	*I(p.Add(a, base.MemoryEA(m, 0, 18400988, 4))) = f
	l = Fn9550(m, 18400844)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 4)))
	return
}
func Fn52359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn52440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn52450(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, c, k, d, e, l, f, g i
	h = 1
	if l0 == 0 {
		g = h
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 18402792 {
			g = h
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if j == 0 {
				d = b
				for {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					if d != l {
						d = e
						continue
					}
					break
					break
				}
				f = e
			} else {
				c = j
				for {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if k != 0 {
						c = k
						continue
					}
					break
					break
				}
				f = c
			}
			*I(p.Add(a, u(l0))) = f
			g = base.B2i32(f == 18402792)
		}
	}
	return g
}
func Fn52469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn52480(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h i
	var b j
	_, _ = d, g
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18402844, 4))) = 18402848
	*J(p.Add(a, base.MemoryEA(m, 0, 18402848, 8))) = 0
	d = Fn9255(m, 22633, c, 1024)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18402864, 8))) = b
	*J(p.Add(a, k[21])) = b
	*I(p.Add(a, base.MemoryEA(m, 0, 18402872, 4))) = 1065353216
	g = Fn9255(m, 22634, f, 1024)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn52504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn52509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn52522(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, c, k, d, e, l, f, g i
	h = 1
	if l0 == 0 {
		g = h
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 18402920 {
			g = h
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if j == 0 {
				d = b
				for {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					if d != l {
						d = e
						continue
					}
					break
					break
				}
				f = e
			} else {
				c = j
				for {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if k != 0 {
						c = k
						continue
					}
					break
					break
				}
				f = c
			}
			*I(p.Add(a, u(l0))) = f
			g = base.B2i32(f == 18402920)
		}
	}
	return g
}
func Fn52532(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 64)
	a = m.M
	return
}
func Fn52572(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, b, l, d, e i
	var c, f, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = Fn52573(m, h, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 255 {
		goto a
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(c) < 4 {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(d) < u(e) {
		goto d
	}
	f = base.I64_extend_i32_s(d - e)
e:
	g = c + -4
	if v(f) <= v(g) {
		goto f
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 86983
	return b
a:
	return b
b:
	return 0
f:
	*J(p.Add(a, v(u(l0))+16)) = g
	goto a
d:
	f = c
	goto e
}
func Fn52880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn52887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, h, a, e, j, k, l, n, f, o, g, d i
	_ = l
	c = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	if l1 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	e = 2
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 16, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, a+14, e, e, l1, l2, 0)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if f != 0 {
		goto c
	}
	g = o
d:
	d = g & 255
a:
	m.G0 = a + 16
	return d
b:
	return 0
c:
	g = f
	goto d
}
func Fn52922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, h, j, e, k, l, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l2
	b = Fn58288(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 1502 {
		f = 137
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if d != 0 {
		e = d
		goto d
	}
c:
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	e = j
d:
	k = Fn52799(m, b, 0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
b:
	return f
a:
	return 0
}
func Fn53006(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, b, k, c, d i
	var e, f, l j
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 8))) = l1
	b = i(u(h)>>1) & 15
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if b != 0 {
		c = i(512) << (uint(b) % 32) & 130048
	} else {
		c = k & 131071
	}
	e = base.I64_extend_i32_u(c)
	*J(p.Add(a, v(u(l4))+16)) = e * base.I64_extend_i32_u(l3)
	f = e * base.I64_extend_i32_u(l2)
	*J(p.Add(a, u(l4))) = f
	if l1 == 0 {
		d = g
	} else {
		l = base.I64_div_u_s(f, l1)
		d = base.I32_wrap_i64(l)
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 64, 4))) = d
	return
}
func Fn53157(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, j, k, l, n i
	c = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4)))
	if e == 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l0))+1090)))
	if f != 1 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+1092))
	Fn57557(m, 18416520, g)
	a = m.M
	d = 0
	*I(p.Add(a, v(u(l0))+1092)) = d
	*B(p.Add(a, v(u(l0))+1090)) = b(d)
	h = *I(p.Add(a, v(u(l0))+1100))
	if h != 2 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1100)) = 0
a:
	Fn53192(m, l0+544)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	Fn53192(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	return l0
c:
	m.ExcPending = 0
	m.G0 = c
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
	return 0
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53159(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l0) {
		goto b
	}
	b = Fn9055(m, l0<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn53191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var r, j, c, k, s, l, e, a, n, f, d, o, t, g, q, h i
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = (l1 - l0) >> 2
	if j == 0 {
		goto a
	}
	c = l0
	k = j
c:
	s = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s != r {
		goto d
	}
	e = c
e:
	if e != 0 {
		goto f
	}
	a = l1
g:
	if a == l1 {
		h = a
		goto b
	}
	n = a + 4
	if n == l1 {
		h = a
		goto b
	}
	f = n
	d = a
h:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(b, u(l2)))
	if o == t {
		g = d
		goto i
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	g = d + 4
i:
	q = f + 4
	if q != l1 {
		f = q
		d = g
		goto h
	}
	h = g
b:
	return h
a:
	e = 0
	goto e
d:
	l = k + -1
	if l != 0 {
		c = c + 4
		k = l
		goto c
	}
	goto a
f:
	a = e
	goto g
}
func Fn53279(m *base.Module) {
	b := m.M
	var e, a, c, d, f, g, h, j i
	e = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 14870640, 4)))
	if a == e {
		goto b
	}
	if u(a) < 32769 {
		goto c
	}
	c = 4194304
d:
	if u(a) < 16385 {
		goto e
	}
	d = c
f:
	f = base.I32_div_u_s(d, a)
	g = base.I32_rem_u_s(a, f)
	if g == 0 {
		return
	}
	Fn58989(m, 1451053, 509650, 794)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1084305, 509650, 793)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = 2097152
	goto d
e:
	d = 1048576
	goto f
a:
	return
}
func Fn53303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn53306(m, l0, l1, l2, l3, l4, l6)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != -1 {
		goto b
	}
	d = 0
c:
	m.G0 = a + 16
	return d
b:
	*I(p.Add(b, base.MemoryEA32(m, u(a), 12, 16))) = c
	g = *I(p.Add(b, base.MemoryEA32(m, u(l0), 20, 24)))
	*I(p.Add(b, v(u(a))+8)) = g
	h = Fn53301(m, a+8, l1, l5, l6, l7)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		d = h
		goto c
	}
a:
	return 0
}
func Fn53357(m *base.Module, l0 int32) {
	a := m.M
	var d, c, g, e, b, k, l, n, o, q, r, s, t, w, h, x i
	var f, j, y i
	_, _, _ = s, t, w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == g {
			f = c
			j = d
		} else {
			e = g
			for {
				b = e + -84
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+72))
					n = *I(p.Add(a, v(u(b))+80))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+71)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+60))
					r = *I(p.Add(a, v(u(b))+68))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = Fn53562(m, e+-44)
				a = m.M
				t = Fn53563(m, e+-64)
				a = m.M
				w = Fn53563(m, b)
				a = m.M
				if b != c {
					e = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			f = x
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, f, y-f)
		a = m.M
	}
	return
}
func Fn53358(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, s, t, w, h, x i
	var e, j, y i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -56
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+36))
					n = *I(p.Add(a, v(u(b))+44))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+35)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+24))
					r = *I(p.Add(a, v(u(b))+32))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, v(u(b))+12))
					w = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = x
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, y-e)
		a = m.M
	}
	return
}
func Fn53383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, k, d, e, l, f, n, o, q, r, s, g, t i
	var w j
	_ = o
	b = l0 + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = h + -12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = b + k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = e | 512
	l = *I(p.Add(a, u(c)))
	f = b + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = n&-75 | 8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = Fn8127(m, b, w)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	g = b + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(g))+4)) = e | t
	return l0
}
func Fn53492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn53547(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+36))
		d = *I(p.Add(a, v(u(l0))+44))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+24))
		g = *I(p.Add(a, v(u(l0))+32))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		k = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return
}
func Fn53560(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, c, d, h, j, k i
	_ = j
	e = m.G0
	a = e - 160
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 156, 4))) = l1
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if g < 0 {
		goto b
	}
	c = l0
c:
	*I(p.Add(b, u(a))) = c
	d = Fn52840(m, a+4, 2, 12191, a, a+156)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	j = Fn59015(m, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = a + 160
	return
b:
	c = f
	goto c
a:
	return
}
func Fn53654(m *base.Module, l0 int32) {
	a := m.M
	var f, d, c, g, e, h, j, l, n i
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9016), 4)))))
	if f != 512 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9012, 4)))
	if d == 0 {
		goto c
	}
	c = d
d:
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))) = b(g)
	e = *I(p.Add(a, v(u(c))+56))
	if e != 0 {
		c = e
		goto d
	}
c:
	h = *I(p.Add(a, v(u(l0))+v(k[22])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9020, 4))) = h
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9016), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9024, 4))) = j
	Fn53653(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	Fn58989(m, 861524, 504031, 1499)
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
func Fn53662(m *base.Module, l0 int64, l1 int32) int64 {
	c := m.M
	var w, a, x i
	var e, g, b, h, k, d, l, n, o, q, r, f, y, s, t j
	w = m.G0
	a = w - 48
	m.G0 = a
	Fn52871(m, a+24, l1+16, a+47)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	e = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 8)))
	g = 0
	b = 32
	h = j(v(l0) >> (uint(b) % 64))
	k = j(v(e) >> (uint(b) % 64))
	d = 4294967295
	l = l0 & d
	n = e & d
	o = l * n
	q = j(v(o)>>(uint(b)%64)) + l*k
	r = q&d + h*n
	*J(p.Add(c, v(u(a))+8)) = g*e + g*l0 + h*k + j(v(q)>>(uint(b)%64)) + j(v(r)>>(uint(b)%64))
	*J(p.Add(c, u(a))) = r<<(uint(b)%64) | o&d
	f = *J(p.Add(c, v(u(a))+24))
	y = *J(p.Add(c, v(u(a))+8))
	m.G0 = a + 48
	s = l0 - f*y
	if v(s) < v(f) {
		t = 0
	} else {
		t = f
	}
	return s - t
}
func Fn53665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, d, f, g, h i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(b+51200015) < 399999 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if b == e {
		goto a
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.B2i32(b == 0)&base.B2i32(c == -4294967296) != 0 {
		goto a
	}
	if 4294967295 < v(c) {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	m.T0[g].(func(*base.Module, i, j))(m, d, base.I64_extend_i32_u(b)<<32|c)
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
func Fn53766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, d, f, g, h i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(b+51200015) < 399999 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if b == e {
		goto a
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.B2i32(b == 0)&base.B2i32(c == -4294967296) != 0 {
		goto a
	}
	if 4294967295 < v(c) {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	m.T0[g].(func(*base.Module, i, j))(m, d, base.I64_extend_i32_u(b)<<32|c)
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
func Fn53894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, d, w, e, f, x, k, b, l, y, g, n, h, z, o i
	var q, j, r, s i
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	d = i(u(t)>>20) & 1023
	if d == c {
		b = c
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	e = 0
	f = w + 12
c:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if l1 == x&1023 {
		b = e
		goto b
	}
	k = e + 1
	if d != k {
		e = k
		f = f + 40
		goto c
	}
	return 0
b:
	if b == d {
		s = c
		goto d
	}
	l = 0
	y = *I(p.Add(a, v(u(l0))+56))
	if u(i(u(y)>>20)&1023) <= u(b) {
		j = l
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if g == 0 {
		j = l
		goto a
	}
	if b != 0 {
		goto e
	}
	r = g
f:
	s = r
d:
	return s
a:
	r = j
	goto f
e:
	n = b
	h = g
g:
	z = Fn9478(m, h)
	a = m.M
	o = h + z + 1
	q = n + -1
	if q != 0 {
		n = q
		h = o
		goto g
	}
	j = o
	goto a
}
func Fn53895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, k, d, e, l, g, f, n, h i
	b = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = i(u(j)>>20) & 1023
	if c == b {
		f = b
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = 0
	e = k + 12
b:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if l1 == l&1023 {
		f = d
		goto a
	}
	g = d + 1
	if c != g {
		d = g
		e = e + 40
		goto b
	}
	return 0
a:
	if f == c {
		h = b
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	h = n + f*40
c:
	return h
}
func Fn53914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, f, g, d, h i
	b = 0
	Fn59046(m, l0, l1, 964703, 8, 256, 6, b, -1, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn59046(m, l0, l1, 964560, 8, 257, 6, c, -1, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if g&128 != 0 {
		goto b
	}
	d = 0
	Fn59046(m, l0, l1, 810724, 8, 258, 7, d, -1, d, d)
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
func Fn53950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, a, g, d, e, h, j, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if c == 0 {
		goto b
	}
	a = c
c:
	if l4 == a {
		goto a
	}
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 33, 1))))
	if g&24 != 0 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4)))
	if d&2097152 != 0 {
		goto a
	}
	e = 25165824
	if d&e == e {
		goto a
	}
	h = Fn53951(m, l0, l1, l2, l3, a, l4, l5, l6)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if h == 0 {
		goto a
	}
	return a
b:
	return 0
a:
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 348, 4)))
	if f != 0 {
		a = f
		goto c
	}
	goto b
d:
	return 0
}
func Fn53987(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, g, h i
	var d j
	b = Fn9055(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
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
b:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+29)), 0, 8))) = d
	Fn54027(m, b, 87, 505635, 728)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn54001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, e, c, f, k, g i
	var l, n j
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if d == e {
		goto a
	}
	c = d
b:
	f = 8
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn53975(m, l1+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = c + 16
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
func Fn54017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54025(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 268435456 <= u(l0) {
		goto b
	}
	b = Fn9055(m, l0<<4)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 214748365 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*20)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*24)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, c, k, l, d, e, f i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	if l1 == 0 {
		goto e
	}
	base.MemoryFill(m, f, i(0), l1)
e:
	return f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	f = d + e
	goto d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn54243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*24)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, h, e, j, f, k, a, g, l, n, c i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d != h {
		c = 0
		goto a
	}
	e = 1
	if u(d+e) < 2 {
		c = e
		goto a
	}
	j = *I(p.Add(b, v(u(l0))+4))
	f = -1
	k = *I(p.Add(b, v(u(l1))+4))
	a = d
b:
	g = base.B2i32(a == 0)
	if a == 0 {
		c = g
		goto a
	}
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(j+f+a)), 0, 1))))
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(k+f+a)), 0, 1))))
	if l == n {
		a = a + -1
		goto b
	}
	c = g
a:
	return c
}
func Fn54325(m *base.Module, l0 int32, l1 int32) int32 {
	var c, d, b, e, f, a i
	c = l0 & 64
	d = i(u(l0)>>1) & 15
	if l0&32 == 0 {
		goto c
	}
	b = 0
	if l0&1 == b {
		a = b
		goto a
	}
	if 5 < u(d) {
		a = b
		goto a
	}
	if base.B2i32(u(l0) < 128)|base.B2i32(c == 0) != 0 {
		goto b
	}
	a = b
a:
	return a
b:
	a = base.B2i32(u(l0) < 128) | base.B2i32(l1&16 == 0)
	goto a
c:
	e = 0
	if d != 0 {
		a = e
		goto a
	}
	f = 0
	if base.B2i32(u(l0) < 128)|base.B2i32(c == f) == f {
		a = e
		goto a
	}
	goto b
	goto b
}
func Fn54380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, f, d, g, h, j, e, k, l, n, o, q, r, s, b i
	c = l0 + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = Fn54367(m, c, l1, f, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	if j != 0 {
		b = 0
		goto b
	}
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14862284, 4)))
	l = *I(p.Add(a, u(l0)))
	n = Fn54463(m, e, k, c, l, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = e
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	r = Fn54367(m, c, l1, q, l2, l3, l4)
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
func Fn54407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 357913942 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*12)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var g, c, b, d, h, j, k, l, e, n, o, f, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		return 0
	}
	c = 0
	b = c
	d = c
a:
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+b)), 0, 4)))
	e = Fn57921(m, l1, l2, 1, j, l, l3, base.I32_wrap_i64(l4))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = base.B2i32(e == 0)
	if e == 0 {
		goto c
	}
	f = d + 1
	q = *I(p.Add(a, v(u(l0))+12))
	if u(f) < u(q) {
		b = b + 4
		d = f
		goto a
	}
c:
	return o
b:
	return 0
}
func Fn54577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = m.G0
	c = Fn54544(m, l0+48)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn58989(m, 1464817, 507107, 2251)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn54575(m, l0, l1, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 19173962 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*224)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn54982(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, h, d, j, k, l, n i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = Fn54981(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 10 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn57587(m, h, c+10, c+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(d)
	if d == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn57598(m, k, 54, 105, 0, c+11)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn55005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 357913942 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*12)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55072(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.M
	var e, a, f, d, g, h, j, k, l, c i
	e = m.G0
	a = e - 128
	m.G0 = a
	Fn55073(m, l0, l1, l2, a+16, 100)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	g = Fn57587(m, a+16, a+11, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
	if j&1 == 0 {
		c = d
		goto b
	}
	k = Fn57602(m, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	m.G0 = a + 128
	return c
a:
	return 0
}
func Fn55159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, c, k, l, d, b, e, f i
	g = m.G0
	if l1 != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
		l = base.I32_div_u_s(k, l1)
		d = l & -4096
		if u(d) < u(c) {
			b = c
		} else {
			b = d
		}
		e = 4096
		if u(e) < u(b) {
			f = b
		} else {
			f = e
		}
		return f
	}
	Fn58989(m, 1082828, 503434, 217)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = g
		Fn8954(m)
		a = m.M
		j = m.ExcPending
		if j != 0 {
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
func Fn55195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 536870912 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<3)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55284(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, k, l, n, o, q, r i
	var s j
	_ = k
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 1))))
	if f != 1 {
		goto b
	}
	Fn55265(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *I(p.Add(a, v(u(b))+24))
	c = 1
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(16), 4))), base.Ui32(c)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	*I(p.Add(a, v(u(b))+96)) = l + c
	n = *I(p.Add(a, v(u(b))+24))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 232, 8)))
	*J(p.Add(a, v(u(b))+72)) = s
	o = *I(p.Add(a, v(u(b))+8))
	Fn57561(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	return
a:
	return
c:
	m.ExcPending = 0
	m.G0 = d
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
func Fn55306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o, q i
	var r j
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if d&16 != 0 {
		goto b
	}
	Fn58989(m, 1465223, 509275, 1171)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+l1<<2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	o = Fn55383(m, k, r, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
c:
	m.ExcPending = 0
	m.G0 = b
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
func Fn55335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, b, k, l, n i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 33, 1))))
	if e&16 != 0 {
		goto b
	}
	Fn58989(m, 1465223, 509275, 1180)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+l1<<2)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 92, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn55378(m, b, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
c:
	m.ExcPending = 0
	m.G0 = c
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
	return
}
func Fn55345(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l0) {
		goto b
	}
	b = Fn9055(m, l0<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55409(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l0) {
		goto b
	}
	b = Fn9055(m, l0<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn55419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	Fn58989(m, 1468575, 511192, 408)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+l1<<2)), 0, 4)))
	Fn54056(m, l2, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	m.ExcPending = 0
	m.G0 = b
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
func Fn55724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 59652324 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 72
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
func Fn56021(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, Q, d, R, c, w, e, x, f, g, y, h, j, z, k, A i
	var l, C, D, E, F, G, S, T, H, n, o, J, q, K, r, L i
	var N, s, U, V, W, O, X, P, Y, Z, aa i
	t = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	d = Q + 132
	R = m.G0
	c = R - 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(e) <= u(w) {
		G = t
		goto a
	}
	x = 0
	f = w
	g = -1
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if y == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	h = 0
	j = c + 8
f:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if z == 0 {
		goto g
	}
	k = 0
	A = g - h
h:
	l = 1
	C = A + l
	if i(u(z)>>(uint(k)%32))&l == 0 {
		k = k + l
		A = C
		goto h
	}
	s = C
b:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 4)))
	if U != 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(l0))+504))
	P = V
j:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 283, 1))) = b(Y)
	if s != -1 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+276)) = 64
	return 0
c:
	s = -1
	goto b
a:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = *I(p.Add(a, v(u(d))+8))
	H = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = S & (T ^ H)
	n = t
	o = G + H
l:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+n)), 0, 1))))
	if J == 0 {
		goto m
	}
	q = 0
	K = o
n:
	r = 1
	L = K + r
	if i(u(J)>>(uint(q)%32))&r == 0 {
		q = q + r
		K = L
		goto n
	}
	s = L
	goto b
o:
	G = E << 5
	goto a
e:
	E = x + 1
	F = f + 4
	if u(F) < u(e) {
		x = E
		f = F
		g = g + 32
		goto d
	}
	goto o
g:
	D = h + -8
	if D != -32 {
		h = D
		j = j + 1
		goto f
	}
	goto c
m:
	N = n + 1
	if N != 4 {
		n = N
		o = o + 8
		goto l
	}
	goto c
i:
	Fn22185(m, l0+552)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		O = *I(p.Add(a, v(u(l0))+504))
		X = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(O)), 280, 1))) = b(X)
		P = O
		goto j
	}
p:
	return 0
k:
	Z = Fn52909(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto p
	}
	return Z
}
func Fn56047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, h, j, e, k, l, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l2
	b = Fn58288(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 1502 {
		f = 137
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if d != 0 {
		e = d
		goto d
	}
c:
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	e = j
d:
	k = Fn52799(m, b, 0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
b:
	return f
a:
	return 0
}
func Fn56164(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, a, e, f, g, h, j, k i
	d = m.G0
	a = d - 1040
	m.G0 = a
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 20, 4)))
	f = Fn55784(m, e, a+16, 1024)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 10 {
		goto b
	}
	h = *I(p.Add(c, v(u(l1))+20))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = h
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 4))) = a + 16
	Fn25222(m, l0, 1, 1088, 196206, a)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 404, 1))) = b(k)
	m.G0 = a + 1040
	return
a:
	return
}
func Fn56179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, c, k, l, d, e, f i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	if l1 == 0 {
		goto e
	}
	base.MemoryFill(m, f, i(0), l1)
e:
	return f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	f = d + e
	goto d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn56351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn56412(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, h, e, c, k, l, n, f i
	var g j
	d = 0
	b = Fn59055(m, d, 16384, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b != 0 {
		e = b + 16
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
		c = b + 24
		k = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = k
		*I(p.Add(a, u(e))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
		l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
		n = l + 1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(n))
		f = 10
	} else {
		f = 13
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = b
	return f
}
func Fn56524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 67108864 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<6)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn56536(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 19884108 <= u(l0) {
		goto b
	}
	b = Fn9055(m, l0*216)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn56744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, e, d, g, k, s, t, w, l, n, x, y, z, o, A, f i
	var C, D, E, q, F, G i
	var c j
	_, _ = s, x
	Fn57561(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = 1
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 8))) = c
	g = l1 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1120, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1128, 1))) = b(e)
	*I(p.Add(a, v(u(l1))+1084)) = d
	*J(p.Add(a, v(u(l1))+1076)) = c
	k = l1 + 564
	*I(p.Add(a, v(u(l1))+548)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+560)), 0, 4))) = d
	*I(p.Add(a, u(g))) = k
	s = 556
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(556), 4)))))
	w = t + e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(556), 4))), u(w))
	*J(p.Add(a, u(l1))) = c
	l = l1 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c
	*I(p.Add(a, v(u(l1))+540)) = d
	*J(p.Add(a, v(u(l1))+532)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 4))) = d
	n = l1 + 20
	*I(p.Add(a, v(u(l1))+4)) = n
	*I(p.Add(a, u(l))) = n
	x = 12
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4)))))
	z = y + e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), u(z))
	*J(p.Add(a, v(u(l1))+1104)) = 12231
	*J(p.Add(a, v(u(l1))+1096)) = c
	*H(p.Add(a, v(u(l1))+1088)) = h(d)
	*B(p.Add(a, v(u(l1))+1090)) = b(d)
	*I(p.Add(a, v(u(l1))+1112)) = l1
	Fn57559(m, l1)
	a = m.M
	o = *I(p.Add(a, v(u(l1))+1100))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1100, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o<<2+f)), 14862256, 1))))
	if C != 1 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+1100)) = f
d:
	if f != 2 {
		goto a
	}
	if o != 2 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(l1))+1090)))
	if D != 1 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+1092))
	Fn57557(m, 18416520, E)
	a = m.M
	q = 0
	*I(p.Add(a, v(u(l1))+1092)) = q
	*B(p.Add(a, v(u(l1))+1090)) = b(q)
	F = *I(p.Add(a, v(u(l1))+1100))
	if F != 2 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+1100)) = 0
b:
	*I(p.Add(a, v(u(l1))+1100)) = 2
a:
	Fn56743(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
c:
	return
}
func Fn56842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, e, d, g, k, s, t, w, l, n, x, y, z, o, A, f i
	var C, D, E, q, F, G i
	var c j
	_, _ = s, x
	Fn57561(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = 1
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 8))) = c
	g = l1 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1120, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1128, 1))) = b(e)
	*I(p.Add(a, v(u(l1))+1084)) = d
	*J(p.Add(a, v(u(l1))+1076)) = c
	k = l1 + 564
	*I(p.Add(a, v(u(l1))+548)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+560)), 0, 4))) = d
	*I(p.Add(a, u(g))) = k
	s = 556
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(556), 4)))))
	w = t + e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(556), 4))), u(w))
	*J(p.Add(a, u(l1))) = c
	l = l1 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c
	*I(p.Add(a, v(u(l1))+540)) = d
	*J(p.Add(a, v(u(l1))+532)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 4))) = d
	n = l1 + 20
	*I(p.Add(a, v(u(l1))+4)) = n
	*I(p.Add(a, u(l))) = n
	x = 12
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4)))))
	z = y + e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), u(z))
	*J(p.Add(a, v(u(l1))+1104)) = 12231
	*J(p.Add(a, v(u(l1))+1096)) = c
	*H(p.Add(a, v(u(l1))+1088)) = h(d)
	*B(p.Add(a, v(u(l1))+1090)) = b(d)
	*I(p.Add(a, v(u(l1))+1112)) = l1
	Fn57559(m, l1)
	a = m.M
	o = *I(p.Add(a, v(u(l1))+1100))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1100, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o<<2+f)), 14862256, 1))))
	if C != 1 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+1100)) = f
d:
	if f != 2 {
		goto a
	}
	if o != 2 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(l1))+1090)))
	if D != 1 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+1092))
	Fn57557(m, 18416520, E)
	a = m.M
	q = 0
	*I(p.Add(a, v(u(l1))+1092)) = q
	*B(p.Add(a, v(u(l1))+1090)) = b(q)
	F = *I(p.Add(a, v(u(l1))+1100))
	if F != 2 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+1100)) = 0
b:
	*I(p.Add(a, v(u(l1))+1100)) = 2
a:
	Fn56841(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
c:
	return
}
func Fn56944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, h, k, g, l, n, o, q, r i
	_ = l
	c = i(1) << (uint(l1&7) % 32)
	d = l0 + i(u(l1)>>3)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	f = c & e
	if f == 0 {
	} else {
		h = e & i(j(c)^j(i(-1)))
		*B(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 1))) = b(h)
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		g = 1
		l = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, k, i(192), 4))), base.Ui32(g)))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
		if n&g == 0 {
		} else {
			o = *I(p.Add(a, u(l0)))
			q = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(116), 4))), u(q))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
			*I(p.Add(a, v(u(l0))+48)) = r & -257
		}
	}
	return base.B2i32(f != 0)
}
func Fn56959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, d, c, f, g, h, j i
	_ = f
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if e == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		j = m.ExcPending
		if j != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if b != 0 {
			d = b
		} else {
			d = l0
		}
		c = *I(p.Add(a, v(u(l1))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b
		}
		*J(p.Add(a, v(u(l1))+4)) = 0
		f = 8
		g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		h = g + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(h))
		return
	}
}
func Fn57037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn57076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn57078(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l0) {
		goto b
	}
	b = Fn9055(m, l0<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn57319(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, c, g, h, j i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18514420, 4)))
	if b == d {
		goto a
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if e&-2 != 2 {
		goto a
	}
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18514432, 4)))
	if c == f {
		goto c
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if g&-2 == 2 {
		return
	}
c:
	Fn58989(m, 1469367, 513418, 902)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn58989(m, 1469243, 513418, 901)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn57403(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, h, s, e, j, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -24
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+12))
					n = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, u(b)))
					r = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = s
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, t-e)
		a = m.M
	}
	return
}
func Fn57423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	if b == 0 {
		return 1
	}
	d = Fn52798(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = Fn57394(m, f)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return base.I64_extend_i32_u(g)
	}
a:
	return 0
}
func Fn57508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn57917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, f, b, e, c, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2+12)), 0, 4)))
	if 0 <= b {
		if b&536870912 == 0 {
			if b&268435456 != 0 {
				e = -5
			} else {
				e = b & 268435455
			}
			c = e
		} else {
			c = -2
		}
	} else {
		c = -1
	}
	g = *I(p.Add(a, u(d)))
	h = Fn57918(m, l3, g, f, l1, c, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return h
}
func Fn58177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 134217728 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<5)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58185(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, h, e, b, f, j, k i
	_ = j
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
	if c == l0 {
		goto a
	}
	b = c
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = Fn58225(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	Fn9058(m, b)
	a = m.M
	if f != l0 {
		b = f
		goto b
	}
a:
	return
c:
	return
}
func Fn58186(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, h, e, b, f, j, k i
	_ = j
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
	if c == l0 {
		goto a
	}
	b = c
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = Fn58195(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	Fn9058(m, b)
	a = m.M
	if f != l0 {
		b = f
		goto b
	}
a:
	return
c:
	return
}
func Fn58211(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 536870912 <= u(l0) {
		goto b
	}
	b = Fn9055(m, l0<<3)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58216(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l0) {
		goto b
	}
	b = Fn9055(m, l0<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 89478486 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*48)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 357913942 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*12)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*24)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 214748365 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1*20)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn9055(m, l1<<2)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706648
	Fn9040(m, c, 9706704, 3542)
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
func Fn58864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, e, g, h, c i
	var k j
	d = 0
	f = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+40)) = d
	*I(p.Add(a, u(l0))) = l1
	e = l0 + 4
	base.MemoryFill(m, e, i(0), i(33))
	Fn58938(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
			Fn9058(m, c)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn58901(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, c, k i
	d = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if e != 0 {
		c = d
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b == 1 {
		goto c
	}
	if b == 0 {
		goto d
	}
	if b&1 == 0 {
		c = b
		goto a
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	Fn57909(m, g, l0+72, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+72))
	c = j
a:
	return c
c:
	Fn58989(m, 1453806, 340703, 81)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn59051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, c, k, l, d, e, f i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l2 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, f, l1, l2)
e:
	return f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	f = d + e
	goto d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn59115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, g, d, f, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	d = l1 + 9
	if e != d {
		goto a
	}
	f = l0 + 9
	*I(p.Add(a, u(l0))) = f
	if c != 0 {
		base.MemoryCopy(m, f, d, c)
		return l0
	}
b:
	return l0
a:
	h = 0
	*B(p.Add(a, v(u(l1))+8)) = b(h)
	*I(p.Add(a, v(u(l1))+4)) = 40
	*I(p.Add(a, u(l1))) = d
	goto b
}
func Fn59178(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, j i
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if e == 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	if b == 11206224 {
		goto a
	}
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == f {
		goto b
	}
	g = *I(p.Add(a, k[23]))
	m.T0[c].(func(*base.Module, i, i))(m, g, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
func Fn59181(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, b, e, f, g, h i
	var k, c j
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
	k = *J(p.Add(a, v(u(l0))+112))
	c = k
	goto a
}
func Fn59202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, b, k, e, l, n, o, q, f i
	var r j
	c = 0
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c < h {
		f = c
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if 0 < d {
		e = d
		goto c
	}
	b = Fn60392(m, 272)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	e = 7
c:
	*I(p.Add(a, u(l1))) = e
	return 0
b:
	return f
d:
	l = Fn59116(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	f = l
	goto b
a:
	return 0
e:
	o = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn60393(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn59217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, d, e, b, f, g, h, n, j i
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if c < l {
		j = c
		goto a
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if d <= b {
		goto b
	}
	g = 66304
	h = d
c:
	Fn59216(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	j = h
a:
	return j
b:
	f = b + l1
	*I(p.Add(a, v(u(e))+100)) = f
	if !(16777200 <= u(f)) {
		return b
	}
	g = 66324
	h = b
	goto c
d:
	return 0
}
func Fn59267(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, j, k, d, l, n, o i
	_, _, _ = e, h, l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11205552
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	e = Fn59114(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn60393(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto c
	}
	h = Fn59114(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn60393(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto d
	}
	l = Fn59114(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn60393(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	return l0
a:
	return 0
}
func Fn59451(m *base.Module) int32 {
	a := m.M
	var f, d, g, h, j, e, b, l, n, o, c i
	f = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525652, 4)))
	if d == f {
		goto b
	}
	g = Fn59452(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn60393(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*I(p.Add(a, k[24])) = e
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525656, 4)))
	if b == e {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*I(p.Add(a, k[25])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18525660), 4))), u(c))
	return 1
a:
	return 0
}
func Fn59640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, j, f, k, l, g, h, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+8))
	if (d-c)>>1 <= l1 {
		*I(p.Add(a, v(u(l0))+16)) = c
		f = *I(p.Add(a, v(u(l0))+4))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
		l = i(*H(p.Add(a, v(u(f))+4)))
		if l&2 != 0 {
			g = 29
		} else {
			g = k
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = g
		h = c
	} else {
		e = d - l1<<1
		*I(p.Add(a, v(u(l0))+16)) = e
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, v(u(l0))+20)) = j + l1
		h = e
	}
	*I(p.Add(a, v(u(l0))+12)) = h
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(n)
	return
}
func Fn59727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, f, b, g, h, k, l, n, o i
	var c j
	_ = h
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
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = Fn59679(m, e, l1, f, b, b+g, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	m.T0[n].(func(*base.Module, i))(m, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn59784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, j, k, l, n, o, q, r i
	_, _ = f, k
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	j = 47
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(j)
	k = Fn60342(m, l1, b+14, 0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 16
		return q
	}
a:
	return 0
}
func Fn59957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, k, l, n, g, j i
	c = l1
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = l0 + d<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4))) = b
	f = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+d<<(uint(f)%32)+60)), 0, 2))) = h(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = l2
	k = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = k + f
	l = *I(p.Add(a, v(u(l0))+4))
	if l2 == b {
		g = b
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
		g = n
	}
	j = 37
	*I(p.Add(a, v(u(l0))+4)) = g + (l*j+c)*j
	return
}
func Fn59970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var b i
	if l0 != l1 {
		c = 0
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		d = -4
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h+d)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if g != k {
			b = c
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if l != n {
				b = c
			} else {
				o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 2))))
				q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 2))))
				if o != q {
					b = c
				} else {
					r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					if r != s {
						b = c
					} else {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
						b = base.B2i32(t == w)
					}
				}
			}
		}
		return b
	}
	return 1
}
func Fn60057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, j, k i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, v(u(a))+8)) = l1
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, v(u(a))+4)) = l1
	e = m.T0[d].(func(*base.Module, i) i)(m, a+4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, v(u(a))+12))
	*I(p.Add(b, u(a))) = g
	h = Fn60056(m, l0, a, e)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 4, 4)))
		m.G0 = a + 16
		return k
	}
a:
	return 0
}
func Fn60058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, j, k i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, v(u(a))+8)) = l1
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, v(u(a))+4)) = l1
	e = m.T0[d].(func(*base.Module, i) i)(m, a+4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, v(u(a))+12))
	*I(p.Add(b, u(a))) = g
	h = Fn60056(m, l0, a, e)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 4, 4)))
		m.G0 = a + 16
		return k
	}
a:
	return 0
}
func Fn60129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d i
	if -1 < l1 {
		b = l1
		goto b
	}
	e = Fn9478(m, l0)
	a = m.M
	b = e
b:
	if b != 2 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if u((c+-48)&255) < 10 {
		goto c
	}
	if 25 < u((c&-33+-65)&255) {
		goto a
	}
c:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if 229 < u((f&223+-91)&255) {
		d = 1
		goto d
	}
a:
	d = 0
d:
	return d
}
func Fn60158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < d {
		goto a
	}
	if u(l1) < 1114112 {
		goto c
	}
	*I(p.Add(a, u(l3))) = 1
	return
a:
	return
c:
	e = Fn60159(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto d
	}
	b = Fn60160(m, l0, i(u(l1)>>4))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if -1 < b {
		goto e
	}
d:
	*I(p.Add(a, u(l3))) = 7
	return
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h+b<<(uint(c)%32)+l1&15<<(uint(c)%32))), 0, 4))) = l2
	goto a
b:
	return
}
func Fn60201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, G, H, J, l, c, K, n, o, L, q, d, b, N, r, e i
	var O, s, P, t, w, f, Q, x, y, R, z, g, A, S, U, V i
	var C, h, W, D, E, X, F, j i
	if l1&4 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	H = Fn60367(m, k, G)
	a = m.M
	d = H
e:
	if d < 0 {
		goto a
	}
	b = d
f:
	if 255 < u(b) {
		goto g
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11207952, 1))))
	if N&4 != 0 {
		goto c
	}
a:
	return
d:
	J = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	n = i(*T(p.Add(a, v(u(c))+4)))
	if n < 0 {
		goto h
	}
	o = n >> 5
i:
	if o <= l {
		q = -1
		goto j
	}
	L = Fn60367(m, c, l)
	a = m.M
	q = L
j:
	d = q
	goto e
h:
	o = K
	goto i
c:
	r = 1
	e = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = O + r
	*I(p.Add(a, v(u(l0))+16)) = s
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	t = i(*T(p.Add(a, v(u(e))+4)))
	if t < 0 {
		goto l
	}
	w = t >> 5
m:
	if s != w {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
n:
	A = *I(p.Add(a, v(u(l0))+12))
	if A == 0 {
		goto o
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	U = Fn60367(m, A, S)
	a = m.M
	j = U
p:
	if -1 < j {
		b = j
		goto f
	}
	goto a
g:
	if u(b+-8234) < 4294967268 {
		goto a
	}
	if u(b+-8208) < 24 {
		goto a
	}
	goto c
b:
	goto n
k:
	f = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	x = Q + r
	*I(p.Add(a, v(u(f))+4)) = x
	y = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	z = i(*T(p.Add(a, v(u(y))+4)))
	if z < 0 {
		goto q
	}
	g = z >> 5
r:
	if x <= g {
		goto b
	}
	*I(p.Add(a, v(u(f))+4)) = g
	goto b
l:
	w = P
	goto m
q:
	g = R
	goto r
o:
	V = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = i(*T(p.Add(a, v(u(h))+4)))
	if D < 0 {
		goto s
	}
	E = D >> 5
t:
	if E <= C {
		F = -1
		goto u
	}
	X = Fn60367(m, h, C)
	a = m.M
	F = X
u:
	j = F
	goto p
s:
	E = W
	goto t
}
func Fn60253(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, o, q, b, f, g, r, s, h, j, k, l, t, n i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = 2
	o = base.I32_div_s(d, e)
	if d < e {
		k = c
	} else {
		q = *I(p.Add(a, v(u(l0))+8))
		b = q
		f = o
		g = 0
		for {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			h = r + g - s
			j = f + -1
			if j != 0 {
				b = b + 8
				f = j
				g = h
				continue
			}
			break
			break
		}
		k = h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if l == 0 {
		n = c
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
		n = t
	}
	return n + k
}
func Fn60478(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, A, b, o, q, r, c, f, C, g, s, D, t, w, h, j i
	var d, k, E, l, x, F, y, z, n i
	e = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = q
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	if c == e {
		h = e
	} else {
		f = Fn9478(m, c)
		a = m.M
		C = base.I32_div_s(f+-32, i(32))
		if f < 1 {
			h = e
		} else {
			g = c
			s = 0
			for {
				D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
				t = s*37 + D
				w = g + C + 1
				if u(w) < u(c+f) {
					g = w
					s = t
					continue
				}
				break
				break
			}
			h = t
		}
	}
	*I(p.Add(a, u(b))) = r
	*I(p.Add(a, v(u(b))+8)) = r
	j = 0
	d = *I(p.Add(a, u(b)))
	if d == j {
		n = j
	} else {
		k = Fn9478(m, d)
		a = m.M
		E = base.I32_div_s(k+-32, i(32))
		if k < 1 {
			n = j
		} else {
			l = d
			x = 0
			for {
				F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
				y = x*37 + F
				z = l + E + 1
				if u(z) < u(d+k) {
					l = z
					x = y
					continue
				}
				break
				break
			}
			n = y
		}
	}
	m.G0 = b + 16
	return h + n*37
}
func Fn60623(m *base.Module, l0 int32) {
	a := m.M
	var k, d, e, f, b, g, l, h, n, o, q, c, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 1 {
		goto a
	}
	e = 0
	f = d
	b = e
	g = e
b:
	l = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l+b)), 0, 4)))
	if h == 0 {
		c = f
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+16))
	m.T0[n].(func(*base.Module, i))(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+4))
	c = q
c:
	j = g + 1
	if j < c {
		f = c
		b = b + 4
		g = j
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
d:
	return
}
func Fn60659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, f, g, e, h, c, j i
	if 268435455 < l1 {
		goto a
	}
	d = 0
	if d < l1 {
		goto b
	}
	b = d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = b
	if l1 < 1 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+8))
	if f <= b {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = Fn59309(m, g, b<<3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if e == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = e
	c = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+8)) = c
	j = *I(p.Add(a, v(u(l0))+4))
	if j <= c {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = c
a:
	return
b:
	b = l1
	goto c
d:
	return
}
func Fn60726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, d, e, k, f, b, l, g, n, o, q, r, s, t, h i
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 320, 4)))
	if e == c {
		f = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	f = k
b:
	b = Fn14665(m, d, 0, l2, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 164, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1676, 4)))
	s = Fn14702(m, b, g, q, r, 2, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		h = b
		goto d
	}
c:
	h = 0
d:
	return h
a:
	return 0
}
func Fn60775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d, h, j, k, l, n, o, q, r i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b+-1 < 1 {
		o = l1
		q = e
	} else {
		c = l1
		f = e
		g = b
		d = b*12 + l0 + -4
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			j = base.I32_div_u_s(c, h)
			k = c - j*h
			l = *I(p.Add(a, base.MemoryEA(m, v(u(f+j<<2)), 0, 4)))
			n = g + -1
			if 1 < u(n) {
				c = k
				f = l
				g = n
				d = d + -12
				continue
			}
			break
			break
		}
		o = k
		q = l
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	return q + r*o
}
func Fn60783(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, g, o, q, r, h, d, j, s, t, k, c, w, x, y i
	var l, z, e, A i
	_, _ = q, A
	f = 18400760
	n = i(*B(p.Add(a, base.MemoryEA(m, 18400760, 0, 1))))
	if n&15 != 0 {
		goto d
	}
	g = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if o == g {
		goto e
	}
d:
	q = Fn9547(m, f, 0)
	a = m.M
e:
	r = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18527560, 4)))
	if h == r {
		goto b
	}
	d = h
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 164, 4)))
	t = Fn9471(m, l0, s)
	a = m.M
	if t == 0 {
		goto g
	}
	k = *I(p.Add(a, v(u(d))+4))
	if k == 0 {
		goto b
	}
	d = k
	goto f
a:
	A = Fn9550(m, 18400760)
	a = m.M
	return e
h:
	l = 44
	z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(z+496)), 0, 4))) = l
	e = l
	goto a
c:
	if c == 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if w != 0 {
		goto i
	}
	Fn60780(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	e = 0
	goto a
b:
	c = 0
	goto c
g:
	c = j
	goto c
i:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 1))) = b(y)
	e = 0
	goto a
j:
	return 0
}
func Fn61007(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	a := m.M
	var g, q j
	var h, k, l, r, d, b, n, e, s, t, w, o, c, f i
	g = 0
	h = base.B2i32(l2 != g)
	if l2 == g {
		f = h
		goto a
	}
	if l3 != 0 {
		f = h
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 304, 4)))
	if l != 0 {
		goto c
	}
	return 1
a:
	return f
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 412, 4)))
	d = l + -1
	b = r
d:
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 18, 2))))
	e = i(*H(p.Add(a, v(u(b))+6)))
	if e&128 == 0 {
		o = n
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	o = n + w*31 + -336
e:
	if e&1024 == 0 {
		goto f
	}
	c = 1
b:
	if c != 0 {
		goto g
	}
	if d != 0 {
		d = d + -1
		b = b + 68
		goto d
	}
g:
	f = c ^ 1
	goto a
f:
	if e&168 == 0 {
		c = 0
		goto b
	}
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14890232, 8)))
	c = base.B2i32(v(q) < v(l1*base.I64_extend_i32_u(o)))
	goto b
}
func Fn61050(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	e = Fn52206(m, q+l+92, 0)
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
	F = Fn61038(m, l0, n, l2)
	a = m.M
	G = Fn61043(m, l0, l1, n, F)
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
	d = l2 + t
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
func Fn61305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, b, g, n, h, c, o, j, q, d, k, r, e i
	f = 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))))
	if l != f {
		e = f
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	if l1 != 24 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+4)) = 0
b:
	g = 0
	n = *I(p.Add(a, v(u(l0))+8))
	if b == n {
		e = g
		goto a
	}
	h = g
	c = b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = Fn61058(m, o, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if j != 0 {
		goto e
	}
	d = h
f:
	k = c + 16
	r = *I(p.Add(a, v(u(l0))+8))
	if k != r {
		h = d
		c = k
		goto c
	}
	e = d
a:
	return e
d:
	return 0
e:
	d = j
	goto f
}
func Fn61351(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, l, n, o, q, d, r, s, b i
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if f != 1 {
		b = e
		goto a
	}
	c = 0
	g = i(*B(p.Add(a, k[26])))
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 1))))
	if j != 1 {
		b = c
		goto a
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6321, 1))))
	if o != 0 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if d != 0 {
		goto c
	}
	return 131
a:
	return b
c:
	r = m.T0[d].(func(*base.Module) i)(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto a
	}
	return 0
}
func Fn61627(m *base.Module) {
	b := m.M
	var d, a, e, c, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = m.G1
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e+544)), 0, 4)))
	if c == 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+8)) = 11541184
	Fn61628(m, 18540956, a+8)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return
b:
	return
}
func Fn61646(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, f, e, g, n, c, h, o i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if k == 0 {
		} else {
			l = *I(p.Add(a, u(b)))
			if l == 0 {
			} else {
				f = 0
				e = f
				g = f
				for {
					n = *I(p.Add(a, v(u(b))+4))
					c = n + e
					d = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = d
					h = g + 1
					o = *I(p.Add(a, u(b)))
					if u(h) < u(o) {
						e = e + 32
						g = h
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
func Fn61666(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, j, k, c, l, o, n, d, a, e, f, g i
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = (j - h) >> 2
	if k == 0 {
		goto a
	}
	c = h
	l = k
c:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o != l1 {
		goto d
	}
	d = c
e:
	if d != 0 {
		goto f
	}
	a = j
g:
	e = *I(p.Add(b, v(u(l0))+4))
	if a == e {
		goto h
	}
	f = a + 4
	g = e - f
	if e == f {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, a, f, g)
b:
	*I(p.Add(b, v(u(l0))+4)) = a + g
h:
	return
a:
	d = 0
	goto e
d:
	n = l + -1
	if n != 0 {
		c = c + 4
		l = n
		goto c
	}
	goto a
f:
	a = d
	goto g
}
func Fn61788(m *base.Module) {
	b := m.M
	var d, a, e, c, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = m.G1
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e+544)), 0, 4)))
	if c == 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+8)) = 11542880
	Fn61789(m, 18542340, a+8)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return
b:
	return
}
func Fn62043(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var k, c, l, n, o, d, e, f, q, r, s, t, w, x, y, z i
	var g, h j
	k = m.G0
	c = k - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	g = 1000000
	h = base.I64_div_u_s(l1, g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l1 - h*g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
a:
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == d {
		goto d
	}
	f = e + d
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	s = q | r
	*B(p.Add(a, u(f))) = b(s)
e:
	goto c
b:
	return
d:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if t != 1 {
		goto f
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(w)
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = z
f:
	goto e
}
func Fn62141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn62158(m *base.Module) {
	b := m.M
	var d, a, e, c, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = m.G1
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e+544)), 0, 4)))
	if c == 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+8)) = 11543820
	Fn62159(m, 18541648, a+8)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return
b:
	return
}
func Fn62327(m *base.Module, l0 int32, l1 int32) {
	var Z u
	a := m.M
	var g, l, aa, h, ab, o, ac, ad, ae, q, n, r, c, e, s, af i
	var ag, t, d, ah, ai, f i
	var w, aj, ak, al, am, x, an, y, z, ao, ap, aq, ar, A, as, C j
	var D, at, au, av, aw, E, ax, F, G, ay, az, aA, aB, H, aC, K j
	var L, aD, aE, aF, aG, N, aH, O, P, aI, aJ, aK, aL, Q, aM, R j
	var S, aN, aO, aP, aQ, T, aR, V, W, aS, aT, aU, aV, X, aW, Y j
	_ = ab
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	l = 0
j:
	Z++
	if Z&8191 == 0 {
		base.SpinRelax()
	}
	aa = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+l, i(0), 4)))))
	if h == aa {
		goto b
	}
	ab = 68
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(g) < u(o) {
		goto b
	}
	if u(ac+ad*704) <= u(g) {
		goto b
	}
	ae = base.I32_rem_u_s(g-o, i(704))
	if ae == 0 {
		n = g
		goto k
	}
b:
	q = l + 4
	if q != 16384 {
		l = q
		goto j
	}
	n = 0
k:
	if n == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 404, 4)))
	if 63 < u(r+-1) {
		goto l
	}
	c = l0 + 8
	e = l1 + 40
	s = r
m:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if af != 1 {
		goto c
	}
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ag)
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if w == 0 {
		goto d
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = aj + w
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = ak + al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(am) <= v(x) {
		goto n
	}
	*J(p.Add(a, v(u(c))+24)) = x
n:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	if v(y) <= v(an) {
		goto d
	}
	*J(p.Add(a, v(u(c))+32)) = y
d:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if z == 0 {
		goto e
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(c))+40)) = ao + z
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*J(p.Add(a, v(u(c))+48)) = ap + aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	if v(ar) <= v(A) {
		goto o
	}
	*J(p.Add(a, v(u(c))+56)) = A
o:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
	if v(C) <= v(as) {
		goto e
	}
	*J(p.Add(a, v(u(c))+64)) = C
e:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	if D == 0 {
		goto f
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = at + D
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	*J(p.Add(a, v(u(c))+80)) = au + av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8)))
	if v(aw) <= v(E) {
		goto p
	}
	*J(p.Add(a, v(u(c))+88)) = E
p:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8)))
	if v(F) <= v(ax) {
		goto f
	}
	*J(p.Add(a, v(u(c))+96)) = F
f:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8)))
	if G == 0 {
		goto c
	}
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	*J(p.Add(a, v(u(c))+104)) = ay + G
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+112)) = az + aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8)))
	if v(aB) <= v(H) {
		goto q
	}
	*J(p.Add(a, v(u(c))+120)) = H
q:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8)))
	if v(K) <= v(aC) {
		goto c
	}
	*J(p.Add(a, v(u(c))+128)) = K
c:
	t = s + -1
	if t != 0 {
		e = e + 136
		s = t
		goto m
	}
l:
	d = l0 + 8
	f = l1 + i(k[27])
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ah != 1 {
		goto a
	}
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ai)
	L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if L == 0 {
		goto g
	}
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = aD + L
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+16)) = aE + aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aG) <= v(N) {
		goto r
	}
	*J(p.Add(a, v(u(d))+24)) = N
r:
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if v(O) <= v(aH) {
		goto g
	}
	*J(p.Add(a, v(u(d))+32)) = O
g:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if P == 0 {
		goto h
	}
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(d))+40)) = aI + P
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	*J(p.Add(a, v(u(d))+48)) = aJ + aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	if v(aL) <= v(Q) {
		goto s
	}
	*J(p.Add(a, v(u(d))+56)) = Q
s:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	if v(R) <= v(aM) {
		goto h
	}
	*J(p.Add(a, v(u(d))+64)) = R
h:
	S = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	if S == 0 {
		goto i
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	*J(p.Add(a, v(u(d))+72)) = aN + S
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, v(u(d))+80)) = aO + aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 8)))
	if v(aQ) <= v(T) {
		goto t
	}
	*J(p.Add(a, v(u(d))+88)) = T
t:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 8)))
	if v(V) <= v(aR) {
		goto i
	}
	*J(p.Add(a, v(u(d))+96)) = V
i:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 8)))
	if W == 0 {
		goto a
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
	*J(p.Add(a, v(u(d))+104)) = aS + W
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8)))
	*J(p.Add(a, v(u(d))+112)) = aT + aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8)))
	if v(aV) <= v(X) {
		goto u
	}
	*J(p.Add(a, v(u(d))+120)) = X
u:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8)))
	if v(Y) <= v(aW) {
		goto a
	}
	*J(p.Add(a, v(u(d))+128)) = Y
a:
	return
}
func Fn62778(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, d, h, j, k, e, l, n, b i
	f = 0
	c = 137
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	if g == f {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+72)) = d
	if d == 0 {
		b = c
		goto a
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(h) < u(d) {
		b = c
		goto a
	}
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	e = k + d<<8 + -256
	if e == j {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+76)) = l + 1
	Fn62779(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = 0
a:
	return b
b:
	return 0
}
func Fn63073(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 472)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 284, 4))) = c
	*J(p.Add(b, v(u(a))+276)) = 4294967295
	*I(p.Add(b, v(u(a))+16)) = c
	*I(p.Add(b, v(u(a))+4)) = 15045988
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 464, 4))) = c
	*J(p.Add(b, v(u(a))+456)) = 0
	*I(p.Add(b, u(a))) = 11557176
	*I(p.Add(b, v(u(a))+8)) = a + 456
	return a
}
func Fn63145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, d, b, e, t, w, f, g, n, x, y, z, o, h, A i
	var C, q, j, l, D, E, F, G, H, c i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		s = 0
		d = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 4)))
		if u(b) < u(d) {
			c = s
		} else {
			e = 0
			t = *I(p.Add(a, k[28]))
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
func Fn63168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c, e, h, j, f, k, b i
	d = 0
	if 33554431 < u(l1) {
		b = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(u(l1)>>22)&1020)), 0, 4)))
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+i(u(l1)>>8)&65532, i(148), 4)))))
	if c == 0 {
		goto b
	}
	e = l1 & 1023
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if u(h) <= u(e) {
		b = d
		goto a
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	f = j + e*72
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4)))))
	if k&3 == 2 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn63202(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 112)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15047092
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = c
	*J(p.Add(b, v(u(a))+96)) = 4294967297
	*J(p.Add(b, v(u(a))+88)) = 1
	*J(p.Add(b, v(u(a))+80)) = 4294967296
	*I(p.Add(b, u(a))) = 11559576
	*I(p.Add(b, v(u(a))+12)) = 18715096
	*I(p.Add(b, v(u(a))+8)) = a + 80
	return a
}
func Fn63257(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, e, f i
	var d j
	a = Fn9012(m, 560)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = d
	*I(p.Add(c, v(u(a))+4)) = 15047476
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 532, 8))) = d
	e = 0
	*B(p.Add(c, v(u(a))+20)) = b(e)
	*I(p.Add(c, u(a))) = 11560196
	f = a + 548
	*I(p.Add(c, v(u(a))+8)) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+540)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a+556)), 0, 4))) = e
	return a
}
func Fn63282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, h, c, d, j, k, l, f, n, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if e == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, h, l1, e)
b:
	c = 134
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		b = c
		goto a
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(j) < u(d) {
		b = c
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	f = l + d*320 + -320
	if f == k {
		b = c
		goto a
	}
	Fn63280(m, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	b = 0
a:
	return b
c:
	return 0
}
func Fn63450(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, h, s, e, j, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -24
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+12))
					n = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, u(b)))
					r = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = s
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, t-e)
		a = m.M
	}
	return
}
func Fn63461(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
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
	h = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, u(l0)))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return
}
func Fn63462(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, s, t, w, h, x i
	var e, j, y i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -36
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+24))
					n = *I(p.Add(a, v(u(b))+32))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+12))
					r = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, u(b)))
					w = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = x
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, y-e)
		a = m.M
	}
	return
}
func Fn63517(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 364)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(c, v(u(a))+4)) = 15049012
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 276, 4))) = d
	*I(p.Add(c, u(a))) = 11563560
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 360, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+352)) = e
	*J(p.Add(c, v(u(a))+344)) = e
	*B(p.Add(c, v(u(a))+20)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 344
	return a
}
func Fn63545(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 204)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(c, v(u(a))+4)) = 15049268
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 116, 4))) = d
	*I(p.Add(c, u(a))) = 11563968
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+192)) = e
	*J(p.Add(c, v(u(a))+184)) = e
	*B(p.Add(c, v(u(a))+20)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 184
	return a
}
func Fn63987(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, j, e, k, b i
	c = 137
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if f != 1 {
		b = c
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+24)) = d
		if d == 0 {
			b = c
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701376), 4)))))
			if u(g) < u(d) {
				b = c
			} else {
				h = 0
				j = *I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4)))
				e = j + d<<8 + -256
				if e == h {
					b = c
				} else {
					*I(p.Add(a, v(u(l0))+20)) = e
					k = *I(p.Add(a, v(u(l0))+24))
					*I(p.Add(a, v(u(l0))+28)) = k + 1
					b = 0
				}
			}
		}
	}
	return b
}
func Fn64027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, h, c, d, j, k, l, f, n, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if e == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, h, l1, e)
b:
	c = 134
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		b = c
		goto a
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(j) < u(d) {
		b = c
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	f = l + d*320 + -320
	if f == k {
		b = c
		goto a
	}
	Fn64025(m, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	b = 0
a:
	return b
c:
	return 0
}
func Fn64093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, c i
	if l1 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l1 != d {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))))
	if e&1 != 0 {
		c = 0
		goto b
	}
c:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	if f&3 != 2 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3752, 4)))
	if g == 0 {
		c = 1
		goto b
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296076, 1))) = b(h)
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	c = l
b:
	return c
a:
	return 1
d:
	return 0
}
func Fn64260(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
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
	h = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, u(l0)))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return
}
func Fn64262(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, b, k, l, n, o, q, r, s, t, w, h, x i
	var e, j, y i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			j = d
		} else {
			g = f
			for {
				b = g + -36
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+24))
					n = *I(p.Add(a, v(u(b))+32))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, v(u(b))+12))
					r = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, u(b)))
					w = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				if b != c {
					g = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			e = x
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, e, y-e)
		a = m.M
	}
	return
}
func Fn64522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, d, b, f, g, j, k, l i
	c = Fn64523(m, l0+400, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		return 2
	}
	d = c
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	g = Fn64455(m, b+8, l1, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g == 0 {
		d = b
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = c
	k = 256
	*H(p.Add(a, u(l2))) = h(k)
	if l3 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = b
	l = 256
	*H(p.Add(a, u(l3))) = h(l)
d:
	return 0
a:
	return 0
}
func Fn64589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h i
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l1
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 112, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = e
	*I(p.Add(b, v(u(a))+16)) = l1
	f = *I(p.Add(b, v(u(c))+12))
	*I(p.Add(b, v(u(a))+20)) = f
	*I(p.Add(b, v(u(a))+12)) = l2
	g = Fn64590(m, l0, 10, a+24, a+16, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 32
	return g
}
func Fn64696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, O, j, P, x, Q, k, R, y, T, b, U i
	var c, z, A, B, l, C, D, d, E, n, V, o, W, F, X, q i
	var Y, G, Z, e, aa, f, H, J, K, r, L, N i
	_, _, _, _ = P, R, W, Y
	s = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		goto a
	}
	g = t
	w = s
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	x = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	y = l1
h:
	T = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto i
	}
	b = k
j:
	U = *I(p.Add(a, v(u(h))+4))
	if j < 0 {
		goto k
	}
	c = j
l:
	if u(b) < u(c) {
		goto m
	}
	z = c
n:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		l = A
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	B = 1
p:
	l = B
b:
	C = 0
	D = base.I32_extend8_s(base.B2i32(C < l) - base.B2i32(l < C))
	if D < 0 {
		goto q
	}
	d = g
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		w = d
		goto d
	}
	if d == s {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l1)))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	F = l1
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	G = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l1))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	H = f
B:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		r = J
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	K = 1
D:
	r = K
c:
	L = 0
	if -1 < base.I32_extend8_s(base.B2i32(L < r)-base.B2i32(r < L)) {
		N = d
		goto E
	}
a:
	N = s
E:
	return N
e:
	x = O
	goto f
g:
	y = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	z = b
	goto n
o:
	B = -1
	goto p
q:
	d = w
	goto r
s:
	F = V
	goto t
u:
	G = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	H = e
	goto B
C:
	K = -1
	goto D
}
func Fn64703(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, h, f, j, k, c, l, n, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if l0 != d {
			k = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
			if d == k {
				g = b
			} else {
				c = d
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if l != 0 {
						c = l
						continue
					}
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					if n != 0 {
						c = n
						continue
					}
					break
					break
				}
				g = c
			}
		} else {
			*I(p.Add(a, u(b))) = 0
			e = b
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				if h == 0 {
					g = e
					break
				}
				f = h
				for {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if j != 0 {
						f = j
						continue
					}
					break
					break
				}
				e = f
				continue
				break
			}
		}
		return g
	}
	return 0
}
func Fn64705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, e, z, f, A, o, B, g, C, q, D, c, E, d i
	var r, s, t, h, w, x, y, j, k i
	_, _ = A, C
	l = *I(p.Add(a, base.MemoryEA(m, 0, 23988036, 4)))
	if l != 0 {
		goto d
	}
	n = 23988036
	j = n
	k = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = j
	return k
d:
	b = l
b:
	e = b + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	A = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	o = l1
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
	E = *I(p.Add(a, v(u(l1))+4))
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
func Fn64877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, d, f, g, h, j, k, l, n, o, q, r, s, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+l2<<2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if j != 1 {
		} else {
			k = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(k)
		}
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		h = f & (g ^ -1)
		*B(p.Add(a, u(d))) = b(h)
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, c, l, n, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	return base.B2i32(s != 0)
}
func Fn64879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, d, f, g, h, j, k, l, n, o, q, r, s, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+l2<<2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if j != 1 {
		} else {
			k = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(k)
		}
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		h = f & (g ^ -1)
		*B(p.Add(a, u(d))) = b(h)
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, c, l, n, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	return base.B2i32(s != 0)
}
func Fn64923(m *base.Module) {
	var a, b i
	Fn64924(m, 23988080, 23988084, 23988088, 23988092, 23988096, 23988100, 23988104, 23988108)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn64924(m, 23988112, 23988116, 23988120, 23988124, 23988128, 23988132, 23988136, 23988140)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn64946(m *base.Module, l0 int32) int32 {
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
	f = Fn28684(m, e)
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
	Fn52473(m, 90952)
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
func Fn64960(m *base.Module, l0 int32) int32 {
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
	f = Fn28686(m, e)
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
	Fn52473(m, 84008)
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
func Fn65087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, f, j, d, e, k, g, b i
	c = 1
	if l0 == 0 {
		b = c
	} else {
		if l3 == 0 {
			b = c
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			f = *I(p.Add(a, v(u(l0))+16))
			if u((h-f)>>2) <= u(l1) {
				b = c
			} else {
				j = Fn9471(m, l2, 406314)
				a = m.M
				if j != 0 {
					b = c
				} else {
					d = 0
					e = *I(p.Add(a, base.MemoryEA(m, v(u(f+l1<<2)), 0, 4)))
					if e == d {
						g = d
					} else {
						k = Fn9478(m, e)
						a = m.M
						g = k
					}
					*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = g
					*I(p.Add(a, u(l3))) = e
					b = d
				}
			}
		}
	}
	return b
}
func Fn65335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, l, n, e, o, q, r, f, d, s, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if h == 0 {
		g = l1
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = l1
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	e = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, c, c+k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if e != 0 {
		f = e
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+q)), 0, 1))))
	*B(p.Add(a, u(c))) = b(r)
	f = 1
d:
	d = c + f
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if s != 0 {
		c = d
		goto b
	}
	g = d
a:
	return g - l1
c:
	return 0
}
func Fn65336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, l, n, e, o, q, r, f, d, s, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if h == 0 {
		g = l1
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = l1
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	e = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, c, c+k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if e != 0 {
		f = e
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+q)), 0, 1))))
	*B(p.Add(a, u(c))) = b(r)
	f = 1
d:
	d = c + f
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if s != 0 {
		c = d
		goto b
	}
	g = d
a:
	return g - l1
c:
	return 0
}
func Fn65472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 51130564 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 84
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
func Fn65520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, h, j, k, c, d i
	_ = h
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, l0, l3, a+4, a+14)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	if l2 == 0 {
	} else {
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		c = l1
		for {
			*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = k
			d = c + 4
			if u(d) < u(l1+l2) {
				c = d
				continue
			}
			break
			break
		}
	}
	m.G0 = a + 16
	return
}
func Fn65656(m *base.Module, l0 int32, l1 int64) int32 {
	var a, b, c, d, e, f i
	if 99999 < v(l1) {
		if 99999999 < v(l1) {
			if v(l1) < 1000000000 {
				f = 9
			} else {
				f = 10
			}
			return f
		}
		if v(l1) < 1000000 {
			d = 6
		} else {
			d = 7
		}
		if v(l1) < 10000000 {
			e = d
		} else {
			e = 8
		}
		return e
	}
	if 999 < v(l1) {
		if v(l1) < 10000 {
			c = 4
		} else {
			c = 5
		}
		return c
	}
	if v(l1) < 10 {
		a = 1
	} else {
		a = 2
	}
	if v(l1) < 100 {
		b = a
	} else {
		b = 3
	}
	return b
}
func Fn65731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, e, f, n, c, g, d, h, o, j i
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+4)) = e
c:
	Fn7952(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	c = l1
	g = l2
e:
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u(d+-65) < 26 {
		goto f
	}
	h = d
g:
	Fn7959(m, l0, base.I32_extend8_s(h))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	j = g + -1
	if j != 0 {
		c = c + 1
		g = j
		goto e
	}
d:
	return
b:
	f = 0
	*B(p.Add(a, v(u(l0))+11)) = b(f)
	*B(p.Add(a, u(l0))) = b(f)
	goto c
a:
	return
f:
	h = d | 32
	goto g
}
func Fn65946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, b, c, d, e, f, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if j != 2 {
		k = *I(p.Add(a, v(u(l1))+56))
		if k != 1 {
			l = *I(p.Add(a, u(l1)))
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<2)), 0, 4)))
			b = o + 1
			c = 31 - base.I32_clz(b)
			d = 8
			e = c<<(uint(d)%32) + i(u(b<<(uint(d)%32))>>(uint(c)%32))
			f = *I(p.Add(a, v(u(l1))+40))
			g = f + -256
			if u(e) <= u(g) {
				h = e
			} else {
				h = g
			}
			return f - h
		}
		return 1536
	}
	return 2048
}
func Fn66194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, f, g, d, h i
	var k, l j
	e = m.G0
	b = e - 16
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c&1 == 0 {
		goto a
	}
	d = c&-2 + 4
b:
	l = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = l
	Fn66298(m, l1, b, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.G0 = b + 16
	return
a:
	f = Fn66135(m, l0+4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = f
		goto b
	}
c:
	return
}
func Fn66224(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var e, a, c, f, g, d, h, j i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if c&1 == 0 {
		goto a
	}
	d = c&-2 + 4
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	h = Fn66300(m, l1&4294967295, a+12, l2, l5)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.G0 = a + 16
	return h
a:
	f = Fn66135(m, l4)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		d = f
		goto b
	}
c:
	return 0
}
func Fn66285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn66323(m *base.Module, l0 int32) int32 {
	var c, a, d, e, b, f, g, h i
	var k j
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn9639(m, l0, 1475708, 1)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn9012(m, 12)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15195(m, b, l0+4, a+15)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.G0 = a + 16
	return b
a:
	return 0
b:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn9018(m, b, 12)
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn66502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 3040
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = l4
	*I(p.Add(b, u(a))) = l1
	*I(p.Add(b, v(u(a))+4)) = l2
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = a + 32
	*I(p.Add(b, v(u(a))+24)) = 3000
	Fn66503(m, a+28, a+24, a, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l0 != 3 {
		goto b
	}
	Fn9185(m)
	b = m.M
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
	m.G0 = a + 3040
	return
}
