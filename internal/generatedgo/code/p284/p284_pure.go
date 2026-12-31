package p284

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p283"
	"sync/atomic"
	p "unsafe"
)

func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, k, d, l, e, n, o, f, q, g, b, r, s, t, w i
	var x, y, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 1))))
	if k&8 != 0 {
		goto a
	}
	d = *I(p.Add(a, u(c)))
	if d < 772 {
		goto a
	}
	if d == 65536 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if l != 0 {
		goto d
	}
	e = 0
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn167(m, l0)
	a = m.M
	f = o & 255
	if 13 < u(f) {
		g = e
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+f<<2)), 716, 4)))
	g = q
e:
	b = 0
	r = Fn575(m, l0, g, b, b, b, l0+1000)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		h = e
		goto c
	}
d:
	t = Fn576(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return base.B2i32(t != 0)
c:
	return h
a:
	x = Fn169(m, l0, l1, l2, 0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		h = x
		goto c
	}
b:
	return 0
}
func Fn238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, e, k, l, n, o, f, g, h, c, q, r, s, t, w i
	var x, y, d i
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		d = b
		goto a
	}
	e = l0 + 984
	k = Fn234(m, l0+992, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	if n != 0 {
		goto d
	}
	if l0 == 0 {
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	if o != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+984))
	if f != 0 {
		c = f
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+4))
	if g == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if h != 0 {
		c = h
		goto e
	}
c:
	c = 0
e:
	if c == 0 {
		goto d
	}
	q = Fn4777(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = q
d:
	if k == 0 {
		d = b
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s != 0 {
		goto f
	}
	return 1
a:
	return d
b:
	return 0
f:
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	x = Fn235(m, t, e, l0+988, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = x
	goto a
}
func Fn257(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, j, d, k, l, n, o i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531362, 693, 41900)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 20, 195, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531362, 697, 41900)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 228, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
}
func Fn263(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f, g, h, j, k, l, n, o i
	_ = e
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	e = base.AtomicFence(m)
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	m.T0[f].(func(*base.Module, i))(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	Fn3576(m, 0, l0, l0+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	Fn259(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn4029(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3734(m, l0, 531362, 1441)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, j, k, d, l, e, n, o, f, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	c = -1
	if c < l2 {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531362, 2662, 373589)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 271, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = c
c:
	m.G0 = b + 16
	return g
b:
	e = Fn304(m, l0, l1, l2, 0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if 0 < e {
		goto d
	}
	f = e
e:
	g = f
	goto c
a:
	return 0
d:
	f = o
	goto e
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, h, j, k, l, n, o, q, r, e, f, s, g, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if c == 0 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 760, 1))))
	if d != 255 {
		goto c
	}
	h = 0
	*B(p.Add(a, v(u(c))+760)) = b(h)
a:
	return 1
c:
	if 3 < u((d+-1)&255) {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	k = *I(p.Add(a, v(u(l0))+2324))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, j, i(256)<<(uint(d)%32))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+2328))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	e = *I(p.Add(a, v(u(l0))+1880))
	if e == 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 760, 1))))
	if 3 < u((f+-1)&255) {
		goto b
	}
	g = i(256) << (uint(f) % 32)
e:
	m.T0[q].(func(*base.Module, i, i))(m, r, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
d:
	return 0
b:
	s = *I(p.Add(a, v(u(l0))+2020))
	g = s
	goto e
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, b, o, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4)))
	if d == 0 {
		goto b
	}
	e = Fn532(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+2104)) = 0
	return 2
c:
	g = Fn3788(m, l1, 35, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	j = Fn3788(m, l1, 0, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = 1
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 523925, 1761, 94073)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = b
e:
	return c
a:
	return 0
}
func Fn1008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, c, k, l, d, n, o, q, e, r, s, t, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if g != 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 660, 4)))
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 664, 4)))
	if j != 0 {
		goto b
	}
c:
	c = 0
	k = Fn139(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	d = c
e:
	return d
b:
	n = *I(p.Add(a, v(u(l0))+288))
	if n != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 523954, 3585, 424703)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 786691, e, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
d:
	d = 2
	goto e
f:
	s = Fn139(m, l0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	f = 0
h:
	return f
g:
	f = 2
	goto h
}
func Fn1286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, d, k, b, e, f, g, c i
	if l0 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn2573(m, 531277, 813, 389809)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = 0
	Fn2574(m, 32, 786690, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return 0
d:
	b = l0
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l1&255 != 0 {
		goto f
	}
	if f&l1 == 0 {
		goto a
	}
	c = b
c:
	return c
b:
	return 0
g:
	c = 0
	goto c
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if g != 0 {
		b = g
		goto e
	}
	goto g
f:
	if f == l1 {
		c = b
		goto c
	}
	goto a
	goto a
}
func Fn1456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, s, t, w, d, b, x, y, z, A, B, C, D, c, h, E i
	var j, F, e, k, l, n, f, g, G, H, o, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	if t<<1 < r+s {
		q = 0
		goto f
	}
	Fn1421(m, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	b = Fn1423(m, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	if l1 != l2 {
		goto g
	}
	y = Fn1480(m, b, l1, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	c = d
b:
	if l4 == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if h == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l4))+36)) = h + -1
i:
	q = c
f:
	return q
a:
	return 0
c:
	C = Fn1457(m, l0, b, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
	goto b
g:
	A = Fn1472(m, b, l1, l2, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto b
	}
	goto c
d:
	goto i
h:
	E = *I(p.Add(a, v(u(l4))+24))
	j = E + -1
	*I(p.Add(a, v(u(l4))+24)) = j
	F = *I(p.Add(a, v(u(l4))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F+j<<2)), 0, 4)))
	k = *I(p.Add(a, v(u(l4))+32))
	if u(k) <= u(e) {
		goto e
	}
	l = *I(p.Add(a, v(u(l4))+12))
	n = e - k
	*I(p.Add(a, v(u(l4))+12)) = l + n
	f = n
	g = (l + -1) & 15
j:
	if f == 0 {
		goto e
	}
	if g != 0 {
		goto k
	}
	G = *I(p.Add(a, v(u(l4))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = H
	o = 15
l:
	f = f + 1
	g = o
	goto j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = e
	goto d
k:
	o = g + -1
	goto l
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, j, d, g, e, k, l, h i
	if l1 == 0 {
		d = l0
		g = i(u(l2) >> 1)
		e = l2 + l0 + -1
		for {
			if g == 0 {
				break
			}
			k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			*B(p.Add(a, u(e))) = b(l)
			*B(p.Add(a, u(d))) = b(k)
			h = -1
			d = d + 1
			g = g + h
			e = e + h
			continue
			break
		}
	} else {
		f = l1
		c = l2
		for {
			if c == 0 {
				break
			}
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l0+-1+c)), 0, 1))) = b(j)
			f = f + 1
			c = c + -1
			continue
			break
		}
	}
	return
}
func Fn1665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if 1 <= c {
		goto c
	}
	b = 0
d:
	if b == 0 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if h&4 != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if j&4 != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if k&4 != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = Fn1666(m, l0, n, l2, l3, l4, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return o
e:
	t = Fn1668(m, l0, l1, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return t
c:
	d = *I(p.Add(a, u(l3)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = e & 1
	goto d
a:
	r = Fn1667(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
b:
	return 0
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, g, e, k, l, h, j, n, o, f, q, r, s, t, w i
	var b i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g != 0 {
		h = d
		j = g
		goto c
	}
	e = Fn2036(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = e
	if e == 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	h = l
	j = e
c:
	n = Fn2092(m, h, j, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = c
		goto a
	}
	f = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = q + f
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t&2 != 0 {
		b = f
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*I(p.Add(a, v(u(l0))+28)) = w & 254
	b = f
a:
	return b
b:
	return 0
}
func Fn2242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, n, b, o, e, f, q, r, g, s, t, c, d, h, w, x i
	var k, y, z, A, l i
	var L, N, O, P, C, Q, R, S, D, T, U, E, V, W, X, F j
	var Y, Z, aa, G, ab, ac, ad, H, ae, af, I, ag, ah j
	K = m.G0
	n = 64
	b = K - n
	m.G0 = b
	o = l1 + n
	e = 0
	for {
		if e == 64 {
			break
		}
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
		N = *J(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = L + N
		e = e + 8
		continue
		break
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	C = j(v(P) >> 56)
	*J(p.Add(a, v(u(b))+32)) = O + C
	f = 0
	for {
		if f == -56 {
			break
		}
		q = b + f
		r = q + 56
		Q = j(*B(p.Add(a, base.MemoryEA(m, v(u(q+55)), 0, 1))))
		R = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		*J(p.Add(a, u(r))) = Q + R&72057594037927935
		f = f + -8
		continue
		break
	}
	S = *J(p.Add(a, u(b)))
	D = S&72057594037927935 + C
	*J(p.Add(a, u(b))) = D
	T = *J(p.Add(a, v(u(b))+32))
	U = *J(p.Add(a, v(u(b))+56))
	E = j(v(U) >> 56)
	*J(p.Add(a, v(u(b))+32)) = T + E
	g = 0
	for {
		if g == -56 {
			break
		}
		s = b + g
		t = s + 56
		V = j(*B(p.Add(a, base.MemoryEA(m, v(u(s+55)), 0, 1))))
		W = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		*J(p.Add(a, u(t))) = V + W&72057594037927935
		g = g + -8
		continue
		break
	}
	*J(p.Add(a, u(b))) = D&72057594037927935 + E
	c = l0 + 64
	d = 0
	for {
		if d == 64 {
			break
		}
		X = *J(p.Add(a, base.MemoryEA(m, v(u(o+d)), 0, 8)))
		if d == 32 {
			F = 144115188075855868
		} else {
			F = 144115188075855870
		}
		Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = X + F - Y
		d = d + 8
		continue
		break
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	G = j(v(aa) >> 56)
	*J(p.Add(a, v(u(c))+32)) = Z + G
	h = 0
	for {
		if h == -56 {
			break
		}
		w = c + h
		x = w + 56
		ab = j(*B(p.Add(a, base.MemoryEA(m, v(u(w+55)), 0, 1))))
		ac = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		*J(p.Add(a, u(x))) = ab + ac&72057594037927935
		h = h + -8
		continue
		break
	}
	ad = *J(p.Add(a, u(c)))
	H = ad&72057594037927935 + G
	*J(p.Add(a, u(c))) = H
	ae = *J(p.Add(a, v(u(c))+32))
	af = *J(p.Add(a, v(u(c))+56))
	I = j(v(af) >> 56)
	*J(p.Add(a, v(u(c))+32)) = ae + I
	k = 0
	for {
		if k == -56 {
			break
		}
		y = c + k
		z = y + 56
		ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(y+55)), 0, 1))))
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		*J(p.Add(a, u(z))) = ag + ah&72057594037927935
		k = k + -8
		continue
		break
	}
	*J(p.Add(a, u(c))) = H&72057594037927935 + I
	A = 192
	Fn2196(m, l0+A, c, b)
	a = m.M
	l = l1 + A
	Fn2196(m, l0, l, c)
	a = m.M
	Fn2196(m, c, l, b)
	a = m.M
	Fn2198(m, l0+128, l)
	a = m.M
	m.G0 = b + 64
	return
}
func Fn2578(m *base.Module) int32 {
	a := m.M
	var b, j, k, c, l, e, f, n, g, d, h i
	b = Fn2550(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 576, 4)))
	c = k
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 580, 4)))
	if l == c {
		h = 0
		goto b
	}
	e = b + 64 + c<<2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		goto d
	}
	Fn2577(m, b, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+576))
	if 0 < g {
		goto e
	}
	d = 15
f:
	*I(p.Add(a, v(u(b))+576)) = d
	c = d
	goto c
a:
	return 0
b:
	return h
d:
	*I(p.Add(a, u(e))) = f + -1
	h = 1
	goto b
e:
	d = g + -1
	goto f
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, n, d, k, l, c, e, f, o, q, r, b, s, g, t, w i
	var x, y, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if j != 0 {
		goto d
	}
	d = -1
e:
	k = 0
	if k < d {
		goto f
	}
	l = k
g:
	c = 0
h:
	if l != c {
		goto i
	}
	h = 0
b:
	return h
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	d = n
	goto e
f:
	l = d
	goto g
i:
	e = *I(p.Add(a, v(u(l0))+68))
	f = 0
	if e == f {
		b = f
		goto a
	}
	if c < 0 {
		b = f
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o <= c {
		b = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+c<<2)), 0, 4)))
	b = r
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if s&l2 != l2 {
		goto c
	}
	g = *I(p.Add(a, u(b)))
	if l1 == g {
		h = b
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if t != w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if x == y {
		h = b
		goto b
	}
c:
	c = c + 1
	goto h
}
func Fn3337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, j, e, k, b, l, n, o, q, f, r, s, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 527170, 424, 295851)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 139, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	b = Fn1985(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	n = *I(p.Add(a, u(d)))
	o = Fn2006(m, b, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	f = Fn3238(m, l1, 408, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
d:
	Fn1987(m, b)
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
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, h, b, j, k, l, n, d, e i
	if l4 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528050, 65, 266556)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 786690, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = b
	if l2 == b {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if j != 0 {
		goto b
	}
	d = 1
d:
	*I(p.Add(a, u(l4))) = d
	e = 1
e:
	return e
a:
	return 0
b:
	k = Fn3966(m, l0, l1, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = b
		goto e
	}
	n = *I(p.Add(a, u(l4)))
	d = base.B2i32(n == 0)
	goto d
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, c, d, e, a, f, g i
	if l0 != 0 {
		goto c
	}
	b = Fn3730(m, l2, l3, l4)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	return b
c:
	if l2 != 0 {
		goto d
	}
	Fn3736(m, l0, l1, l3, l4)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
e:
	if l1 == 0 {
		goto f
	}
	base.MemoryCopy(m, a, l0, l1)
f:
	Fn3736(m, l0, l1, l3, l4)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return a
d:
	if u(l1) <= u(l2) {
		goto g
	}
	Fn3737(m, l0+l2, l1-l2)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return l0
g:
	a = Fn3730(m, l2, l3, l4)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, h, b, d, j i
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 530304, 329, 349001)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 786690, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
c:
	if l3 != 0 {
		b = l3
		goto d
	}
	h = Fn9478(m, l2)
	a = m.M
	b = h
d:
	d = Fn3803(m, l0, l1, b, b+1, 4, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	return 0
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = l2
	return 1
}
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, b, j, k i
	c = Fn4247(m, l3, 9375696, l0, l1, l2, 1, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 530009, 79, 38414)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 35, 103, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	b = Fn3731(m, 8, 530009, 83)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn1146(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = l3
	return b
}
func Fn4264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, h, a, d, j, e, k, l, n, f, o, g i
	c = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	if l1 == c {
		g = c
		goto b
	}
	d = Fn4263(m, l1, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *I(p.Add(b, v(u(a))+12))
	if d < 0 {
		f = 0
		goto c
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(b, v(u(a))+8)) = k
	l = Fn1115(m, l2, a+8, d, l0, l3, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
c:
	Fn1490(m, e)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = f
b:
	m.G0 = a + 16
	return g
a:
	return 0
}
func Fn4660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, d, a, e, f, g, b, h i
	if l3 <= l1 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 529548, 24, 393083)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 4, 110, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l1 <= l3 {
		goto c
	}
	Fn2571(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 529548, 29, 393083)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 4, 122, b, b)
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	if l3 == 0 {
		goto d
	}
	base.MemoryCopy(m, l0, l2, l3)
d:
	return 1
}
func Fn4724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, b, j, k, e, l, c, n, o, q, r, d i
	_, _ = j, q
	f = Fn1369(m, l1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		return 0
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l1))+16)) = h | 4
	b = 1
c:
	j = Fn1683(m, l4, 0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn1689(m, l1, l3, l2, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < e {
		goto d
	}
	c = 0
	if e < c {
		d = c
		goto b
	}
	n = Fn1485(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = b + 1
		goto c
	}
	d = c
b:
	return d
a:
	return 0
d:
	q = Fn1683(m, l4, 2, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn5050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, l, d, f, n, g, h, o, q, j, r, k, b i
	e = 0
	c = Fn5051(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		b = e
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		b = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = *I(p.Add(a, u(d)))
	switch n {
	case 0:
		goto d
	case 1:
		g = e
		goto c
	default:
	}
	if f != 0 {
		k = d
		goto e
	}
f:
	h = Fn1167(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = h
	j = 0
	if h == j {
		b = j
		goto a
	}
	r = *I(p.Add(a, v(u(c))+4))
	k = r
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	b = 1
a:
	return b
b:
	return 0
c:
	if f == 0 {
		goto f
	}
	b = g
	goto a
d:
	g = 1
	goto c
}
func Fn5302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn5299(m, b, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	*I(p.Add(a, v(u(b))+8)) = 1019130
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(b))) = 1019199
	Fn2568(m, 4, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = b + 16
	return d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	d = 1
	goto c
a:
	return 0
}
func Fn5892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, k, c i
	if l1 == 0 {
		goto b
	}
	if u(l5) <= u(l3) {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 521724, 122, 232444)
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
c:
	return c
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 1 {
		c = 0
		goto c
	}
	if l2 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l5
d:
	c = 1
	goto c
a:
	return 0
}
func Fn7007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, f, n, c, g, o, q, e, r, h, s, j, k, l, t i
	var w i
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	b = l1
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		c = d
		goto b
	}
	n = Fn9471(m, 366773, f)
	a = m.M
	if n != 0 {
		goto d
	}
	c = b
b:
	if c == 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	if g != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 529037, 432, 362262)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 129, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = e
g:
	t = Fn3848(m, c, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		return 0
	}
e:
	return 1
d:
	b = b + 20
	goto c
f:
	h = Fn2821(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	if j < h {
		goto h
	}
	k = j
i:
	l = k
	goto g
a:
	return 0
h:
	k = h
	goto i
}
func Fn7008(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, q, h, c, d, r, e, s, j, l, t, n, w, x i
	var o, y i
	b = 0
b:
	f = b + 36
	if f == 216 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	if g != 0 {
		h = g
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	h = q
d:
	c = l0
	d = h
e:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = Fn3556(m, r)
	a = m.M
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = Fn3556(m, s)
	a = m.M
	if e != j {
		n = j
		goto f
	}
	l = 1
	t = i(*B(p.Add(a, u(c))))
	if t != 0 {
		c = c + l
		d = d + l
		goto e
	}
	n = e
f:
	if e-n != 0 {
		b = f
		goto b
	}
	return b + 9658080
c:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 526481, 168, 367613)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 176, o, o)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
}
func Fn7129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, g, h, j, f, k, l, n, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	if l0 == 0 {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == 0 {
		c = b
		goto a
	}
	e = Fn2038(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn2573(m, 522644, 1017, 239629)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = 0
	Fn2574(m, 57, 176, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return 0
a:
	return c
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn2032(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*I(p.Add(a, v(u(l0))+68)) = e
		c = 1
		goto a
	}
b:
	return 0
}
func Fn7305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, h, q, c, r, s, t, w, x, g, d, j, y, e, k i
	var l, z, A, n, B, C, o i
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	b = l1
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h == 0 {
		c = f
		goto b
	}
	q = Fn9471(m, 366773, h)
	a = m.M
	if q != 0 {
		goto e
	}
	c = b
b:
	if c == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = Fn3446(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn3848(m, c, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		return 0
	}
f:
	g = 0
	if l1 == g {
		e = g
		goto c
	}
	d = l1
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j == 0 {
		e = g
		goto c
	}
	y = Fn9471(m, 365897, j)
	a = m.M
	if y != 0 {
		goto h
	}
	e = d
c:
	if e == 0 {
		goto i
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	if l == 0 {
		n = k
		goto j
	}
	z = Fn2820(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
j:
	B = Fn3825(m, e, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		o = k
		goto k
	}
i:
	o = 1
k:
	return o
e:
	b = b + 20
	goto d
a:
	return 0
h:
	d = d + 20
	goto g
}
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, c, d, f, h, j, k, l, n, o, q i
	g = m.G0
	e = 16
	c = g - e
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	d = 0
	for {
		if l3 == d {
			break
		}
		f = l1 + d
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))))
		k = h ^ j
		*B(p.Add(a, u(f))) = b(k)
		d = d + 1
		continue
		break
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn2724(m, l, l1, c+12, l1, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	q = *I(p.Add(a, v(u(c))+12))
	m.G0 = c + 16
	return base.B2i32(n != 0) & base.B2i32(q == l3)
}
func Fn7452(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, z, b, A, c, h, B, C, k, D, l, n, f, E, e, o i
	var F, q, r, G, d, H, K, L i
	var s, t, w, N, O, P, x, Q, R, y j
	_ = H
	g = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G0
	c = A - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	h = Fn9165(m, c+12)
	a = m.M
	if h == g {
		C = *I(p.Add(a, v(u(c))+12))
		k = C
	} else {
		B = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(B+28)), 0, 4))) = h
		k = -1
	}
	m.G0 = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	D = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = D
	l = 0
	n = 16
	f = b + n
	E = m.G0
	e = E - n
	m.G0 = e
	o = Fn9115(m, l, 1, e+8)
	a = m.M
	if o == l {
		q = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = q
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		t = 1000000000
		w = base.I64_div_u_s(s, t)
		*J(p.Add(a, u(f))) = w
		N = s - w*t
		*U(p.Add(a, v(u(f))+8)) = u(N)
		r = q
	} else {
		F = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = o
		r = -1
	}
	m.G0 = e + 16
	if r != 0 {
		G = m.G0
		d = G - 16
		m.G0 = d
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
		x = 1000000000
		H = Fn9115(m, 0, x, d+8)
		a = m.M
		Q = *J(p.Add(a, v(u(d))+8))
		R = base.I64_div_u_s(Q, x)
		m.G0 = d + 16
		y = R
	} else {
		O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		P = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
		y = O<<32 + P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = y
	K = Fn4512(m, l0, b, 16, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		return 0
	}
	m.G0 = b + 32
	return K
}
func Fn7466(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, a, e, g, h, j, k, l, n, o, d i
	c = 0
	f = m.G0
	a = f - 80
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	if l0 == 0 {
		d = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if e == 0 {
		d = c
		goto a
	}
	g = Fn2617(m, e, a+16, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 344, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 348, 4)))
	l = *I(p.Add(b, v(u(a))+12))
	n = Fn7467(m, l0, j, k, a+16, l)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
a:
	m.G0 = a + 80
	return d
b:
	return 0
}
func Fn7537(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, a, e, g, h, j, k, l, n, o, d i
	c = 0
	f = m.G0
	a = f - 80
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	if l0 == 0 {
		d = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if e == 0 {
		d = c
		goto a
	}
	g = Fn2617(m, e, a+16, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 344, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 348, 4)))
	l = *I(p.Add(b, v(u(a))+12))
	n = Fn7538(m, l0, j, k, a+16, l)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
a:
	m.G0 = a + 80
	return d
b:
	return 0
}
func Fn7687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, e, k, l, b i
	if l0 == 0 {
		return 0
	}
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g != 32768 {
		goto b
	}
	d = Fn3819(m, l1, 385107)
	a = m.M
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	Fn3734(m, h, 528226, 2020)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 8))) = 0
	e = 0
	k = Fn3858(m, d, l0+156, e, l0+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		b = e
		goto a
	}
b:
	b = 1
a:
	return b
c:
	return 0
}
func Fn7858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(c+b) <= u(l2) {
		goto c
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 526602, 70, 536544)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 786691, d, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	return 1
c:
	if b == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	base.MemoryCopy(m, l0+c, h, b)
d:
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l1))) = j + k
	*I(p.Add(a, u(l4))) = 0
	goto b
a:
	return 0
}
func Fn7872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, b, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if u(l3) < u(c) {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+52))
	if d == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = i(*B(p.Add(a, v(u(l0))+80)))
	e = 1
	m.T0[d].(func(*base.Module, i, i, i, i, i))(m, l2, l1, l3, f, i(u(g)>>(uint(e)%32))&e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	return 1
b:
	b = 0
d:
	if u(l3-c) < u(b) {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, v(u(l0))+48))
	m.T0[k].(func(*base.Module, i, i, i))(m, l2+b, l1+b, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = b + c
		goto d
	}
c:
	return 0
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var e, a, c, f, g, d, h, j, l, n, k i
	e = l6 + 1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(a) < u(e) {
		k = 0
		goto a
	}
	c = -1
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2+a+c)), 0, 1))))
	g = f + 1
	d = e + f
	h = a - d ^ d | (d ^ a) ^ a | (l5-g)&(l5^c)
	if c < h {
		goto b
	}
	j = 0
c:
	*I(p.Add(b, u(l0))) = a - j
	l = Fn7879(m, l0, l1, l2, l3, l4, l5, l6, h>>31^-1, l7)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	k = l
a:
	return k
b:
	j = g
	goto c
d:
	return 0
}
func Fn7937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, d, e, f i
	var l j
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
	b = Fn9478(m, l1)
	a = m.M
	c = Fn9012(m, b+13)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		k = i(m.ExcTag)
		l = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(l)
			m.ExcPending = 1
		}
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, u(c))) = b
	e = c + 12
	f = b + 1
	if f == d {
	} else {
		base.MemoryCopy(m, e, l1, f)
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	return l0
}
func Fn7940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, d, e, f i
	var l j
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706800
	b = Fn9478(m, l1)
	a = m.M
	c = Fn9012(m, b+13)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		k = i(m.ExcTag)
		l = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(l)
			m.ExcPending = 1
		}
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, u(c))) = b
	e = c + 12
	f = b + 1
	if f == d {
	} else {
		base.MemoryCopy(m, e, l1, f)
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	return l0
}
func Fn7947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, f, g, h, d, e, j, k i
	a = l2
	if 2147483640 <= u(a) {
		goto c
	}
	if u(a) < 11 {
		goto d
	}
	f = a | 7
	g = Fn9012(m, f+1)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
	*I(p.Add(c, u(l0))) = g
	*I(p.Add(c, v(u(l0))+4)) = a
	d = g
e:
	if a == 0 {
		e = d
		goto b
	}
	base.MemoryCopy(m, d, l1, a)
	e = d
b:
	j = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e+a)), 0, 1))) = b(j)
	return
c:
	Fn9654(m)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
		e = l0
		goto b
	}
	d = l0
	goto e
a:
	return
}
func Fn8042(m *base.Module, l0 int32) {
	a := m.M
	var f, c, d, b, e, g, h, j, k, l i
	Fn8039(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = -1
	b = c&2147483647 + d
	e = b | c&-2147483648
	*I(p.Add(a, v(u(l0))+120)) = e
	if d < e {
		goto c
	}
	if b != 0 {
		goto b
	}
	Fn8040(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn8005(m, l0+72)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
b:
	Fn8040(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
c:
	if b != 2147483646 {
		goto b
	}
	Fn8040(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn8005(m, l0+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
}
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, k, l, n, b i
	var o, c, q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = -1
	*J(p.Add(a, u(l0))) = 0
	return
c:
	k = *I(p.Add(a, v(u(l1))+64))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	l = Fn9398(m, k, o, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = -1
	*J(p.Add(a, u(l0))) = 0
	return
a:
	return
d:
	c = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	b = 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = q
	return
}
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, c, h, j, k, l, n, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e != g {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if c != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+24)) = l3
	*I(p.Add(a, v(u(l1))+16)) = l2
	*I(p.Add(a, v(u(l1))+36)) = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, v(u(l1))+20)) = h
	return
a:
	return
c:
	j = *I(p.Add(a, v(u(l1))+20))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if j != k {
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+16))
	if l != l2 {
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+24))
	if n != 2 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+24)) = l3
	return
b:
	d = 1
	*B(p.Add(a, v(u(l1))+54)) = b(d)
	*I(p.Add(a, v(u(l1))+24)) = 2
	*I(p.Add(a, v(u(l1))+36)) = c + d
	goto a
}
func Fn9211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, g, h, d, w, x, y, z, b, A, k, l, C, e, n i
	var D, E, F, f, o i
	var q, r, s, G j
	t = m.G0
	c = t - 16
	m.G0 = c
	g = m.G1
	h = g + 32
	d = Fn9200(m, l0, c+12, h, g+36, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if d != -1 {
		goto d
	}
	x = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(x+28)), 0, 4))) = 44
	o = -1
e:
	m.G0 = c + 16
	return o
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	z = m.G0
	b = z - 96
	m.G0 = b
	if 7 < u(l1) {
		goto f
	}
	l = Fn9135(m, d, 1, y, b+32)
	a = m.M
	if l == 0 {
		goto g
	}
	C = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(C+28)), 0, 4))) = l
a:
	f = -1
b:
	m.G0 = b + 96
	o = f
	goto e
c:
	return 0
f:
	A = m.G1
	k = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(A+k)), 0, 4))) = k
	goto a
g:
	e = 0
	if l1 == e {
		f = e
		goto b
	}
	n = Fn9120(m, d, b+8)
	a = m.M
	if n != 0 {
		D = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(D+28)), 0, 4))) = n
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if E == 3 {
		goto h
	}
	q = 2
i:
	if u(l1) < 4 {
		goto j
	}
	r = q
k:
	s = r | base.I64_extend_i32_u(l1<<5&64)
	G = *J(p.Add(a, v(u(b))+24))
	if s&G == s {
		f = e
		goto b
	}
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = 2
	goto a
h:
	q = 16384
	goto i
j:
	r = 0
	goto k
}
func Fn9212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, d, e, f, l, n, o, q, b, g, r, s, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	d = m.G1
	e = d + 32
	f = Fn9200(m, l0, c+12, e, d+36, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if f != -1 {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		q = m.G0
		b = q - 16
		m.G0 = b
		g = Fn9137(m, f, o, l1, l2, b+12)
		a = m.M
		if g == 0 {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			h = s
		} else {
			r = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 4))) = g
			h = -1
		}
		m.G0 = b + 16
		j = h
	} else {
		n = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = 44
		j = -1
	}
	m.G0 = c + 16
	return j
}
func Fn9213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, f, h, k, l, A, C, D, E, b, n, F, e, G, o, H i
	var g, q i
	var c, K, L, N, O, r, d, s, t, w, x, y, P, Q, R j
	z = m.G0
	f = z - 16
	m.G0 = f
	h = m.G1
	k = h + 32
	l = Fn9200(m, l0, f+12, k, h+36, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	if l != -1 {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		E = m.G0
		b = E - 64
		m.G0 = b
		n = Fn9135(m, l, 1, D, b)
		a = m.M
		if n == 0 {
			c = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = c
			K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			*J(p.Add(a, v(u(l1))+16)) = K
			L = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, v(u(l1))+8)) = L
			N = *J(p.Add(a, u(b)))
			*J(p.Add(a, u(l1))) = N
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = c
			O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			*J(p.Add(a, v(u(l1))+48)) = O
			e = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = e
			*I(p.Add(a, v(u(l1))+84)) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = c
			r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
			d = 1000000000
			s = base.I64_div_u_s(r, d)
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8))) = s
			t = *J(p.Add(a, v(u(b))+48))
			w = base.I64_div_u_s(t, d)
			*J(p.Add(a, v(u(l1))+88)) = w
			x = *J(p.Add(a, v(u(b))+40))
			y = base.I64_div_u_s(x, d)
			*J(p.Add(a, v(u(l1))+72)) = y
			P = x - y*d
			*U(p.Add(a, v(u(l1))+80)) = u(P)
			Q = t - w*d
			*U(p.Add(a, v(u(l1))+96)) = u(Q)
			R = r - s*d
			*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = u(R)
			*I(p.Add(a, base.MemoryEA(m, v(u(l1+140)), 0, 4))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+132)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+124)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 8))) = c
			G = i(*B(p.Add(a, v(u(b))+16)))
			o = (G + -1) & 255
			if 8 < u(o) {
				g = e
			} else {
				H = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 9708300, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4))) = H
				g = e
			}
		} else {
			F = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = n
			g = -1
		}
		m.G0 = b + 64
		q = g
	} else {
		C = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(C+28)), 0, 4))) = 44
		q = -1
	}
	m.G0 = f + 16
	return q
}
func Fn9214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, f, h, k, l, C, D, E, n, F, b, o, G, e, H, q i
	var K, g, r i
	var c, L, N, O, P, s, d, t, w, x, y, z, Q, R, S j
	A = m.G0
	f = A - 16
	m.G0 = f
	h = m.G1
	k = h + 32
	l = Fn9200(m, l0, f+12, k, h+36, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		return 0
	}
	if l != -1 {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		n = 0
		F = m.G0
		b = F - 64
		m.G0 = b
		o = Fn9135(m, l, n, E, b)
		a = m.M
		if o == n {
			c = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = c
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			*J(p.Add(a, v(u(l1))+16)) = L
			N = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, v(u(l1))+8)) = N
			O = *J(p.Add(a, u(b)))
			*J(p.Add(a, u(l1))) = O
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = c
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			*J(p.Add(a, v(u(l1))+48)) = P
			e = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = e
			*I(p.Add(a, v(u(l1))+84)) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = c
			s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
			d = 1000000000
			t = base.I64_div_u_s(s, d)
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8))) = t
			w = *J(p.Add(a, v(u(b))+48))
			x = base.I64_div_u_s(w, d)
			*J(p.Add(a, v(u(l1))+88)) = x
			y = *J(p.Add(a, v(u(b))+40))
			z = base.I64_div_u_s(y, d)
			*J(p.Add(a, v(u(l1))+72)) = z
			Q = y - z*d
			*U(p.Add(a, v(u(l1))+80)) = u(Q)
			R = w - x*d
			*U(p.Add(a, v(u(l1))+96)) = u(R)
			S = s - t*d
			*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = u(S)
			*I(p.Add(a, base.MemoryEA(m, v(u(l1+140)), 0, 4))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+132)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+124)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 8))) = c
			H = i(*B(p.Add(a, v(u(b))+16)))
			q = (H + -1) & 255
			if 8 < u(q) {
				g = e
			} else {
				K = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 9708300, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4))) = K
				g = e
			}
		} else {
			G = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = o
			g = -1
		}
		m.G0 = b + 64
		r = g
	} else {
		D = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(D+28)), 0, 4))) = 44
		r = -1
	}
	m.G0 = f + 16
	return r
}
func Fn9226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, f, h, k, l, C, D, E, F, b, n, o, G, e, H, q i
	var K, g, r i
	var c, L, N, O, P, s, d, t, w, x, y, z, Q, R, S j
	A = m.G0
	f = A - 16
	m.G0 = f
	h = m.G1
	k = h + 32
	l = Fn9200(m, l0, f+12, k, h+36, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		return 0
	}
	if l != -1 {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		F = m.G0
		b = F - 64
		m.G0 = b
		n = -1
		o = Fn9135(m, l, (l2^n)&1, E, b)
		a = m.M
		if o == 0 {
			c = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = c
			L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			*J(p.Add(a, v(u(l1))+16)) = L
			N = *J(p.Add(a, v(u(b))+8))
			*J(p.Add(a, v(u(l1))+8)) = N
			O = *J(p.Add(a, u(b)))
			*J(p.Add(a, u(l1))) = O
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = c
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			*J(p.Add(a, v(u(l1))+48)) = P
			e = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = e
			*I(p.Add(a, v(u(l1))+84)) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = c
			s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
			d = 1000000000
			t = base.I64_div_u_s(s, d)
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8))) = t
			w = *J(p.Add(a, v(u(b))+48))
			x = base.I64_div_u_s(w, d)
			*J(p.Add(a, v(u(l1))+88)) = x
			y = *J(p.Add(a, v(u(b))+40))
			z = base.I64_div_u_s(y, d)
			*J(p.Add(a, v(u(l1))+72)) = z
			Q = y - z*d
			*U(p.Add(a, v(u(l1))+80)) = u(Q)
			R = w - x*d
			*U(p.Add(a, v(u(l1))+96)) = u(R)
			S = s - t*d
			*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = u(S)
			*I(p.Add(a, base.MemoryEA(m, v(u(l1+140)), 0, 4))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+132)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+124)), 0, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 8))) = c
			H = i(*B(p.Add(a, v(u(b))+16)))
			q = (H + -1) & 255
			if 8 < u(q) {
				g = e
			} else {
				K = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 9708300, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4))) = K
				g = e
			}
		} else {
			G = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = o
			g = n
		}
		m.G0 = b + 64
		r = g
	} else {
		D = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(D+28)), 0, 4))) = 44
		r = -1
	}
	m.G0 = f + 16
	return r
}
func Fn9264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, d i
	if l1 != 0 {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		b = Fn9269(m, e, f, l0)
		a = m.M
		if b != 0 {
			c = b
		} else {
			c = l0
		}
		d = c
	} else {
		d = l0
	}
	return d
}
func Fn9389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, j, e, k, f, l, n, o, q, r i
	c = l0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	if d < 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+376)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if d&1073741823 != j {
		goto a
	}
c:
	e = c & 255
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if e == k {
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+20))
	l = *I(p.Add(a, v(u(l1))+16))
	if f == l {
		goto b
	}
	*I(p.Add(a, v(u(l1))+20)) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(c)
	return e
a:
	q = Fn9390(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return q
b:
	n = Fn9388(m, l1, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
d:
	return 0
}
func Fn9415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, j, e, k, f, l, n, o, q, r i
	c = l0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	if d < 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+376)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if d&1073741823 != j {
		goto a
	}
c:
	e = c & 255
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if e == k {
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+20))
	l = *I(p.Add(a, v(u(l1))+16))
	if f == l {
		goto b
	}
	*I(p.Add(a, v(u(l1))+20)) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(c)
	return e
a:
	q = Fn9416(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return q
b:
	n = Fn9388(m, l1, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
d:
	return 0
}
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	b = d - 144
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l0
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = -1
	c = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	e = *I(p.Add(a, v(u(c))+40))
	f = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = base.I64_extend_i32_s(e - f)
	g = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+100)) = g
	o = Fn9436(m, b+8, l2, 1, j(-9223372036854775807-1))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if l1 == 0 {
	} else {
		k = *I(p.Add(a, v(u(b))+12))
		l = *I(p.Add(a, v(u(b))+48))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0 + (k - l) + n
	}
	m.G0 = b + 144
	return o
}
func Fn9907(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, h, k, l, n, c, o, q, r, s, d, t, w i
	var x i
	var y, z, A j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 161, 1))))
	if e != 1 {
		goto b
	}
	f = i(*B(p.Add(a, v(u(l0))+160)))
	if f&1 == 0 {
		goto c
	}
b:
	g = *I(p.Add(a, v(u(l0))+116))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 192, 4)))
	y = m.T0[k].(func(*base.Module, i) j)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 192, 4)))
	z = m.T0[q].(func(*base.Module, i) j)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 192, 4)))
	A = m.T0[w].(func(*base.Module, i) j)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+152)) = y | z&A
c:
	return
a:
	return
}
func Fn10054(m *base.Module, l0 int32) {
	a := m.M
	var f, c, k, l, n, o, g, d, h, e, q, r, s, t, j i
	_, _ = n, s
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 169, 1))) = b(f)
	c = *I(p.Add(a, v(u(l0))+164))
	if c == f {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	g = 0
	*I(p.Add(a, v(u(l0))+164)) = g
	d = g
c:
	h = l0 + 180 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(h))) = 0
d:
	j = d + 4
	if j != 24 {
		d = j
		goto c
	}
	return
a:
	return
}
func Fn10060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r, s i
	_, _, _, _ = c, k, n, r
	c = Fn9813(m, l2, 40)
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
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if j != 1 {
		goto b
	}
	k = Fn28764(m, l2, 71404, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = Fn28764(m, l2, 1476495, 5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn12017(m, l0, l1, l2, 1, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28764(m, l2, 1464094, 2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn10166(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, l, n, c, o, q, r, s, t, d i
	var w, x, y, z i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14836432, 4)))
	if f == g {
		return 1
	}
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 2 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 12 {
		return 0
	}
b:
	t = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 724, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
a:
	return 0
}
func Fn10909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, b i
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != g {
		b = c
		goto b
	}
	j = Fn16375(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if u(j) < u(o) {
		b = c
		goto b
	}
	r = Fn16374(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if u(r) < 256 {
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 124, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 256 {
		b = c
		goto b
	}
c:
	z = Fn10910(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
b:
	return b
a:
	return 0
}
func Fn10939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, h, j, e, k, l, f, n, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if d != 1 {
		j = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
		e = j
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		e = h
	}
	k = *I(p.Add(a, v(u(l0))+144))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if l != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l2))+12)) = f
		*B(p.Add(a, v(u(l2))+16)) = b(f)
		n = *I(p.Add(a, u(l2)))
		Fn9058(m, n)
		a = m.M
	}
	g = 0
	*B(p.Add(a, v(u(l2))+16)) = b(g)
	*I(p.Add(a, v(u(l2))+12)) = g
	*I(p.Add(a, v(u(l2))+4)) = e
	*I(p.Add(a, v(u(l2))+8)) = k
	*I(p.Add(a, u(l2))) = c + d
	return l2
}
func Fn11056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, b, d, h, j, k, l, n, o, q, r, s, t, e, w i
	var f, x i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g == 0 {
		return 1
	}
	c = 0
	b = c
	d = c
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	e = m.T0[t].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, j, l, o, r, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	f = d + 1
	x = *I(p.Add(a, u(l1)))
	if u(f) < u(x) {
		b = b + 4
		d = f
		goto a
	}
c:
	return base.B2i32(e == 0)
b:
	return 0
}
func Fn11061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, k, l, d, n, o, q, r, s, t, b i
	var e j
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != k {
		b = c
		goto b
	}
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if base.I32_wrap_i64(j(v(e&32)>>5)) != i(u(d&32)>>5) {
		b = c
		goto b
	}
	if base.I32_wrap_i64(j(v(e&512)>>9)) != i(u(d&512)>>9) {
		b = c
		goto b
	}
	n = Fn16375(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = base.B2i32(n == s)
b:
	return b
a:
	return 0
}
func Fn11068(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, c, f, l, d, n, o, q, r, g, h, s, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if e == 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+4))
		base.MemoryFill(m, k, i(0), e)
	}
	c = *I(p.Add(a, v(u(l0))+144))
	if c == 0 {
	} else {
		f = *I(p.Add(a, v(u(l0))+152))
		if f == 0 {
		} else {
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			d = -1
			n = i(*B(p.Add(a, v(u(l0))+148)))
			o = l & i(j(i(j(d<<(uint(f)%32))^j(d))<<(uint(n)%32))^j(d))
			*B(p.Add(a, u(c))) = b(o)
			q = *I(p.Add(a, v(u(l0))+152))
			r = i(*B(p.Add(a, v(u(l0))+148)))
			g = q + r
			if u(g) < 9 {
			} else {
				h = *I(p.Add(a, v(u(l0))+144))
				s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
				t = s & (i(-1) << (uint(g+-8) % 32))
				*B(p.Add(a, v(u(h))+1)) = b(t)
			}
		}
	}
	return 0
}
func Fn12068(m *base.Module, l0 int32) float64 {
	c := m.M
	var e, g, a, h, j, k, l, n i
	var o, f d
	_ = l
	e = 0
	g = m.G0
	a = g - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = e
	*I(p.Add(c, v(u(a))+16)) = 9
	*B(p.Add(c, v(u(a))+20)) = b(e)
	*J(p.Add(c, v(u(a))+8)) = 1
	*I(p.Add(c, v(u(a))+24)) = a + 28
	h = Fn12067(m, l0, a+8)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if k != 0 {
		f = d(0)
		goto b
	}
	l = Fn52025(m, h, a)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *D(p.Add(c, u(a)))
	f = o
b:
	m.G0 = a + 64
	return f
a:
	return d(0)
}
func Fn12173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, d, F, G, H, n, q, K, L, N, r, s, O, P, h, o i
	var t, Q, f, l, R, w, S, x, y, c, e, z i
	var g, A, T, C, D j
	E = m.G0
	d = E - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	F = Fn12171(m, l0, d+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if F != 0 {
		z = 1
		goto e
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	g = *J(p.Add(a, v(u(d))+8))
	switch H + -7 {
	case 0, 5:
		goto f
	default:
	case 3:
		goto g
	case 4:
		goto h
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = -1
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if K|L != 0 {
		r = 1
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	r = base.B2i32(N != 0)
i:
	if r == 0 {
		goto j
	}
	if l2&17 == 1 {
		goto k
	}
	s = 32
	O = *I(p.Add(a, v(u(l1))+4))
	if O == 0 {
		c = s
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if P == 0 {
		c = s
		goto a
	}
k:
	h = 0
	if l2&64 != 0 {
		e = h
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+4))
	if o == 0 {
		e = h
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[2]))), 0, 1))))
	if u(t) <= u(Q) {
		e = h
		goto b
	}
	f = 2
	if o != f {
		c = f
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	if l&3 != 0 {
		c = f
		goto a
	}
	R = base.I32_rem_u_s(l, i(100))
	if R != 0 {
		x = 1
		goto l
	}
	w = 0
	S = base.I32_rem_u_s(l, i(400))
	x = base.B2i32(l != w) & base.B2i32(S == w)
l:
	if t != 29 {
		c = f
		goto a
	}
	if x == 0 {
		c = f
		goto a
	}
	e = h
b:
	z = e
e:
	m.G0 = d + 16
	return z
d:
	return 0
f:
	Fn65700(m, l1, g)
	a = m.M
	goto c
g:
	Fn65700(m, l1, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 0
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	*I(p.Add(a, v(u(l1))+8)) = 0
	*J(p.Add(a, u(l1))) = 0
	A = 63
	T = j(v(g) >> (uint(A) % 64))
	*B(p.Add(a, v(u(l1))+28)) = b(T)
	C = g >> (uint(A) % 64)
	D = g ^ C - C
	*I(p.Add(a, v(u(l1))+24)) = base.I32_wrap_i64(D) & 16777215
	n = base.I32_wrap_i64(j(v(D) >> 24))
	q = 63
	*I(p.Add(a, v(u(l1))+20)) = n & q
	*I(p.Add(a, v(u(l1))+16)) = i(u(n)>>6) & q
	*I(p.Add(a, v(u(l1))+12)) = i(u(n)>>12) & 1023
	goto c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = c
	e = 1
	goto b
j:
	y = 0
	if l2&32 == y {
		e = y
		goto b
	}
	c = 8
	goto a
}
func Fn12207(m *base.Module, l0 int32) {
	a := m.M
	var o, g, h, j, e, k, q, c, l, r, d, s, t, f, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if g == 0 {
		} else {
			h = 0
			j = g
			e = h
			k = h
			for {
				q = *I(p.Add(a, v(u(l0))+4))
				c = q + e
				l = c + 16
				r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
				if r != 1 {
					f = j
				} else {
					d = 0
					*B(p.Add(a, u(l))) = b(d)
					*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					Fn9058(m, s)
					a = m.M
					*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = d
					*I(p.Add(a, u(c))) = d
					t = *I(p.Add(a, v(u(l0))+8))
					f = t
				}
				n = k + 1
				if u(n) < u(f) {
					j = f
					e = e + 20
					k = n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn12216(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, j, k, l, n, o, q, c, e i
	var r, f, g d
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 69, 1))) = b(h)
	j = Fn12214(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return d(0)
	}
	if j == 0 {
		l = *I(p.Add(a, u(l0)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
		r = m.T0[n].(func(*base.Module, i, i, i, i) d)(m, l0+40, l0+8, l0+69, l0+68)
		a = m.M
		o = i(*B(p.Add(a, v(u(l0))+69)))
		q = i(*B(p.Add(a, v(u(l0))+68)))
		c = o | q&255
		if c != 0 {
			f = d(0)
		} else {
			f = r
		}
		e = base.B2i32(c != 0)
		g = f
	} else {
		e = 1
		g = d(0)
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(e)
	return g
}
func Fn12948(m *base.Module, l0 int32) {
	a := m.M
	var d, b, f, g, c, e, h, k, l, n, o, q, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == f {
		j = b
		goto b
	}
	g = f
c:
	c = g + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	*I(p.Add(a, u(c))) = h
	if e == h {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	if c != b {
		g = c
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	j = q
b:
	*I(p.Add(a, v(u(d))+4)) = b
	Fn9058(m, j)
	a = m.M
a:
	return
e:
	return
}
func Fn12969(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, k, l, n, o i
	var e, q j
	f = m.G0
	b = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, base.I32_wrap_i64(e))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = k
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn12976(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, k, l, n, o i
	var e, q j
	f = m.G0
	b = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, base.I32_wrap_i64(e))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = k
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn12979(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, k, l, n, o i
	var e, q j
	f = m.G0
	b = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, base.I32_wrap_i64(e))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = k
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn13057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, k, l, n, o, q, r, d, e, s, t, w, x, b i
	var f j
	if l0 == l1 {
		return 1
	}
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k != q {
		b = c
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == 0 {
		b = c
		goto b
	}
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))))
	if f == 0 {
		b = c
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, e, d, base.I32_wrap_i64(f))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = base.B2i32(w == 0)
b:
	return b
a:
	return 0
}
func Fn13095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, C, D, n, E, F, G, K, L, N, O, P, Q, R, e, S i
	var f, o, d, q, T, g, r, k, V, W, X i
	var s, c, t, w, x, l, y, z j
	_, _, _ = E, G, O
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = *I(p.Add(a, v(u(l2))+4))
	n = C + D + 8
	if u(n) <= u(A) {
		goto b
	}
	E = Fn28751(m, l2, n, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	s = *J(p.Add(a, v(u(l0))+112))
	G = Fn28764(m, l2, base.I32_wrap_i64(s), base.I32_wrap_i64(j(v(s)>>32)))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 952, 1))))
	if N != 0 {
		goto c
	}
	O = Fn9813(m, l2, 64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))))
	Q = *I(p.Add(a, u(l2)))
	R = *I(p.Add(a, v(u(l2))+4))
	e = Q + R
	S = m.G0
	f = S - 16
	m.G0 = f
	if !(-1 < c) {
	}
	o = Fn65655(m, f+15, c)
	a = m.M
	d = e + o
	if o&1 != 0 {
		goto d
	}
	g = d
	x = c
e:
	if u(g) <= u(e) {
		goto f
	}
	r = g
	l = x
g:
	k = r + -2
	y = 100
	z = base.I64_div_u_s(l, y)
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(l-z*y)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(V)
	if u(e) < u(k) {
		r = k
		l = z
		goto g
	}
f:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(W)
	m.G0 = f + 16
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - X
c:
	return
a:
	return
d:
	q = d + -1
	t = 10
	w = base.I64_div_u_s(c, t)
	T = base.I32_wrap_i64(c-w*t) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(T)
	g = q
	x = w
	goto e
}
func Fn13137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, k, l, f, n, g, o, h, q, r, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e == 0 {
		goto c
	}
	d = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	f = k & l
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(f != d))
	if f == d {
		goto a
	}
	j = d
d:
	return j
b:
	return 0
a:
	q = Fn11016(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	j = q
	goto d
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if n != 1 {
		goto f
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g == 0 {
		goto a
	}
	goto b
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto b
	}
	goto a
e:
	return 0
}
func Fn13139(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, k, l, e, f, n, g, o, h, q, r, s i
	var t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = k & l
	f = 0
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(e != f))
	if e == f {
		goto a
	}
b:
	return 0
a:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	t = m.T0[r].(func(*base.Module, i) j)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return t
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if n != 1 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		goto b
	}
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn13140(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, k, l, e, f, n, g, o, h, q, r, s i
	var t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = k & l
	f = 0
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(e != f))
	if e == f {
		goto a
	}
b:
	return 0
a:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	t = m.T0[r].(func(*base.Module, i) j)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return t
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if n != 1 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		goto b
	}
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn13141(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, k, l, e, f, n, g, o, h, q, r, s i
	var t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = k & l
	f = 0
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(e != f))
	if e == f {
		goto a
	}
b:
	return 0
a:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	t = m.T0[r].(func(*base.Module, i) j)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return t
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if n != 1 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		goto b
	}
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn13142(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, k, l, e, f, n, g, o, h, q, r, s i
	var t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = k & l
	f = 0
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(e != f))
	if e == f {
		goto a
	}
b:
	return 0
a:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	t = m.T0[r].(func(*base.Module, i) j)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return t
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if n != 1 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		goto b
	}
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn13143(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, k, l, e, f, n, g, o, h, q, r, s i
	var t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = k & l
	f = 0
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(e != f))
	if e == f {
		goto a
	}
b:
	return 0
a:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	t = m.T0[r].(func(*base.Module, i) j)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return t
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if n != 1 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		goto b
	}
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn13284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, d, c, q, f, g, r, s, t, w, x, h, y, z, A, C i
	var D i
	var e, k, E, l, n j
	_, _, _, _ = r, w, z, C
	o = m.G0
	d = o - 96
	m.G0 = d
	c = d + 8
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	switch q + -7 {
	case 0, 5:
		goto c
	default:
	case 3:
		goto d
	case 4:
		goto e
	}
	base.MemoryFill(m, c, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = -1
b:
	r = Fn28764(m, l2, 1498852, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(l0))+104)))
	w = Fn65686(m, d+8, d+48, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = d + 48
	y = Fn9478(m, h)
	a = m.M
	z = Fn28764(m, l2, h, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn9813(m, l2, 39)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = d + 96
	return
c:
	Fn65700(m, c, e)
	a = m.M
	goto b
d:
	Fn65700(m, c, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 2
	*I(p.Add(a, v(u(c))+8)) = 0
	*J(p.Add(a, u(c))) = 0
	k = 63
	E = j(v(e) >> (uint(k) % 64))
	*B(p.Add(a, v(u(c))+28)) = b(E)
	l = e >> (uint(k) % 64)
	n = e ^ l - l
	*I(p.Add(a, v(u(c))+24)) = base.I32_wrap_i64(n) & 16777215
	f = base.I32_wrap_i64(j(v(n) >> 24))
	g = 63
	*I(p.Add(a, v(u(c))+20)) = f & g
	*I(p.Add(a, v(u(c))+16)) = i(u(f)>>6) & g
	*I(p.Add(a, v(u(c))+12)) = i(u(f)>>12) & 1023
	goto b
a:
	return
}
func Fn13292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, o, f, q, r, e, s, g, t, w, x, y, z, k, A i
	var C, D, c, l, E j
	d = 0
	n = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = C
	o = 12
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = D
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
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	*I(p.Add(a, u(l0))) = 9923272
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn13290(m, l0, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		y = i(m.ExcTag)
		E = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if z != 1 {
		} else {
			k = 0
			*I(p.Add(a, v(u(l0))+36)) = k
			*B(p.Add(a, v(u(l0))+40)) = b(k)
			A = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, A)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(y)
			m.ExcVals[0] = v(E)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn13350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, l, n, o, q, d, r, e, s, t, w i
	var x, y, z, A, B, b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 13 {
		b = c
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 664, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		b = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 280, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 280, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = base.B2i32(w == A)
b:
	return b
a:
	return 0
}
func Fn13432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, ak, bb, bc, bd, be, bf, bg, c, C, bh, bi, N, bj, al, am i
	var q, O, h, d, bk, an, bl, ao, n, e, ap, w, r, f, P, Q i
	var g, aq, ar, R, as, S, at, T, bm, bn, au, av, aw, ax, ay, bo i
	var j, az, l, aA, U, aB, V, bp, aC, aD, W, bq, aE, x, aF, br i
	var X, Y, bs, o, aG, Z, aH, aI, aJ, aK, aL, aM, aN, aa, s, D i
	var bt, aO, aP, aQ, bu, ab, aR, aS, aT, aU, ac, y, aV, bv, ad, ae i
	var E, aW, af, aX, ag, ah, bw, F, aY, ai, aZ, a0, a1, a2, a3, a4 i
	var aj, z, A, t, a5, a6, bx, by, a7, a8, G, H, K, bz, bA, a9 i
	var bB, bC, L i
	_, _, _, _ = bt, bu, bz, bB
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if ba != 0 {
		goto o
	}
	ak = 0
	bb = *I(p.Add(a, u(l0)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 672, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto e
	}
	if bd == 0 {
		L = ak
		goto f
	}
	bf = i(*B(p.Add(a, v(u(l0))+106)))
	if bf&1 == 0 {
		goto k
	}
	L = ak
f:
	return L
k:
	c = l0 + 144
	C = i(*B(p.Add(a, v(u(l0))+104)))
	if C < 1 {
		goto p
	}
	bh = base.I32_div_u_s(C+8, i(9))
	N = bh
q:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	al = 8
	am = 9
	q = base.I32_div_s(bj+al, am)
	O = *I(p.Add(a, u(c)))
	h = base.I32_div_s(O+al, am)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch i(2) {
	case 0:
		goto r
	case 1, 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
		n = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ap = d - h
	w = h + N
	r = base.B2i32(d < w)
	if d < w {
		goto v
	}
	f = C
w:
	if -1 < f+O {
		goto x
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = P
	*B(p.Add(a, v(u(c))+12)) = b(P)
	*J(p.Add(a, u(c))) = 1
	K = P
g:
	bz = Fn28811(m, c, 30, K)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	a9 = 0
	bB = Fn28812(m, 30, c, a9, a9, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto e
	}
	L = l1
	goto f
o:
	bg = i(*B(p.Add(a, v(u(l0))+106)))
	if bg != 0 {
		L = 0
		goto f
	}
	goto k
e:
	return 0
p:
	bi = base.I32_div_s(C+1, i(9))
	N = bi
	goto q
r:
	n = 10
	goto b
u:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if bl != 0 {
		goto y
	}
	ao = 10
z:
	n = ao
	goto b
t:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if bk != 0 {
		goto A
	}
	an = 0
B:
	n = an
	goto b
s:
	n = 5
	goto b
A:
	an = 10
	goto B
y:
	ao = 0
	goto z
x:
	Q = *I(p.Add(a, v(u(c))+16))
	if d < w {
		goto C
	}
	g = N
D:
	if c == c {
		av = Q
		goto E
	}
	if g < q {
		goto F
	}
	aq = g
G:
	ar = 2
	R = aq<<(uint(ar)%32) + h<<(uint(ar)%32)
	if R < 1 {
		goto H
	}
	as = R + Q
	S = R + e + -4
I:
	at = -4
	T = as + at
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bm
	if u(Q) < u(T) {
		as = T
		S = S + at
		goto I
	}
H:
	bn = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(bn)
	if d < h {
		goto J
	}
	au = h
K:
	*I(p.Add(a, u(c))) = au * 9
	av = e
E:
	if g <= q {
		goto L
	}
	if d < w {
		goto M
	}
	aw = w
N:
	ax = (aw - (h + q)) << 2
	if ax == 0 {
		G = r
		H = f
		goto h
	}
	ay = 2
	base.MemoryFill(m, e+h<<(uint(ay)%32)+q<<(uint(ay)%32), i(0), ax)
	G = r
	H = f
h:
	*I(p.Add(a, v(u(c))+4)) = H
	K = G
	goto g
v:
	f = ap * 9
	goto w
C:
	g = ap
	goto D
F:
	aq = q
	goto G
J:
	au = d
	goto K
L:
	bo = *I(p.Add(a, v(u(c))+4))
	if bo <= f {
		G = r
		H = f
		goto h
	}
	j = g + h
	az = j<<2 + -4
	l = e + az
	aA = g * 9
	if f != aA {
		goto O
	}
	U = av + az
	if n == 5 {
		goto P
	}
	if n != 0 {
		goto c
	}
	aB = q - g
	if aB < 1 {
		goto c
	}
	V = U + aB<<2
Q:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if bp != 0 {
		goto i
	}
	aC = V + -4
	if u(aC) <= u(U) {
		goto c
	}
	V = aC
	goto Q
M:
	aw = d
	goto N
d:
	if q <= g {
		goto j
	}
	if u(O+16) < 17 {
		goto R
	}
	aG = j
S:
	if f != 0 {
		goto T
	}
	Z = aG
U:
	if d <= Z {
		goto j
	}
	aH = 2
	aI = Z << (uint(aH) % 32)
	aJ = e + aI
	aK = aJ + 4
	aL = d<<(uint(aH)%32) + e
	if u(aL) < u(aK) {
		goto V
	}
	aM = aL
W:
	aN = (e^-1-aI+aM)&-4 + 4
	if aN == 0 {
		goto j
	}
	base.MemoryFill(m, aJ, i(0), aN)
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if 999999999 < aa {
		goto X
	}
	if aa != 0 {
		z = o
		A = r
		t = f
		goto a
	}
	ag = o
Y:
	if ag == e {
		goto Z
	}
	ah = ag + -4
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bw != 0 {
		z = ah
		A = r
		t = f
		goto a
	}
	ag = ah
	goto Y
aa:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = bs + 1
	o = l
	goto d
i:
	if 1 <= j {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 1000000000
	o = l + 4
	goto d
O:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u((aA+(f^-1))<<2+i(k[3]))), 0, 4)))
	x = base.I32_div_s(bq, aE)
	aF = 10
	br = base.I32_div_s(x, aF)
	X = x - br*aF
	if n < X {
		goto ab
	}
	if n != 5 {
		Y = x
		goto l
	}
	if X != 5 {
		Y = x
		goto l
	}
ab:
	Y = x + 10
l:
	*I(p.Add(a, u(l))) = (Y - X) * aE
	o = l
	goto d
c:
	if g != 0-h {
		o = l
		goto d
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = W
	*B(p.Add(a, v(u(c))+12)) = b(W)
	*J(p.Add(a, u(c))) = 1
	K = W
	goto g
P:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if 599999999 < aD {
		goto i
	}
	if 99999999 < u(aD+-500000000) {
		goto c
	}
	goto i
R:
	aG = 1
	goto S
T:
	Z = j
	goto U
V:
	aM = aK
	goto W
a:
	a5 = *I(p.Add(a, u(c)))
	a6 = base.I32_rem_s(a5, i(9))
	if a6 == 0 {
		goto m
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(a6<<2+i(k[3]))), 0, 4)))
	if bx < by {
		goto m
	}
	*I(p.Add(a, u(c))) = a5 + 1
m:
	a7 = 0
	if a7 < t {
		goto ac
	}
	a8 = a7
ad:
	G = A
	H = a8
	goto h
X:
	*I(p.Add(a, u(o))) = aa + -1000000000
	s = o + -4
ae:
	if u(s) < u(e) {
		goto af
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bt = base.B2i32(999999998 < D)
	if 999999998 < D {
		goto ag
	}
	aO = 1
ah:
	*I(p.Add(a, u(s))) = aO + D
	if 999999998 < D {
		s = s + -4
		goto ae
	}
	z = s + 0
	A = r
	t = f
	goto a
af:
	aP = h << 2
	aQ = g + -1
	bu = base.B2i32(j < d)
	if j < d {
		goto ai
	}
	ab = aQ
aj:
	aR = 0
	if aR < ab {
		goto ak
	}
	aS = aR
al:
	aT = aS << 2
	aU = e + aP + aT
	if j < d {
		goto am
	}
	ac = 1
an:
	if 1 <= aT+aP {
		goto ao
	}
	E = aU
	aW = ac
ap:
	if j < d {
		goto aq
	}
	af = aQ * 9
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 1
	aX = *I(p.Add(a, u(c)))
	if aX < d*9 {
		goto as
	}
	z = E
	A = 2
	t = af
	goto a
ag:
	aO = -999999999
	goto ah
ai:
	ab = g
	goto aj
ak:
	aS = ab
	goto al
am:
	ac = r
	goto an
ao:
	y = aU
	aV = ac
at:
	if u(e+d<<2) <= u(y) {
		ad = 2
		goto au
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = bv
	ad = aV
au:
	ae = y + -4
	if u(e) < u(ae) {
		y = ae
		aV = ad
		goto at
	}
	E = ae
	aW = ad
	goto ap
aq:
	af = f
	goto ar
as:
	*I(p.Add(a, u(c))) = aX + 1
	z = E
	A = aW
	t = af
	goto a
Z:
	F = 0
	*B(p.Add(a, v(u(c))+12)) = b(F)
	*I(p.Add(a, u(c))) = 1
	if F < f {
		goto av
	}
	aY = F
aw:
	*I(p.Add(a, v(u(c))+4)) = aY
	if g < 0 {
		aj = F
		goto n
	}
	ai = 0
	aZ = 2
	a0 = j << (uint(aZ) % 32)
	a1 = h << (uint(aZ) % 32)
	a2 = a0 - a1
	if u(e-a1+a0) < u(a2) {
		goto ax
	}
	a3 = a2
ay:
	a4 = a3 + 4
	if a4 == 0 {
		aj = ai
		goto n
	}
	base.MemoryFill(m, e, i(0), a4)
	aj = ai
n:
	K = aj
	goto g
av:
	aY = f
	goto aw
ax:
	a3 = ai
	goto ay
ac:
	a8 = t
	goto ad
}
func Fn13443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, c, d, j, f, k, l, n, o, q, r, s, g, t, w i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = l1
	if l1 == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if h == 0 {
		goto c
	}
	e = 0
	c = e
	d = e
d:
	j = *I(p.Add(a, v(u(l0))+144))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j+c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 536, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 668, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, f, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = d + 1
	t = *I(p.Add(a, v(u(l0))+148))
	if u(g) < u(t) {
		c = c + 4
		d = g
		goto d
	}
c:
	return
b:
	w = 1
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	return
a:
	return
}
func Fn13754(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, h, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+284)) = 0
	}
	f = i(*B(p.Add(a, v(u(l0))+132)))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+128)) = c
		*B(p.Add(a, v(u(l0))+132)) = b(c)
		g = *I(p.Add(a, v(u(l0))+116))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+116)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, v(u(l0))+40)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn13805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	_ = q
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c == 0 {
		goto d
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&e != 0 {
		goto a
	}
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	return
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1701, 1))) = b(l)
	n = *I(p.Add(a, u(l2)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 136, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	return
d:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if f != 1 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	if g == 0 {
		goto b
	}
	goto a
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1690, 1))))
	if j != 1 {
		goto b
	}
	goto a
c:
	return
}
func Fn13881(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, k, d, l, n, e, o, q, f, r i
	var g, s j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if k == 11 {
		goto b
	}
	d = 136
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h+d)), 0, 4)))
	g = m.T0[l].(func(*base.Module, i) j)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	o = *I(p.Add(a, v(u(l0))+4))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	if q != 1 {
		goto e
	}
	if e&1 != 0 {
		goto a
	}
	f = 1
	*B(p.Add(a, v(u(l0))+8)) = b(f)
	return f
b:
	d = 140
	goto c
d:
	return 0
a:
	return 0
e:
	if e&1 != 0 {
		goto f
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if g == s {
		goto a
	}
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	r = 0
	*B(p.Add(a, v(u(l0))+8)) = b(r)
	return 1
}
func Fn13920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, g, h, k i
	var l j
	d = m.G0
	c = d - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(f)
	*I(p.Add(a, v(u(c))+8)) = c + 15
	*I(p.Add(a, v(u(c))+4)) = c
	Fn13921(m, l2, c+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		l = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if k == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+8)) = 0
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(l)
			m.ExcPending = 1
		}
		return
	}
	m.G0 = c + 16
	return
}
func Fn14586(m *base.Module, l0 float64, l1 int32) {
	c := m.M
	var f, g d
	var e, a, h, i, k, l, n, o, q j
	f = d(0)
	if base.F64_eq(l0, f) != 0 {
		g = f
	} else {
		g = l0
	}
	e = base.I64_reinterpret_f64(g)
	a = e>>63 ^ e
	*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 7, 1))) = b(a)
	h = j(v(a) >> 8)
	*B(p.Add(c, v(u(l1))+6)) = b(h)
	i = j(v(a) >> 48)
	*B(p.Add(c, v(u(l1))+1)) = b(i)
	k = j(v(a) >> 16)
	*B(p.Add(c, v(u(l1))+5)) = b(k)
	l = j(v(a) >> 40)
	*B(p.Add(c, v(u(l1))+2)) = b(l)
	n = j(v(a) >> 24)
	*B(p.Add(c, v(u(l1))+4)) = b(n)
	o = j(v(a) >> 32)
	*B(p.Add(c, v(u(l1))+3)) = b(o)
	q = j(v(a|(e^-1)&j(-9223372036854775807-1)) >> 56)
	*B(p.Add(c, u(l1))) = b(q)
	return
}
func Fn14615(m *base.Module, l0 int32) {
	a := m.M
	var d, c, h, j, k, l, e, n, o, f, g, q i
	_ = k
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = d
	if c == d {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if e == 0 {
		goto c
	}
	Fn52066(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+96))
	Fn9058(m, o)
	a = m.M
	*I(p.Add(a, v(u(l0))+96)) = 0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	g = 0
	*I(p.Add(a, v(u(l0))+104)) = g
	if f == g {
		goto d
	}
	Fn9058(m, f)
	a = m.M
d:
	q = 0
	*B(p.Add(a, v(u(l0))+100)) = b(q)
	return
a:
	return
}
func Fn14616(m *base.Module, l0 int32) {
	a := m.M
	var c, b, f, g, d, h, j, k, n, e, l, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		if b == f {
			e = b
			l = c
		} else {
			g = f
			for {
				d = g + -4
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				j = 0
				*I(p.Add(a, u(d))) = j
				if h == j {
				} else {
					Fn9058(m, h)
					a = m.M
				}
				if d != b {
					g = d
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(l0)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			e = n
			l = k
		}
		*I(p.Add(a, v(u(c))+4)) = b
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		Fn9018(m, e, o-e)
		a = m.M
	}
	return
}
func Fn14779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64) {
	a := m.M
	var g, h, k, c, l, n, o, e i
	var q, f, r, s d
	var b j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	q = m.T0[h].(func(*base.Module, i, i, d) d)(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1820, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = Fn14777(m, n, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
		e = *I(p.Add(a, v(u(c))+1816))
		r = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		*D(p.Add(a, u(l0))) = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(f, r), base.F64_mul(base.F64_sub(d(1), f), s))), d(0))
		return
	}
a:
	return
}
func Fn14796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n i
	var o j
	_ = o
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = Fn14784(m, e, l1, l2, l3, b+8, b+12, l6)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, u(l5))))
	if g&64 != 0 {
		goto b
	}
	h = Fn14797(m, l0, l1, base.I64_extend_i32_u(l3), l5, l4, l6)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
b:
	l = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l5))) = l
	n = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = n
c:
	m.G0 = b + 16
	return 0
a:
	return 0
}
func Fn14971(m *base.Module) {
	a := m.M
	var b, f, g, c, h, l, n, o i
	var d, e j
	_, _, _ = f, h, n
	b = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17821000, 8))) = d
	*J(p.Add(a, k[4])) = d
	*I(p.Add(a, base.MemoryEA(m, 0, 17821008, 4))) = b
	f = Fn9255(m, 8493, b, 1024)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17821068, 8))) = e
	*J(p.Add(a, k[5])) = e
	*I(p.Add(a, base.MemoryEA(m, 0, 17821076, 4))) = c
	h = Fn9255(m, 8494, c, 1024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 8495, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn14999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, j, f, k, l, n, o, g, h, q, r, s, t i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 492, 4)))
	if c == 0 {
		goto c
	}
	b = c
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == l0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+20))
	if 1 < u(j+-1) {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	h = *I(p.Add(a, v(u(b))+24))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 124, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	m.T0[t].(func(*base.Module, i, i, i))(m, g, q, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	if d != 0 {
		b = d
		goto d
	}
c:
	return
b:
	return
}
func Fn15205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, d, k, q, r, l, e, c, f, s, E, t, F, w, x, j i
	var g, y, G, H, h, K, z, L, N, n, o, O, P, A, C i
	_ = P
	D = m.G0
	d = D - 16
	m.G0 = d
	k = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto c
	}
	j = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if y != 0 {
		A = y
		C = 0
		goto d
	}
	Fn15352(m, d, l1, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = H
	*I(p.Add(a, u(g))) = h
	K = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if z == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = z
f:
	L = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, L, h)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = N + 1
	n = 0
	*I(p.Add(a, u(d))) = n
	o = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = n
	if o == n {
		goto g
	}
	O = i(*B(p.Add(a, v(u(d))+8)))
	if O != 1 {
		goto h
	}
	P = Fn15513(m, o+16)
	a = m.M
h:
	Fn9018(m, o, 52)
	a = m.M
g:
	A = h
	C = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(C)
	*I(p.Add(a, u(l0))) = A
	m.G0 = d + 16
	return
c:
	r = l2 + 24
	e = k
	f = q
	l = e
	c = f
b:
	s = c + 40
	E = Fn15126(m, r, s)
	a = m.M
	if -1 < base.I32_extend8_s(E) {
		goto i
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t != 0 {
		e = c
		f = t
		l = e
		c = f
		goto b
	}
	j = c
	g = c
	goto a
j:
	j = c
	g = w
	goto a
i:
	F = Fn15126(m, s, r)
	a = m.M
	if -1 < base.I32_extend8_s(F) {
		j = c
		g = l
		goto a
	}
	w = c + 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if x != 0 {
		e = w
		f = x
		l = e
		c = f
		goto b
	}
	goto j
e:
	return
}
func Fn15330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, c, e, t, w, x, L, N, y, h, j, O, P, k, l, n i
	var Q, o, z, f, A, R, S, C, q, D, r, T, s, U, V, d i
	var E, W, X, g, Y, F, Z, aa, ab, G, H i
	K = m.G0
	c = K - 32
	m.G0 = c
	e = c + 28
	t = c + 24
	w = l1 + 4
	if l2 == w {
		goto c
	}
	x = l2 + 16
	L = Fn15126(m, l3, x)
	a = m.M
	if -1 < base.I32_extend8_s(L) {
		goto d
	}
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == N {
		s = l2
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if y != 0 {
		goto f
	}
	h = l2
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h == O {
		h = j
		goto g
	}
	r = j
h:
	T = Fn15126(m, r+16, l3)
	a = m.M
	if -1 < base.I32_extend8_s(T) {
		goto b
	}
	s = r
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if U != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = l2
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if E != 0 {
		G = E
		H = 0
		goto j
	}
	Fn15121(m, c+12, l1, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	g = *I(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = X
	*I(p.Add(a, u(d))) = g
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if F == 0 {
		goto l
	}
	*I(p.Add(a, u(l1))) = F
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, Z, g)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = aa + 1
	ab = *I(p.Add(a, v(u(c))+12))
	G = ab
	H = 1
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(H)
	*I(p.Add(a, u(l0))) = G
	m.G0 = c + 32
	return
b:
	V = Fn15332(m, l1, e, l3)
	a = m.M
	d = V
	goto a
f:
	q = y
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if D != 0 {
		q = D
		goto m
	}
	r = q
	goto h
d:
	P = Fn15126(m, x, l3)
	a = m.M
	if -1 < base.I32_extend8_s(P) {
		goto n
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if k != 0 {
		goto o
	}
	l = l2
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != Q {
		l = n
		goto p
	}
	f = n
q:
	A = l2 + 4
	if f == w {
		C = k
		goto r
	}
	R = Fn15126(m, l3, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(R) {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = S
r:
	if C != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = A
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = t
	goto a
o:
	o = k
t:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if z != 0 {
		o = z
		goto t
	}
	f = o
	goto q
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	d = f
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = s
	d = s + 4
	goto a
k:
	return
}
func Fn15478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, d, b, e, h, k, l, n, o, f i
	var q j
	c = 0
	g = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = c
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if d == c {
		goto a
	}
	b = l1 + 1
	e = d
b:
	Fn7959(m, l0, base.I32_extend8_s(e))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if f != 0 {
		b = b + 1
		e = f
		goto b
	}
a:
	return
c:
	k = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	return
}
func Fn15517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, d, j, c, l, f, n, g, o, q i
	_ = l
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l1 == 0 {
		goto a
	}
	if e != l0+3384 {
		goto b
	}
a:
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17821784, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, 0, 17821795, 1))))
	l = base.B2i32(c < d)
	if c < d {
		goto c
	}
	f = 17821784
d:
	n = *I(p.Add(a, k[6]))
	if c < d {
		goto e
	}
	g = c
f:
	Fn15659(m, b+14, e, f, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	base.AtomicStore32_8(m, l0, i(9081), q)
b:
	m.G0 = b + 16
	return
c:
	f = j
	goto d
e:
	g = n
	goto f
g:
	return
}
func Fn15698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var e, c, b, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G j
	e = m.G0
	c = e - 48
	m.G0 = c
	b = Fn15512(m, c+12, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = Fn15694(m, l0, l1, b, l3, l4, l5, l6, l7, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < x {
		goto c
	}
	y = *I(p.Add(a, v(u(b))+24))
	z = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, y, z&2147483647)
	a = m.M
c:
	A = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < A {
		goto d
	}
	B = *I(p.Add(a, v(u(b))+12))
	C = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, B, C&2147483647)
	a = m.M
d:
	D = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < D {
		goto e
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4))) = l8
	*I(p.Add(a, u(d))) = 9968812
	m.G0 = c + 48
	return d
b:
	h = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < k {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+24))
	n = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, l, n&2147483647)
	a = m.M
f:
	o = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < o {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+12))
	r = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, q, r&2147483647)
	a = m.M
g:
	s = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < s {
		goto h
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn15706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, d, k, l, n, c, o, e, q, f, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))))
	if h != 1 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+112))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 840, 4)))
	l = *I(p.Add(a, v(u(d))+836))
	if k == l {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	o = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	e = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	q = *I(p.Add(a, u(l1)))
	if c < 0 {
		goto d
	}
	f = l1
e:
	*I(p.Add(a, v(u(b))+8)) = f
	t = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = t
	r = Fn15650(m, d, b, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = r
a:
	m.G0 = b + 16
	return
b:
	e = n
	goto c
d:
	f = q
	goto e
f:
	return
}
func Fn15973(m *base.Module) {
	a := m.M
	var f, b, g, h, c, j, l, d, n, o, e, q i
	f = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17822448, 4)))
	if b == f {
		goto b
	}
	Fn15954(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	c = *I(p.Add(a, k[8]))
	if c == h {
		goto c
	}
	Fn9018(m, c, 24)
	a = m.M
c:
	j = 0
	*I(p.Add(a, k[8])) = j
b:
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17823772, 4)))
	if d == l {
		goto d
	}
	Fn15954(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	e = *I(p.Add(a, k[7]))
	if e == o {
		goto e
	}
	Fn9018(m, e, 24)
	a = m.M
e:
	q = 0
	*I(p.Add(a, k[7])) = q
d:
	return
a:
	return
}
func Fn15999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, d i
	var k j
	c = 0
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	*J(p.Add(a, u(l0))) = 0
	if l1 == c {
		goto a
	}
	Fn16000(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if l1 == 0 {
		goto c
	}
	base.MemoryFill(m, d, i(0), l1)
c:
	*I(p.Add(a, v(u(l0))+4)) = d + l1
a:
	return l0
b:
	g = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, h-b)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	return 0
}
func Fn16173(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, j, d, f, k, l, n, g, o, h, q, r, s, t, b i
	var w, x, y, z, A, B, C, D, E i
	c = l0 + 56
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == 0 {
		goto a
	}
	j = Fn15674(m, e)
	a = m.M
	Fn9018(m, j, 20)
	a = m.M
a:
	*I(p.Add(a, v(u(c))+4)) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	f = 0
	*I(p.Add(a, v(u(l0))+80)) = f
	if d == f {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
b:
	g = *I(p.Add(a, v(u(c))+4))
	if g == 0 {
		goto d
	}
	o = Fn15674(m, g)
	a = m.M
	Fn9018(m, o, 20)
	a = m.M
d:
	*I(p.Add(a, v(u(c))+4)) = 0
	h = *I(p.Add(a, v(u(c))+4))
	if h == 0 {
		goto e
	}
	q = Fn15674(m, h)
	a = m.M
	Fn9018(m, q, 20)
	a = m.M
e:
	*I(p.Add(a, v(u(c))+4)) = 0
	r = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+44))
	t = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	b = l0 + 8
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, v(u(b))+24))
	y = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	z = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, v(u(b))+12))
	B = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, A, B&2147483647)
	a = m.M
h:
	C = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < C {
		goto i
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
i:
	return l0
c:
	return 0
}
func Fn16349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if d == c {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if e&1 == 0 {
		b = c
		goto a
	}
c:
	f = *I(p.Add(a, v(u(l1))+12))
	if f != 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 168, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 252 {
		goto d
	}
	l = *I(p.Add(a, v(u(l1))+96))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))))
	if l == n {
		b = 1
		goto a
	}
d:
	o = *I(p.Add(a, v(u(l1))+12))
	if o != 0 {
		b = 0
		goto a
	}
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 164, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))))
	b = base.B2i32(s == w)
a:
	return b
b:
	return 0
}
func Fn16351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, d, e, h, f, g, j i
	a = l2
	if 10 < u(a) {
		goto a
	}
	*B(p.Add(c, base.MemoryEA32(m, u(l0), 11, 12))) = b(a)
	f = l0
b:
	g = a + 1
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, f, l1, g)
c:
	return
d:
	Fn11140(m)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if 2147483640 <= u(a) {
		goto d
	}
	d = a | 7
	e = Fn11139(m, l0, d+1, 0)
	c = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(c, base.MemoryEA32(m, u(l0), 8, 12))) = d + -2147483647
		*I(p.Add(c, u(l0))) = e
		*I(p.Add(c, v(u(l0))+4)) = a
		f = e
		goto b
	}
e:
	return
}
func Fn16433(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, j, d, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == e {
			d = b
		} else {
			f = e
			for {
				c = f + -4
				g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				h = 0
				*I(p.Add(a, u(c))) = h
				if g == h {
				} else {
					Fn9058(m, g)
					a = m.M
				}
				if c != b {
					f = c
					continue
				}
				break
				break
			}
			j = *I(p.Add(a, u(l0)))
			d = j
		}
		*I(p.Add(a, v(u(l0))+4)) = b
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, d, k-d)
		a = m.M
		*I(p.Add(a, v(u(l0))+8)) = 0
		*J(p.Add(a, u(l0))) = 0
	}
	return
}
func Fn16566(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, q, r, d, g, e, s, h, t, c, w, k, x, l i
	var f, y j
	n = m.G0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	o = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 1))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = 4561245703459831808
	Fn16584(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
		d = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+4))
		if d == g {
			c = d
		} else {
			e = d
			for {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				Fn9018(m, s, 4096)
				a = m.M
				h = e + 4
				if h != g {
					e = h
					continue
				}
				break
				break
			}
			t = *I(p.Add(a, u(l0)))
			c = t
		}
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			w = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, w-c)
			a = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		return 0
	}
	k = *I(p.Add(a, v(u(l0))+16))
	if k == 0 {
	} else {
		x = *I(p.Add(a, v(u(l0))+20))
		l = x << 3
		if l == 0 {
		} else {
			base.MemoryFill(m, k, i(0), l)
		}
	}
	return l0
}
func Fn16869(m *base.Module, l0 int32) {
	a := m.M
	var j, c, d, k, e, l, b, f, g, n, o, q, r, h i
	_ = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = -1
	*J(p.Add(a, v(u(l0))+216)) = 1
	j = *I(p.Add(a, v(u(l0))+164))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	if d == 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 525, 1))))
	if k != 1 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if e == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+236))
	b = l
	f = e << 2
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	h = f + -4
	if h != 0 {
		b = b + 4
		f = h
		goto b
	}
a:
	return
c:
	return
}
func Fn17446(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, d, k i
	_ = e
	e = Fn17278(m, l0+180)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		h = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	j = i(*B(p.Add(a, v(u(l0))+40)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		k = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17454(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, d, k i
	_ = e
	e = Fn17278(m, l0+184)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		h = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	j = i(*B(p.Add(a, v(u(l0))+40)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		k = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, f, g j
	var b, h, k, o, l, q, r, c i
	d = (base.I64_extend_i32_u(l1) ^ -3750763034362895579) * 1099511628211
	if l3 == 0 {
		g = d
		goto a
	}
	b = l2
	h = l3
	e = d
b:
	n = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = (e ^ n) * 1099511628211
	k = h + -1
	if k != 0 {
		b = b + 1
		h = k
		e = f
		goto b
	}
	g = f
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, v(u(l0))+12))
	if 7 < o-l {
		c = l
		goto c
	}
	Fn17721(m, l0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+12))
	c = r
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+12)) = c + 8
	return 1
d:
	return 0
}
func Fn17727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, n, c, o, q, r j
	var s, t, w, d, k, l, x i
	_ = s
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(e) < v(b) {
		c = e
		goto a
	}
	f = 1
	if b == 0 {
		goto b
	}
	g = j(v(b+f)>>(uint(f)%64)) + b
c:
	s = Fn17735(m, l0, g, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	n = *J(p.Add(a, u(l0)))
	c = n
a:
	*J(p.Add(a, u(l0))) = c + 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = w + base.I32_wrap_i64(c)*24
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = o
	k = 16
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = q
	l = 8
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = r
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))) = h(x)
	return l0
b:
	g = 16
	goto c
d:
	return 0
}
func Fn17740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, d, f, g, b, h, k, l, n, o i
	var q j
	e = m.G0
	c = e - 16
	m.G0 = c
	d = Fn17747(m, c+8, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(d))) = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = b
	*J(p.Add(a, u(l0))) = q
	if b == 0 {
		goto b
	}
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if h != 0 {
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
	Fn7929(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn17782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if c != 1 {
		goto c
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+4))
	if d != e {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l1))+44)))
	if f&1 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = -994
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = g
b:
	*I(p.Add(a, v(u(l1))+40)) = b
	return
a:
	*I(p.Add(a, u(l1))) = -993
	b = 0
	goto b
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if h != 1 {
		goto a
	}
	j = *I(p.Add(a, v(u(l1))+8))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+-1)), 0, 1))))
	switch k + -10 {
	case 0, 3:
	default:
		goto a
	}
	*I(p.Add(a, u(l1))) = -994
	l = *I(p.Add(a, v(u(l0))+4))
	b = l
	goto b
}
func Fn17917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, k, l, n, o i
	var d, q j
	_, _ = k, n
	e = m.G0
	a = e - 32
	m.G0 = a
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = d
	*J(p.Add(b, v(u(a))+8)) = base.I64_extend_i32_s(l2)
	if -1 < l2 {
		goto b
	}
	c = 182
c:
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(c)
	Fn17920(m, l0, l1, a+8, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = a + 32
	return l0
b:
	c = 502
	goto c
d:
	g = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn17561(m, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn18064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, k, l, n, o i
	var d, q j
	_, _ = k, n
	e = m.G0
	a = e - 32
	m.G0 = a
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = d
	*J(p.Add(b, v(u(a))+8)) = base.I64_extend_i32_s(l2)
	if -1 < l2 {
		goto b
	}
	c = 182
c:
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(c)
	Fn17920(m, l0, l1, a+8, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = a + 32
	return l0
b:
	c = 502
	goto c
d:
	g = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn17561(m, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn18091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, f, g j
	var b, h, k, o, l, q, r, c i
	d = (base.I64_extend_i32_u(l1) ^ -3750763034362895579) * 1099511628211
	if l3 == 0 {
		g = d
		goto a
	}
	b = l2
	h = l3
	e = d
b:
	n = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = (e ^ n) * 1099511628211
	k = h + -1
	if k != 0 {
		b = b + 1
		h = k
		e = f
		goto b
	}
	g = f
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, v(u(l0))+12))
	if 7 < o-l {
		c = l
		goto c
	}
	Fn18082(m, l0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+12))
	c = r
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+12)) = c + 8
	return 1
d:
	return 0
}
func Fn18176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, n, o, q, d, e, r, f, g, s, h, t, k i
	var w j
	c = 1
	l = Fn12006(m, l0, l1, 0, c, c, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		k = c
		goto b
	}
	o = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = e
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	*J(p.Add(a, v(u(l0))+48)) = w
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	f = r << 24
	*I(p.Add(a, v(u(l0))+80)) = f
	if f != 0 {
		goto c
	}
	g = 15
d:
	*B(p.Add(a, v(u(l0))+98)) = b(g)
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17903576, 4)))
	h = Fn13858(m, l1+4, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = h
	k = base.B2i32(h == 0)
b:
	return k
a:
	return 0
c:
	g = -5
	goto d
}
func Fn18459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, e, h, c, j, k, l, n i
	d = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if d != 0 {
	} else {
		g = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(g)
		e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
		*I(p.Add(a, v(u(l0))+44)) = e
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
		c = h << 6
		*I(p.Add(a, v(u(l0))+80)) = c
		if 65535 < u(c) {
			if 16777215 < u(c) {
				l = 251
				*B(p.Add(a, v(u(l0))+98)) = b(l)
			} else {
				k = 250
				*B(p.Add(a, v(u(l0))+98)) = b(k)
			}
		} else {
			j = 15
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		}
		n = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(n)
	}
	return d
}
func Fn18743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, e, f, g, h, q, r, s, c, t, d, k, l, n i
	var w, x, y j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != o {
		c = b
		goto a
	}
	e = 1
	f = b << (uint(e) % 32)
	g = 20
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	q = Fn18730(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q != 0 {
		n = e
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+8))
	c = s
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	t = *I(p.Add(a, v(u(l0))+4))
	d = t + c*24
	k = 16
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = w
	l = 8
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	n = 0
e:
	return n
b:
	h = f
	goto c
d:
	return 0
}
func Fn19150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, e, h, f i
	var d j
	c = Fn19151(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 229, 8))) = d
	e = 1
	*B(p.Add(a, v(u(c))+228)) = b(e)
	*I(p.Add(a, v(u(c))+224)) = 2
	*I(p.Add(a, v(u(c))+44)) = 15060140
	*I(p.Add(a, u(c))) = 9992076
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+237)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if h&4096 != 0 {
		f = e
	} else {
		f = 3
	}
	*I(p.Add(a, v(u(c))+52)) = f
	return c
}
func Fn19152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, f i
	var e j
	c = Fn19151(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 229, 8))) = e
	d = 1
	*B(p.Add(a, v(u(c))+228)) = b(d)
	*J(p.Add(a, v(u(c))+220)) = 8589934592
	*J(p.Add(a, v(u(c))+212)) = e
	*B(p.Add(a, v(u(c))+211)) = b(d)
	*I(p.Add(a, v(u(c))+44)) = 15060140
	*I(p.Add(a, u(c))) = 9991216
	*J(p.Add(a, base.MemoryEA(m, v(u(c+237)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if h&4096 != 0 {
		f = d
	} else {
		f = 3
	}
	*I(p.Add(a, v(u(c))+52)) = f
	return c
}
func Fn19251(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, g, h, c, j, d, o, q, k, r, s, t, w, x, e i
	var l, f i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if n == b {
		f = b
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	if g == 0 {
		f = b
		goto a
	}
	h = 0
	c = h
	j = g
	d = h
c:
	o = *I(p.Add(a, v(u(l0))+36))
	if i(u(o)>>(uint(c)%32))&1 == 0 {
		e = j
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+28))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 244, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if t == 0 {
		goto e
	}
	return 1
a:
	return f
f:
	f = 0
	goto a
b:
	l = c + 1
	if u(l) < u(e) {
		c = l
		j = e
		d = d + 4
		goto c
	}
	goto f
e:
	x = *I(p.Add(a, v(u(l0))+4))
	e = x
	goto b
d:
	return 0
}
func Fn20392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, c, j, k, l, n i
	d = 1
	e = Fn12006(m, l0, l1, 0, d, d, 15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
		g = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(g)
		h = *I(p.Add(a, base.MemoryEA(m, 88, 15060140, 4)))
		c = h << 4
		*I(p.Add(a, v(u(l0))+80)) = c
		if 65535 < u(c) {
			if 16777215 < u(c) {
				l = 251
				*B(p.Add(a, v(u(l0))+98)) = b(l)
			} else {
				k = 250
				*B(p.Add(a, v(u(l0))+98)) = b(k)
			}
		} else {
			j = 15
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		}
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(n)
	}
	return e
}
func Fn20415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, d, b, c, k, l, n, e, o, q, r, f, s, t i
	var w i
	_, _, _ = g, k, t
	g = Fn9813(m, l2, 40)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if j == 0 {
		goto b
	}
	d = 0
	b = d
	c = d
c:
	if c == 0 {
		goto d
	}
	k = Fn9813(m, l2, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = *I(p.Add(a, v(u(l0))+112))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 220, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i))(m, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = c + 1
	s = *I(p.Add(a, v(u(l0))+136))
	if u(f) < u(s) {
		b = b + 4
		c = f
		goto c
	}
b:
	t = Fn9813(m, l2, 41)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
}
func Fn20475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, g, h, d, e, j, k i
	a = l2
	if 2147483640 <= u(a) {
		goto c
	}
	if u(a) < 11 {
		goto d
	}
	f = a | 7
	g = Fn9012(m, f+1)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
	*I(p.Add(c, u(l0))) = g
	*I(p.Add(c, v(u(l0))+4)) = a
	d = g
e:
	if a == 0 {
		e = d
		goto b
	}
	base.MemoryCopy(m, d, l1, a)
	e = d
b:
	j = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e+a)), 0, 1))) = b(j)
	return l0
c:
	Fn20479(m)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
		e = l0
		goto b
	}
	d = l0
	goto e
a:
	return 0
}
func Fn20499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, C, e, D, n, E, f, F, o, G, b, H, c, h, j, k i
	var l, q, r, s, t, w, g, x, y, z, A i
	_, _ = D, F
	d = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	D = base.B2i32(e < d)
	if e < d {
		goto c
	}
	n = l0
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	F = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	o = l1
f:
	G = *I(p.Add(a, v(u(l1))+4))
	if f < 0 {
		goto g
	}
	b = f
h:
	H = *I(p.Add(a, v(u(l0))+4))
	if e < d {
		goto i
	}
	c = e
j:
	if u(b) < u(c) {
		goto k
	}
	h = c
l:
	j = 0
	if h == j {
		g = j
		goto a
	}
	k = n
	l = o
	q = h
m:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if r != s {
		goto n
	}
	t = 1
	w = q + -1
	if w != 0 {
		k = k + t
		l = l + t
		q = w
		goto m
	}
	g = j
a:
	if g != 0 {
		goto o
	}
	if c == b {
		A = d
		goto b
	}
	if u(c) < u(b) {
		goto p
	}
	x = 1
q:
	return x
b:
	return A
o:
	y = -1
	if y < g {
		goto r
	}
	z = y
s:
	A = z
	goto b
c:
	n = C
	goto d
e:
	o = E
	goto f
g:
	b = G
	goto h
i:
	c = H
	goto j
k:
	h = b
	goto l
n:
	g = r - s
	goto a
p:
	x = -1
	goto q
r:
	z = 1
	goto s
}
func Fn20656(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, k, l, n, o i
	var e, q j
	f = m.G0
	b = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, base.I32_wrap_i64(e))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = k
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn20788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, k, l, f, b, n, o, q, r, d i
	var s, t j
	g = m.G0
	c = g - 16
	m.G0 = c
	e = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn16390(m, h, 20000, c+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 8)))
	*J(p.Add(a, v(u(f))+136)) = s | 128
	b = *I(p.Add(a, v(u(l1))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = Fn26157(m, n, o, b+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = e
		goto b
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, v(u(b))+112)) = t | 268435968
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn20890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, e, h, j, k, l, n, o, c, q, r, s, f, t, d i
	g = m.G0
	b = g - 16
	m.G0 = b
	e = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = Fn16390(m, h, 20000, b+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = e
		goto b
	}
	l = Fn20734(m, l1, l0+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = e
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 340, 4)))
	r = *I(p.Add(a, v(u(c))+336))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = Fn26140(m, o, c, q, r, s, 1427773)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	d = base.B2i32(f == 0)
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn20905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, j, e, k, l, n, o, q, r, s, t, w i
	var x, b i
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
	e = *I(p.Add(a, v(u(l1))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 980, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = Fn10178(m, l, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	r = Fn21342(m, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = d
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = x
	b = 0
b:
	m.G0 = c + 16
	return b
a:
	return 0
}
func Fn21537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, k, l, n, o, q, r, s, t, g, w, h i
	var j i
	_ = n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto b
	}
	b = d
	e = c
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto d
	}
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 10231856, 4)))
	n = Fn21535(m, l1, l, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j != 0 {
		b = j
		e = h
		goto c
	}
b:
	return
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10231856, 4)))
	g = 0
	Fn20661(m, r, t, 369366, 4, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
e:
	return
}
func Fn21539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, k, n, o, l, q, r, s, t, c, w i
	var x, y, z, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if e != 0 {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if f != 0 {
		c = f
		goto a
	}
	g = l0 + 112
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = 0
	k = base.B2i32(b != j)
	if b == j {
		d = k
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	l = b + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == 0 {
		g = h
		goto c
	}
	d = k
b:
	return d
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = y
		goto b
	}
d:
	return 0
}
func Fn21955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, l, n, o, q, d, r, s, t, w, x i
	var e, y, b i
	c = 1
	f = Fn13023(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	j = Fn10068(m, h, l1, l0+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		b = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	n = Fn10068(m, l, l1, l0+120)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = c
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+116))
	d = m.T0[q].(func(*base.Module, i) i)(m, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+112))
	t = *I(p.Add(a, v(u(l0))+120))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	e = m.T0[x].(func(*base.Module, i, i, i) i)(m, d, s, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	b = base.B2i32(e == 0)
b:
	return b
a:
	return 0
}
func Fn22053(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, j, k, e, l, f, n, o, q, g, r, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == d {
		goto a
	}
	b = c
b:
	j = *I(p.Add(a, v(u(l0))+32))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	e = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<(uint(e)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+b&255<<(uint(e)%32))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	m.T0[o].(func(*base.Module, i))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = b + 1
	if d != g {
		b = g
		goto b
	}
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	h = i(u(r) >> 1)
	*I(p.Add(a, v(u(l0))+40)) = h
	*I(p.Add(a, v(u(l0))+36)) = h
	return
c:
	return
}
func Fn22152(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, k, l, n, o, q, c, r, d, s, t i
	var e j
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(f)
	g = *I(p.Add(a, u(l2)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 84, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 2 {
		goto b
	}
	n = *I(p.Add(a, u(l2)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	e = m.T0[o].(func(*base.Module, i) j)(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 107, 1))))
	d = base.B2i32(-1 < e) | r
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(d)
	if d&1 != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 79, 1))) = b(t)
b:
	*I(p.Add(a, v(u(l1))+8)) = 0
	return
a:
	return
}
func Fn22169(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, j, d, b, e, k, f, g i
	_ = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10266552
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, j)
		a = m.M
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	b = *I(p.Add(a, v(u(l0))+24))
	e = 0
	*I(p.Add(a, v(u(l0))+24)) = e
	if b == e {
	} else {
		if b == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			Fn22233(m, b, k)
			a = m.M
			f = *I(p.Add(a, u(b)))
			g = 0
			*I(p.Add(a, u(b))) = g
			if f == g {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			Fn9018(m, b, 44)
			a = m.M
		}
	}
	return l0
}
func Fn22207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, h, j, k, e, l i
	f = l2
	Fn22201(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = c
	*B(p.Add(a, v(u(l0))+72)) = b(f)
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+36)) = -1
	d = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	*I(p.Add(a, v(u(l0))+96)) = c
	*I(p.Add(a, v(u(l0))+92)) = h + l1*112
	j = i(*B(p.Add(a, v(u(l0))+16)))
	if j != 1 {
	} else {
		k = *I(p.Add(a, u(d)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 444, 4)))
		if e == 64 {
		} else {
			if l1 == e {
			} else {
				l = *I(p.Add(a, v(u(d))+160))
				*I(p.Add(a, v(u(l0))+96)) = l + e*112
			}
		}
	}
	return 0
}
func Fn22270(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, f, g, h, j, e, k, l, n i
	b = 0
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if d == b {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l0+4, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if e == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+4))
	m.T0[e].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22326(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, k, l, n, o i
	var e, q j
	f = m.G0
	b = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, base.I32_wrap_i64(e))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = k
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn22356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, k, b, c, l, n, o, q, d, r, s, t i
	var e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, l0, 16777216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4500, 4)))
	if c == 18 {
		goto b
	}
	if c == 30 {
		goto b
	}
	e = 0
	l = Fn22354(m, b, l1, l2, e, e, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
c:
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1532, 4)))
	Fn22355(m, l0+20, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return d
	}
a:
	return 0
b:
	o = Fn22357(m, b, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
	goto c
}
func Fn22670(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j, k, l, n, o i
	_ = l
	b = Fn22673(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 15 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = f + b
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1504, 4)))
	if u(i(u(j)>>1)) <= u(c) {
		goto c
	}
	Fn22667(m, l0+24, c, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	l = Fn22673(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = o + b
c:
	return
a:
	return
}
func Fn22802(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, d, j, k, l, c, n, o, e i
	f = 0
	g = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(f)
	h = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, v(u(l0))+16))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = d + 8
	c = d
b:
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	o = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, u(c))) = o
c:
	e = 0
	*I(p.Add(a, v(u(l0))+72)) = e
	*I(p.Add(a, v(u(l0))+60)) = c
	return e
a:
	j = Fn52150(m, l0+12, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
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
func Fn22970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, g, h, j, d, e, k, c i
	f = m.G0
	a = f - 16
	m.G0 = a
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g&131072 == 0 {
		goto c
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, a+14, h, 825039, 28)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
	e = base.B2i32(d == 0)
	if l2 != 0 {
		c = e
		goto a
	}
	if d != 0 {
		c = e
		goto a
	}
	*I(p.Add(b, u(a))) = 825039
	Fn52178(m, 1227, 0, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
c:
	c = 0
	goto a
b:
	return 0
}
func Fn22971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, n, o, e, q, r, s, t, w, f, x, y, z, A, C i
	var D, E, F, G, g, h i
	var H, k, l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	H = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))))
	if e&66560 != 0 {
		l = 1099511627776
		goto c
	}
	q = *I(p.Add(a, v(u(l1))+32))
	if q == 1 {
		goto d
	}
	k = 0
e:
	l = k
c:
	*J(p.Add(a, v(u(d))+4)) = l | base.I64_extend_i32_u(i(u(e)>>17)&1)<<32 | H
	r = 1
	*B(p.Add(a, v(u(d))+12)) = b(r)
	s = i(*B(p.Add(a, v(u(l1))+30)))
	if s&2 == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4)))
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1493, 1))) = b(w)
a:
	f = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x == f {
		goto f
	}
	y = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, v(u(c))+8))
	A = Fn22970(m, l1, y, base.B2i32(z == 1))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		h = f
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 404, 4))) = l1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 1))))
	if E != 0 {
		goto h
	}
	F = *I(p.Add(a, v(u(c))+24))
	m.T0[F].(func(*base.Module, i, i, i))(m, c+16, d, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
h:
	g = 0
	*I(p.Add(a, v(u(d))+404)) = g
	h = g
g:
	return h
d:
	k = 1099511627776
	goto e
b:
	return 0
}
func Fn22974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, n, o, e, q, r, s, t, w, f, x, y, z, A, C i
	var D, E, F, G, g, h i
	var H, k, l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	H = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))))
	if e&66560 != 0 {
		l = 1099511627776
		goto c
	}
	q = *I(p.Add(a, v(u(l1))+32))
	if q == 1 {
		goto d
	}
	k = 0
e:
	l = k
c:
	*J(p.Add(a, v(u(d))+4)) = l | base.I64_extend_i32_u(i(u(e)>>17)&1)<<32 | H
	r = 1
	*B(p.Add(a, v(u(d))+12)) = b(r)
	s = i(*B(p.Add(a, v(u(l1))+30)))
	if s&2 == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4)))
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1493, 1))) = b(w)
a:
	f = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x == f {
		goto f
	}
	y = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, v(u(c))+8))
	A = Fn22970(m, l1, y, base.B2i32(z == 1))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		h = f
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 4))) = l1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 1))))
	if E != 0 {
		goto h
	}
	F = *I(p.Add(a, v(u(c))+24))
	m.T0[F].(func(*base.Module, i, i, i))(m, c+16, d, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
h:
	g = 0
	*I(p.Add(a, v(u(d))+212)) = g
	h = g
g:
	return h
d:
	k = 1099511627776
	goto e
b:
	return 0
}
func Fn22992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, c, e, t, w, x, L, N, y, h, j, O, P, k, l, n i
	var Q, o, z, f, A, R, S, C, q, D, r, T, s, U, V, d i
	var E, W, X, g, Y, F, Z, aa, ab, G, H i
	K = m.G0
	c = K - 32
	m.G0 = c
	e = c + 28
	t = c + 24
	w = l1 + 4
	if l2 == w {
		goto c
	}
	x = l2 + 16
	L = Fn15126(m, l3, x)
	a = m.M
	if -1 < base.I32_extend8_s(L) {
		goto d
	}
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == N {
		s = l2
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if y != 0 {
		goto f
	}
	h = l2
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h == O {
		h = j
		goto g
	}
	r = j
h:
	T = Fn15126(m, r+16, l3)
	a = m.M
	if -1 < base.I32_extend8_s(T) {
		goto b
	}
	s = r
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if U != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = l2
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if E != 0 {
		G = E
		H = 0
		goto j
	}
	Fn15371(m, c+12, l1, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	g = *I(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = X
	*I(p.Add(a, u(d))) = g
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if F == 0 {
		goto l
	}
	*I(p.Add(a, u(l1))) = F
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, Z, g)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = aa + 1
	ab = *I(p.Add(a, v(u(c))+12))
	G = ab
	H = 1
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(H)
	*I(p.Add(a, u(l0))) = G
	m.G0 = c + 32
	return
b:
	V = Fn15370(m, l1, e, l3)
	a = m.M
	d = V
	goto a
f:
	q = y
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if D != 0 {
		q = D
		goto m
	}
	r = q
	goto h
d:
	P = Fn15126(m, x, l3)
	a = m.M
	if -1 < base.I32_extend8_s(P) {
		goto n
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if k != 0 {
		goto o
	}
	l = l2
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != Q {
		l = n
		goto p
	}
	f = n
q:
	A = l2 + 4
	if f == w {
		C = k
		goto r
	}
	R = Fn15126(m, l3, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(R) {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = S
r:
	if C != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = A
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = t
	goto a
o:
	o = k
t:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if z != 0 {
		o = z
		goto t
	}
	f = o
	goto q
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	d = f
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = s
	d = s + 4
	goto a
k:
	return
}
func Fn23077(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, k, l, n, o i
	var e, q j
	f = m.G0
	b = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, base.I32_wrap_i64(e))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = k
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn23083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, k, b, l i
	var n j
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 16
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10274436
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1748, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_rotl(n, j(32))
c:
	return b
a:
	g = Fn52150(m, c, 16)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn24147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, h, l, y, b, c, e, r, z, j, A, s, t, f, g, B i
	var n, C, w, d, o, D, k, q i
	x = m.G0
	h = x - 16
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 556, 4)))
	if l1 == y {
		q = l
		goto b
	}
f:
	b = 0
	c = *I(p.Add(a, v(u(l0))+4))
	if c == b {
		d = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4)))
	r = base.I32_popcnt(c)
	if 1 < u(r) {
		goto g
	}
	j = (c + -1) & e
c:
	A = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(A+j<<2)), 0, 4)))
	if s == 0 {
		d = b
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		d = b
		goto a
	}
	f = t
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto i
	}
	if 1 < u(r) {
		goto j
	}
	n = g & (c + -1)
d:
	if n != j {
		d = b
		goto a
	}
k:
	w = *I(p.Add(a, u(f)))
	if w != 0 {
		f = w
		goto h
	}
	d = b
a:
	if d == 0 {
		k = b
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if o == 0 {
		k = b
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 596, 4)))
	if D != 0 {
		q = 0
		goto b
	}
	k = o
e:
	*I(p.Add(a, v(u(l0))+72)) = k
	q = k
b:
	m.G0 = h + 16
	return q
g:
	if u(e) < u(c) {
		j = e
		goto c
	}
	z = base.I32_rem_u_s(e, c)
	j = z
	goto c
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if C != e {
		goto k
	}
	d = f
	goto a
j:
	if u(g) < u(c) {
		n = g
		goto d
	}
	B = base.I32_rem_u_s(g, c)
	n = B
	goto d
}
func Fn24167(m *base.Module, l0 int32) {
	a := m.M
	var k, c, d, l, n, e, f, g, h, j, o, q i
	_ = o
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1180, 4)))
	if d == 0 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1784, 1))))
	if l&1 != 0 {
		f = d
		goto c
	}
b:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if n != 1 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+1184))
	if e == 0 {
		goto a
	}
	f = e
c:
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 14232, 1))) = b(g)
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	*I(p.Add(a, v(u(c))+8)) = 14091
	j = 8
	o = Fn26360(m, l0, c+j, g, j, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
a:
	m.G0 = c + 16
	return
d:
	return
}
func Fn24168(m *base.Module, l0 int32) {
	a := m.M
	var j, c, e, k, l, f, g, d, h, n, o i
	_ = n
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1180, 4)))
	if e == 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1784, 1))))
	if k&1 != 0 {
		g = e
		goto c
	}
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if l != 1 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+1184))
	if f == 0 {
		goto a
	}
	g = f
c:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 14232, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = 14092
	h = 8
	n = Fn26360(m, l0, c+h, 1, h, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
a:
	m.G0 = c + 16
	return
d:
	return
}
func Fn24179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, d, g, e, h, j i
	_ = g
	f = m.G0
	a = f - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	c = l0 + 9208
	if l2 != 0 {
		goto b
	}
	d = Fn24183(m, c, a+12)
	b = m.M
	if d != 0 {
		goto c
	}
a:
	m.G0 = a + 32
	return 0
b:
	e = a + 12
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = e
	Fn24181(m, a+24, c, e, 9958345, a+20, a+19)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(j)), 12, 4))) = l2
	goto a
c:
	g = Fn24245(m, c, d)
	b = m.M
	goto a
d:
	return 0
}
func Fn24316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f i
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
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9840024
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f i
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
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9839220
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f i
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
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9838420
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f i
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
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9837584
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f i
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
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9836780
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f i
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
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9835976
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, r j
	var f, g, s, t, c, d, b, h, e, w, l, x, n, o, y, z i
	_ = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l5
	f = 0
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+24)) = l4
	*I(p.Add(a, u(l0))) = 10715792
	if l4 == f {
		goto b
	}
	g = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1756, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	c = 3860
	d = g
	b = -40
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[9]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[10]))), 0, 4)))
	if c < e {
		goto a
	}
	if h+e <= c {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	l = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+(c-e)<<(uint(l)%32)+d<<(uint(l)%32))), 0, 4)))
	o = x
d:
	y = Fn24115(m, l2, 1681, g, 1, o, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
b:
	return l0
f:
	o = 433701
	goto d
a:
	n = b + 4
	if n != 0 {
		d = h + d
		b = n
		goto c
	}
	goto f
e:
	return 0
}
func Fn24510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, o, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = 1
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if f != c {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 287002
	*I(p.Add(a, u(b))) = 780750
	Fn52178(m, 1221, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
c:
	h = *I(p.Add(a, v(u(l1))+4))
	j = Fn16390(m, h, 20000, b+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = Fn10068(m, l, l1, l0+20)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = n
		goto b
	}
a:
	return 0
}
func Fn24735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, k, e, b, l, f, n i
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
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = o | 128
		b = *I(p.Add(a, v(u(l1))+48))
		q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
		*J(p.Add(a, v(u(b))+112)) = q | 8192
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
		if l != 0 {
			f = 32
		} else {
			f = 131072
		}
		n = *I(p.Add(a, v(u(b))+104))
		*I(p.Add(a, v(u(b))+104)) = f | n&-131105
	}
	m.G0 = c + 16
	return d
}
func Fn24737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, k, e, b, l, f, n i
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
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = o | 128
		b = *I(p.Add(a, v(u(l1))+48))
		q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
		*J(p.Add(a, v(u(b))+112)) = q | 16384
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
		if l != 0 {
			f = 64
		} else {
			f = 262144
		}
		n = *I(p.Add(a, v(u(b))+104))
		*I(p.Add(a, v(u(b))+104)) = f | n&-262209
	}
	m.G0 = c + 16
	return d
}
func Fn25266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, h, a, j, n, o, k, c, d, l, e, f i
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == h {
		goto b
	}
	a = g
	j = h
c:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if n != l0 {
		goto d
	}
	Fn25267(m, l2, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	k = *I(p.Add(b, v(u(l1))+4))
	c = a + 8
	d = k - c
	if k == c {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, a, c, d)
a:
	l = a + d
	*I(p.Add(b, v(u(l1))+4)) = l
	e = a
	f = l
f:
	if e != f {
		a = e
		j = f
		goto c
	}
b:
	return
d:
	e = a + 8
	f = j
	goto f
e:
	return
}
func Fn25268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, h, a, j, n, o, k, c, d, l, e, f i
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == h {
		goto b
	}
	a = g
	j = h
c:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if n != l0 {
		goto d
	}
	Fn25253(m, l2, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	k = *I(p.Add(b, v(u(l1))+4))
	c = a + 8
	d = k - c
	if k == c {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, a, c, d)
a:
	l = a + d
	*I(p.Add(b, v(u(l1))+4)) = l
	e = a
	f = l
f:
	if e != f {
		a = e
		j = f
		goto c
	}
b:
	return
d:
	e = a + 8
	f = j
	goto f
e:
	return
}
func Fn25365(m *base.Module, l0 int32) {
	a := m.M
	var o, h, c, d, e, f, q, b, g, r, s, j, t, w, x, y i
	var z, A, k, l, C, D, E, F, n i
	_, _, _ = r, t, z
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	if o&1 != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4344, 4)))
	if h == 0 {
		goto b
	}
	c = h
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1808, 4)))
	if f == 0 {
		k = e
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	g = b + 396
	r = Fn9546(m, g)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4)))
	j = 1
	*I(p.Add(a, v(u(b))+468)) = s + j
	t = Fn9550(m, g)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+q<<(uint(j)%32))), 0, 2))))
	y = i(*H(p.Add(a, v(u(b))+508)))
	z = Fn52308(m, g)
	a = m.M
	if x&y != 0 {
		goto e
	}
	A = *I(p.Add(a, v(u(d))+100))
	k = A
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 332, 4)))
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 580, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17708504, 4)))
	if D == E {
		goto a
	}
e:
	Fn25358(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
a:
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto c
	}
b:
	return
f:
	return
}
func Fn25451(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, j, d, k, e, l, f, n, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222832
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	b = 1
	c = i(u(h) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+184)) = c
	*I(p.Add(a, v(u(l0))+180)) = c
	j = *I(p.Add(a, v(u(l0))+148))
	d = i(u(j) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+144)) = d
	*I(p.Add(a, v(u(l0))+140)) = d
	k = *I(p.Add(a, v(u(l0))+116))
	e = i(u(k) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+112)) = e
	*I(p.Add(a, v(u(l0))+108)) = e
	l = *I(p.Add(a, v(u(l0))+72))
	f = i(u(l) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+68)) = f
	*I(p.Add(a, v(u(l0))+64)) = f
	n = *I(p.Add(a, v(u(l0))+40))
	g = i(u(n) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	return l0
}
func Fn25498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, c, d, b, h, j, k, l, n, e, o, q, r i
	_, _, _ = f, l, q
	if l2 == 0 {
		goto b
	}
	f = Fn28764(m, l1, 1476966, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(l2))+4))
	b = d
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	Fn26873(m, l0, l1, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9813(m, l1, 44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = b + 8
	if e != d+c<<3 {
		b = e
		goto d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l1))+4)) = o + -1
	q = Fn9813(m, l1, 41)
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
func Fn25849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, c j
	var e, k, g, l, d, n, h, o i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = base.I32_wrap_i64(b)
	if b&1 == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 1
	c = b
	d = e
a:
	if c&1 == 0 {
		goto c
	}
	*J(p.Add(a, u(l0))) = c
	return
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = k << 6
	if g == 0 {
		c = b
		d = e
		goto a
	}
	Fn19048(m, l0, l2, g)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = *J(p.Add(a, u(l1)))
		c = f
		d = base.I32_wrap_i64(f)
		goto a
	}
	return
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = n<<3 | 4
	if h == 0 {
		goto d
	}
	o = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, o, d, h)
d:
	return
}
func Fn25960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, d, b, k, e, f, l i
	var n, o, g j
	if l0 == l1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, v(u(l0))+4))
			d = c
			b = h + 8
			for {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if k == 0 {
				} else {
					*I(p.Add(a, u(b))) = 0
				}
				e = d + -1
				if e != 0 {
					d = e
					b = b + 32
					continue
				}
				break
				break
			}
			*I(p.Add(a, v(u(l0))+8)) = 0
		}
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*J(p.Add(a, u(l0))) = n
		f = l1 + 8
		o = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
		g = 0
		*J(p.Add(a, u(f))) = g
		*J(p.Add(a, u(l1))) = g
		l = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l1))) = l
	}
	return l0
}
func Fn25985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, e, f, g, h, q, r, s, c, t, d, k, w, l, n i
	var x, y j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != o {
		c = b
		goto a
	}
	e = 1
	f = b << (uint(e) % 32)
	g = 20
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	q = Fn26002(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q != 0 {
		n = e
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+8))
	c = s
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	t = *I(p.Add(a, v(u(l0))+4))
	d = t + c*20
	k = 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 4))) = w
	l = 8
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	n = 0
e:
	return n
b:
	h = f
	goto c
d:
	return 0
}
func Fn26035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, c, H, q, K, L, r, N, O, s, e, P, d, t, w, Q i
	var k, l, x, f, n, g, y, R, S, T, U, o, z, h, A, V i
	var C, D, E i
	var F, W, X, Y j
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	q = H + l3*40
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(K)
	F = *J(p.Add(a, u(q)))
	*J(p.Add(a, v(u(c))+16)) = F
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	r = base.I32_wrap_i64(j(v(F) >> 32))
	N = Fn25997(m, L, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = r
	*I(p.Add(a, v(u(c))+8)) = N
	W = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = W
	s = 16
	e = c + s
	P = m.G0
	d = P - s
	m.G0 = d
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if w == 0 {
		goto a
	}
	Q = *I(p.Add(a, u(e)))
	k = 0
	l = k
	x = w
	f = Q
	n = k
	g = k
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = n
	*I(p.Add(a, v(u(d))+8)) = f
	y = f + l
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	X = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = X
	S = Fn26001(m, l2, R, d, 1)
	a = m.M
	if S != 0 {
		o = x
		z = f
		h = g
		goto d
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+g<<3)), 0, 8))) = Y
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, v(u(e))+4))
	o = U
	z = T
	h = g + 1
d:
	A = n + 1
	if u(A) < u(o) {
		l = l + 8
		x = o
		f = z
		n = A
		g = h
		goto c
	}
	if h == 0 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	D = V
	E = h
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(D)
	*I(p.Add(a, v(u(l0))+4)) = E
	*I(p.Add(a, u(l0))) = t
	m.G0 = d + 16
	m.G0 = c + 32
	return
b:
	return
a:
	C = 0
	D = C
	E = C
	goto e
}
func Fn26076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, s, t, j, A, w, k, C, d, f, D, x, E, F i
	var G, H, g, J, y, e, K, l, L, n, z, c, N, h i
	if l1 == l2 {
		h = 1
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+l1<<(uint(q)%32))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+l2<<(uint(q)%32))), 0, 4)))
	if r < s {
		h = 0
		goto b
	}
	t = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j < t {
		goto c
	}
	if j == 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+16))
	base.MemoryFill(m, A, i(0), j)
c:
	w = 1
	k = r + w
	C = m.G0
	d = C - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	if l2 == l1 {
		c = w
		goto a
	}
	f = 0
	D = *I(p.Add(a, v(u(l0))+16))
	x = D + l2
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if E != 0 {
		c = f
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+l2<<2)), 0, 4)))
	if k <= G {
		c = f
		goto a
	}
	H = 1
	*B(p.Add(a, u(x))) = b(H)
	g = Fn26079(m, l0+40, d+12)
	a = m.M
	if g == 0 {
		c = f
		goto a
	}
	J = *I(p.Add(a, v(u(d))+12))
	y = g
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if e == 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if K == J {
		y = e
		goto d
	}
e:
	if g == e {
		c = f
		goto a
	}
	l = g
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = Fn26077(m, l0, L, k, l1)
	a = m.M
	if n != 0 {
		c = n
		goto a
	}
	z = *I(p.Add(a, u(l)))
	if z != e {
		l = z
		goto f
	}
	c = n
a:
	m.G0 = d + 16
	if c != 0 {
		h = t
		goto b
	}
	Fn26078(m, l0, s, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	h = 0
b:
	return h
g:
	return 0
}
func Fn26120(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, f, g, h, j, a i
	b = Fn9471(m, l1, 807806)
	if b == 0 {
		goto a
	}
	c = Fn9471(m, l1, 803669)
	if c == 0 {
		goto a
	}
	d = Fn9471(m, l1, 860809)
	if d == 0 {
		goto a
	}
	e = Fn9471(m, l1, 800465)
	if e == 0 {
		goto a
	}
	f = Fn9471(m, l1, 905564)
	if f == 0 {
		goto a
	}
	g = Fn9471(m, l1, 803680)
	if g != 0 {
		a = 0
		goto b
	}
a:
	h = Fn15245(m, l0, 256)
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	a = h
b:
	return a
c:
	return 0
}
func Fn26129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, j, c, d, e, k, l i
	base.MemoryFill(m, l0, i(0), i(393))
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if u(b+-5) < 4 {
		goto a
	}
	if b != 15 {
		goto b
	}
a:
	f = i(*H(p.Add(a, u(l1))))
	g = i(*H(p.Add(a, v(u(l1))+4)))
	c = f + g + 1
c:
	d = c & 65535
	if d == 0 {
		goto d
	}
	e = 6
	base.MemoryCopy(m, l0+e, l1+e, d)
d:
	k = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = k
	l = i(*H(p.Add(a, v(u(l1))+4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(l)
	return l0
b:
	j = i(*H(p.Add(a, u(l1))))
	c = j
	goto c
}
func Fn26183(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 254 {
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 15 {
		return 0
	}
b:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 308, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 168, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 254 {
		goto c
	}
	return 1
a:
	return 0
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	return base.B2i32(w&16 == 0)
}
func Fn26184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, k, l, n, o, f, q, g, r, h, s, j, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto c
	}
	c = l0 + 4
	b = e
e:
	k = Fn26183(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 308, 4)))
	f = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if l1 != 0 {
		goto f
	}
	return 1
b:
	return d
c:
	d = 0
	goto b
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j != 0 {
		c = c + 4
		b = j
		goto e
	}
	goto c
d:
	return 0
f:
	g = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if u(g) < u(r) {
		d = g
		goto b
	}
	h = 1
	s = *I(p.Add(a, v(u(f))+76))
	if u(h) < u(s) {
		d = h
		goto b
	}
	goto a
	goto a
}
func Fn26390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, b i
	if l0 != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17709732, 4)))
	b = d
a:
	return b + l1
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1340, 4)))
	if c == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1344, 4)))
	if u(l1) <= u(e) {
		b = c
		goto a
	}
c:
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	if g != l0 {
		goto d
	}
	Fn26361(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	j = *I(p.Add(a, v(u(l0))+1340))
	b = j
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17709732, 4)))
	b = k
	goto a
e:
	return 0
}
func Fn26399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, s, t, w, h, k, b, x, l, y, z, A, n, c, B, o i
	var C, d, D, q, E, F, G, r, g, H, K, L, e i
	var N j
	f = Fn26397(m, l0, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch w&127 + -6 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		e = f
	}
a:
	return e
b:
	return 0
h:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	d = *I(p.Add(a, v(u(l0))+968))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = D & 383
	switch q + -6 {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
	switch q + -262 {
	case 0:
		goto c
	case 1:
		goto j
	default:
		r = 0
	}
k:
	g = r
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	K = Fn27607(m, l1, 0, N, H, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	e = K
	goto a
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = 1016608
	b = *I(p.Add(a, v(u(l0))+968))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = x & 383
	switch l + -6 {
	case 0:
		goto l
	case 1:
		goto e
	default:
	}
	switch l + -262 {
	case 0:
		goto e
	case 1:
		goto m
	default:
		n = 0
	}
n:
	c = n
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(B) <= u(h) {
		e = k
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o == 0 {
		e = k
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+h<<2)), 0, 4)))
	return C
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	n = A
	goto n
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = z
	goto f
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	c = y
	goto f
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	r = G
	goto k
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	g = F
	goto d
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	g = E
	goto d
}
func Fn26536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, e, l, f, d, n, o, q, r, s, g i
	var h j
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(l)
	f = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if n&f == 0 {
		goto a
	}
	h = 4294967716
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	o = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 300, 4)))
	*J(p.Add(a, u(c))) = h
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, d, c, 3, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		g = f
		goto c
	}
a:
	g = 0
c:
	m.G0 = c + 16
	return g
b:
	return 0
}
func Fn26557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, c, l, d, n, o, q, e i
	var r, s, t, w, x j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 188, 4)))
	r = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(c))+80)) = s | r&t
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if d == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 432, 4)))
	if o != 1 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	*J(p.Add(a, v(u(e))+80)) = w | x
a:
	return 0
c:
	return 0
}
func Fn26981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, e, f, c, n, g, B, o, C, q, r, D, E i
	var F, h, j, d, s, l, G, t, H, w, x, J i
	y = m.G0
	b = y - 32
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	e = 3161
	f = 0
	c = -40
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	if e < g {
		goto a
	}
	if n+g <= e {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	o = 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+(e-g)<<(uint(o)%32)+f<<(uint(o)%32))), 0, 4)))
	r = C
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	Fn25222(m, l1, 1, 3161, r, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+1756))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	h = 1266
	j = 0
	d = -40
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[9]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 4)))
	if h < l {
		goto c
	}
	if s+l <= h {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	t = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(h-l)<<(uint(t)%32)+j<<(uint(t)%32))), 0, 4)))
	x = H
h:
	*I(p.Add(a, v(u(b))+4)) = l4
	*I(p.Add(a, u(b))) = l3
	Fn25222(m, l1, 1, 1266, x, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.G0 = b + 32
	return
i:
	r = 433701
	goto f
a:
	q = c + 4
	if q != 0 {
		f = n + f
		c = q
		goto e
	}
	goto i
b:
	return
d:
	x = 433701
	goto h
c:
	w = d + 4
	if w != 0 {
		j = s + j
		d = w
		goto g
	}
	goto d
	goto d
}
func Fn27042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, n, e, w, c, x, y, z, f, A, B, C, g, h, d i
	var o, l, D, q, E, r, s, F i
	var G, H, K, L j
	_, _ = x, A
	t = m.G0
	b = t - 32
	m.G0 = b
	n = 16
	e = b + n
	w = m.G0
	c = w - n
	m.G0 = c
	if e == 0 {
		goto b
	}
	x = Fn9092(m, 0, c)
	a = m.M
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = G
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = base.I32_div_s(y, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.I64_extend_i32_s(z)
b:
	m.G0 = c + 16
	f = 0
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	L = H*1000000 + K
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(17906848), 8))), v(L))
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(17906856), 4))), base.Ui32(i(1))))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 52, 4)))
	g = 6124
	h = f
	d = -40
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[9]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 4)))
	if g < l {
		goto a
	}
	if o+l <= g {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	q = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+(g-l)<<(uint(q)%32)+h<<(uint(q)%32))), 0, 4)))
	s = E
d:
	*I(p.Add(a, u(b))) = l1
	Fn25222(m, l0, 1, 6124, s, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	m.G0 = b + 32
	return
f:
	s = 433701
	goto d
a:
	r = d + 4
	if r != 0 {
		h = o + h
		d = r
		goto c
	}
	goto f
e:
	return
}
func Fn27263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, b, c, f, g, h, l i
	var n, o j
	if l0 != 0 {
		b = l0
		goto b
	}
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	b = e
b:
	if l2 == 0 {
		goto c
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4316, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = n
c:
	if l1 == 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4316, 8))) = o
	c = *I(p.Add(a, v(u(b))+v(k[11])))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(3300), 4))), u(h))
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 6096, 4))) = 0
	return
d:
	return
}
func Fn27299(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, d, n, f, o, q, r, s, e, g, t, w, h i
	_, _ = q, w
	j = m.G0
	c = j - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	k = Fn52410(m, l0+4, c+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = l0 + 12
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if n&15 != 0 {
		goto b
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto c
	}
b:
	q = Fn9547(m, d, 0)
	a = m.M
c:
	if k != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(c))+12))
	if r != 0 {
		e = 1
		goto e
	}
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = base.B2i32(s == 0)
e:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	t = e ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(t)
	w = Fn9550(m, d)
	a = m.M
	m.G0 = c + 16
	if e != 0 {
		goto f
	}
	h = g
g:
	return h
a:
	return 0
f:
	h = l0
	goto g
}
func Fn27302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, e, f, g, h, o, q, r, d, s, b, j, t, k, w i
	var x, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != n {
		d = c
		goto b
	}
	e = 1
	f = c << (uint(e) % 32)
	g = 20
	if u(g) < u(f) {
		goto c
	}
	h = g
d:
	o = Fn13909(m, l0, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		l = e
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+8))
	d = r
b:
	*I(p.Add(a, v(u(l0))+8)) = d + 1
	s = *I(p.Add(a, v(u(l0))+4))
	b = s + d<<4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = k
	w = Fn27303(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	l = k
e:
	return l
c:
	h = f
	goto d
a:
	return 0
}
func Fn27455(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, j, k, l, c, e, n, o, q, r i
	_ = q
	f = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if g != 1 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 284, 4)))
	m.T0[j].(func(*base.Module, i, i))(m, d, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	c = *I(p.Add(a, v(u(l0))+8))
	e = 0
	*I(p.Add(a, v(u(l0))+8)) = e
	if c == e {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	return l0
c:
	m.ExcPending = 0
	m.G0 = f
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
func Fn27770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, d, o, e, q, r i
	_, _ = h, r
	f = m.G0
	c = f - 16
	m.G0 = c
	g = base.AtomicLoad32_8u(m, i(0), i(17708204))
	if g != 1 {
		goto a
	}
	h = Fn9550(m, 17820852)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 10807912
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	j = base.AtomicLoad32_8u(m, l1, i(9081))
	k = j ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, l, c+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 17820852
	o = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if o&15 != 0 {
		goto c
	}
	e = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if q == e {
		goto a
	}
c:
	r = Fn9547(m, d, 0)
	a = m.M
a:
	m.G0 = c + 16
	return 0
b:
	return 0
}
func Fn28125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, n, c, d, o, g, q, r, s, t, w, h i
	var x, e i
	_ = t
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	f = k + l<<2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != 0 {
		goto c
	}
	e = 0
b:
	m.G0 = b + 16
	return e
c:
	c = f
d:
	d = Fn9798(m, 212)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = base.B2i32(d == 0)
	if d == 0 {
		e = g
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = Fn13131(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r
	t = Fn12334(m, l1, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = c + 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if x != 0 {
		c = h
		goto d
	}
	e = g
	goto b
a:
	return 0
}
func Fn28138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, d, l, n, o, f, g, q, r, s, h, e i
	var t, w j
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if d == c {
		e = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	t = m.T0[n].(func(*base.Module, i) j)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if t != 0 {
		e = c
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+192))
	if f != 0 {
		goto c
	}
	g = l0
d:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = w
	Fn52178(m, 1369, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1042, 1))))
	if s != 0 {
		goto e
	}
	h = 1
f:
	e = h
a:
	m.G0 = b + 16
	return e
b:
	return 0
c:
	g = f
	goto d
e:
	h = 2
	goto f
}
func Fn28339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, k, b, l i
	var n j
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 16
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10831796
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1748, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_rotl(n, j(32))
c:
	return b
a:
	g = Fn52150(m, c, 16)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn28475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, d, g, e, h, j, k, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = f + (b - c)
	Fn28478(m, l0, b, c, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn28546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, g, h, j, k, l, n, o, q, r, s, t, w, e i
	var x i
	_, _, _ = h, n, w
	c = 17906692
	f = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if f&15 != 0 {
		goto b
	}
	d = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if g == d {
		goto c
	}
b:
	h = Fn9547(m, c, 0)
	a = m.M
c:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if j&12 == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l1))+12))
	if k == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = l + 1
e:
	n = Fn9550(m, 17906692)
	a = m.M
	o = *I(p.Add(a, v(u(l1))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l2, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))) = b(s)
	e = l1
f:
	Fn26325(m, 0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 1
d:
	w = Fn9550(m, 17906692)
	a = m.M
	e = 0
	goto f
a:
	return 0
}
func Fn28672(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 740, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(b))+740)) = c | d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	switch f {
	case 0:
	default:
		goto b
	case 3:
		goto c
	}
	Fn28610(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn28673(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+28))
	if l < 0 {
		goto d
	}
	Fn28616(m, b)
	a = m.M
d:
	n = i(*B(p.Add(a, v(u(l0))+448)))
	if n != 1 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+444))
	Fn9058(m, o)
	a = m.M
e:
	return 0
c:
	h = *I(p.Add(a, u(l0)))
	return h
a:
	return 0
}
func Fn28728(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, g, a, h, j, k, l, e, f, b i
	d = 0
	g = m.G0
	a = g - 144
	m.G0 = a
	h = Fn52202(m, l0, a, d)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if h != 0 {
		f = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 4)))
		if f&2 == 0 {
			b = d
		} else {
			b = base.B2i32((f&57344+-16384)&-24576 == 0)
		}
	} else {
		k = m.G4
		l = *I(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 4)))
		if l == 2 {
			e = -2
		} else {
			e = -1
		}
		b = e
	}
	m.G0 = a + 144
	return b
}
func Fn28830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, k, l, f, g, c, n, o, h, q, r, d i
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = 1
	k = Fn28764(m, l1, b+12, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto c
	}
	c = f
d:
	n = Fn28820(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = e
		goto b
	}
	h = c + 92
	if h != g {
		c = h
		goto d
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = r + -4
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn29110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, t, w, x, U, V, y, e, z, b, A, B, g, h, k i
	var C, D, E, W, c, l, F, G, H, X, d, K, L, Y, N, Z i
	var O, n, o, P, Q, R, q, S, T, r, aa i
	var ab, ac, ad, ae, af, ag, ah, ai j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f+(l1<<1+-2)&-4)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4)))
	w = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+l1<<(uint(w)%32))), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 76, 4)))
	if U != w {
		goto h
	}
	if t != 2 {
		goto a
	}
i:
	if l1 == 0 {
		goto b
	}
	O = *I(p.Add(a, u(l0)))
	n = l1
j:
	o = 2
	P = n + -1
	Q = i(u(P) >> 1)
	R = O + Q<<(uint(o)%32)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	T = O + n<<(uint(o)%32)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 76, 4)))
	if aa != o {
		goto k
	}
	if S == 2 {
		goto c
	}
b:
	return
a:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = (V - f) >> 2
	e = *I(p.Add(a, u(l0)))
	z = l1
	b = l1
l:
	A = 1
	B = b << (uint(A) % 32)
	g = B + 2
	h = B | A
	if u(y) <= u(h) {
		c = z
		goto d
	}
	k = 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+h<<(uint(k)%32))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 76, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+b<<(uint(k)%32))), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 76, 4)))
	if W != k {
		goto m
	}
	if D != 2 {
		goto e
	}
	c = b
d:
	if u(y) <= u(g) {
		d = c
		goto f
	}
	l = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e+g<<(uint(l)%32))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 76, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e+c<<(uint(l)%32))), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 76, 4)))
	if X != l {
		goto n
	}
	if G != 2 {
		goto g
	}
	d = c
f:
	if d == b {
		goto o
	}
	K = 2
	L = e + b<<(uint(K)%32)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = e + d<<(uint(K)%32)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(L))) = Z
	*I(p.Add(a, u(N))) = Y
	z = d
	b = d
	goto l
h:
	if t == 2 {
		goto a
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	if ab <= ac {
		goto i
	}
	goto a
o:
	return
e:
	c = h
	goto d
m:
	if D == 2 {
		goto e
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 8)))
	if ad <= ae {
		c = b
		goto d
	}
	goto e
g:
	d = g
	goto f
n:
	if G == 2 {
		goto g
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 8)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 96, 8)))
	if af <= ag {
		d = c
		goto f
	}
	goto g
c:
	*I(p.Add(a, u(R))) = r
	*I(p.Add(a, u(T))) = q
	if 1 < u(P) {
		n = Q
		goto j
	}
	goto b
k:
	if S == 2 {
		goto b
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 8)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 96, 8)))
	if ai < ah {
		goto b
	}
	goto c
	goto c
}
func Fn29225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) {
	b := m.M
	var c, a, d, e, f, g, h, j i
	_ = e
	c = m.G0
	a = c - 288
	m.G0 = a
	if l0 == 0 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto a
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = l4
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = l3
	e = Fn9423(m, a+32, 256, 45650, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(b, u(l0)))
	m.T0[h].(func(*base.Module, i, i, i))(m, g, 0, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = a + 288
	return
b:
	return
}
func Fn29275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var h, a, j, k, l, e, n, d, f, o, q, r, g i
	h = m.G0
	a = h - 64
	m.G0 = a
	j = Fn9478(m, l2)
	c = m.M
	Fn52382(m, a+32, l2, j)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn52382(m, a, a+32, 20)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 20
	Fn52383(m, l0, l1, e, a, e)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
b:
	f = l0 + d
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a+32+d)), 0, 1))))
	q = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = o ^ q
	*B(p.Add(c, u(f))) = b(r)
	g = d + 1
	if g != 20 {
		d = g
		goto b
	}
	m.G0 = a + 64
	return
a:
	return
}
func Fn29276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var s, a, g, t, d, h, w, x, y, j, z, e, f, k, l, n i
	var o, q, r i
	s = m.G0
	a = s - 64
	m.G0 = a
	g = 20
	Fn52383(m, a+32, l1, g, l2, g)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
b:
	h = a + 32 + d
	w = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+d)), 0, 1))))
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))))
	y = w ^ x
	*B(p.Add(c, u(h))) = b(y)
	j = d + 1
	if j != 20 {
		d = j
		goto b
	}
	Fn52382(m, a, a+32, 20)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = l2
	f = a
	k = 20
c:
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))))
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
	if l != n {
		goto d
	}
	o = 1
	q = k + -1
	if q != 0 {
		e = e + o
		f = f + o
		k = q
		goto c
	}
	r = 0
e:
	m.G0 = a + 64
	return base.B2i32(r != 0)
a:
	return 0
d:
	r = l - n
	goto e
}
func Fn29520(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, x, y, b, j, z, A, B, C, g, E, F, G, h, H, J i
	var k, K, L, N, l, O, P, Q, R, S, n, T, o, U, q, V i
	var c, W, r, s, t, e i
	var X, Y, Z, aa, ab, w d
	f = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = Fn29539(m, x)
	a = m.M
	if y != 0 {
		e = f
		goto a
	}
	b = l0 + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	B = Fn29554(m, b)
	a = m.M
	C = Fn29558(m, z, A, B)
	a = m.M
	if C != 0 {
		e = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	E = *I(p.Add(a, v(u(l0))+196))
	F = *I(p.Add(a, v(u(l0))+200))
	if E|F != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+32))
	if G != 2 {
		goto d
	}
	h = base.B2i32(g != -1)
b:
	if h == 0 {
		e = f
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn29539(m, H)
	a = m.M
	if J != 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	N = Fn29557(m, b)
	a = m.M
	l = Fn29558(m, K, L, N)
	a = m.M
	O = *I(p.Add(a, v(u(b))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = Fn29554(m, b)
	a = m.M
	R = Fn29557(m, b)
	a = m.M
	S = Fn29558(m, P, Q, R)
	a = m.M
	if l != 0-S {
		e = 0
		goto a
	}
	if l != 0 {
		e = 1
		goto a
	}
e:
	n = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	U = *I(p.Add(a, v(u(b))+4))
	q = Fn29560(m, U)
	a = m.M
	V = m.G0
	c = V - 32
	m.G0 = c
	Fn29647(m, c, T, o, o)
	a = m.M
	W = Fn29648(m, c)
	a = m.M
	if W != 0 {
		t = 0
		goto f
	}
	X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	Y = *D(p.Add(a, u(c)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	ab = *D(p.Add(a, v(u(c))+8))
	w = base.F64_add(X, base.F64_add(base.F64_mul(Y, Z), base.F64_mul(aa, ab)))
	if base.F64_gt(w, d(0)) != 0 {
		goto g
	}
	r = -1
h:
	if base.F64_eq(w, d(0)) != 0 {
		goto i
	}
	s = r
j:
	t = s
f:
	m.G0 = c + 32
	e = base.B2i32(t == -1)
a:
	return e
c:
	h = base.B2i32(g == 1)
	goto b
d:
	h = base.B2i32(g == 0)
	goto b
g:
	r = 1
	goto h
i:
	s = 0
	goto j
}
func Fn29521(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, x, y, b, j, z, A, B, C, g, E, F, G, h, H, J i
	var k, K, L, N, l, O, P, Q, R, S, n, T, o, U, q, V i
	var c, W, r, s, t, e i
	var X, Y, Z, aa, ab, w d
	f = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = Fn29539(m, x)
	a = m.M
	if y != 0 {
		e = f
		goto a
	}
	b = l0 + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	B = Fn29557(m, b)
	a = m.M
	C = Fn29558(m, z, A, B)
	a = m.M
	if C != 0 {
		e = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	E = *I(p.Add(a, v(u(l0))+196))
	F = *I(p.Add(a, v(u(l0))+200))
	if E|F != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+32))
	if G != 2 {
		goto d
	}
	h = base.B2i32(g != -1)
b:
	if h == 0 {
		e = f
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	J = Fn29539(m, H)
	a = m.M
	if J != 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(b))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	N = Fn29554(m, b)
	a = m.M
	l = Fn29558(m, K, L, N)
	a = m.M
	O = *I(p.Add(a, v(u(b))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = Fn29557(m, b)
	a = m.M
	R = Fn29554(m, b)
	a = m.M
	S = Fn29558(m, P, Q, R)
	a = m.M
	if l != 0-S {
		e = 0
		goto a
	}
	if l != 0 {
		e = 1
		goto a
	}
e:
	n = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	U = *I(p.Add(a, v(u(b))+8))
	q = Fn29560(m, U)
	a = m.M
	V = m.G0
	c = V - 32
	m.G0 = c
	Fn29647(m, c, T, o, o)
	a = m.M
	W = Fn29648(m, c)
	a = m.M
	if W != 0 {
		t = 0
		goto f
	}
	X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	Y = *D(p.Add(a, u(c)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	ab = *D(p.Add(a, v(u(c))+8))
	w = base.F64_add(X, base.F64_add(base.F64_mul(Y, Z), base.F64_mul(aa, ab)))
	if base.F64_gt(w, d(0)) != 0 {
		goto g
	}
	r = -1
h:
	if base.F64_eq(w, d(0)) != 0 {
		goto i
	}
	s = r
j:
	t = s
f:
	m.G0 = c + 32
	e = base.B2i32(t == -1)
a:
	return e
c:
	h = base.B2i32(g == 1)
	goto b
d:
	h = base.B2i32(g == 0)
	goto b
g:
	r = 1
	goto h
i:
	s = 0
	goto j
}
func Fn29555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, f, c, t, e, g, w, x, h, j, k, l i
	var n, o, y, z, A, C, E, F, G, q d
	r = 0
	s = m.G0
	f = 32
	c = s - f
	m.G0 = c
	t = m.G0
	e = t - f
	m.G0 = e
	Fn29646(m, e, l0, l1)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(r)
	n = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(c))) = n
	o = *D(p.Add(a, u(e)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(o)
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	z = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+16)) = base.F64_sub(base.F64_mul(o, y), base.F64_mul(n, z))
	m.G0 = e + f
	g = 0
	w = Fn29370(m, c, 10840792)
	a = m.M
	if w == g {
		h = g
	} else {
		x = Fn29370(m, c+8, 10840792)
		a = m.M
		h = x
	}
	if h != 0 {
		l = g
	} else {
		A = *D(p.Add(a, v(u(c))+16))
		C = *D(p.Add(a, u(c)))
		E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		F = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
		G = *D(p.Add(a, v(u(c))+8))
		q = base.F64_add(A, base.F64_add(base.F64_mul(C, E), base.F64_mul(F, G)))
		if base.F64_gt(q, d(0)) != 0 {
			j = 1
		} else {
			j = -1
		}
		if base.F64_eq(q, d(0)) != 0 {
			k = 0
		} else {
			k = j
		}
		l = k
	}
	m.G0 = c + 32
	return l
}
func Fn29558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, c, g, h, j, t, w d
	var x, b, k, y, z, A, B, C, E, l, e, n, o i
	f = d(0)
	x = m.G0
	b = x - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	k = b + 24
	y = Fn29294(m, l0, l1)
	a = m.M
	if y != 0 {
		c = f
		goto a
	}
	z = Fn29294(m, l0, l2)
	a = m.M
	if z != 0 {
		c = f
		goto a
	}
	A = Fn29294(m, l1, l2)
	a = m.M
	if A != 0 {
		c = f
		goto a
	}
	B = Fn29593(m, l2, l0)
	a = m.M
	if B == 0 {
		goto e
	}
	C = Fn29593(m, l2, l1)
	a = m.M
	if C == 0 {
		goto c
	}
	q = Fn29594(m, l2, l0, l1, k)
	a = m.M
	g = q
d:
	*D(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, v(u(b))+8)) = 0
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if base.F64_eq(h, j) != 0 {
		e = 1
		goto b
	}
	l = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		e = l
		goto b
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(j)&9223372036854775807 {
		e = l
		goto b
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	e = base.F64_le(base.F64_abs(base.F64_sub(h, j)), base.F64_mul(t, d(2.220446049250313e-16)))
b:
	w = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	if base.F64_gt(w, d(0)) != 0 {
		goto f
	}
	n = -1
g:
	if e != 0 {
		goto h
	}
	o = n
i:
	return o
a:
	g = c
	goto d
c:
	s = Fn29594(m, l1, l2, l0, k)
	a = m.M
	c = s
	goto a
e:
	E = Fn29593(m, l0, l1)
	a = m.M
	if E == 0 {
		goto c
	}
	r = Fn29594(m, l0, l1, l2, k)
	a = m.M
	g = r
	goto d
f:
	n = 1
	goto g
h:
	o = 0
	goto i
}
func Fn29573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, c, e, f i
	var h, j, k, l, n, o, q d
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_abs(h)
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, v(u(b))+32)) = base.F64_abs(j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_abs(k)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_abs(l)
	*J(p.Add(a, v(u(b))+8)) = 4607182418800017408
	c = b + 8
	e = Fn29596(m, b+40, b+32, b+24, b+16)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if base.F64_lt(n, o) != 0 {
		f = c
	} else {
		f = e
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = q
	m.G0 = b + 48
	return l0
}
func Fn29589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, f, c, h, r, k, l, n, o i
	var e, q, s, t, w, x, y, z j
	var A, C d
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	f = g
	for {
		c = l0 + f
		h = 56
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = e
		q = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = e
		r = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(r)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = q
		k = f + h
		if k != 112 {
			f = k
			continue
		}
		break
		break
	}
	l = 1
	*I(p.Add(a, u(l0))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(l)
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = A
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, v(u(l0))+16)) = C
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(l0))+40)) = s
	n = 48
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, v(u(l0))+64)) = x
	o = 72
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = z
	return
}
func Fn29650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, e, f, g, h, j, n, c, o, q, k, r, s i
	var t, w, x, y, z, A d
	l = m.G0
	b = l - 32
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = t
	w = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = w
	e = 0
	for {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
		*D(p.Add(a, v(u(b))+8)) = x
		y = *D(p.Add(a, v(u(f))+8))
		*D(p.Add(a, u(b))) = y
		g = 16
		h = b + g
		j = 0
		n = m.G0
		c = n - g
		m.G0 = c
		z = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
		A = *D(p.Add(a, u(b)))
		*D(p.Add(a, u(c))) = A
		o = Fn29370(m, c+8, c)
		a = m.M
		if o == j {
			k = j
		} else {
			q = Fn29652(m, h, b)
			a = m.M
			k = q
		}
		m.G0 = c + 16
		if k == 0 {
			break
		}
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
		if u(s) <= u(e) {
			break
		}
		Fn29670(m, l2, 1)
		a = m.M
		e = e + 1
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn30003(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, g, o, q, r, s, e, t, w, x, f, y, z i
	var h, A, B, C, j, D, E, F, G, H, k, J, K, L, N, O i
	var P, c i
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = Fn30019(m, l)
	a = m.M
	if n != 0 {
		c = d
		goto a
	}
	b = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	r = Fn30035(m, b)
	a = m.M
	s = Fn30039(m, b, o, q, r)
	a = m.M
	if s != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	t = *I(p.Add(a, v(u(l0))+220))
	w = *I(p.Add(a, v(u(l0))+224))
	if t|w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+56))
	if x != 2 {
		goto d
	}
	f = base.B2i32(e != -1)
b:
	if f == 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = Fn30019(m, y)
	a = m.M
	if z != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(b))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	C = Fn30038(m, b)
	a = m.M
	j = Fn30039(m, b, A, B, C)
	a = m.M
	D = *I(p.Add(a, v(u(b))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn30035(m, b)
	a = m.M
	G = Fn30038(m, b)
	a = m.M
	H = Fn30039(m, b, E, F, G)
	a = m.M
	if j != 0-H {
		c = 0
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
e:
	k = *I(p.Add(a, v(u(l0))+24))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+16))
	N = Fn30041(m, L)
	a = m.M
	O = Fn30036(m, J, K, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	c = base.B2i32(O == -1)
a:
	return c
c:
	f = base.B2i32(e == 1)
	goto b
d:
	f = base.B2i32(e == 0)
	goto b
f:
	return 0
}
func Fn30004(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, g, o, q, r, s, e, t, w, x, f, y, z i
	var h, A, B, C, j, D, E, F, G, H, k, J, K, L, N, O i
	var P, c i
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = Fn30019(m, l)
	a = m.M
	if n != 0 {
		c = d
		goto a
	}
	b = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	r = Fn30038(m, b)
	a = m.M
	s = Fn30039(m, b, o, q, r)
	a = m.M
	if s != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	t = *I(p.Add(a, v(u(l0))+220))
	w = *I(p.Add(a, v(u(l0))+224))
	if t|w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+56))
	if x != 2 {
		goto d
	}
	f = base.B2i32(e != -1)
b:
	if f == 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = Fn30019(m, y)
	a = m.M
	if z != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(b))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	C = Fn30035(m, b)
	a = m.M
	j = Fn30039(m, b, A, B, C)
	a = m.M
	D = *I(p.Add(a, v(u(b))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn30038(m, b)
	a = m.M
	G = Fn30035(m, b)
	a = m.M
	H = Fn30039(m, b, E, F, G)
	a = m.M
	if j != 0-H {
		c = 0
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
e:
	k = *I(p.Add(a, v(u(l0))+28))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+20))
	N = Fn30041(m, L)
	a = m.M
	O = Fn30036(m, J, K, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	c = base.B2i32(O == -1)
a:
	return c
c:
	f = base.B2i32(e == 1)
	goto b
d:
	f = base.B2i32(e == 0)
	goto b
f:
	return 0
}
func Fn30111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, f, g, l, h, c, j, n, o, q i
	var r, s, t, w d
	k = m.G0
	b = k - 32
	m.G0 = b
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = r
	s = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = s
	e = 0
	for {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		t = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
		*D(p.Add(a, v(u(b))+8)) = t
		w = *D(p.Add(a, v(u(f))+8))
		*D(p.Add(a, u(b))) = w
		g = 16
		l = m.G0
		h = 32
		c = l - h
		m.G0 = c
		j = c + g
		Fn29877(m, b+g, j)
		a = m.M
		Fn29877(m, b, c)
		a = m.M
		n = Fn29840(m, j, c)
		a = m.M
		m.G0 = c + h
		if n == 0 {
			break
		}
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 68, 4)))
		if u(q) <= u(e) {
			break
		}
		Fn30113(m, l2, 1)
		a = m.M
		e = e + 1
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn30695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, t, c, w, x, f, g, e, l, y, d, h, z, n, A, C i
	var j, D, E, o, F, q, G, H, r, s i
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(k)
	*I(p.Add(a, v(u(c))+8)) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = *I(p.Add(a, v(u(l1))+4))
	f = x
b:
	g = f + 24
	if g == w {
		goto c
	}
	e = c + 8
	l = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(l)
	*B(p.Add(a, v(u(d))+14)) = b(l)
	h = Fn30697(m, l0, f, g, e, d+15, d+14)
	a = m.M
	switch h + 1 {
	case 0, 2:
		goto d
	case 1:
		goto a
	default:
	}
	C = Fn29558(m, f, g, l0)
	a = m.M
	j = C
e:
	if j == 0 {
		goto f
	}
	if j*h < 1 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = D + h
a:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	q = E ^ 1
g:
	m.G0 = d + 16
	if q&1 != 0 {
		f = g
		goto b
	}
c:
	G = *I(p.Add(a, v(u(c))+8))
	H = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if G != 0 {
		goto h
	}
	r = -1
i:
	if H != 0 {
		goto j
	}
	s = r
k:
	return s
f:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(F)
	q = o
	goto g
d:
	z = i(*B(p.Add(a, v(u(d))+15)))
	if z != 0 {
		goto l
	}
	n = g
m:
	A = Fn30698(m, l0, n, h)
	a = m.M
	j = A
	goto e
l:
	n = f
	goto m
h:
	r = 1
	goto i
j:
	s = 0
	goto k
}
func Fn30944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, n, k, e, o, N, q, f, O, c, P, Q, r, s i
	var g, h, t, R, S, T, U, V, W j
	var w, x, y, z, A, X, C, E, F, G, Y, H, K, L, Z, aa d
	l = 0
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = g
	*J(p.Add(a, v(u(l0))+16)) = g
	*I(p.Add(a, u(l0))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = g
	*J(p.Add(a, v(u(l0))+40)) = g
	n = 10841320
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l0))+32)) = n
	k = l
	for {
		e = l0 + k
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = h
		t = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = t
		o = 56
		*J(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = h
		N = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 1))) = b(N)
		*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = t
		q = k + o
		if q != 112 {
			k = q
			continue
		}
		break
		break
	}
	*I(p.Add(a, u(l0))) = 1
	f = l0 + 8
	O = m.G0
	c = O - 32
	m.G0 = c
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.F64_add(base.F64_mul(w, w), base.F64_mul(x, x))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(c))+16)) = base.F64_add(base.F64_mul(y, y), base.F64_mul(z, z))
	A = d(1)
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 8)))
	C = base.F64_abs(base.F64_sub(d(0.5), base.F64_div(X, d(1e+06))))
	E = base.F64_add(C, C)
	if base.F64_gt(E, A) != 0 {
		F = A
	} else {
		F = E
	}
	*D(p.Add(a, v(u(c))+8)) = F
	G = d(1)
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	H = base.F64_abs(base.F64_sub(d(0.5), base.F64_div(Y, d(1e+06))))
	K = base.F64_add(H, H)
	if base.F64_gt(K, G) != 0 {
		L = G
	} else {
		L = K
	}
	*D(p.Add(a, u(c))) = L
	P = Fn29617(m, c+24, c+16, c+8, c)
	a = m.M
	if P == 0 {
		Fn30951(m, l2, f, l3, l4)
		a = m.M
	} else {
		Fn30950(m, l2, f, l3, l4)
		a = m.M
	}
	Z = *D(p.Add(a, v(u(l2))+40))
	if base.F64_lt(base.F64_abs(Z), d(0.001)) == 0 {
	} else {
		aa = *D(p.Add(a, v(u(l2))+64))
		if base.F64_lt(base.F64_abs(aa), d(0.001)) == 0 {
		} else {
			Fn30952(m, f, l3)
			a = m.M
			Fn30952(m, f, l4)
			a = m.M
		}
	}
	m.G0 = c + 32
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(Q)
	R = *J(p.Add(a, v(u(l2))+32))
	*J(p.Add(a, v(u(l0))+56)) = R
	r = 64
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = S
	s = 72
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = T
	U = *J(p.Add(a, v(u(l2))+56))
	*J(p.Add(a, v(u(l0))+80)) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l2+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l2+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = W
	return
}
func Fn31011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, c, n, o, q, r, H, K, L, N, s, f, g, O, b, h i
	var P, d, t, w, e, x, y, k, Q, R, S, z, A, T, B, U i
	var C, D i
	var E, F, V, W, l, X, Y, Z, aa, ab, ac, ad, ae, af j
	_ = P
	G = m.G0
	c = G - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != o {
		q = *I(p.Add(a, u(l1)))
		r = *I(p.Add(a, u(l0)))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		K = base.I32_div_s(n-H, i(168))
		L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		N = base.I32_div_s(o-L, i(-168))
		s = i(u(q-r)>>2)*24 + K + N
	} else {
		s = 0
	}
	f = s
	for {
		if 1 < f {
			E = *J(p.Add(a, u(l0)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = E
			F = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(c))) = F
			*J(p.Add(a, v(u(c))+8)) = E
			*J(p.Add(a, v(u(c))+16)) = F
			g = c + 8
			O = m.G0
			b = O - 224
			m.G0 = b
			if f < 2 {
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
				V = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = V
				W = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = W
				base.MemoryCopy(m, b+56, h+24, i(144))
				l = *J(p.Add(a, u(g)))
				*J(p.Add(a, v(u(b))+40)) = l
				*J(p.Add(a, v(u(b))+16)) = l
				Fn31013(m, b+48, b+16, l2, f)
				a = m.M
				P = Fn30987(m, c)
				a = m.M
				d = *I(p.Add(a, v(u(b))+52))
				t = d + 8
				w = b + 208
				e = *I(p.Add(a, v(u(c))+4))
				if d != e {
					Z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = Z
					D = 16
					aa = *J(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8))) = aa
					x = e + 24
					base.MemoryCopy(m, d+24, x, i(144))
					y = d + 168
					*I(p.Add(a, v(u(b))+52)) = y
					k = *I(p.Add(a, v(u(b))+48))
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
					if y-Q != 4032 {
					} else {
						*I(p.Add(a, v(u(b))+48)) = k + 4
						R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
						*I(p.Add(a, v(u(b))+52)) = R
					}
					ab = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = ab
					ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = ac
					base.MemoryCopy(m, x, b+56, i(144))
					*J(p.Add(a, v(u(b))+32)) = l
					ad = *J(p.Add(a, v(u(b))+48))
					*J(p.Add(a, v(u(b))+24)) = ad
					S = Fn30985(m, b+48, g)
					a = m.M
					ae = *J(p.Add(a, v(u(b))+32))
					*J(p.Add(a, v(u(b))+8)) = ae
					af = *J(p.Add(a, v(u(b))+24))
					*J(p.Add(a, u(b))) = af
					Fn31014(m, b+8, b, l2, S)
					a = m.M
				} else {
					X = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = X
					Y = *J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = Y
					base.MemoryCopy(m, d+24, b+56, i(144))
				}
			}
			m.G0 = b + 224
			z = *I(p.Add(a, v(u(l1))+4))
			A = *I(p.Add(a, u(l1)))
			T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			if z != T {
				C = z
			} else {
				B = A + -4
				*I(p.Add(a, u(l1))) = B
				U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
				C = U + 4032
			}
			*I(p.Add(a, v(u(l1))+4)) = C + -168
			f = f + -1
			continue
		}
		break
		break
	}
	m.G0 = c + 32
	return
}
func Fn31098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch e {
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
a:
	Fn31892(m, l0, b, l6, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	goto e
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	j = Fn31840(m, l3, h)
	a = m.M
	b = j
	goto a
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < d {
		goto g
	}
	b = l2 + 4
	goto a
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < c) {
		b = l1 + 4
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	b = f + c*24
	goto a
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = g + d*24
	goto a
f:
	return
}
func Fn31367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, o, f, b, c, g, q, h, k, l, n, r, s, t, w i
	var x, y i
	var z, A j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = o + (d - e)
	b = d
	c = f
	for {
		if b == e {
			break
		}
		g = c + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10842776
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
		h = 16
		z = *J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = z
		k = 24
		A = *J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = A
		*I(p.Add(a, u(g))) = 10841320
		l = 32
		b = b + l
		c = c + l
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = f
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = n
	r = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = r
	*I(p.Add(a, v(u(l1))+4)) = n
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, v(u(l1))+8)) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x
	*I(p.Add(a, v(u(l1))+12)) = w
	y = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = y
	return
}
func Fn31508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, j, q, r, e, c, a, d, k, s, t, l, w, n, o, f i
	var g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = base.I32_div_s(q-j, i(80))
	e = r
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if s != 1 {
				f = c
				g = d
			} else {
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				l = 0
				w = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				n = base.B2i32(t == l) & base.B2i32(w != l)
				if n != 0 {
					o = k
				} else {
					o = c
				}
				f = o
				g = d + n
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn31653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, w, x, o, q, y, z, A, C, c, D, E, d, F, G, H i
	var K, e, f, L, N, O, P, Q, R, k, S, l, T, g, U, r i
	var h, s i
	var n, V j
	t = m.G0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*I(p.Add(a, u(l0))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = n
	w = Fn31660(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	o = 0
	if w == o {
		s = o
		goto d
	}
	q = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y == z {
		k = q
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	c = C
e:
	if c != A {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, v(u(l0))+16))
	d = E
g:
	if d != D {
		goto h
	}
	F = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, v(u(l0))+4))
	e = K
i:
	if e == H {
		k = q
		goto a
	}
	f = G
j:
	if f == F {
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if L != N {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if O != P {
		goto b
	}
	k = 0
a:
	s = k
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(s)
	return l0
c:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	l = 16
	T = m.G0
	g = T - l
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l0 + l
	Fn31665(m, g+12)
	a = m.M
	m.G0 = g + l
	U = m.G0
	r = 16
	h = U - r
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l0 + 4
	Fn31665(m, h+12)
	a = m.M
	m.G0 = h + r
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
f:
	R = Fn31664(m, l0, l3, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = R
	c = c + 16
	goto e
h:
	Q = Fn31664(m, l0, l3, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = Q
	d = d + 16
	goto g
k:
	e = e + 16
	goto i
b:
	f = f + 16
	goto j
}
func Fn31657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, r, s, h, j, t, k, w, x, l, n, o, q i
	var e, f i
	g = 0
	b = l1 + 136
	d = g
	c = g
c:
	if d == 2 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	if r != 2 {
		f = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if s&-2 == 2 {
		f = c
		goto a
	}
	if c&1 == 0 {
		goto e
	}
	h = b + -92
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	k = base.B2i32(j != -1) & base.B2i32(j == t)
	w = *I(p.Add(a, v(u(l1))+44))
	x = *I(p.Add(a, v(u(l1))+148))
	if w != x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto g
	}
	e = base.B2i32(n != l)
b:
	if e == 0 {
		f = 1
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	f = 1
a:
	b = b + 104
	d = d + 1
	c = f
	goto c
d:
	return c & 1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto h
	}
	e = base.B2i32(q != o)
	goto b
g:
	e = base.B2i32(n == l)
	goto b
h:
	e = base.B2i32(q == o)
	goto b
}
func Fn31874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, o, q, r, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == j {
		d = e
		goto a
	}
	b = f
b:
	if b == g {
		d = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	c = l
c:
	if c == k {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn31849(m, l2, o, n, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		c = c + 4
		goto c
	}
	d = 0
a:
	return d
d:
	b = b + 4
	goto b
e:
	return 0
}
func Fn32081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, r, s, h, j, t, k, w, x, l, n, o, q i
	var e, f i
	g = 0
	b = l1 + 136
	d = g
	c = g
c:
	if d == 2 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	if r != 2 {
		f = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if s&-2 == 2 {
		f = c
		goto a
	}
	if c&1 == 0 {
		goto e
	}
	h = b + -92
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	k = base.B2i32(j != -1) & base.B2i32(j == t)
	w = *I(p.Add(a, v(u(l1))+44))
	x = *I(p.Add(a, v(u(l1))+148))
	if w != x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto g
	}
	e = base.B2i32(n != l)
b:
	if e == 0 {
		f = 1
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	f = 1
a:
	b = b + 104
	d = d + 1
	c = f
	goto c
d:
	return c & 1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto h
	}
	e = base.B2i32(q != o)
	goto b
g:
	e = base.B2i32(n == l)
	goto b
h:
	e = base.B2i32(q == o)
	goto b
}
func Fn32125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, o, q, r, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == j {
		d = e
		goto a
	}
	b = f
b:
	if b == g {
		d = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	c = l
c:
	if c == k {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn32119(m, l2, o, n, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		c = c + 4
		goto c
	}
	d = 0
a:
	return d
d:
	b = b + 4
	goto b
e:
	return 0
}
func Fn32244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d, f, g i
	var h, k, l, n j
	e = m.G0
	b = e - 32
	m.G0 = b
	c = 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = n
	d = 0
a:
	f = Fn32243(m, b, b+16)
	a = m.M
	if f^1 == 0 {
		goto b
	}
	Fn32230(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	d = d + 1
	goto a
b:
	m.G0 = b + 32
	return d
c:
	return 0
}
func Fn32571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, r, s, h, j, t, k, w, x, l, n, o, q i
	var e, f i
	g = 0
	b = l1 + 136
	d = g
	c = g
c:
	if d == 2 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	if r != 2 {
		f = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if s&-2 == 2 {
		f = c
		goto a
	}
	if c&1 == 0 {
		goto e
	}
	h = b + -92
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	k = base.B2i32(j != -1) & base.B2i32(j == t)
	w = *I(p.Add(a, v(u(l1))+44))
	x = *I(p.Add(a, v(u(l1))+148))
	if w != x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto g
	}
	e = base.B2i32(n != l)
b:
	if e == 0 {
		f = 1
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	f = 1
a:
	b = b + 104
	d = d + 1
	c = f
	goto c
d:
	return c & 1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto h
	}
	e = base.B2i32(q != o)
	goto b
g:
	e = base.B2i32(n == l)
	goto b
h:
	e = base.B2i32(q == o)
	goto b
}
func Fn32585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, o, q, r, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == j {
		d = e
		goto a
	}
	b = f
b:
	if b == g {
		d = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	c = l
c:
	if c == k {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn32579(m, l2, o, n, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		c = c + 4
		goto c
	}
	d = 0
a:
	return d
d:
	b = b + 4
	goto b
e:
	return 0
}
func Fn32716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, r, s, h, j, t, k, w, x, l, n, o, q i
	var e, f i
	g = 0
	b = l1 + 136
	d = g
	c = g
c:
	if d == 2 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	if r != 2 {
		f = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if s&-2 == 2 {
		f = c
		goto a
	}
	if c&1 == 0 {
		goto e
	}
	h = b + -92
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	k = base.B2i32(j != -1) & base.B2i32(j == t)
	w = *I(p.Add(a, v(u(l1))+44))
	x = *I(p.Add(a, v(u(l1))+148))
	if w != x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto g
	}
	e = base.B2i32(n != l)
b:
	if e == 0 {
		f = 1
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	f = 1
a:
	b = b + 104
	d = d + 1
	c = f
	goto c
d:
	return c & 1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto h
	}
	e = base.B2i32(q != o)
	goto b
g:
	e = base.B2i32(n == l)
	goto b
h:
	e = base.B2i32(q == o)
	goto b
}
func Fn32731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, o, q, r, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == j {
		d = e
		goto a
	}
	b = f
b:
	if b == g {
		d = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	c = l
c:
	if c == k {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn32725(m, l2, o, n, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		c = c + 4
		goto c
	}
	d = 0
a:
	return d
d:
	b = b + 4
	goto b
e:
	return 0
}
func Fn33043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, c, n, o, q, r, H, K, L, N, s, f, g, O, b, h i
	var P, d, t, w, e, x, y, k, Q, R, S, z, A, T, B, U i
	var C, D i
	var E, F, V, W, l, X, Y, Z, aa, ab, ac, ad, ae, af j
	_ = P
	G = m.G0
	c = G - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != o {
		q = *I(p.Add(a, u(l1)))
		r = *I(p.Add(a, u(l0)))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		K = base.I32_div_s(n-H, i(168))
		L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		N = base.I32_div_s(o-L, i(-168))
		s = i(u(q-r)>>2)*24 + K + N
	} else {
		s = 0
	}
	f = s
	for {
		if 1 < f {
			E = *J(p.Add(a, u(l0)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = E
			F = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(c))) = F
			*J(p.Add(a, v(u(c))+8)) = E
			*J(p.Add(a, v(u(c))+16)) = F
			g = c + 8
			O = m.G0
			b = O - 224
			m.G0 = b
			if f < 2 {
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
				V = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = V
				W = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = W
				base.MemoryCopy(m, b+56, h+24, i(144))
				l = *J(p.Add(a, u(g)))
				*J(p.Add(a, v(u(b))+40)) = l
				*J(p.Add(a, v(u(b))+16)) = l
				Fn33045(m, b+48, b+16, l2, f)
				a = m.M
				P = Fn33019(m, c)
				a = m.M
				d = *I(p.Add(a, v(u(b))+52))
				t = d + 8
				w = b + 208
				e = *I(p.Add(a, v(u(c))+4))
				if d != e {
					Z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = Z
					D = 16
					aa = *J(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8))) = aa
					x = e + 24
					base.MemoryCopy(m, d+24, x, i(144))
					y = d + 168
					*I(p.Add(a, v(u(b))+52)) = y
					k = *I(p.Add(a, v(u(b))+48))
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
					if y-Q != 4032 {
					} else {
						*I(p.Add(a, v(u(b))+48)) = k + 4
						R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
						*I(p.Add(a, v(u(b))+52)) = R
					}
					ab = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = ab
					ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = ac
					base.MemoryCopy(m, x, b+56, i(144))
					*J(p.Add(a, v(u(b))+32)) = l
					ad = *J(p.Add(a, v(u(b))+48))
					*J(p.Add(a, v(u(b))+24)) = ad
					S = Fn33017(m, b+48, g)
					a = m.M
					ae = *J(p.Add(a, v(u(b))+32))
					*J(p.Add(a, v(u(b))+8)) = ae
					af = *J(p.Add(a, v(u(b))+24))
					*J(p.Add(a, u(b))) = af
					Fn33046(m, b+8, b, l2, S)
					a = m.M
				} else {
					X = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = X
					Y = *J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = Y
					base.MemoryCopy(m, d+24, b+56, i(144))
				}
			}
			m.G0 = b + 224
			z = *I(p.Add(a, v(u(l1))+4))
			A = *I(p.Add(a, u(l1)))
			T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			if z != T {
				C = z
			} else {
				B = A + -4
				*I(p.Add(a, u(l1))) = B
				U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
				C = U + 4032
			}
			*I(p.Add(a, v(u(l1))+4)) = C + -168
			f = f + -1
			continue
		}
		break
		break
	}
	m.G0 = c + 32
	return
}
func Fn33129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch e {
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
a:
	Fn33855(m, l0, b, l6, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	goto e
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	j = Fn33797(m, l3, h)
	a = m.M
	b = j
	goto a
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < d {
		goto g
	}
	b = l2 + 4
	goto a
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < c) {
		b = l1 + 4
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	b = f + c*24
	goto a
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = g + d*24
	goto a
f:
	return
}
func Fn33352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, o, f, b, c, g, q, h, k, l, n, r, s, t, w i
	var x, y i
	var z, A j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = o + (d - e)
	b = d
	c = f
	for {
		if b == e {
			break
		}
		g = c + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10842776
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
		h = 16
		z = *J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = z
		k = 24
		A = *J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = A
		*I(p.Add(a, u(g))) = 10841392
		l = 32
		b = b + l
		c = c + l
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = f
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = n
	r = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = r
	*I(p.Add(a, v(u(l1))+4)) = n
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, v(u(l1))+8)) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x
	*I(p.Add(a, v(u(l1))+12)) = w
	y = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = y
	return
}
func Fn33449(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, j, q, r, e, c, a, d, k, s, t, l, w, n, o, f i
	var g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = base.I32_div_s(q-j, i(80))
	e = r
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if s != 1 {
				f = c
				g = d
			} else {
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				l = 0
				w = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				n = base.B2i32(t == l) & base.B2i32(w != l)
				if n != 0 {
					o = k
				} else {
					o = c
				}
				f = o
				g = d + n
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn33588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, w, x, o, q, y, z, A, C, c, D, E, d, F, G, H i
	var K, e, f, L, N, O, P, Q, R, k, S, l, T, g, U, r i
	var h, s i
	var n, V j
	t = m.G0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*I(p.Add(a, u(l0))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = n
	w = Fn33595(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	o = 0
	if w == o {
		s = o
		goto d
	}
	q = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y == z {
		k = q
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	c = C
e:
	if c != A {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, v(u(l0))+16))
	d = E
g:
	if d != D {
		goto h
	}
	F = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, v(u(l0))+4))
	e = K
i:
	if e == H {
		k = q
		goto a
	}
	f = G
j:
	if f == F {
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if L != N {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if O != P {
		goto b
	}
	k = 0
a:
	s = k
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(s)
	return l0
c:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	l = 16
	T = m.G0
	g = T - l
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l0 + l
	Fn33600(m, g+12)
	a = m.M
	m.G0 = g + l
	U = m.G0
	r = 16
	h = U - r
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l0 + 4
	Fn33600(m, h+12)
	a = m.M
	m.G0 = h + r
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
f:
	R = Fn33599(m, l0, l3, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = R
	c = c + 16
	goto e
h:
	Q = Fn33599(m, l0, l3, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = Q
	d = d + 16
	goto g
k:
	e = e + 16
	goto i
b:
	f = f + 16
	goto j
}
func Fn33592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, r, s, h, j, t, k, w, x, l, n, o, q i
	var e, f i
	g = 0
	b = l1 + 136
	d = g
	c = g
c:
	if d == 2 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	if r != 2 {
		f = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if s&-2 == 2 {
		f = c
		goto a
	}
	if c&1 == 0 {
		goto e
	}
	h = b + -92
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	k = base.B2i32(j != -1) & base.B2i32(j == t)
	w = *I(p.Add(a, v(u(l1))+44))
	x = *I(p.Add(a, v(u(l1))+148))
	if w != x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto g
	}
	e = base.B2i32(n != l)
b:
	if e == 0 {
		f = 1
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	f = 1
a:
	b = b + 104
	d = d + 1
	c = f
	goto c
d:
	return c & 1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto h
	}
	e = base.B2i32(q != o)
	goto b
g:
	e = base.B2i32(n == l)
	goto b
h:
	e = base.B2i32(q == o)
	goto b
}
func Fn33755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_, _, _ = k, q, s
	e = m.G0
	c = e - 160
	m.G0 = c
	b = Fn15194(m, c+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+h)), 8, 4))) = 36
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = Fn8131(m, d, w, x)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn29412(m, l0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = Fn15197(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 160
		return
	}
a:
	return
b:
	o = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = Fn15197(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn33773(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	l := m.M
	var n, b, a, c, o, e, t, q, r, w d
	var f, g, h, j, s, k i
	n = d(0)
	b = *D(p.Add(l, base.MemoryEA(m, v(u(l0)), 0, 8)))
	g = 1
	j = l2
	c = n
	e = n
	f = g
	h = j
	a = c
	o = e
	for {
		if f&1 != 0 {
			s = h + -8
			t = *D(p.Add(l, base.MemoryEA(m, v(u(s)), 0, 8)))
			k = s
			q = t
		} else {
			k = h
			q = d(0)
		}
		r = base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(b, b), a), q), o)
		if k != l1 {
			g = f ^ 1
			j = k
			c = r
			e = a
			f = g
			h = j
			a = c
			o = e
			continue
		}
		break
		break
	}
	w = *D(p.Add(l, base.MemoryEA(m, v(u(l1)), 0, 8)))
	return base.F64_sub(base.F64_add(base.F64_mul(r, b), w), a)
}
func Fn33843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, o, q, r, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == j {
		d = e
		goto a
	}
	b = f
b:
	if b == g {
		d = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	c = l
c:
	if c == k {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn33820(m, l2, o, n, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		c = c + 4
		goto c
	}
	d = 0
a:
	return d
d:
	b = b + 4
	goto b
e:
	return 0
}
func Fn34031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, r, s, h, j, t, k, w, x, l, n, o, q i
	var e, f i
	g = 0
	b = l1 + 136
	d = g
	c = g
c:
	if d == 2 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	if r != 2 {
		f = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if s&-2 == 2 {
		f = c
		goto a
	}
	if c&1 == 0 {
		goto e
	}
	h = b + -92
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	k = base.B2i32(j != -1) & base.B2i32(j == t)
	w = *I(p.Add(a, v(u(l1))+44))
	x = *I(p.Add(a, v(u(l1))+148))
	if w != x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto g
	}
	e = base.B2i32(n != l)
b:
	if e == 0 {
		f = 1
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	f = 1
a:
	b = b + 104
	d = d + 1
	c = f
	goto c
d:
	return c & 1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto h
	}
	e = base.B2i32(q != o)
	goto b
g:
	e = base.B2i32(n == l)
	goto b
h:
	e = base.B2i32(q == o)
	goto b
}
func Fn34075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, o, q, r, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == j {
		d = e
		goto a
	}
	b = f
b:
	if b == g {
		d = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	c = l
c:
	if c == k {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn34069(m, l2, o, n, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		c = c + 4
		goto c
	}
	d = 0
a:
	return d
d:
	b = b + 4
	goto b
e:
	return 0
}
func Fn34203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d, f, g i
	var h, k, l, n j
	e = m.G0
	b = e - 32
	m.G0 = b
	c = 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = n
	d = 0
a:
	f = Fn34202(m, b, b+16)
	a = m.M
	if f^1 == 0 {
		goto b
	}
	Fn34189(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	d = d + 1
	goto a
b:
	m.G0 = b + 32
	return d
c:
	return 0
}
func Fn34555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, r, s, h, j, t, k, w, x, l, n, o, q i
	var e, f i
	g = 0
	b = l1 + 136
	d = g
	c = g
c:
	if d == 2 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	if r != 2 {
		f = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if s&-2 == 2 {
		f = c
		goto a
	}
	if c&1 == 0 {
		goto e
	}
	h = b + -92
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	k = base.B2i32(j != -1) & base.B2i32(j == t)
	w = *I(p.Add(a, v(u(l1))+44))
	x = *I(p.Add(a, v(u(l1))+148))
	if w != x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto g
	}
	e = base.B2i32(n != l)
b:
	if e == 0 {
		f = 1
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	f = 1
a:
	b = b + 104
	d = d + 1
	c = f
	goto c
d:
	return c & 1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto h
	}
	e = base.B2i32(q != o)
	goto b
g:
	e = base.B2i32(n == l)
	goto b
h:
	e = base.B2i32(q == o)
	goto b
}
func Fn34569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, o, q, r, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == j {
		d = e
		goto a
	}
	b = f
b:
	if b == g {
		d = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	c = l
c:
	if c == k {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn34563(m, l2, o, n, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		c = c + 4
		goto c
	}
	d = 0
a:
	return d
d:
	b = b + 4
	goto b
e:
	return 0
}
func Fn34700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, c, r, s, h, j, t, k, w, x, l, n, o, q i
	var e, f i
	g = 0
	b = l1 + 136
	d = g
	c = g
c:
	if d == 2 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	if r != 2 {
		f = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if s&-2 == 2 {
		f = c
		goto a
	}
	if c&1 == 0 {
		goto e
	}
	h = b + -92
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	k = base.B2i32(j != -1) & base.B2i32(j == t)
	w = *I(p.Add(a, v(u(l1))+44))
	x = *I(p.Add(a, v(u(l1))+148))
	if w != x {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto g
	}
	e = base.B2i32(n != l)
b:
	if e == 0 {
		f = 1
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	f = 1
a:
	b = b + 104
	d = d + 1
	c = f
	goto c
d:
	return c & 1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto h
	}
	e = base.B2i32(q != o)
	goto b
g:
	e = base.B2i32(n == l)
	goto b
h:
	e = base.B2i32(q == o)
	goto b
}
func Fn34715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, o, q, r, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == j {
		d = e
		goto a
	}
	b = f
b:
	if b == g {
		d = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	c = l
c:
	if c == k {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn34709(m, l2, o, n, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		c = c + 4
		goto c
	}
	d = 0
a:
	return d
d:
	b = b + 4
	goto b
e:
	return 0
}
func Fn35455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, c, g, h, j, t, w d
	var x, b, k, y, z, A, B, C, E, l, e, n, o i
	f = d(0)
	x = m.G0
	b = x - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	k = b + 24
	y = Fn29294(m, l0, l1)
	a = m.M
	if y != 0 {
		c = f
		goto a
	}
	z = Fn29538(m, l0, l2)
	a = m.M
	if z != 0 {
		c = f
		goto a
	}
	A = Fn29538(m, l1, l2)
	a = m.M
	if A != 0 {
		c = f
		goto a
	}
	B = Fn35459(m, l2, l0)
	a = m.M
	if B == 0 {
		goto e
	}
	C = Fn35459(m, l2, l1)
	a = m.M
	if C == 0 {
		goto c
	}
	q = Fn35460(m, l2, l0, l1, k)
	a = m.M
	g = q
d:
	*D(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, v(u(b))+8)) = 0
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if base.F64_eq(h, j) != 0 {
		e = 1
		goto b
	}
	l = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		e = l
		goto b
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(j)&9223372036854775807 {
		e = l
		goto b
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	e = base.F64_le(base.F64_abs(base.F64_sub(h, j)), base.F64_mul(t, d(2.220446049250313e-16)))
b:
	w = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	if base.F64_gt(w, d(0)) != 0 {
		goto f
	}
	n = -1
g:
	if e != 0 {
		goto h
	}
	o = n
i:
	return o
a:
	g = c
	goto d
c:
	s = Fn35462(m, l1, l2, l0, k)
	a = m.M
	c = s
	goto a
e:
	E = Fn29593(m, l0, l1)
	a = m.M
	if E == 0 {
		goto c
	}
	r = Fn35461(m, l0, l1, l2, k)
	a = m.M
	g = r
	goto d
f:
	n = 1
	goto g
h:
	o = 0
	goto i
}
func Fn36219(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, j, q, r, e, c, a, d, k, s, t, l, w, n, o, f i
	var g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = base.I32_div_s(q-j, i(80))
	e = r
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if s != 1 {
				f = c
				g = d
			} else {
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				l = 0
				w = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				n = base.B2i32(t == l) & base.B2i32(w != l)
				if n != 0 {
					o = k
				} else {
					o = c
				}
				f = o
				g = d + n
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn36232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, w, x, o, q, y, z, A, C, c, D, E, d, F, G, H i
	var K, e, f, L, N, O, P, Q, R, k, S, l, T, g, U, r i
	var h, s i
	var n, V j
	t = m.G0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*I(p.Add(a, u(l0))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = n
	w = Fn36238(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	o = 0
	if w == o {
		s = o
		goto d
	}
	q = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y == z {
		k = q
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	c = C
e:
	if c != A {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, v(u(l0))+16))
	d = E
g:
	if d != D {
		goto h
	}
	F = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, v(u(l0))+4))
	e = K
i:
	if e == H {
		k = q
		goto a
	}
	f = G
j:
	if f == F {
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if L != N {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if O != P {
		goto b
	}
	k = 0
a:
	s = k
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(s)
	return l0
c:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	l = 16
	T = m.G0
	g = T - l
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l0 + l
	Fn36265(m, g+12)
	a = m.M
	m.G0 = g + l
	U = m.G0
	r = 16
	h = U - r
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l0 + 4
	Fn36265(m, h+12)
	a = m.M
	m.G0 = h + r
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
f:
	R = Fn36264(m, l0, l3, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = R
	c = c + 16
	goto e
h:
	Q = Fn36264(m, l0, l3, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = Q
	d = d + 16
	goto g
k:
	e = e + 16
	goto i
b:
	f = f + 16
	goto j
}
func Fn36393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, j, q, r, e, c, a, d, k, s, t, l, w, n, o, f i
	var g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = base.I32_div_s(q-j, i(80))
	e = r
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if s != 1 {
				f = c
				g = d
			} else {
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				l = 0
				w = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				n = base.B2i32(t == l) & base.B2i32(w != l)
				if n != 0 {
					o = k
				} else {
					o = c
				}
				f = o
				g = d + n
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn36406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, w, x, o, q, y, z, A, C, c, D, E, d, F, G, H i
	var K, e, f, L, N, O, P, Q, R, k, S, l, T, g, U, r i
	var h, s i
	var n, V j
	t = m.G0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*I(p.Add(a, u(l0))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = n
	w = Fn36412(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	o = 0
	if w == o {
		s = o
		goto d
	}
	q = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y == z {
		k = q
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	c = C
e:
	if c != A {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, v(u(l0))+16))
	d = E
g:
	if d != D {
		goto h
	}
	F = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, v(u(l0))+4))
	e = K
i:
	if e == H {
		k = q
		goto a
	}
	f = G
j:
	if f == F {
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if L != N {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if O != P {
		goto b
	}
	k = 0
a:
	s = k
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(s)
	return l0
c:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	l = 16
	T = m.G0
	g = T - l
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l0 + l
	Fn36439(m, g+12)
	a = m.M
	m.G0 = g + l
	U = m.G0
	r = 16
	h = U - r
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l0 + 4
	Fn36439(m, h+12)
	a = m.M
	m.G0 = h + r
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
f:
	R = Fn36438(m, l0, l3, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = R
	c = c + 16
	goto e
h:
	Q = Fn36438(m, l0, l3, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = Q
	d = d + 16
	goto g
k:
	e = e + 16
	goto i
b:
	f = f + 16
	goto j
}
func Fn36536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, j, d, k, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < u(e+4) {
		goto b
	}
	b = Fn36599(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if !(7 <= u(b+-1)) {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706668
	Fn9040(m, d, 9706680, 3542)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706668
	Fn9040(m, c, 9706680, 3542)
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
func Fn36545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, j, d, k, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < u(e+4) {
		goto b
	}
	b = Fn36606(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if !(7 <= u(b+-1)) {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706668
	Fn9040(m, d, 9706680, 3542)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706668
	Fn9040(m, c, 9706680, 3542)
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
func Fn38065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, b, d, c, y, o, l, z, A, B, C, e, f, g, q i
	var r, s, D, h, j, k, t, w i
	x = m.G0
	n = x - 16
	m.G0 = n
	if l0 == l1 {
		goto a
	}
	b = l0
b:
	d = b
c:
	c = d + 168
	if c == l1 {
		goto d
	}
	y = m.G0
	o = 16
	l = y - o
	m.G0 = l
	z = Fn38122(m, l+15, d, c)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	m.G0 = l + o
	if z&base.B2i32(B == A) != 0 {
		d = c
		goto c
	}
	C = Fn29689(m, 18368071, b+32)
	a = m.M
	e = b + 200
	f = C
e:
	if e+-32 != c {
		goto f
	}
	g = b
g:
	if g == c {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+160)), 0, 4))) = f
	g = g + 168
	goto g
a:
	m.G0 = n + 16
	return
d:
	s = d + 168
	D = Fn29689(m, 18368071, b+32)
	a = m.M
	h = b + 200
	j = D
i:
	if h+-32 != s {
		goto j
	}
	k = b
k:
	if k == s {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+160)), 0, 4))) = j
	k = k + 168
	goto k
h:
	b = c
	goto b
f:
	q = Fn29689(m, 18368071, e)
	a = m.M
	if q < f {
		goto l
	}
	r = f
m:
	e = e + 168
	f = r
	goto e
l:
	r = q
	goto m
j:
	t = Fn29689(m, 18368071, h)
	a = m.M
	if t < j {
		goto n
	}
	w = j
o:
	h = h + 168
	j = w
	goto i
n:
	w = t
	goto o
}
func Fn38174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, c, g, h, j, t, w d
	var x, b, k, y, z, A, B, C, E, l, e, n, o i
	f = d(0)
	x = m.G0
	b = x - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	k = b + 24
	y = Fn29538(m, l0, l1)
	a = m.M
	if y != 0 {
		c = f
		goto a
	}
	z = Fn29294(m, l0, l2)
	a = m.M
	if z != 0 {
		c = f
		goto a
	}
	A = Fn38170(m, l1, l2)
	a = m.M
	if A != 0 {
		c = f
		goto a
	}
	B = Fn29593(m, l2, l0)
	a = m.M
	if B == 0 {
		goto e
	}
	C = Fn38178(m, l2, l1)
	a = m.M
	if C == 0 {
		goto c
	}
	q = Fn35461(m, l2, l0, l1, k)
	a = m.M
	g = q
d:
	*D(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, v(u(b))+8)) = 0
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if base.F64_eq(h, j) != 0 {
		e = 1
		goto b
	}
	l = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		e = l
		goto b
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(j)&9223372036854775807 {
		e = l
		goto b
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	e = base.F64_le(base.F64_abs(base.F64_sub(h, j)), base.F64_mul(t, d(2.220446049250313e-16)))
b:
	w = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	if base.F64_gt(w, d(0)) != 0 {
		goto f
	}
	n = -1
g:
	if e != 0 {
		goto h
	}
	o = n
i:
	return o
a:
	g = c
	goto d
c:
	s = Fn35460(m, l1, l2, l0, k)
	a = m.M
	c = s
	goto a
e:
	E = Fn38178(m, l0, l1)
	a = m.M
	if E == 0 {
		goto c
	}
	r = Fn35462(m, l0, l1, l2, k)
	a = m.M
	g = r
	goto d
f:
	n = 1
	goto g
h:
	o = 0
	goto i
}
func Fn38175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, c, g, h, j, t, w d
	var x, b, k, y, z, A, B, C, E, l, e, n, o i
	f = d(0)
	x = m.G0
	b = x - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	k = b + 24
	y = Fn38170(m, l0, l1)
	a = m.M
	if y != 0 {
		c = f
		goto a
	}
	z = Fn38170(m, l0, l2)
	a = m.M
	if z != 0 {
		c = f
		goto a
	}
	A = Fn29294(m, l1, l2)
	a = m.M
	if A != 0 {
		c = f
		goto a
	}
	B = Fn38178(m, l2, l0)
	a = m.M
	if B == 0 {
		goto e
	}
	C = Fn29593(m, l2, l1)
	a = m.M
	if C == 0 {
		goto c
	}
	q = Fn35462(m, l2, l0, l1, k)
	a = m.M
	g = q
d:
	*D(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, v(u(b))+8)) = 0
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if base.F64_eq(h, j) != 0 {
		e = 1
		goto b
	}
	l = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		e = l
		goto b
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(j)&9223372036854775807 {
		e = l
		goto b
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	e = base.F64_le(base.F64_abs(base.F64_sub(h, j)), base.F64_mul(t, d(2.220446049250313e-16)))
b:
	w = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	if base.F64_gt(w, d(0)) != 0 {
		goto f
	}
	n = -1
g:
	if e != 0 {
		goto h
	}
	o = n
i:
	return o
a:
	g = c
	goto d
c:
	s = Fn35461(m, l1, l2, l0, k)
	a = m.M
	c = s
	goto a
e:
	E = Fn35459(m, l0, l1)
	a = m.M
	if E == 0 {
		goto c
	}
	r = Fn35460(m, l0, l1, l2, k)
	a = m.M
	g = r
	goto d
f:
	n = 1
	goto g
h:
	o = 0
	goto i
}
func Fn38374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, b, d, c, y, o, l, z, A, B, C, e, f, g, q i
	var r, s, D, h, j, k, t, w i
	x = m.G0
	n = x - 16
	m.G0 = n
	if l0 == l1 {
		goto a
	}
	b = l0
b:
	d = b
c:
	c = d + 168
	if c == l1 {
		goto d
	}
	y = m.G0
	o = 16
	l = y - o
	m.G0 = l
	z = Fn38429(m, l+15, d, c)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	m.G0 = l + o
	if z&base.B2i32(B == A) != 0 {
		d = c
		goto c
	}
	C = Fn30129(m, 18368082, b+32)
	a = m.M
	e = b + 200
	f = C
e:
	if e+-32 != c {
		goto f
	}
	g = b
g:
	if g == c {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+160)), 0, 4))) = f
	g = g + 168
	goto g
a:
	m.G0 = n + 16
	return
d:
	s = d + 168
	D = Fn30129(m, 18368082, b+32)
	a = m.M
	h = b + 200
	j = D
i:
	if h+-32 != s {
		goto j
	}
	k = b
k:
	if k == s {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+160)), 0, 4))) = j
	k = k + 168
	goto k
h:
	b = c
	goto b
f:
	q = Fn30129(m, 18368082, e)
	a = m.M
	if q < f {
		goto l
	}
	r = f
m:
	e = e + 168
	f = r
	goto e
l:
	r = q
	goto m
j:
	t = Fn30129(m, 18368082, h)
	a = m.M
	if t < j {
		goto n
	}
	w = j
o:
	h = h + 168
	j = w
	goto i
n:
	w = t
	goto o
}
func Fn38662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, b, d, c, y, o, l, z, A, B, C, e, f, g, q i
	var r, s, D, h, j, k, t, w i
	x = m.G0
	n = x - 16
	m.G0 = n
	if l0 == l1 {
		goto a
	}
	b = l0
b:
	d = b
c:
	c = d + 168
	if c == l1 {
		goto d
	}
	y = m.G0
	o = 16
	l = y - o
	m.G0 = l
	z = Fn38714(m, l+15, d, c)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	m.G0 = l + o
	if z&base.B2i32(B == A) != 0 {
		d = c
		goto c
	}
	C = Fn29689(m, 18368067, b+32)
	a = m.M
	e = b + 200
	f = C
e:
	if e+-32 != c {
		goto f
	}
	g = b
g:
	if g == c {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+160)), 0, 4))) = f
	g = g + 168
	goto g
a:
	m.G0 = n + 16
	return
d:
	s = d + 168
	D = Fn29689(m, 18368067, b+32)
	a = m.M
	h = b + 200
	j = D
i:
	if h+-32 != s {
		goto j
	}
	k = b
k:
	if k == s {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+160)), 0, 4))) = j
	k = k + 168
	goto k
h:
	b = c
	goto b
f:
	q = Fn29689(m, 18368067, e)
	a = m.M
	if q < f {
		goto l
	}
	r = f
m:
	e = e + 168
	f = r
	goto e
l:
	r = q
	goto m
j:
	t = Fn29689(m, 18368067, h)
	a = m.M
	if t < j {
		goto n
	}
	w = j
o:
	h = h + 168
	j = w
	goto i
n:
	w = t
	goto o
}
func Fn38905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, b, d, c, y, o, l, z, A, B, C, e, f, g, q i
	var r, s, D, h, j, k, t, w i
	x = m.G0
	n = x - 16
	m.G0 = n
	if l0 == l1 {
		goto a
	}
	b = l0
b:
	d = b
c:
	c = d + 168
	if c == l1 {
		goto d
	}
	y = m.G0
	o = 16
	l = y - o
	m.G0 = l
	z = Fn38957(m, l+15, d, c)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	m.G0 = l + o
	if z&base.B2i32(B == A) != 0 {
		d = c
		goto c
	}
	C = Fn30129(m, 18368078, b+32)
	a = m.M
	e = b + 200
	f = C
e:
	if e+-32 != c {
		goto f
	}
	g = b
g:
	if g == c {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+160)), 0, 4))) = f
	g = g + 168
	goto g
a:
	m.G0 = n + 16
	return
d:
	s = d + 168
	D = Fn30129(m, 18368078, b+32)
	a = m.M
	h = b + 200
	j = D
i:
	if h+-32 != s {
		goto j
	}
	k = b
k:
	if k == s {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+160)), 0, 4))) = j
	k = k + 168
	goto k
h:
	b = c
	goto b
f:
	q = Fn30129(m, 18368078, e)
	a = m.M
	if q < f {
		goto l
	}
	r = f
m:
	e = e + 168
	f = r
	goto e
l:
	r = q
	goto m
j:
	t = Fn30129(m, 18368078, h)
	a = m.M
	if t < j {
		goto n
	}
	w = j
o:
	h = h + 168
	j = w
	goto i
n:
	w = t
	goto o
}
func Fn39314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, l, n, a, j, c, o, q, d, r, s, k, t, w, e, f i
	var g i
	h = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(b, v(u(l0))+4))
	a = n
	j = h
	c = h
d:
	if a == l {
		e = j
		f = c
		goto a
	}
	if c&1 != 0 {
		goto e
	}
	o = Fn39239(m, a, l1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		g = 1
		goto c
	}
	d = 0
	r = Fn35239(m, a, l1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = d
		f = d
		goto a
	}
	g = d
c:
	a = a + 24
	j = 1
	c = g
	goto d
a:
	return f & e & 1
e:
	k = 1
	t = Fn35239(m, a, l1)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		g = k
		goto c
	}
	e = 0
	f = k
	goto a
b:
	return 0
}
func Fn39315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, l, n, a, j, c, o, q, d, r, s, k, t, w, e, f i
	var g i
	h = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(b, v(u(l0))+4))
	a = n
	j = h
	c = h
d:
	if a == l {
		e = j
		f = c
		goto a
	}
	if c&1 != 0 {
		goto e
	}
	o = Fn39240(m, a, l1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		g = 1
		goto c
	}
	d = 0
	r = Fn35240(m, a, l1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = d
		f = d
		goto a
	}
	g = d
c:
	a = a + 24
	j = 1
	c = g
	goto d
a:
	return f & e & 1
e:
	k = 1
	t = Fn35240(m, a, l1)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		g = k
		goto c
	}
	e = 0
	f = k
	goto a
b:
	return 0
}
func Fn39318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, l, n, a, j, c, o, q, d, r, s, k, t, w, e, f i
	var g i
	h = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(b, v(u(l0))+4))
	a = n
	j = h
	c = h
d:
	if a == l {
		e = j
		f = c
		goto a
	}
	if c&1 != 0 {
		goto e
	}
	o = Fn39243(m, a, l1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		g = 1
		goto c
	}
	d = 0
	r = Fn35242(m, a, l1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = d
		f = d
		goto a
	}
	g = d
c:
	a = a + 24
	j = 1
	c = g
	goto d
a:
	return f & e & 1
e:
	k = 1
	t = Fn35242(m, a, l1)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		g = k
		goto c
	}
	e = 0
	f = k
	goto a
b:
	return 0
}
func Fn39319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, l, n, a, j, c, o, q, d, r, s, k, t, w, e, f i
	var g i
	h = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(b, v(u(l0))+4))
	a = n
	j = h
	c = h
d:
	if a == l {
		e = j
		f = c
		goto a
	}
	if c&1 != 0 {
		goto e
	}
	o = Fn39244(m, a, l1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		g = 1
		goto c
	}
	d = 0
	r = Fn35243(m, a, l1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = d
		f = d
		goto a
	}
	g = d
c:
	a = a + 24
	j = 1
	c = g
	goto d
a:
	return f & e & 1
e:
	k = 1
	t = Fn35243(m, a, l1)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		g = k
		goto c
	}
	e = 0
	f = k
	goto a
b:
	return 0
}
func Fn39659(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, g, o, q, r, s, e, t, w, x, f, y, z i
	var h, A, B, C, j, D, E, F, G, H, k, J, K, L, N, O i
	var P, c i
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = Fn39673(m, l)
	a = m.M
	if n != 0 {
		c = d
		goto a
	}
	b = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	r = Fn39686(m, b)
	a = m.M
	s = Fn30039(m, b, o, q, r)
	a = m.M
	if s != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	t = *I(p.Add(a, v(u(l0))+220))
	w = *I(p.Add(a, v(u(l0))+224))
	if t|w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+56))
	if x != 2 {
		goto d
	}
	f = base.B2i32(e != -1)
b:
	if f == 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = Fn39673(m, y)
	a = m.M
	if z != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(b))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	C = Fn39688(m, b)
	a = m.M
	j = Fn30039(m, b, A, B, C)
	a = m.M
	D = *I(p.Add(a, v(u(b))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn39686(m, b)
	a = m.M
	G = Fn39688(m, b)
	a = m.M
	H = Fn30039(m, b, E, F, G)
	a = m.M
	if j != 0-H {
		c = 0
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
e:
	k = *I(p.Add(a, v(u(l0))+24))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+16))
	N = Fn39689(m, L)
	a = m.M
	O = Fn30036(m, J, K, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	c = base.B2i32(O == -1)
a:
	return c
c:
	f = base.B2i32(e == 1)
	goto b
d:
	f = base.B2i32(e == 0)
	goto b
f:
	return 0
}
func Fn39660(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, g, o, q, r, s, e, t, w, x, f, y, z i
	var h, A, B, C, j, D, E, F, G, H, k, J, K, L, N, O i
	var P, c i
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = Fn39673(m, l)
	a = m.M
	if n != 0 {
		c = d
		goto a
	}
	b = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	r = Fn39688(m, b)
	a = m.M
	s = Fn30039(m, b, o, q, r)
	a = m.M
	if s != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	t = *I(p.Add(a, v(u(l0))+220))
	w = *I(p.Add(a, v(u(l0))+224))
	if t|w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+56))
	if x != 2 {
		goto d
	}
	f = base.B2i32(e != -1)
b:
	if f == 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = Fn39673(m, y)
	a = m.M
	if z != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(b))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	C = Fn39686(m, b)
	a = m.M
	j = Fn30039(m, b, A, B, C)
	a = m.M
	D = *I(p.Add(a, v(u(b))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn39688(m, b)
	a = m.M
	G = Fn39686(m, b)
	a = m.M
	H = Fn30039(m, b, E, F, G)
	a = m.M
	if j != 0-H {
		c = 0
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
e:
	k = *I(p.Add(a, v(u(l0))+28))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+20))
	N = Fn39689(m, L)
	a = m.M
	O = Fn30036(m, J, K, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	c = base.B2i32(O == -1)
a:
	return c
c:
	f = base.B2i32(e == 1)
	goto b
d:
	f = base.B2i32(e == 0)
	goto b
f:
	return 0
}
func Fn39696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, f, g, l, h, c, j, n, o, q i
	var r, s, t, w d
	k = m.G0
	b = k - 32
	m.G0 = b
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = r
	s = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = s
	e = 0
	for {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		t = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
		*D(p.Add(a, v(u(b))+8)) = t
		w = *D(p.Add(a, v(u(f))+8))
		*D(p.Add(a, u(b))) = w
		g = 16
		l = m.G0
		h = 32
		c = l - h
		m.G0 = c
		j = c + g
		Fn29877(m, b+g, j)
		a = m.M
		Fn29877(m, b, c)
		a = m.M
		n = Fn29840(m, j, c)
		a = m.M
		m.G0 = c + h
		if n == 0 {
			break
		}
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 68, 4)))
		if u(q) <= u(e) {
			break
		}
		Fn30113(m, l2, 1)
		a = m.M
		e = e + 1
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn39986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, d, o, q, e, f, r, s, b, t, g, h, k, l i
	var w, x j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		c = l0
		goto a
	case 1:
		goto b
	default:
		l = 0
	}
c:
	return l
a:
	d = 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = o + q*28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	b = 24
	t = base.I32_div_s(s-f, b)
	g = t + -1
	h = base.I32_rem_s(r+l3, g)
	k = f + h>>31&g*b + h*b
	w = *J(p.Add(a, base.MemoryEA(m, v(u(k+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+d)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = x
	l = 1
	goto c
b:
	c = l1
	goto a
}
func Fn40241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, d, o, q, e, f, r, s, b, t, g, h, k, l i
	var w, x j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		c = l0
		goto a
	case 1:
		goto b
	default:
		l = 0
	}
c:
	return l
a:
	d = 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = o + q*28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	b = 24
	t = base.I32_div_s(s-f, b)
	g = t + -1
	h = base.I32_rem_s(r+l3, g)
	k = f + h>>31&g*b + h*b
	w = *J(p.Add(a, base.MemoryEA(m, v(u(k+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+d)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = x
	l = 1
	goto c
b:
	c = l1
	goto a
}
func Fn40466(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, b, i, j, k, l, c, n, o, q, r, e, f, g, s d
	h = d(0)
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	i = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	j = base.F64_sub(b, i)
	k = *D(p.Add(a, u(l1)))
	l = base.F64_sub(k, b)
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	o = base.F64_sub(c, n)
	q = *D(p.Add(a, v(u(l1))+8))
	r = base.F64_sub(q, c)
	if base.F64_lt(c, q) != 0 {
		e = base.F64_add(base.F64_mul(r, r), h)
	} else {
		e = h
	}
	if base.F64_gt(c, n) != 0 {
		f = base.F64_add(base.F64_mul(o, o), e)
	} else {
		f = e
	}
	if base.F64_lt(b, k) != 0 {
		g = base.F64_add(base.F64_mul(l, l), f)
	} else {
		g = f
	}
	if base.F64_gt(b, i) != 0 {
		s = base.F64_add(base.F64_mul(j, j), g)
	} else {
		s = g
	}
	return s
}
func Fn40498(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, b, h, j, k, l, n, o, e, c, q, r i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != f {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = g + 24
	b = *I(p.Add(a, v(u(l0))+32))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+40))
	if u(l) < 2 {
		goto d
	}
	e = -24
e:
	if o != h+e {
		goto b
	}
	c = l0 + 32
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = q + 24
	Fn40502(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
b:
	return
c:
	*I(p.Add(a, u(l0))) = d + 24
	goto b
a:
	return
d:
	e = 0
	goto e
}
func Fn40517(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 int32) {
	a := m.M
	var A, c, f, o, q, k, e, r, C, s, E i
	var t, l, w, F, n, G, x, y, H d
	var g, h, z j
	A = m.G0
	c = A - 32
	m.G0 = c
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.F64_sub(l4, l3)
	*D(p.Add(a, v(u(c))+8)) = base.F64_sub(l2, l3)
	f = c + 8
	t = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(l, t) == 0 {
		n = l
		goto a
	}
	w = base.F64_neg(l)
	*D(p.Add(a, v(u(f))+8)) = w
	F = *D(p.Add(a, u(f)))
	*D(p.Add(a, u(f))) = base.F64_neg(F)
	n = w
a:
	if base.F64_eq(n, d(0)) != 0 {
		x = t
		goto b
	}
	G = *D(p.Add(a, u(f)))
	x = base.F64_div(base.F64_mul(G, d(1e+06)), n)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = x
	y = *D(p.Add(a, v(u(c))+8))
	if base.F64_ge(y, d(0)) == 0 {
		goto c
	}
	H = *D(p.Add(a, v(u(c))+16))
	if base.F64_le(y, H) != 0 {
		goto d
	}
c:
	o = 0
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = g
	*J(p.Add(a, v(u(l0))+16)) = g
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = g
	*J(p.Add(a, v(u(l0))+40)) = g
	q = 10841320
	*I(p.Add(a, v(u(l0))+8)) = q
	*I(p.Add(a, v(u(l0))+32)) = q
	k = o
e:
	e = l0 + k
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = h
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = z
	r = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = h
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 1))) = b(C)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = z
	s = k + r
	if s != 112 {
		k = s
		goto e
	}
f:
	m.G0 = c + 32
	return
d:
	Fn30947(m, l0, l1, c+8, l5)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto f
	}
	return
}
func Fn40751(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, b, h, j, k, l, n, o, e, c, q, r i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != f {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = g + 24
	b = *I(p.Add(a, v(u(l0))+32))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+40))
	if u(l) < 2 {
		goto d
	}
	e = -24
e:
	if o != h+e {
		goto b
	}
	c = l0 + 32
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = q + 24
	Fn40755(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
b:
	return
c:
	*I(p.Add(a, u(l0))) = d + 24
	goto b
a:
	return
d:
	e = 0
	goto e
}
func Fn42005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, c, z, k, l, A, B, C, E, e, t, F, G, n, o, H d
	var I, J, K, b, w, x, L, N, q, O, P, Q, R, S d
	var T, f, r, U, V, g, s, W, h i
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	T = m.G0
	f = T - 16
	m.G0 = f
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			U = Fn11984(m, c, f)
			a = m.M
			k = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			l = *D(p.Add(a, u(f)))
			switch U & 3 {
			default:
				A = Fn11982(m, l, k)
				a = m.M
				e = A
			case 1:
				B = Fn11985(m, l, k, 1)
				a = m.M
				e = base.F64_neg(B)
			case 2:
				C = Fn11982(m, l, k)
				a = m.M
				e = base.F64_neg(C)
			case 3:
				E = Fn11985(m, l, k, 1)
				a = m.M
				e = E
			}
		} else {
			e = base.F64_sub(c, c)
		}
	} else {
		if u(r) < 1044816030 {
			e = d(1)
		} else {
			z = Fn11982(m, c, d(0))
			a = m.M
			e = z
		}
	}
	m.G0 = f + 16
	t = d(1)
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	V = m.G0
	g = V - 16
	m.G0 = g
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(s) {
		if u(s) < 2146435072 {
			W = Fn11984(m, c, g)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			o = *D(p.Add(a, u(g)))
			switch W & 3 {
			default:
				H = Fn11985(m, o, n, 1)
				a = m.M
				b = H
			case 1:
				I = Fn11982(m, o, n)
				a = m.M
				b = I
			case 2:
				J = Fn11985(m, o, n, 1)
				a = m.M
				b = base.F64_neg(J)
			case 3:
				K = Fn11982(m, o, n)
				a = m.M
				b = base.F64_neg(K)
			}
		} else {
			b = base.F64_sub(c, c)
		}
	} else {
		if u(s) < 1045430272 {
			b = c
		} else {
			G = Fn11985(m, c, d(0), 0)
			a = m.M
			b = G
		}
	}
	m.G0 = g + 16
	w = base.F64_div(t, base.F64_sqrt(base.F64_sub(t, base.F64_mul(base.F64_mul(F, b), b))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(y, e), w)
	x = *D(p.Add(a, u(l2)))
	h = l0 + 312
	L = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	N = *D(p.Add(a, u(l3)))
	q = base.F64_mul(b, b)
	O = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	P = *D(p.Add(a, v(u(h))+24))
	Q = *D(p.Add(a, v(u(h))+16))
	R = *D(p.Add(a, v(u(h))+8))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(e, base.F64_mul(x, base.F64_mul(x, d(0.5))))), w), base.F64_sub(base.F64_sub(base.F64_mul(L, N), base.F64_mul(base.F64_mul(b, e), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, O), P)), Q)), R))), S))
	return
}
func Fn42202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l i
	var n, o j
	_ = k
	c = m.G0
	d = Fn9012(m, 504)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = Fn41958(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10914064
	Fn42203(m, b+8, b+296)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 10913588
	return b
a:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 504)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	k = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn42211(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var F, q, b, G, h, k, H, I, J, K, c, A, r, s, B, t d
	var C, w, L, E, N, l, n, O, P, Q, R, e d
	var S, f, x, T, o, y, U, g, z, V i
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = base.F64_add(q, q)
	S = m.G0
	f = S - 16
	m.G0 = f
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(x) {
		if u(x) < 2146435072 {
			T = Fn11984(m, b, f)
			a = m.M
			h = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			k = *D(p.Add(a, u(f)))
			switch T & 3 {
			default:
				H = Fn11982(m, k, h)
				a = m.M
				c = H
			case 1:
				I = Fn11985(m, k, h, 1)
				a = m.M
				c = base.F64_neg(I)
			case 2:
				J = Fn11982(m, k, h)
				a = m.M
				c = base.F64_neg(J)
			case 3:
				K = Fn11985(m, k, h, 1)
				a = m.M
				c = K
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(x) < 1044816030 {
			c = d(1)
		} else {
			G = Fn11982(m, b, d(0))
			a = m.M
			c = G
		}
	}
	m.G0 = f + 16
	A = d(0)
	y = 32
	s = F
	t = A
	w = A
	o = y
	r = s
	B = t
	C = w
	for {
		if o == -8 {
			break
		}
		L = *D(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8)))
		E = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(c, c), r), C), L)
		y = o + -8
		s = E
		t = E
		w = r
		o = y
		r = s
		B = t
		C = w
		continue
		break
	}
	U = m.G0
	g = U - 16
	m.G0 = g
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(z) {
		if u(z) < 2146435072 {
			V = Fn11984(m, b, g)
			a = m.M
			l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			n = *D(p.Add(a, u(g)))
			switch V & 3 {
			default:
				O = Fn11985(m, n, l, 1)
				a = m.M
				e = O
			case 1:
				P = Fn11982(m, n, l)
				a = m.M
				e = P
			case 2:
				Q = Fn11985(m, n, l, 1)
				a = m.M
				e = base.F64_neg(Q)
			case 3:
				R = Fn11982(m, n, l)
				a = m.M
				e = base.F64_neg(R)
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(z) < 1045430272 {
			e = b
		} else {
			N = Fn11985(m, b, d(0), 0)
			a = m.M
			e = N
		}
	}
	m.G0 = g + 16
	return base.F64_add(base.F64_mul(B, e), q)
}
func Fn42306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, e, l, b, n, o, f, d, q, g, c i
	var r, h j
	k = m.G0
	e = Fn9012(m, 352)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn41958(m, e, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = h
		*I(p.Add(a, u(b))) = 10922556
		f = b + 8
		d = b + 296
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 4607182418800017408
		Fn42263(m, f, d)
		a = m.M
		q = m.G0
		g = 16
		c = q - g
		m.G0 = c
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 4609753056924675352
		Fn42315(m, f, b+328, c+8)
		a = m.M
		m.G0 = c + g
		*I(p.Add(a, u(b))) = 10922192
		return b
	}
	o = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	Fn9018(m, e, 352)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, G, q, r, H, I, J, K, c, L, h, N, O, P, Q, s d
	var E, F, R, S, b, T, t, w, U, V, W, X, e, Y, Z, x d
	var y, aa, ab, ac, ad, f d
	var ae, k, z, af, ag, l, A, ah, ai, n, B, aj, ak, o, C, al i
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ae = m.G0
	k = ae - 16
	m.G0 = k
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(z) {
		if u(z) < 2146435072 {
			af = Fn11984(m, g, k)
			a = m.M
			q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			r = *D(p.Add(a, u(k)))
			switch af & 3 {
			default:
				H = Fn11985(m, r, q, 1)
				a = m.M
				c = H
			case 1:
				I = Fn11982(m, r, q)
				a = m.M
				c = I
			case 2:
				J = Fn11985(m, r, q, 1)
				a = m.M
				c = base.F64_neg(J)
			case 3:
				K = Fn11982(m, r, q)
				a = m.M
				c = base.F64_neg(K)
			}
		} else {
			c = base.F64_sub(g, g)
		}
	} else {
		if u(z) < 1045430272 {
			c = g
		} else {
			G = Fn11985(m, g, d(0), 0)
			a = m.M
			c = G
		}
	}
	m.G0 = k + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	h = *D(p.Add(a, u(l2)))
	ag = m.G0
	l = ag - 16
	m.G0 = l
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(A) {
		if u(A) < 2146435072 {
			ah = Fn11984(m, h, l)
			a = m.M
			O = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			P = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			Q = Fn11988(m, O, P, ah&1)
			a = m.M
			s = Q
		} else {
			s = base.F64_sub(h, h)
		}
	} else {
		if u(A) < 1044381696 {
			s = h
		} else {
			N = Fn11988(m, h, d(0), 0)
			a = m.M
			s = N
		}
	}
	m.G0 = l + 16
	E = d(1)
	F = base.F64_div(d(1), base.F64_mul(s, base.F64_sqrt(base.F64_sub(E, base.F64_mul(c, base.F64_mul(L, c))))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = F
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 8)))
	S = *D(p.Add(a, u(l5)))
	b = base.F64_mul(R, S)
	ai = m.G0
	n = ai - 16
	m.G0 = n
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(B) {
		if u(B) < 2146435072 {
			aj = Fn11984(m, b, n)
			a = m.M
			t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
			w = *D(p.Add(a, u(n)))
			switch aj & 3 {
			default:
				U = Fn11982(m, w, t)
				a = m.M
				e = U
			case 1:
				V = Fn11985(m, w, t, 1)
				a = m.M
				e = base.F64_neg(V)
			case 2:
				W = Fn11982(m, w, t)
				a = m.M
				e = base.F64_neg(W)
			case 3:
				X = Fn11985(m, w, t, 1)
				a = m.M
				e = X
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(B) < 1044816030 {
			e = d(1)
		} else {
			T = Fn11982(m, b, d(0))
			a = m.M
			e = T
		}
	}
	m.G0 = n + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(F, base.F64_sub(E, e))
	Y = *D(p.Add(a, u(l6)))
	ak = m.G0
	o = ak - 16
	m.G0 = o
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(C) {
		if u(C) < 2146435072 {
			al = Fn11984(m, b, o)
			a = m.M
			x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			y = *D(p.Add(a, u(o)))
			switch al & 3 {
			default:
				aa = Fn11985(m, y, x, 1)
				a = m.M
				f = aa
			case 1:
				ab = Fn11982(m, y, x)
				a = m.M
				f = ab
			case 2:
				ac = Fn11985(m, y, x, 1)
				a = m.M
				f = base.F64_neg(ac)
			case 3:
				ad = Fn11982(m, y, x)
				a = m.M
				f = base.F64_neg(ad)
			}
		} else {
			f = base.F64_sub(b, b)
		}
	} else {
		if u(C) < 1045430272 {
			f = b
		} else {
			Z = Fn11985(m, b, d(0), 0)
			a = m.M
			f = Z
		}
	}
	m.G0 = o + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(Y, f)
	return
}
func Fn42512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, Q, R, S, h, y, T, z, g, l, A i
	var U, V, o, W, X, Y, B, C, E, Z, aa, n, r, ab, ac, ad d
	var ae, af, F, ag, G, b, f, c, s, e, H, I, ah, ai, K, L d
	var t, q, aj, ak, al d
	var w, x, am, N, O j
	_ = T
	P = base.AtomicLoad32_8u(m, i(0), i(18375136))
	if P&1 != 0 {
		goto d
	}
	Q = Fn8947(m, 18375136)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	if Q == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375128, 8))) = 4609753056924675352
	Fn8949(m, 18375136)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
d:
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	o = base.F64_div(base.F64_neg(U), V)
	w = base.I64_reinterpret_f64(o)
	h = base.I32_wrap_i64(j(v(w)>>52)) & 2047
	if 63 <= u(h+-969) {
		goto g
	}
	y = h
h:
	T = 0
	Y = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	C = base.F64_add(base.F64_mul(o, Y), B)
	E = base.F64_sub(C, B)
	Z = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	aa = *D(p.Add(a, k[12]))
	n = base.F64_add(base.F64_mul(E, Z), base.F64_add(base.F64_mul(E, aa), o))
	r = base.F64_mul(n, n)
	ab = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	ac = *D(p.Add(a, k[13]))
	ad = *D(p.Add(a, k[14]))
	ae = *D(p.Add(a, k[15]))
	x = base.I64_reinterpret_f64(C)
	z = base.I32_wrap_i64(x) << 4 & 2032
	af = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 9729496, 8)))
	F = base.F64_add(base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(n, ab), ac)), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(n, ad), ae)), base.F64_add(af, n)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(z+i(k[16]))), 0, 8)))
	N = am + x<<45
	if y != 0 {
		goto i
	}
	ag = Fn11977(m, F, N, x)
	a = m.M
	b = ag
a:
	O = base.I64_reinterpret_f64(b)
	g = base.I32_wrap_i64(j(v(O)>>32)) & 2147483647
	if u(g) < 1141899264 {
		goto j
	}
	if base.F64_ne(b, b) != 0 {
		t = b
		goto c
	}
	q = base.F64_copysign(d(1.5707963267948966), b)
f:
	aj = *D(p.Add(a, base.MemoryEA(m, 0, 18375128, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(aj, base.F64_add(q, q))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	al = *D(p.Add(a, v(u(l0))+96))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_div(ak, al)
	return
e:
	return
g:
	if !(969 <= u(h)) {
		b = d(1)
		goto a
	}
	if u(h) < 1033 {
		y = 0
		goto h
	}
	if w == -4503599627370496 {
		b = d(0)
		goto a
	}
	if h == 2047 {
		b = base.F64_add(o, d(1))
		goto a
	}
	if !(-1 < w) {
		W = Fn9792(m, 0)
		a = m.M
		b = W
		goto a
	}
	X = Fn9791(m, 0)
	a = m.M
	b = X
	goto a
i:
	G = base.F64_reinterpret_i64(N)
	b = base.F64_add(base.F64_mul(G, F), G)
	goto a
c:
	q = t
	goto f
j:
	if 1071382527 < u(g) {
		goto k
	}
	if 1044381696 <= u(g) {
		c = b
		l = -1
		goto b
	}
	t = b
	goto c
b:
	s = base.F64_mul(c, c)
	e = base.F64_mul(s, s)
	H = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	I = base.F64_mul(s, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(g) {
		goto l
	}
	q = base.F64_sub(c, base.F64_mul(c, base.F64_add(H, I)))
	goto f
k:
	f = base.F64_abs(b)
	if 1072889855 < u(g) {
		goto m
	}
	if 1072037887 < u(g) {
		goto n
	}
	c = base.F64_div(base.F64_add(base.F64_add(f, f), d(-1)), base.F64_add(f, d(2)))
	l = 0
	goto b
m:
	if 1073971199 < u(g) {
		goto o
	}
	c = base.F64_div(base.F64_add(f, d(-1.5)), base.F64_add(base.F64_mul(f, d(1.5)), d(1)))
	l = 2
	goto b
n:
	c = base.F64_div(base.F64_add(f, d(-1)), base.F64_add(f, d(1)))
	l = 1
	goto b
o:
	c = base.F64_div(d(-1), f)
	l = 3
	goto b
l:
	A = l << 3
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 9826080, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 9826112, 8)))
	K = base.F64_sub(ah, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(H, I)), ai), c))
	if O < 0 {
		goto p
	}
	L = K
q:
	t = L
	goto c
p:
	L = base.F64_neg(K)
	goto q
}
func Fn42794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l i
	var n, o j
	_ = k
	c = m.G0
	d = Fn9012(m, 352)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = Fn41958(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10965404
	Fn42757(m, l1, b+8, b+296, 5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 10965032
	return b
a:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 352)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	k = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn42801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l i
	var n, o j
	_ = k
	c = m.G0
	d = Fn9012(m, 352)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = Fn41958(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10965936
	Fn42757(m, l1, b+8, b+296, 6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 10965568
	return b
a:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 352)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	k = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn42949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, t, k, x, g, r, y, z, A, h, s, B i
	var C, e, E, l, n, F, G, H, I, b, f, J, K, o, q, L d
	var N, O, P, c d
	w = m.G0
	t = 16
	k = w - t
	m.G0 = k
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = base.F64_mul(C, d(0.8855))
	x = m.G0
	g = x - t
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			y = Fn11984(m, e, g)
			a = m.M
			l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			n = *D(p.Add(a, u(g)))
			switch y & 3 {
			default:
				F = Fn11985(m, n, l, 1)
				a = m.M
				b = F
			case 1:
				G = Fn11982(m, n, l)
				a = m.M
				b = G
			case 2:
				H = Fn11985(m, n, l, 1)
				a = m.M
				b = base.F64_neg(H)
			case 3:
				I = Fn11982(m, n, l)
				a = m.M
				b = base.F64_neg(I)
			}
		} else {
			b = base.F64_sub(e, e)
		}
	} else {
		if u(r) < 1045430272 {
			b = e
		} else {
			E = Fn11985(m, e, d(0), 0)
			a = m.M
			b = E
		}
	}
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_mul(b, d(0.88022))
	f = Fn42012(m, k+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return
	}
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	A = m.G0
	h = A - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(s) {
		if u(s) < 2146435072 {
			B = Fn11984(m, f, h)
			a = m.M
			o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			q = *D(p.Add(a, u(h)))
			switch B & 3 {
			default:
				L = Fn11982(m, q, o)
				a = m.M
				c = L
			case 1:
				N = Fn11985(m, q, o, 1)
				a = m.M
				c = base.F64_neg(N)
			case 2:
				O = Fn11982(m, q, o)
				a = m.M
				c = base.F64_neg(O)
			case 3:
				P = Fn11985(m, q, o, 1)
				a = m.M
				c = P
			}
		} else {
			c = base.F64_sub(f, f)
		}
	} else {
		if u(s) < 1044816030 {
			c = d(1)
		} else {
			K = Fn11982(m, f, d(0))
			a = m.M
			c = K
		}
	}
	m.G0 = h + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, base.F64_mul(J, d(0.92483)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(f, d(1.38725))
	m.G0 = k + 16
	return
}
func Fn43655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, c, j, k, l, n, o, q, r, d, s, t i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 6204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	f = *I(p.Add(a, v(u(l2))+3380))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6204, 4))) = 0
	g = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4))) = 0
	h = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(h+380)), 0, 4))) = 0
	c = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 3380, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3380, 4))) = k
	l = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4))) = c
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4404, 1))) = b(n)
	o = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+380)), 0, 4))) = c + 12
	q = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6204, 4))) = q
	r = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r+544)), 0, 4)))
	if d != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3756, 4)))
		*I(p.Add(a, v(u(l0))+8)) = s
		t = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(d))+3756)) = t
		return l0
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	return l0
}
func Fn43670(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, e, l, n, o, b, q, r, s, t, w, x, c i
	var y, f j
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	h = *I(p.Add(a, v(u(l0))+v(k[17])))
	if h < d {
		e = g
	} else {
		e = l0 + 4604
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e+o*36)), 0, 4)))
	if b == l {
		c = d
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 4)))
		if q != 0 {
			c = 1
		} else {
			r = *I(p.Add(a, v(u(b))+432))
			if r != 2 {
				y = *J(p.Add(a, v(u(b))+344))
				f = y
			} else {
				s = *I(p.Add(a, v(u(b))+384))
				t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
				w = *I(p.Add(a, v(u(b))+336))
				x = *I(p.Add(a, v(u(b))+364))
				f = base.I64_extend_i32_s(t + w - x)
			}
			c = base.B2i32(f != 0)
		}
	}
	return c
}
func Fn43782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, d, h, b, j, l, n, o, q, r, s, t i
	_, _ = l, o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4604, 4)))
	f = *I(p.Add(a, v(u(l1))+v(k[17])))
	if f < 0 {
		goto b
	}
	c = l1 + 4604
c:
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+h*36)), 0, 4)))
	Fn27270(m, l1, d, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = Fn43622(m, b+280)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn43622(m, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
	return 0
b:
	c = e
	goto c
a:
	return 0
}
func Fn43862(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, j, k, l, n, o, d, e, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
		goto a
	}
	h = g
b:
	b = h + -4
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = 0
	*I(p.Add(a, u(b))) = j
	if c == j {
		d = b
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+8))
	d = o
c:
	if f != d {
		h = d
		goto b
	}
a:
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, e, q-e)
	a = m.M
e:
	return l0
d:
	return 0
}
func Fn43972(m *base.Module, l0 int32) {
	a := m.M
	var e, b, h, j, k, c, f, l, n, o, d, g, q, r, s i
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e
	if b == e {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+8))
	f = 0
	*I(p.Add(a, v(u(l0))+8)) = f
	if c == f {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	d = *I(p.Add(a, v(u(l0))+4))
	g = 0
	*I(p.Add(a, v(u(l0))+4)) = g
	if d == g {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	return
a:
	return
}
func Fn44031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, af, ag, ah, bf, ai, aj, bg, A, C, D, E, F, bh, bi, G i
	var ak, H, J, n, t, w, K, al, x, y, am, an, ao, ap, aq, ar i
	var f, bj, as, o, q, bk, bl, at, bm, bn, au, bo, bp, av, bq, br i
	var aw, bs, g, h, ax, ay, az, aA, aB, r, s, bt, L, bu, N, bv i
	var O, bw, P, bx, Q, aC, aD, l, aE, aF, aG, aH, aI, by, R, aJ i
	var bz, aK, aL, bA, S, aM, bB, aN, aO, bC, T, aP, bD, aQ, aR, bE i
	var U, aS, bF, aT, aU, bG, aV, V, bH, aW, aX, W, z, X, b, aY i
	var Y, bI, e, c, bJ, d, aZ, bK, bL, a0, bM, bN, a1, bO, bP, a2 i
	var bQ, bR, a3, bS, bT, a4, bU, bV, a5, a6, bW, bX, a7, a8, Z, a9 i
	var aa, ab, ac, ba, ad, bY, bZ, bb, bc, bd, be, b0, b1, b2, b3 i
	if l3 == 0 {
		return 0
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if af == 0 {
		goto a
	}
	if af != 255 {
		goto c
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17711176, 4)))
	bf = *I(p.Add(a, v(u(l0))+24))
	ai = base.B2i32(ah != ag) & base.B2i32(bf == 3)
	if ai != 0 {
		goto d
	}
	aj = ag
e:
	*I(p.Add(a, u(ae))) = aj
	if ai != 1 {
		goto a
	}
c:
	bg = *I(p.Add(a, v(u(l0))+32))
	if l2 != 0 {
		goto f
	}
	be = 0
g:
	*I(p.Add(a, v(u(l0))+32)) = be
a:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i, j) i)(m, l1, l2, base.I64_extend_i32_u(l3))
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto h
	}
	return b2
d:
	aj = ah
	goto e
f:
	A = bg ^ -1
	if u(l3) < 23 {
		W = l2
		z = l3
		X = A
		goto i
	}
	if l2&3 != 0 {
		goto j
	}
	n = l2
	t = A
	w = l3
b:
	K = base.I32_div_u_s(w, i(20))
	al = K + -1
	if al != 0 {
		goto k
	}
	x = 0
	l = n
	aE = t
	aF = x
	aG = x
	aH = x
	aI = x
l:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = by ^ aE
	aJ = 4
m:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(R&255<<2)), 14736624, 4)))
	aK = bz ^ i(u(R)>>8)
	aL = aJ + -1
	if aL != 0 {
		R = aK
		aJ = aL
		goto m
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	S = aG ^ bA ^ aK
	aM = 4
n:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(S&255<<2)), 14736624, 4)))
	aN = bB ^ i(u(S)>>8)
	aO = aM + -1
	if aO != 0 {
		S = aN
		aM = aO
		goto n
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	T = aF ^ bC ^ aN
	aP = 4
o:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(T&255<<2)), 14736624, 4)))
	aQ = bD ^ i(u(T)>>8)
	aR = aP + -1
	if aR != 0 {
		T = aQ
		aP = aR
		goto o
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	U = aH ^ bE ^ aQ
	aS = 4
p:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(U&255<<2)), 14736624, 4)))
	aT = bF ^ i(u(U)>>8)
	aU = aS + -1
	if aU != 0 {
		U = aT
		aS = aU
		goto p
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aV = 4
	V = aI ^ bG ^ aT
q:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(V&255<<2)), 14736624, 4)))
	aW = bH ^ i(u(V)>>8)
	aX = aV + -1
	if aX != 0 {
		aV = aX
		V = aW
		goto q
	}
	W = l + 20
	z = K*-20 + w
	X = aW
i:
	if u(z) < 8 {
		a9 = W
		aa = z
		ab = X
		goto r
	}
	b = W
	aY = z
	Y = X
s:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = 255
	c = 2
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u((bI^Y)&e<<(uint(c)%32))), 14736624, 4)))
	d = 8
	aZ = bJ ^ i(u(Y)>>(uint(d)%32))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u((bK^aZ)&e<<(uint(c)%32))), 14736624, 4)))
	a0 = i(u(aZ)>>(uint(d)%32)) ^ bL
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 1))))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u((bM^a0)&e<<(uint(c)%32))), 14736624, 4)))
	a1 = i(u(a0)>>(uint(d)%32)) ^ bN
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u((bO^a1)&e<<(uint(c)%32))), 14736624, 4)))
	a2 = i(u(a1)>>(uint(d)%32)) ^ bP
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 1))))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u((bQ^a2)&e<<(uint(c)%32))), 14736624, 4)))
	a3 = i(u(a2)>>(uint(d)%32)) ^ bR
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+5)), 0, 1))))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u((bS^a3)&e<<(uint(c)%32))), 14736624, 4)))
	a4 = i(u(a3)>>(uint(d)%32)) ^ bT
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+6)), 0, 1))))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u((bU^a4)&e<<(uint(c)%32))), 14736624, 4)))
	a5 = i(u(a4)>>(uint(d)%32)) ^ bV
	a6 = 7
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+a6)), 0, 1))))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u((bW^a5)&e<<(uint(c)%32))), 14736624, 4)))
	a7 = i(u(a5)>>(uint(d)%32)) ^ bX
	a8 = b + d
	Z = aY + -8
	if u(a6) < u(Z) {
		b = a8
		aY = Z
		Y = a7
		goto s
	}
	a9 = a8
	aa = Z
	ab = a7
r:
	if aa == 0 {
		bd = ab
		goto t
	}
	ac = a9
	ba = aa
	ad = ab
u:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u((bY^ad)&255<<2)), 14736624, 4)))
	bb = bZ ^ i(u(ad)>>8)
	bc = ba + -1
	if bc != 0 {
		ac = ac + 1
		ba = bc
		ad = bb
		goto u
	}
	bd = bb
t:
	be = bd ^ -1
	goto g
j:
	C = l2 + 1
	D = l2
	E = l3
	F = A
v:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u((bh^F)&255<<2)), 14736624, 4)))
	G = bi ^ i(u(F)>>8)
	ak = 1
	H = D + ak
	J = E + -1
	if E == ak {
		n = H
		t = G
		w = J
		goto b
	}
	if C&3 != 0 {
		C = C + 1
		D = H
		E = J
		F = G
		goto v
	}
	n = H
	t = G
	w = J
	goto b
k:
	y = 0
	am = t
	an = y
	ao = al
	ap = y
	aq = y
	ar = y
	f = n
w:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	as = bj ^ ar
	o = 255
	q = 2
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(as&o<<(uint(q)%32))), 14737648, 4)))
	bl = *I(p.Add(a, v(u(f))+12))
	at = bl ^ aq
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(at&o<<(uint(q)%32))), 14737648, 4)))
	bn = *I(p.Add(a, v(u(f))+8))
	au = bn ^ an
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(au&o<<(uint(q)%32))), 14737648, 4)))
	bp = *I(p.Add(a, v(u(f))+4))
	av = bp ^ ap
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(av&o<<(uint(q)%32))), 14737648, 4)))
	br = *I(p.Add(a, u(f)))
	aw = br ^ am
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aw&o<<(uint(q)%32))), 14737648, 4)))
	g = 0
	h = 8
	ax = bs
	ay = bo
	az = bq
	aA = bm
	aB = bk
x:
	r = 255
	s = 2
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(as)>>(uint(h)%32))&r<<(uint(s)%32)+i(k[18]))), 0, 4)))
	L = bt ^ aB
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(at)>>(uint(h)%32))&r<<(uint(s)%32)+i(k[18]))), 0, 4)))
	N = bu ^ aA
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(au)>>(uint(h)%32))&r<<(uint(s)%32)+i(k[18]))), 0, 4)))
	O = bv ^ ay
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(av)>>(uint(h)%32))&r<<(uint(s)%32)+i(k[18]))), 0, 4)))
	P = bw ^ az
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(aw)>>(uint(h)%32))&r<<(uint(s)%32)+i(k[18]))), 0, 4)))
	Q = bx ^ ax
	aC = g + 1024
	if aC != 3072 {
		g = aC
		h = h + 8
		ax = Q
		ay = O
		az = P
		aA = N
		aB = L
		goto x
	}
	aD = ao + -1
	if aD != 0 {
		am = Q
		an = O
		ao = aD
		ap = P
		aq = N
		ar = L
		f = f + 20
		goto w
	}
	l = n + K*20 + -20
	aE = Q
	aF = O
	aG = P
	aH = N
	aI = L
	goto l
h:
	return 0
}
func Fn44053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, c, l, n, o, q, d, r, s, e, f, t, g, w i
	var h, x, y i
	b = 1
	j = Fn43649(m, l1, b, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	c = 1
	l = Fn43649(m, l1, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
b:
	o = Fn28317(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = b
	f = o
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 4)))
	if t != 0 {
		goto e
	}
	g = 2
	w = *I(p.Add(a, v(u(l1))+1640))
	if w == g {
		goto f
	}
	h = 1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5180, 4))) = h
e:
	Fn45648(m, l0, l1, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 160
	return e | f
c:
	d = 0
	r = Fn28316(m, l1, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = d
		f = r
		goto d
	}
a:
	return 0
f:
	h = g
	goto g
}
func Fn44064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, e, f, c, n, d, g, o, h, j, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	e = i(*B(p.Add(a, v(u(l2))+157)))
	f = b + e
	if u(l1) < u(f) {
		goto a
	}
	c = l0 + e
	if b == 11 {
		d = 0
		goto b
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 2))))
	d = n
b:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	o = *I(p.Add(a, v(u(l2))+88))
	if o != 0 {
		goto c
	}
	h = 0
d:
	j = f + d + g + h + 1
	if !(u(l1) < u(j)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + b + g + d + 1
		return l1 - j
	}
a:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	return k
c:
	h = 4
	goto d
}
func Fn44095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52693(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 168, 4))) = d
	*I(p.Add(c, v(u(a))+136)) = d
	*J(p.Add(c, v(u(a))+128)) = 0
	*I(p.Add(c, v(u(a))+116)) = d
	f = 1
	*B(p.Add(c, v(u(a))+112)) = b(f)
	*I(p.Add(c, v(u(a))+108)) = d
	*I(p.Add(c, v(u(a))+104)) = 11010656
	*I(p.Add(c, u(a))) = 11010608
	*I(p.Add(c, v(u(a))+148)) = a + 88
	*I(p.Add(c, v(u(a))+144)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+120)) = g & h
	return a
}
func Fn44121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, c, f, D, g, q, d, r, E, l, s, n, F, G, K i
	var L, N, O i
	var P, Q, e, t, w, x, o, y, z j
	_, _ = A, N
	A = 0
	C = m.G0
	c = C - 128
	m.G0 = c
	P = *J(p.Add(a, base.MemoryEA(m, 0, 1019362, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 8))) = P
	Q = *J(p.Add(a, k[19]))
	*J(p.Add(a, u(c))) = Q
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0+-8)), 0, 8)))
	f = c | 14
	D = m.G0
	g = D - 16
	m.G0 = g
	if -1 < e {
	} else {
	}
	q = Fn65655(m, g+15, e)
	a = m.M
	d = f + q
	if q&1 != 0 {
		r = d + -1
		t = 10
		w = base.I64_div_u_s(e, t)
		E = base.I32_wrap_i64(e-w*t) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(E)
		l = r
		x = w
	} else {
		l = d
		x = e
	}
	if u(l) <= u(f) {
	} else {
		s = l
		o = x
		for {
			n = s + -2
			y = 100
			z = base.I64_div_u_s(o, y)
			F = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(o-z*y)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(F)
			if u(f) < u(n) {
				s = n
				o = z
				continue
			}
			break
			break
		}
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(G)
	m.G0 = g + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 3090976
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, l1, c, d-c+3, 15060140)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		return 0
	}
	m.G0 = c + 128
	return 0
}
func Fn44122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52589(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 168, 4))) = d
	*I(p.Add(c, v(u(a))+136)) = d
	*J(p.Add(c, v(u(a))+128)) = 0
	*I(p.Add(c, v(u(a))+116)) = d
	f = 1
	*B(p.Add(c, v(u(a))+112)) = b(f)
	*I(p.Add(c, v(u(a))+108)) = d
	*I(p.Add(c, v(u(a))+104)) = 11011320
	*I(p.Add(c, u(a))) = 11011284
	*I(p.Add(c, v(u(a))+148)) = a + 88
	*I(p.Add(c, v(u(a))+144)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+120)) = g & h
	return a
}
func Fn44169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52670(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 168, 4))) = d
	*I(p.Add(c, v(u(a))+136)) = d
	*J(p.Add(c, v(u(a))+128)) = 0
	*I(p.Add(c, v(u(a))+116)) = d
	f = 1
	*B(p.Add(c, v(u(a))+112)) = b(f)
	*I(p.Add(c, v(u(a))+108)) = d
	*I(p.Add(c, v(u(a))+104)) = 11001704
	*I(p.Add(c, u(a))) = 11001660
	*I(p.Add(c, v(u(a))+148)) = a + 88
	*I(p.Add(c, v(u(a))+144)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+120)) = g & h
	return a
}
func Fn44261(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, g, e, k, l i
	var d, n, o, q, r, s j
	f = m.G0
	a = f - 16
	m.G0 = a
	d = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 1))) = b(d)
	g = i(*H(p.Add(c, base.MemoryEA(m, v(u(l0)), 104, 2))))
	*H(p.Add(c, base.MemoryEA(m, v(u(a)), 14, 2))) = h(g)
	n = j(v(d) >> 40)
	*B(p.Add(c, v(u(a))+13)) = b(n)
	o = j(v(d) >> 32)
	*B(p.Add(c, v(u(a))+12)) = b(o)
	q = j(v(d) >> 24)
	*B(p.Add(c, v(u(a))+11)) = b(q)
	r = j(v(d) >> 16)
	*B(p.Add(c, v(u(a))+10)) = b(r)
	s = j(v(d) >> 8)
	*B(p.Add(c, v(u(a))+9)) = b(s)
	e = 8
	k = Fn44031(m, l0+192, l1, a+e, e)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = a + 16
	return k
}
func Fn44299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52588(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 168, 4))) = d
	*I(p.Add(c, v(u(a))+136)) = d
	*J(p.Add(c, v(u(a))+128)) = 0
	*I(p.Add(c, v(u(a))+116)) = d
	f = 1
	*B(p.Add(c, v(u(a))+112)) = b(f)
	*I(p.Add(c, v(u(a))+108)) = d
	*I(p.Add(c, v(u(a))+104)) = 11010516
	*I(p.Add(c, u(a))) = 11010472
	*I(p.Add(c, v(u(a))+148)) = a + 88
	*I(p.Add(c, v(u(a))+144)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+120)) = g & h
	return a
}
func Fn44357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52624(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 168, 4))) = d
	*I(p.Add(c, v(u(a))+136)) = d
	*J(p.Add(c, v(u(a))+128)) = 0
	*I(p.Add(c, v(u(a))+116)) = d
	f = 1
	*B(p.Add(c, v(u(a))+112)) = b(f)
	*I(p.Add(c, v(u(a))+108)) = d
	*I(p.Add(c, v(u(a))+104)) = 11003044
	*I(p.Add(c, u(a))) = 11002996
	*I(p.Add(c, v(u(a))+148)) = a + 88
	*I(p.Add(c, v(u(a))+144)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+120)) = g & h
	return a
}
func Fn44426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52634(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 168, 4))) = d
	*I(p.Add(c, v(u(a))+136)) = d
	*J(p.Add(c, v(u(a))+128)) = 0
	*I(p.Add(c, v(u(a))+116)) = d
	f = 1
	*B(p.Add(c, v(u(a))+112)) = b(f)
	*I(p.Add(c, v(u(a))+108)) = d
	*I(p.Add(c, v(u(a))+104)) = 11003424
	*I(p.Add(c, u(a))) = 11003408
	*I(p.Add(c, v(u(a))+148)) = a + 88
	*I(p.Add(c, v(u(a))+144)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+120)) = g & h
	return a
}
func Fn44427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52635(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 176, 4))) = d
	*I(p.Add(c, v(u(a))+144)) = d
	*J(p.Add(c, v(u(a))+136)) = 0
	*I(p.Add(c, v(u(a))+124)) = d
	f = 1
	*B(p.Add(c, v(u(a))+120)) = b(f)
	*I(p.Add(c, v(u(a))+116)) = d
	*I(p.Add(c, v(u(a))+112)) = 11003532
	*I(p.Add(c, u(a))) = 11003516
	*I(p.Add(c, v(u(a))+156)) = a + 88
	*I(p.Add(c, v(u(a))+152)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+128)) = g & h
	return a
}
func Fn44717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, k, b i
	var e, l, f, n j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	if c == 64 {
		goto b
	}
	if c != 2 {
		b = 0
		goto a
	}
b:
	d = Fn44729(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6856, 8)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, h, i(0), 8)))))
	if (e^l)&9223372036854775807 != 0 {
		goto d
	}
	f = 9223372036854775807
	k = *I(p.Add(a, v(u(d))+20))
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8)))))
	if v(e&f) < v(n&f) {
		b = 1
		goto a
	}
d:
	b = 0
a:
	return b
c:
	return 0
}
func Fn44777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, n, o, j, q, k, r, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = l1 + 4
	if c == d {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = 1
	h = l0 + f>>(uint(g)%32)
	b = c
b:
	if b == 0 {
		goto a
	}
	if f&g == 0 {
		j = e
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+e)), 0, 4)))
	j = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, h, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if k != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l != d {
		b = l
		goto b
	}
a:
	return 0
e:
	return k
d:
	return 0
}
func Fn44978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, j, d, k, l, e, b, f, g, n, o, q i
	_, _ = l, q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h == 0 {
		goto a
	}
	c = l0 + 4
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j&15 != 0 {
		goto b
	}
	d = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if k == d {
		goto a
	}
b:
	l = Fn9547(m, c, 0)
	a = m.M
a:
	e = l1 + -1
	if l1 < 2 {
		goto c
	}
	b = l2 + 16
	f = e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = b + 8
	g = f + -1
	if g != 0 {
		b = b + 24
		f = g
		goto d
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+e*24)), 16, 4))) = n
	*I(p.Add(a, v(u(l0))+76)) = l2
	o = *I(p.Add(a, u(l0)))
	if o == 0 {
		goto e
	}
	q = Fn9550(m, l0+4)
	a = m.M
e:
	return
}
func Fn45005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, k, l, n, o, q, d, r, e, s, t i
	var w j
	_, _, _ = l, q, s
	if l0 == l1 {
		goto a
	}
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		goto b
	}
	if b < 0 {
		goto c
	}
	w = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = w
	c = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = g
	return l0
a:
	return l0
b:
	o = *I(p.Add(a, u(l1)))
	q = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	d = l1
e:
	r = *I(p.Add(a, v(u(l1))+4))
	if b < 0 {
		goto f
	}
	e = b
g:
	s = Fn45038(m, l0, d, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	goto a
c:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	l = Fn45037(m, l0, h, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l0
	}
h:
	return 0
d:
	d = o
	goto e
f:
	e = r
	goto g
}
func Fn45025(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11013432
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		d = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+20))
		g = *I(p.Add(a, v(u(l0))+28))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+8))
		k = *I(p.Add(a, v(u(l0))+16))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11013380
	return l0
}
func Fn45102(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, b, o, c i
	var q j
	_ = k
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014108
	e = Fn45104(m, l0+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(h))
	k = Fn45105(m, l0+20)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = 0
	base.AtomicStore32_8(m, o, c, c)
	return l0
a:
	return 0
b:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11014160
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto c
	}
	Fn9058(m, b)
	a = m.M
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn45219(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, h, k i
	var l, e, n, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if l&9223372036854775807 != 0 {
		goto b
	}
	c = Fn44729(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn44757(m, b, c+4, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, v(u(c))+64)) = n + 1
	k = *I(p.Add(a, v(u(c))+20))
	o = e & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), v(o))
	*J(p.Add(a, v(u(l0))+8)) = e
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn45267(m *base.Module) {
	a := m.M
	var e, f, b, g, h, c, l, d, n, o i
	var q j
	_ = n
	e = 0
	f = m.G0
	*J(p.Add(a, base.MemoryEA(m, 0, 18381596, 8))) = 4575657221408423936
	*J(p.Add(a, k[20])) = 0
	b = *I(p.Add(a, k[21]))
	*I(p.Add(a, k[22])) = b
	*I(p.Add(a, k[23])) = b
	*I(p.Add(a, k[24])) = e
	Fn45264(m, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = Fn9255(m, 18864, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return
a:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	c = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18381588, 4)))
	Fn45231(m, l)
	a = m.M
	d = *I(p.Add(a, k[20]))
	*I(p.Add(a, k[20])) = c
	if d == c {
		goto c
	}
	Fn9058(m, d)
	a = m.M
c:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
b:
	return
}
func Fn45285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, j, e, k, l, c, n, o, q, b, f, r, g, d i
	_ = h
	h = 1500
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(1500), 4)))))
	e = base.B2i32(j != 0)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(1500), 4)))))
	if l != 0 {
		c = e | 2
	} else {
		c = e
	}
	if l3 != 0 {
		b = c
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, 0, 17703612, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
		if u(o+-4) < 4294967293 {
			b = c
		} else {
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9677, 1))))
			b = c | q<<3&8
		}
	}
	if l2 == 0 {
		d = b
	} else {
		f = b ^ 3
		if l3 == 0 {
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9677, 1))))
			if r != 0 {
				g = b ^ 11
			} else {
				g = f
			}
			d = g
		} else {
			d = f
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	return
}
func Fn45656(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, l, n, o, q, e, r, c, s, f, t, w, x, y i
	var z, A j
	_, _, _ = w, x, A
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5260, 1))) = b(g)
	h = i(*B(p.Add(a, v(u(l0))+1496)))
	if h != 1 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+1508))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	m.T0[n].(func(*base.Module, i))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, v(u(l0))+1496)) = b(q)
	e = 1
	Fn43704(m, l0+1856, 5, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = l0 + 6992
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[25]))), 0, 1))))
	if s&15 != 0 {
		goto c
	}
	f = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if t == f {
		goto d
	}
c:
	w = Fn9547(m, c, 0)
	a = m.M
d:
	z = *J(p.Add(a, v(u(l0))+2928))
	A = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(6952), 8))), base.Ui64(z)))
	*J(p.Add(a, v(u(l0))+2928)) = 0
	x = Fn9550(m, c)
	a = m.M
	Fn45644(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn45960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	_ = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 37 {
		goto d
	}
	g = Fn7962(m, l0+8, l1+-68)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto e
	}
	j = Fn23813(m, l1+-160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(l)
a:
	return 0
c:
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(w)
	goto a
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if o != 1 {
		goto a
	}
	goto c
b:
	return 0
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if n != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn46342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, h, j, k, l, f, n, o, g, b i
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if 19 < u(d) {
		b = c
		goto b
	}
	e = i(1) << (uint(d) % 32)
	if e&397440 != 0 {
		goto d
	}
	if e&526336 == 0 {
		b = c
		goto b
	}
	h = Fn16373(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if u(h) < 11 {
		goto c
	}
	f = -11
e:
	n = Fn16373(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n + f
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	b = 0
b:
	return b
g:
	f = -20
	goto e
c:
	g = 0
	goto f
d:
	k = Fn16373(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 19 < u(k) {
		goto g
	}
	goto c
a:
	return 0
}
func Fn46412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, l, aE, aF, A, n, aG, Z, f, c, b, g, aa, ab, ac, C i
	var ad, ae, af, aH, D, o, ag, E, q, F, r, aI, ah, G, H, s i
	var J, K, t, aJ, ai, aj, L, d, h, ak, N, al, O, P, am, aK i
	var an, k, w, x, Q, ao, aL, R, ap, T, aM, aq, V, aN, ar, y i
	var as, at, W, au, X, av, z i
	var aO, aw, ax, ay, az, Y, aA, aB, aC, e j
	aD = m.G0
	l = aD - 16
	m.G0 = l
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if aF < 0 {
		goto m
	}
	A = l0
n:
	n = l + 12
	aG = m.G0
	Z = aG - 16
	f = A
o:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if c == 9 {
		goto e
	}
	if c == 32 {
		goto e
	}
	if c == 0 {
		goto p
	}
	b = f + 65535
	g = Z + 12
	if c != 45 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = -1
	aa = f + 1
	if aa == b {
		y = g
		goto c
	}
	C = aa
	ad = 8
	ae = 368547758
	af = 92233720
r:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	D = aH
	o = C
	ag = ad
	E = ae
	q = af
s:
	if D&255 != 48 {
		goto t
	}
	F = o
u:
	r = F + 1
	if r != b {
		goto v
	}
	W = 0
	au = b
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = au
	if c == 45 {
		goto x
	}
	aC = base.I64_extend_i32_u(W)
y:
	e = aC
a:
	X = 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if u(av+-1) < 4294967294 {
		z = X
		goto d
	}
	if v(e+-2147483648) < 18446744069414584320 {
		z = X
		goto d
	}
	if base.B2i32(e < 0)&base.B2i32(av == 0) != 0 {
		z = X
		goto d
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(e)
	z = 0
d:
	m.G0 = l + 16
	return z
m:
	A = aE
	goto n
f:
	W = as
	au = at
	goto w
b:
	*I(p.Add(a, u(n))) = 34
	if c == 45 {
		goto z
	}
	aB = -1
A:
	e = aB
	goto a
g:
	e = aA
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 33
	aA = 0
	goto g
p:
	y = Z + 12
	goto c
e:
	f = f + 1
	goto o
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	ab = i(*B(p.Add(a, u(f))))
	if ab != 43 {
		D = ab
		o = f
		ag = 15
		E = 737095516
		q = 184467440
		goto s
	}
	ac = f + 1
	if ac == b {
		y = g
		goto c
	}
	C = ac
	ad = 15
	ae = 737095516
	af = 184467440
	goto r
h:
	if u(b) < u(H) {
		goto B
	}
	J = H
C:
	if s == J {
		d = G
		h = s
		goto D
	}
	K = G
	t = s
E:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ai = (aJ + -48) & 255
	if 9 < u(ai) {
		as = K
		at = t
		goto f
	}
	aj = K*10 + ai
	L = t + 1
	if L != J {
		K = aj
		t = L
		goto E
	}
	d = aj
	h = L
D:
	if h == b {
		as = d
		at = h
		goto f
	}
	ak = h + 9
	if u(b) < u(ak) {
		goto F
	}
	N = ak
G:
	al = 0
	O = al
	P = al
H:
	am = h + O
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	an = (aK + -48) & 255
	if 9 < u(an) {
		Q = am
		ao = P
		goto I
	}
	k = P*10 + an
	w = O + 1
	x = h + w
	if x != N {
		O = w
		P = k
		goto H
	}
	if N != b {
		goto J
	}
	if w == 9 {
		goto i
	}
	Q = x
	ao = k
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = Q
	aO = j(*U(p.Add(a, base.MemoryEA(m, v(u((Q-h)<<2)), 14720672, 4))))
	aw = aO*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(ao)
	if c == 45 {
		goto K
	}
	ax = aw
L:
	e = ax
	goto a
t:
	ah = D + -48
	if 9 < u(ah&255) {
		y = g
		goto c
	}
	G = ah & 255
	H = o + 9
	s = o + 1
	goto h
M:
	G = 0
	H = F + 10
	s = r
	goto h
v:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aI == 48 {
		F = r
		goto u
	}
	goto M
B:
	J = b
	goto C
F:
	N = b
	goto G
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = T
	Y = base.I64_extend_i32_u(k)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(R)&255
	if c != 45 {
		aA = Y
		goto g
	}
	if 9223372036854775808 < v(Y) {
		goto b
	}
	e = 0 - Y
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = x
	ay = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(k)
	if c == 45 {
		goto N
	}
	az = ay
O:
	e = az
	goto a
J:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	R = aL + -48
	if 9 < u(R&255) {
		goto i
	}
	ap = h + w
	T = ap + 1
	if T == b {
		goto j
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aq = aM + -48
	if 9 < u(aq&255) {
		goto j
	}
	V = ap + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	if V == b {
		goto P
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if u((aN+-48)&255) < 10 {
		goto b
	}
	if u(d) <= u(q) {
		goto k
	}
	goto b
K:
	ax = 0 - aw
	goto L
k:
	ar = aq + R*10
	if d != q {
		goto l
	}
	if u(E) < u(k) {
		goto b
	}
	if k != E {
		goto l
	}
	if u(ag) < u(ar&255) {
		goto b
	}
l:
	e = base.I64_extend_i32_u(k)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(ar)&255
	goto a
P:
	if u(q) < u(d) {
		goto b
	}
	goto k
N:
	az = 0 - ay
	goto O
z:
	aB = j(-9223372036854775807 - 1)
	goto A
x:
	aC = base.I64_extend_i32_s(0 - W)
	goto y
}
func Fn46426(m *base.Module) int32 {
	c := m.M
	var f, a, g, h, k i
	var d, e j
	f = m.G0
	a = Fn52206(m, 64, 16)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		m.ExcPending = 0
		m.G0 = f
		Fn8954(m)
		c = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			d = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = d
			e = -1
			*J(p.Add(c, v(u(a))+8)) = e
			k = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(k)
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 36, 8))) = d
			*I(p.Add(c, v(u(a))+32)) = 11060948
			*I(p.Add(c, u(a))) = 11060784
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8))) = e
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a+44)), 0, 8))) = d
		}
		return a
	}
}
func Fn46432(m *base.Module) int32 {
	a := m.M
	var q, c, r, s, t, f, g, e, w, x, h, l, y, z, A, C i
	var D, E, n, F, G, H, K, L, N, O, P, o i
	var d j
	_ = t
	q = m.G0
	c = Fn52206(m, 224, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		m.ExcPending = 0
		m.G0 = q
		Fn8954(m)
		a = m.M
		s = m.ExcPending
		if s != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if c == 0 {
		} else {
			base.MemoryFill(m, c, i(0), i(224))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 11080456
			t = 11078664
			f = 0
			g = *I(p.Add(a, base.MemoryEA(m, 11078664, 8, 4)))
			*I(p.Add(a, u(c))) = g
			e = -20
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, 11078664, 12, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 4))) = x
			h = *I(p.Add(a, k[26]))
			*I(p.Add(a, u(c))) = h
			l = -24
			y = *I(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, 11078664, 16, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4))) = z
			A = *I(p.Add(a, u(c)))
			C = *I(p.Add(a, base.MemoryEA(m, v(u(A+e)), 0, 4)))
			D = *I(p.Add(a, base.MemoryEA(m, 11078664, 20, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 4))) = D
			*J(p.Add(a, v(u(c))+8)) = -1
			E = 1
			*B(p.Add(a, v(u(c))+28)) = b(E)
			*J(p.Add(a, v(u(c))+16)) = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
			n = *I(p.Add(a, k[27]))
			*I(p.Add(a, u(c))) = n
			F = *I(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 4)))
			G = *I(p.Add(a, base.MemoryEA(m, 11078664, 24, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 4))) = G
			H = *I(p.Add(a, u(c)))
			K = *I(p.Add(a, base.MemoryEA(m, v(u(H+e)), 0, 4)))
			L = *I(p.Add(a, base.MemoryEA(m, 11078664, 28, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 4))) = L
			N = *I(p.Add(a, u(c)))
			O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-28)), 0, 4)))
			P = *I(p.Add(a, base.MemoryEA(m, 11078664, 32, 4)))
			*B(p.Add(a, v(u(c))+44)) = b(f)
			*I(p.Add(a, v(u(c))+40)) = 2
			*J(p.Add(a, v(u(c))+32)) = 4294967298
			*I(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 4))) = P
			base.MemoryFill(m, c+48, i(0), i(132))
			d = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = d
			*J(p.Add(a, v(u(c))+184)) = d
			*I(p.Add(a, v(u(c))+216)) = 11078448
			*I(p.Add(a, u(c))) = 11077980
		}
		if c != 0 {
			o = c + 216
		} else {
			o = 0
		}
		return o
	}
}
func Fn46700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, c, n, o, d, q, e, r, f, g, s, t, h i
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 4)))
	c = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	q = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	e = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	r = *I(p.Add(a, v(u(c))+4))
	if d < 0 {
		goto d
	}
	f = d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = Fn26321(m, l0, b+8, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		h = 0
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	h = t
f:
	m.G0 = b + 16
	return h
a:
	return 0
b:
	e = o
	goto c
d:
	f = r
	goto e
}
func Fn46835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o i
	var q j
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn47992(m, b+4, l1, 2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn46373(m, e, b+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, o)
	a = m.M
c:
	m.G0 = b + 16
	return 0
a:
	return 0
b:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, l)
	a = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn46868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn46871(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn46870(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn46886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn46889(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn46888(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn47167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn47497(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, b, o, q, r, s, t, w, h, c, x, y, z, A i
	var B, C, j, d, D, E, k, e, F, G, f, H, J i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46515(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	b = *I(p.Add(a, v(u(l0))+100))
	if b == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46464(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46464(m, g, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027536
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, s)
	a = m.M
c:
	Fn9058(m, b)
	a = m.M
b:
	t = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = l0 + 64
	c = *I(p.Add(a, v(u(l0))+68))
	if c == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46463(m, h, x)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46463(m, h, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, A)
	a = m.M
e:
	Fn9058(m, c)
	a = m.M
d:
	B = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46462(m, j, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46462(m, j, E)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46467(m, k, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46467(m, k, G)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46461(m, l0, H)
	a = m.M
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46461(m, l0, J)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	return l0
a:
	return 0
}
func Fn47535(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46471(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46471(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46472(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46470(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46470(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46469(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46469(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46473(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46473(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46468(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46468(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47562(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46477(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46477(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46472(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46476(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46476(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46475(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46475(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46478(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46478(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46474(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46474(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47586(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46482(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46482(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46481(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46481(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46480(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46480(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46483(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46483(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46479(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46479(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47613(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46487(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46487(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46486(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46486(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46485(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46485(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46488(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46488(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46484(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46484(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47640(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46497(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46497(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46498(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46496(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46496(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027920
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+52))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46495(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46495(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46499(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46499(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46494(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46494(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47670(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46503(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46503(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46502(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46502(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46501(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46501(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46504(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46504(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46500(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46500(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47697(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46508(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46508(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46465(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46507(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46507(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46506(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46506(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46509(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46509(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46505(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46505(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47722(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46513(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46513(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46472(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46512(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46512(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46511(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46511(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46514(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46514(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46510(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46510(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47751(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn46516(m, l0+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l0 + 96
	c = *I(p.Add(a, v(u(l0))+100))
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46492(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46492(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
b:
	r = *I(p.Add(a, v(u(l0))+84))
	Fn46472(m, l0+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46491(m, h, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46491(m, h, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, y)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	z = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l0 + 32
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46490(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46490(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	k = l0 + 16
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46493(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46493(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46489(m, l0, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46489(m, l0, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	return l0
a:
	return 0
}
func Fn47835(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w i
	_, _, _, _, _, _, _, _, _, _ = a, c, e, g, j, l, o, r, t, v
	a = Fn47723(m, 18388144)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn47698(m, 18387904)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn47671(m, 18387664)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn47641(m, 18387424)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn47752(m, 18387184)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn47614(m, 18386944)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn47587(m, 18386704)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn47563(m, 18386464)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn47536(m, 18386224)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn47498(m, 18385984)
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
}
func Fn48683(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11060012
	*I(p.Add(a, u(l0))) = 11059776
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+48))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, e)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11059660
	*I(p.Add(a, u(l0))) = 11059532
	f = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, g)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn48797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, k, l, n, o, q, r, s, c i
	var t j
	_ = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	t = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-48)), 0, 4)))
	b = l0 + h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = t
	*J(p.Add(a, v(u(l1))+4)) = 8589934593
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	r = Fn12400(m, l1+24, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if q != 0 {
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
func Fn51702(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, j, k, l, n, c, o, q, r, s, t, w, d i
	var x, y, z, e, A, B, C, D, E i
	b = Fn48549(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn47144(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn49042(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn48589(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn47144(m, l0, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = Fn48580(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-60)), 0, 4)))
	e = d + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn47144(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
}
func Fn52049(m *base.Module, l0 int32) {
	a := m.M
	var g, b, q, r, h, j, s, c, e, t, d, f, w, k, x, l i
	var n, o, y i
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(40), 4)))))
	if g == 0 {
		goto a
	}
	b = g
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+q, i(0), 4)))))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if j == r {
		goto c
	}
	m.T0[j].(func(*base.Module, i))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
c:
	Fn9058(m, b)
	a = m.M
	if h != 0 {
		b = h
		goto b
	}
a:
	c = 0
	e = l0
e:
	t = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if d == t {
		goto f
	}
	if c == 0 {
		goto g
	}
	f = 0
h:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+f, i(0), 4)))))
	Fn52051(m, w, c+-1)
	a = m.M
	k = f + 4
	if k != 1024 {
		f = k
		goto h
	}
	l = d
i:
	Fn9058(m, l)
	a = m.M
f:
	n = 4
	o = c + 1
	if o != n {
		c = o
		e = e + n
		goto e
	}
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(40), 4))), u(y))
	return
d:
	return
g:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+-4, i(0), 4)))))
	l = x
	goto i
}
func Fn52133(m *base.Module) {
	a := m.M
	var e, f, b, g, h, c, l, d, n, o i
	var q j
	_ = n
	e = 0
	f = m.G0
	*J(p.Add(a, base.MemoryEA(m, 0, 18399568, 8))) = 4575657221408423936
	*J(p.Add(a, k[28])) = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18399604, 4)))
	*I(p.Add(a, k[29])) = b
	*I(p.Add(a, k[30])) = b
	*I(p.Add(a, k[31])) = e
	Fn52127(m, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = Fn9255(m, 22530, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return
a:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	c = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18399560, 4)))
	Fn52120(m, 18399548, l)
	a = m.M
	d = *I(p.Add(a, k[28]))
	*I(p.Add(a, k[28])) = c
	if d == c {
		goto c
	}
	Fn9058(m, d)
	a = m.M
c:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
b:
	return
}
func Fn52297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, f, h, q, c, d, g, j, k, l, n, e, r i
	o = m.G0
	f = o - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l3
	if l2 == 0 {
		e = l0
		goto a
	}
	h = l0 + l1
	q = *I(p.Add(a, v(u(f))+12))
	c = l0
	d = l2
	g = q
b:
	if c != h {
		goto d
	}
	e = h
a:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(r)
	return e
c:
	e = c
	goto a
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(j)
	if j != 0 {
		k = 1
		c = c + k
		d = d + k
		goto b
	}
	l = g + 4
	*I(p.Add(a, v(u(f))+12)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if n != 0 {
		d = n
		g = l
		goto b
	}
	goto c
	goto c
}
func Fn52311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, g, d, h, j, k, l, n i
	if l1 == l0+4 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn52311(m, l0, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+272))
	if c == 0 {
		goto d
	}
	d = l1 + c
e:
	h = *I(p.Add(a, v(u(l0))+296))
	m.T0[b].(func(*base.Module, i, i, i))(m, d, 1, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn52311(m, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, v(u(l0))+340)))
	if n != 1 {
		goto b
	}
	Fn9058(m, l1)
	a = m.M
b:
	return
a:
	return
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = g
	goto e
}
func Fn52445(m *base.Module, l0 int32) {
	a := m.M
	var d, b, g, h, e, c, j, n, o, q, r, k, s, f, l, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if b == g {
			f = b
			l = d
		} else {
			h = g
			for {
				e = h + -4
				c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				j = 0
				*I(p.Add(a, u(e))) = j
				if c == j {
				} else {
					n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
					if -1 < n {
					} else {
						o = *I(p.Add(a, v(u(c))+24))
						q = *I(p.Add(a, v(u(c))+32))
						Fn9018(m, o, q&2147483647)
						a = m.M
					}
					r = Fn52465(m, c)
					a = m.M
					Fn9018(m, r, 36)
					a = m.M
				}
				if e != b {
					h = e
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(l0)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			f = s
			l = k
		}
		*I(p.Add(a, v(u(d))+4)) = b
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		Fn9018(m, f, t-f)
		a = m.M
	}
	return
}
func Fn52547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, f, e, x, y, h, z, K, j, L, k, l, N, n, A, o i
	var O, P, Q, q, R, r, s, t, S, w, C, g, T, U, V, c i
	var D, d, W, X, Y, Z, aa, E, ab, ac, F, G i
	H = m.G0
	f = H - 16
	m.G0 = f
	e = f + 12
	x = f + 8
	y = l1 + 4
	if l2 == y {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	K = Fn9471(m, h, z)
	a = m.M
	if -1 < K {
		goto d
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == L {
		q = l2
		goto e
	}
	if j != 0 {
		goto f
	}
	k = l2
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k == N {
		k = l
		goto g
	}
	o = l
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Q = Fn9471(m, O, P)
	a = m.M
	if -1 < Q {
		goto b
	}
	q = o
e:
	if j != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	c = l2
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if D != 0 {
		F = D
		G = 0
		goto j
	}
	d = Fn9012(m, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = Z
	*I(p.Add(a, u(c))) = d
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if E == 0 {
		goto l
	}
	*I(p.Add(a, u(l1))) = E
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, ab, d)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ac + 1
	F = d
	G = 1
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(G)
	*I(p.Add(a, u(l0))) = F
	m.G0 = f + 16
	return
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	c = x
	goto a
b:
	V = Fn52541(m, l1, e, l3)
	a = m.M
	c = V
	goto a
d:
	R = Fn9471(m, z, h)
	a = m.M
	if -1 < R {
		goto m
	}
	r = *I(p.Add(a, v(u(l2))+4))
	if r != 0 {
		goto n
	}
	s = l2
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != S {
		s = t
		goto o
	}
	g = t
p:
	if g == y {
		goto q
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	U = Fn9471(m, h, T)
	a = m.M
	if -1 < U {
		goto b
	}
q:
	if r != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	c = l2 + 4
	goto a
f:
	n = j
s:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if A != 0 {
		n = A
		goto s
	}
	o = n
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = q
	c = q + 4
	goto a
n:
	w = r
t:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if C != 0 {
		w = C
		goto t
	}
	g = w
	goto p
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = g
	c = g
	goto a
k:
	return
}
func Fn52729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, j, k, l, n, d, o i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i))(m, b+8, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	switch c + -1 {
	case 0, 3:
		goto b
	default:
		d = c
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = o
	m.G0 = b + 16
	return
a:
	return
b:
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	m.T0[k].(func(*base.Module, i))(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+8))
	d = n
	goto c
}
func Fn52857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, Z, r, aa, s, t, g, d, w, j, e, b, k, l, x, ab i
	var y, z, A, n, C, D, E, F, G, H, J, ac, K, L, ad, N i
	var O, P, o, Q, R, T, U, V, W, ae, af, ag, ah, f, c, ai i
	var X, h, Y i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 120, 4)))
	r = Z + l1*112
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if aa == 4 {
		return 0
	}
	s = *I(p.Add(a, v(u(r))+4))
	if s&1024 != 0 {
		return 205
	}
	t = 335
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 196, 4)))
	if g == 0 {
		h = t
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14853780, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = w & 255
	if j != 0 {
		goto d
	}
	c = g
a:
	if c == 0 {
		h = t
		goto c
	}
	ai = Fn9478(m, g)
	a = m.M
	if ai == 5 {
		goto e
	}
	X = 335
f:
	h = X
c:
	if s&524288 != 0 {
		goto g
	}
	Y = h
h:
	return Y
d:
	e = 0
	b = Fn9469(m, g, w)
	a = m.M
	if b == e {
		f = e
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if k != 0 {
		goto i
	}
	c = b
	goto a
b:
	c = f
	goto a
i:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if l == 0 {
		f = e
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	if x != 0 {
		goto j
	}
	ab = i(*B(p.Add(a, u(b))))
	y = 8
	z = ab<<(uint(y)%32) | l
	A = j<<(uint(y)%32) | k
	if z != A {
		goto k
	}
	c = b
	goto a
j:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if J == 0 {
		f = e
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	if ac != 0 {
		goto l
	}
	K = 8
	L = 16
	ad = i(*B(p.Add(a, u(b))))
	N = 24
	O = J<<(uint(K)%32) | l<<(uint(L)%32) | ad<<(uint(N)%32)
	P = k<<(uint(L)%32) | j<<(uint(N)%32) | x<<(uint(K)%32)
	if O != P {
		goto m
	}
	c = b
	goto a
k:
	n = b
	C = z
n:
	D = n + 1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+2)), 0, 1))))
	F = E & 255
	if F == 0 {
		goto o
	}
	G = C<<8&65280 | F
	if G != A {
		n = D
		C = G
		goto n
	}
o:
	if E&255 != 0 {
		goto p
	}
	H = 0
q:
	c = H
	goto a
p:
	H = D
	goto q
l:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if ae == 0 {
		f = e
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if af != 0 {
		goto r
	}
	ag = Fn9490(m, b, d)
	a = m.M
	c = ag
	goto a
m:
	o = b
	Q = O
s:
	R = o + 1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+3)), 0, 1))))
	U = T & 255
	if U == 0 {
		goto t
	}
	V = (Q | U) << 8
	if V != P {
		o = R
		Q = V
		goto s
	}
t:
	if T&255 != 0 {
		goto u
	}
	W = 0
v:
	c = W
	goto a
u:
	W = R
	goto v
r:
	ah = Fn9491(m, b, d)
	a = m.M
	f = ah
	goto b
e:
	X = 79
	goto f
g:
	Y = h & 267
	goto h
}
func Fn52968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 348, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+344)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn53168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o, q, r i
	var s, t j
	_, _, _ = h, n, q
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	c = l0 + 8
	d = Fn8027(m, l0+20)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn59065(m, c, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	return l0
a:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = Fn53173(m, l0+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = Fn8033(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
b:
	return 0
c:
	g = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = Fn8028(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn53256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, e, f, l, g, h, d, n, o, q, r, k i
	var s j
	_ = n
	if l1 == l2 {
		goto b
	}
	c = l3
	b = l1
c:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = s
	e = 8
	f = b + e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))) = l
	*J(p.Add(a, u(b))) = 0
	*I(p.Add(a, u(f))) = 0
	g = 12
	h = b + g
	if h != l2 {
		c = c + g
		b = h
		goto c
	}
	d = l1
d:
	n = Fn53173(m, d+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn8033(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 12
	if q+k != l2 {
		d = d + k
		goto d
	}
b:
	return
a:
	return
}
func Fn53390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+200)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn53402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, n, o, q, r, s, t, g, w, c, d, x, h, y, b i
	var j, z, k, A, e, C i
	f = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = base.AtomicLoad32_8u(m, l, i(32))
	if n != 0 {
		e = f
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if o != 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if q != 0 {
		goto f
	}
	r = Fn53386(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = f
		goto c
	}
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if t != 0 {
		goto d
	}
	g = *I(p.Add(a, u(l1)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 73, 1))))
	switch w + -1 {
	case 0, 1:
		b = 1
		goto a
	default:
	case 3:
		goto g
	}
	b = 0
a:
	j = b
h:
	if j == 0 {
		goto d
	}
	Fn53364(m, l0+56, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	k = 1
	A = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l1))+40)) = A + k
	e = k
c:
	return e
f:
	Fn58989(m, 1085099, 512239, 7432)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
g:
	c = 0
	d = *I(p.Add(a, v(u(g))+20))
	if d == c {
		b = c
		goto a
	}
	if u(d+50800016) < 50800000 {
		b = c
		goto a
	}
	x = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if h == x {
		b = 1
		goto a
	}
	y = Fn53277(m, h, d)
	a = m.M
	j = y ^ 1
	goto h
}
func Fn53414(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if d != 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	e = 0
	f = Fn53415(m, e, 11150804, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, k[32])) = f
	m.G0 = b + 16
	return
c:
	Fn58989(m, 1083392, 512239, 3627)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 204298, 512239, 3625)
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
func Fn53502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if c != 0 {
		goto c
	}
	d = Fn57687(m, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	*I(p.Add(a, v(u(l0))+4)) = d
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+l1<<2)), 0, 4)))
	h = Fn53631(m, g+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = h
	return
c:
	Fn58989(m, 1471140, 337615, 398)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 203333, 337615, 397)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn53536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, j, d, k, c, e, l, n, o, f, g, q, r i
	h = m.G0
	a = h - 16
	m.G0 = a
	Fn53537(m, a+4, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	c = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if c < d {
		goto b
	}
	e = c
c:
	if e == 0 {
		f = c
		g = d
		goto d
	}
	l = Fn25610(m, l0, a+4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(b, v(u(a))+15)))
	f = o
	g = base.B2i32(l != 0)
d:
	if -1 < base.I32_extend8_s(f) {
		goto e
	}
	q = *I(p.Add(b, v(u(a))+4))
	r = *I(p.Add(b, v(u(a))+12))
	Fn9018(m, q, r&2147483647)
	b = m.M
e:
	m.G0 = a + 16
	return g
a:
	return 0
b:
	e = k
	goto c
}
func Fn53575(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, j, k, l, n, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == f {
	} else {
		b = f
		for {
			c = b + -12
			*I(p.Add(a, v(u(l0))+8)) = c
			g = -1
			j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 1))))
			if j <= g {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				Fn9018(m, k, l&2147483647)
				a = m.M
				n = *I(p.Add(a, v(u(l0))+8))
				d = n
			} else {
				d = c
			}
			if e != d {
				b = d
				continue
			}
			break
			break
		}
	}
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
	} else {
		Fn9058(m, h)
		a = m.M
	}
	return l0
}
func Fn53658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+188)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn53699(m *base.Module, l0 int32) {
	a := m.M
	var c, e, d i
	var f, b j
	c = 0
	for {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4096, 4)))
		switch e + -3 {
		default:
		}
		f = 0
		atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0+56+c, i(0), 8))), v(f))
		d = c + 64
		if d != 4096 {
			c = d
			continue
		}
		break
		break
	}
	b = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4104), 8))), v(b))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4112), 8))), v(b))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4120), 8))), v(b))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4128), 8))), v(b))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4136), 8))), v(b))
	base.MemoryFill(m, l0+4144, i(0), i(40))
	return
}
func Fn53721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, j, b, g, k, l, n, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	d = *I(p.Add(a, v(u(l0))+224))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	f = 12
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	b = e + c*f
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	if u(l1) < u(k) {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+l*264+-80)), 0, 4)))
	if u(n+j) <= u(l1) {
		goto b
	}
	return 1
a:
	return 0
b:
	h = b + 12
	if u(h) < u(e+d*f) {
		b = h
		goto c
	}
	goto a
	goto a
}
func Fn53861(m *base.Module, l0 int32) {
	a := m.M
	var j, c, b, d, k, l, n, e, o, q, f, g, h, r i
	_ = l
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if j == 0 {
		goto b
	}
	c = 0
	b = c
	d = c
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	l = Fn58607(m, k+b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	e = d + 1
	o = *I(p.Add(a, v(u(l0))+44))
	if u(e) < u(o) {
		b = b + 72
		d = e
		goto c
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn9058(m, q)
	a = m.M
	*J(p.Add(a, v(u(l0))+44)) = 0
	f = 0
	*I(p.Add(a, u(l0))) = f
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	if g == f {
		goto a
	}
	h = g << 2
	if h == 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+40))
	base.MemoryFill(m, r, i(0), h)
a:
	return
d:
	return
}
func Fn53941(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, n, o, b, c, q, d, r, e, f, g, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn54019(m, l0+64, j&1023)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	l = i(*H(p.Add(a, v(u(l0))+40)))
	if l&1023 == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		o = *I(p.Add(a, v(u(l0))+60))
		b = o
		c = 0
		for {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
			r = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 2))))
			if r&4095 != 0 {
				e = i(u(d) >> 16)
			} else {
				e = d & 32767
			}
			f = 1
			*H(p.Add(a, base.MemoryEA(m, v(u(n+e<<(uint(f)%32))), 0, 2))) = h(c)
			g = c + f
			s = *I(p.Add(a, v(u(l0))+40))
			if u(g) < u(s&1023) {
				b = b + 12
				c = g
				continue
			}
			break
			break
		}
	}
	return
}
func Fn54012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, d, j, e, k, w, l, n, o, q, x, r, f, s, y i
	var z, A, C, D, g i
	t = m.G0
	c = t - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d&4352 != 4096 {
		goto a
	}
	j = 0
	if l2|base.B2i32(d&1048576 == j) == j {
		goto a
	}
	e = c + 8
	k = d & 255
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	l = i(u(k)>>6) & 15
	if l != 0 {
		goto c
	}
	n = 16384
d:
	o = n & 130560
	q = w<<16&-131072 | o
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = i(u(k)>>1) & 15
	if r != 0 {
		goto e
	}
	f = q & 16645632
	s = o
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(f)
	y = i(u(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(y)
	*I(p.Add(a, u(e))) = s | x&-131072
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	if z<<16&131072 != 0 {
		g = 104
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+36))
	C = Fn53509(m, A, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	g = C
b:
	m.G0 = c + 16
	return g
a:
	g = 104
	goto b
c:
	n = i(512) << (uint(l) % 32)
	goto d
e:
	f = q | 131072
	s = i(512) << (uint(r) % 32) & 130048
	goto f
g:
	return 0
}
func Fn54515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A i
	_, _ = t, z
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	c = Fn9639(m, l0, 1018482, 17)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*H(p.Add(a, u(l1))))
	f = Fn8123(m, c, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9639(m, f, 1553880, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn8123(m, h, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9639(m, k, 1018693, 7)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	r = Fn8115(m, n, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9639(m, r, 10659, 12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn54514(m, l0, x, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9639(m, l0, 10485, 1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
}
func Fn54545(m *base.Module, l0 int32, l1 int32) int32 {
	var g u
	a := m.M
	var h, b, j, k, d, c, e, f, l, n, o, q i
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4)))))
	b = h
a:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = j + k&b<<3
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	e = b + 1
	if c != e {
		goto c
	}
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4))), base.Ui32(b), base.Ui32(c)))
	if f == b {
		goto d
	}
	b = f
	goto a
b:
	return base.B2i32(c == e)
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n
	o = *I(p.Add(a, v(u(l0))+68))
	q = o + c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(q))
	goto b
c:
	if c < e {
		goto b
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4)))))
	b = l
	goto a
}
func Fn54554(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, c, h i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11155632
	Fn53150(m, l0+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn57691(m, l0+40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = b
	Fn9058(m, b)
	a = m.M
c:
	c = *I(p.Add(a, v(u(l0))+52))
	if c == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	Fn9058(m, c-h)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+52)) = 0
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
func Fn54565(m *base.Module, l0 int32, l1 int32) int32 {
	var g u
	a := m.M
	var h, b, j, k, d, c, e, f, l, n, o, q i
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4)))))
	b = h
a:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = j + k&b<<3
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	e = b + 1
	if c != e {
		goto c
	}
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4))), base.Ui32(b), base.Ui32(c)))
	if f == b {
		goto d
	}
	b = f
	goto a
b:
	return base.B2i32(c == e)
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n
	o = *I(p.Add(a, v(u(l0))+68))
	q = o + c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(q))
	goto b
c:
	if c < e {
		goto b
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4)))))
	b = l
	goto a
}
func Fn54959(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c i
	d = 0
	e = m.G0
	f = i(base.AtomicRmwOrU32(U(p.Add(a, base.AtomicEA(m, l0, i(36), 4))), base.Ui32(d)))
	if f == d {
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
		return l0
	}
	Fn58989(m, 1088127, 504076, 3770)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		m.ExcPending = 0
		m.G0 = e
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
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn54977(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, x, Y, Z, aa, y, g, ab, b, z, c, A, n, h, B, C i
	var D, E, F, ac, G, ad, H, d, J, e, j, ae, af, o, K, L i
	var N, O, q, ag, ah, k, f, r, P, Q, ai, aj, l, R, S, T i
	var s, t, U, V, w, ak, W, al i
	_, _ = Y, al
	X = m.G0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if x == -1 {
		goto c
	}
	Y = Fn57604(m, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+24)) = -1
c:
	y = *I(p.Add(a, u(l0)))
	if y == 0 {
		goto e
	}
	Fn9058(m, y)
	a = m.M
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if g == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Fn9018(m, g, ab-g)
	a = m.M
f:
	b = l0 + 56
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	if z != c {
		goto g
	}
	k = c
	f = c
	r = l0 + 76
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	P = (k - f) >> 2
	if u(P) < 3 {
		s = k
		t = f
		U = P
		goto h
	}
	Q = f
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9018(m, ai, 4096)
	a = m.M
	aj = *I(p.Add(a, v(u(b))+4))
	l = aj + 4
	*I(p.Add(a, v(u(b))+4)) = l
	R = *I(p.Add(a, v(u(b))+8))
	S = 2
	T = (R - l) >> (uint(S) % 32)
	if u(S) < u(T) {
		Q = l
		goto i
	}
	s = R
	t = l
	U = T
h:
	switch U + -1 {
	case 0:
		V = 64
		goto b
	case 1:
		goto j
	default:
	}
k:
	if t == s {
		goto l
	}
	w = t
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9018(m, ak, 4096)
	a = m.M
	W = w + 4
	if W != s {
		w = W
		goto m
	}
l:
	al = Fn55042(m, b)
	a = m.M
	return l0
d:
	m.ExcPending = 0
	m.G0 = X
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 0
g:
	A = l0 + 76
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	h = 5
	B = 134217724
	C = c + i(u(n)>>(uint(h)%32))&B
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = 127
	F = D + n&E<<(uint(h)%32)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	G = ac + n
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(G)>>(uint(h)%32))&B)), 0, 4)))
	H = ad + G&E<<(uint(h)%32)
	if F == H {
		k = z
		f = c
		r = A
		goto a
	}
	d = C
	J = D
	e = F
o:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if j == 0 {
		o = J
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = j
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	Fn9018(m, j, ae-j)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = af
p:
	K = e + 32
	if K-o != 4096 {
		N = d
		O = o
		q = K
		goto q
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	N = d + 4
	O = L
	q = L
q:
	if q != H {
		d = N
		J = O
		e = q
		goto o
	}
	ag = *I(p.Add(a, v(u(b))+4))
	ah = *I(p.Add(a, v(u(b))+8))
	k = ah
	f = ag
	r = A
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = V
	goto k
j:
	V = 128
	goto b
}
func Fn55185(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, f, g, h, j, e, k, l, n i
	b = 0
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if d == b {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l0+4, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if e == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+4))
	m.T0[e].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55186(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, f, g, h, j, e, k, l, n i
	b = 0
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if d == b {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l0+4, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if e == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+4))
	m.T0[e].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, g, c, h, k, d, o, q, r, e, f i
	var s j
	l = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = l1 * 20
	*I(p.Add(a, v(u(l0))+8)) = n + b
	g = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	k = (b + 7) & -8
	s = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(s) {
		e = c
		f = h
		goto a
	}
	d = Fn59052(m, g, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + k
	return e + f
b:
	m.ExcPending = 0
	m.G0 = l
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
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = r
	goto a
}
func Fn55213(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, d, g, h, j, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	Fn55214(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == 0 {
		goto b
	}
	Fn54284(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 52
	Fn55215(m, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	Fn9058(m, c)
	a = m.M
d:
	m.G0 = b + 16
	return l0
a:
	return 0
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
func Fn55267(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if c != 1 {
		goto b
	}
	Fn58989(m, 482502, 517310, 587)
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
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *I(p.Add(a, v(u(l0))+28))
	f = *I(p.Add(a, v(u(l0))+4))
	g = Fn57743(m, e, f, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	Fn58989(m, 1411771, 517310, 588)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
f:
	k = *I(p.Add(a, v(u(l0))+8))
	Fn57561(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	return
}
func Fn55327(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, z, A, k, B, C, b, l, d, n, o, D, E, c, q, r i
	var s, e, f, t, w, g, F, x, G, h, y, H, J, K i
	_, _ = G, J
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
		goto c
	}
	z = Fn55184(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9058(m, z)
	a = m.M
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if k == 0 {
		goto d
	}
	B = Fn55377(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn9058(m, B)
	a = m.M
d:
	b = l0 + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	l = *I(p.Add(a, v(u(b))+8))
	d = *I(p.Add(a, v(u(b))+4))
	n = (l - d) >> 2
	if u(n) < 3 {
		e = l
		f = d
		t = n
		goto e
	}
	o = d
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, D)
	a = m.M
	E = *I(p.Add(a, v(u(b))+4))
	c = E + 4
	*I(p.Add(a, v(u(b))+4)) = c
	q = *I(p.Add(a, v(u(b))+8))
	r = 2
	s = (q - c) >> (uint(r) % 32)
	if u(r) < u(s) {
		o = c
		goto f
	}
	e = q
	f = c
	t = s
e:
	switch t + -1 {
	case 0:
		w = 256
		goto b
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
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, F)
	a = m.M
	x = g + 4
	if x != e {
		g = x
		goto j
	}
i:
	G = Fn55183(m, b)
	a = m.M
	h = *I(p.Add(a, v(u(l0))+40))
	y = 0
	*I(p.Add(a, v(u(l0))+40)) = y
	if h == y {
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
	Fn9058(m, h-H)
	a = m.M
k:
	J = Fn55238(m, l0+16)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return l0
	}
a:
	return 0
b:
	*I(p.Add(a, v(u(b))+16)) = w
	goto h
g:
	w = 512
	goto b
}
func Fn55513(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var e, a, b, c, f, g i
	e = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a = 24
	b = 65280
	c = 8
	*I(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 4))) = e<<(uint(a)%32) | e&b<<(uint(c)%32) | (i(u(e)>>(uint(c)%32))&b | i(u(e)>>(uint(a)%32)))
	f = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(d, base.MemoryEA(m, v(u(l1)), 4, 4))) = f<<(uint(a)%32) | f&b<<(uint(c)%32) | (i(u(f)>>(uint(c)%32))&b | i(u(f)>>(uint(a)%32)))
	g = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 4))) = g<<(uint(a)%32) | g&b<<(uint(c)%32) | (i(u(g)>>(uint(c)%32))&b | i(u(g)>>(uint(a)%32)))
	return
}
func Fn55756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+152)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn55871(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, e, z, c, n, A, o, C, D, E, f, F, G, q, H i
	var r, s, g, t, w, d, J, h, K, L, x, j, y, N i
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l == k {
		j = k
		goto b
	}
	e = l
d:
	z = *I(p.Add(a, v(u(l0))+12))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+z<<2)), 0, 4)))
	if c == 0 {
		j = e
		goto b
	}
	if c == 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+20))
	if n == 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+12))
	o = n + A<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if c != C {
		goto c
	}
	*I(p.Add(a, u(o))) = 0
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if D == 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, E)
	a = m.M
f:
	Fn9058(m, c)
	a = m.M
e:
	f = 0
	F = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(F+G<<2)), 0, 4))) = f
	q = *I(p.Add(a, v(u(l0))+20))
	if q == f {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+H<<2)), 0, 4)))
	if r == 0 {
		goto a
	}
	Fn55866(m, r, l0)
	a = m.M
	s = *I(p.Add(a, v(u(l0))+20))
	g = *I(p.Add(a, v(u(l0))+12))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s+g<<2)), 0, 4))) = t
	if g == t {
		goto a
	}
	w = g + -1
	*I(p.Add(a, v(u(l0))+12)) = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+w<<2)), 0, 4)))
	if d == 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = J
	h = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = h
	*I(p.Add(a, v(u(l0))+36)) = h
	K = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = K
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, v(u(l0))+24)) = b(L)
	*I(p.Add(a, v(u(l0))+48)) = 1
a:
	x = *I(p.Add(a, v(u(l0))+20))
	if x != 0 {
		e = x
		goto d
	}
	j = f
b:
	Fn9058(m, j)
	a = m.M
	y = 0
	*I(p.Add(a, v(u(l0))+20)) = y
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn9058(m, N)
	a = m.M
	Fn9058(m, l0)
	a = m.M
	return y
}
func Fn55884(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, e, z, c, n, A, o, C, D, E, f, F, G, q, H i
	var r, s, g, t, w, d, J, h, K, L, x, j, y, N i
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l == k {
		j = k
		goto b
	}
	e = l
d:
	z = *I(p.Add(a, v(u(l0))+12))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+z<<2)), 0, 4)))
	if c == 0 {
		j = e
		goto b
	}
	if c == 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+20))
	if n == 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+12))
	o = n + A<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if c != C {
		goto c
	}
	*I(p.Add(a, u(o))) = 0
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if D == 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, E)
	a = m.M
f:
	Fn9058(m, c)
	a = m.M
e:
	f = 0
	F = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(F+G<<2)), 0, 4))) = f
	q = *I(p.Add(a, v(u(l0))+20))
	if q == f {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+H<<2)), 0, 4)))
	if r == 0 {
		goto a
	}
	Fn55879(m, r, l0)
	a = m.M
	s = *I(p.Add(a, v(u(l0))+20))
	g = *I(p.Add(a, v(u(l0))+12))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s+g<<2)), 0, 4))) = t
	if g == t {
		goto a
	}
	w = g + -1
	*I(p.Add(a, v(u(l0))+12)) = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+w<<2)), 0, 4)))
	if d == 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = J
	h = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = h
	*I(p.Add(a, v(u(l0))+36)) = h
	K = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = K
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, v(u(l0))+24)) = b(L)
	*I(p.Add(a, v(u(l0))+48)) = 1
a:
	x = *I(p.Add(a, v(u(l0))+20))
	if x != 0 {
		e = x
		goto d
	}
	j = f
b:
	Fn9058(m, j)
	a = m.M
	y = 0
	*I(p.Add(a, v(u(l0))+20)) = y
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn9058(m, N)
	a = m.M
	Fn9058(m, l0)
	a = m.M
	return y
}
func Fn56078(m *base.Module, l0 int32) float64 {
	a := m.M
	var ab, aP, n, aQ, h, ac, o, ad, q, r, ae, s, t, af, w, ag i
	var x, ah, ai, aj, ak, al, aR, aS, am, y, z, an, A, ao, C, ap i
	var aq, j, aT, D, aU, aV, aW, aX, aY, aZ, f, a0, c, g, a1, E i
	var a2, F, G, a3, ar, k, as, a4, a5, H, a6, at, J, K, au, L i
	var av, N, aw, ax, ay, l, O, az, P, Q, aA, R, aB, S, aC, aD i
	var a7, a8, T, U, aE, V, aF, W, aG, aH, X, Y, aI, Z, aJ, aa i
	var aK, aL, e, a9 i
	var aM, ba, aN, aO d
	ab = 0
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	n = aP + 132
	aQ = m.G0
	h = aQ - 16
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if u(o) <= u(ac) {
		al = ab
		goto c
	}
	ad = 0
	q = ac
	r = -1
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ae == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = ae
	s = 0
	t = h + 8
i:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if af == 0 {
		goto j
	}
	w = 0
	ag = r - s
k:
	x = 1
	ah = ag + x
	if i(u(af)>>(uint(w)%32))&x == 0 {
		w = w + x
		ag = ah
		goto k
	}
	j = ah
d:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(aT) <= u(j) {
		aO = d(0)
		goto l
	}
	aM = d(0)
	D = j
m:
	aU = *I(p.Add(a, v(u(l0))+504))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 32, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+D<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4))) = aX
	ba = Fn53001(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto n
	}
	aN = base.F64_add(aM, ba)
	aZ = *I(p.Add(a, v(u(l0))+564))
	f = aZ + 132
	a0 = m.G0
	c = a0 - 16
	g = D + 1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(a1) <= u(g) {
		e = -1
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	a2 = *I(p.Add(a, u(f)))
	F = i(u(g) >> 5)
	G = a2 + F<<2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = a3
	ar = 3
	k = i(u(g)>>(uint(ar)%32)) & ar
	if k == 0 {
		goto e
	}
	if k == 0 {
		goto e
	}
	base.MemoryFill(m, c+8, i(0), k)
e:
	as = c + 8 | k
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	a5 = a4 & (i(255) << (uint(g&7) % 32))
	*B(p.Add(a, u(as))) = b(a5)
	H = *I(p.Add(a, v(u(c))+8))
	if G != E {
		goto o
	}
	a6 = *I(p.Add(a, v(u(f))+8))
	at = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = H & (a6 ^ at)
	J = 0
	K = g&-32 + at
p:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+J)), 0, 1))))
	if au == 0 {
		goto q
	}
	L = 0
	av = K
r:
	N = 1
	aw = av + N
	if i(u(au)>>(uint(L)%32))&N == 0 {
		L = L + N
		av = aw
		goto r
	}
	e = aw
a:
	a9 = *I(p.Add(a, v(u(l0))+572))
	if u(e) < u(a9) {
		aM = aN
		D = e
		goto m
	}
	aO = aN
l:
	return aO
f:
	j = -1
	goto d
c:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aS = *I(p.Add(a, v(u(n))+8))
	am = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aR & (aS ^ am)
	y = ab
	z = al + am
s:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+12+y)), 0, 1))))
	if an == 0 {
		goto t
	}
	A = 0
	ao = z
u:
	C = 1
	ap = ao + C
	if i(u(an)>>(uint(A)%32))&C == 0 {
		A = A + C
		ao = ap
		goto u
	}
	j = ap
	goto d
v:
	al = aj << 5
	goto c
h:
	aj = ad + 1
	ak = q + 4
	if u(ak) < u(o) {
		ad = aj
		q = ak
		r = r + 32
		goto g
	}
	goto v
j:
	ai = s + -8
	if ai != -32 {
		s = ai
		t = t + 1
		goto i
	}
	goto f
t:
	aq = y + 1
	if aq != 4 {
		y = aq
		z = z + 8
		goto s
	}
	goto f
n:
	return d(0)
b:
	e = -1
	goto a
o:
	if H != 0 {
		goto w
	}
	ay = G
	l = F<<5 | 31
x:
	O = ay + 4
	if u(E) <= u(O) {
		goto y
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if az == 0 {
		ay = O
		l = l + 32
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = az
	P = 0
	Q = l
z:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+P)), 0, 1))))
	if aA == 0 {
		goto A
	}
	R = 0
	aB = Q
B:
	S = 1
	aC = aB + S
	if i(u(aA)>>(uint(R)%32))&S == 0 {
		R = R + S
		aB = aC
		goto B
	}
	e = aC
	goto a
q:
	ax = J + 1
	if ax != 4 {
		J = ax
		K = K + 8
		goto p
	}
	goto b
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = H
	X = 0
	Y = F<<5 + -1
C:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+X)), 0, 1))))
	if aI == 0 {
		goto D
	}
	Z = 0
	aJ = Y
E:
	aa = 1
	aK = aJ + aa
	if i(u(aI)>>(uint(Z)%32))&aa == 0 {
		Z = Z + aa
		aJ = aK
		goto E
	}
	e = aK
	goto a
y:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a8 = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = a7 & (a8 ^ -1)
	T = 0
	U = c + 12
F:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aE == 0 {
		goto G
	}
	V = 0
	aF = l - T
H:
	W = 1
	aG = aF + W
	if i(u(aE)>>(uint(V)%32))&W == 0 {
		V = V + W
		aF = aG
		goto H
	}
	e = aG
	goto a
A:
	aD = P + 1
	if aD != 4 {
		P = aD
		Q = Q + 8
		goto z
	}
	goto b
G:
	aH = T + -8
	if aH != -32 {
		T = aH
		U = U + 1
		goto F
	}
	goto b
D:
	aL = X + 1
	if aL != 4 {
		X = aL
		Y = Y + 8
		goto C
	}
	goto b
	goto b
}
func Fn56594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, k, l, n i
	var d j
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = d
	*J(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g&(c-h&131071) + 1
	k = Fn53750(m, b+24, l1, 2, c, c, b+8, l3, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	m.G0 = b + 32
	return n
}
func Fn56675(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	Fn56676(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn56677(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, d+12, -1, 4, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, g+16, 0, 2, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, k+18, 0, 2, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, o+20, 0, 2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, s+22, 0, 2, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
}
func Fn57097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h i
	var c, l, b, n, o j
	_ = o
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if d == 1 {
		goto b
	}
	e = i(*B(p.Add(a, k[33])))
	if e == 1 {
		goto c
	}
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < c {
		b = c
		goto d
	}
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	b = l
d:
	n = base.I64_div_u_s(b, j(496))
	o = Fn57512(m, l0, b+n<<4+12, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
c:
	Fn58989(m, 1467548, 513793, 1195)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 427958, 513793, 1194)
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
func Fn57209(m *base.Module, l0 int64) int64 {
	b := m.M
	var c, a, d j
	var e, f, g i
	c = j(*U(p.Add(b, base.MemoryEA(m, 0, 14870640, 4))))
	a = j(v(l0)>>5) & (0 - c)
	if v(a) <= 65535 {
		goto b
	}
	if 17179869185 <= v(a) {
		goto c
	}
	d = base.I64_rem_u_s(a, c)
	if base.B2i32(d == 0) != 0 {
		return a
	}
	Fn58989(m, 1087042, 502953, 542)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 906191, 502953, 541)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 362346, 502953, 540)
	b = m.M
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
func Fn57284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, k, l i
	var n, o, q j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))) = h(c)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = q
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, u(l1)))
	if d != e {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if f == g {
		return l0
	}
	Fn58989(m, 536740, 510431, 428)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 33794, 510431, 427)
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
func Fn57311(m *base.Module) int32 {
	a := m.M
	var F, G, H, f, g, K, L, h, N, k, O, l, P, c, d, Q i
	var R, n, o, S, T, q, V, r, W, s, X, Y, Z, t, w, aa i
	var ab, x, ac, y, ad, z, ae i
	var af, ag, A, e, C, ah, D, E, ai, aj, ak, al j
	F = m.G1
	G = m.G1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+536)), 0, 1))))
	if H != 0 {
	} else {
		f = m.G1
		g = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(f+536)), 0, 1))) = b(g)
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+512)), 0, 1))))
		if K&g == 0 {
			h = m.G1
			N = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(h+512)), 0, 1))) = b(N)
			k = h + 508
			O = Fn9565(m)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = O
			l = k
		} else {
			L = m.G1
			l = L + 508
		}
		P = m.G1
		Fn53267(m)
		a = m.M
		af = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(P+528)), 0, 8))) = af
	}
	c = F + 528
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	A = 0
	d = 14870720
	e = A
	C = A
	for {
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+base.I32_wrap_i64(j(v(ag)>>(uint(e)%64)))&255<<6)), 0, 8)))
		D = ah ^ C
		E = e + 8
		if E != 64 {
			d = d + 8
			e = E
			C = D
			continue
		}
		break
		break
	}
	Q = m.G1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+536)), 0, 1))))
	if R != 0 {
	} else {
		n = m.G1
		o = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(n+536)), 0, 1))) = b(o)
		S = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+512)), 0, 1))))
		if S&o == 0 {
			q = m.G1
			V = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(q+512)), 0, 1))) = b(V)
			r = q + 508
			W = Fn9565(m)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = W
			s = r
		} else {
			T = m.G1
			s = T + 508
		}
		X = m.G1
		Fn53267(m)
		a = m.M
		ai = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(X+528)), 0, 8))) = ai
	}
	*J(p.Add(a, u(c))) = D
	Y = m.G1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+536)), 0, 1))))
	if Z != 0 {
	} else {
		t = m.G1
		w = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(t+536)), 0, 1))) = b(w)
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+512)), 0, 1))))
		if aa&w == 0 {
			x = m.G1
			ac = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(x+512)), 0, 1))) = b(ac)
			y = x + 508
			ad = Fn9565(m)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ad
			z = y
		} else {
			ab = m.G1
			z = ab + 508
		}
		ae = m.G1
		Fn53267(m)
		a = m.M
		aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(ae+528)), 0, 8))) = aj
	}
	ak = *J(p.Add(a, u(c)))
	al = base.I64_rem_u_s(ak, j(4294967295))
	return base.I32_wrap_i64(al) + 1
}
func Fn57335(m *base.Module, l0 int32) {
	b := m.M
	var a, e, g i
	var f, c, d j
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18469264, 4)))
	if u(a) <= 262143 {
		Fn58989(m, 858654, 513418, 1336)
		b = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 144, 4))) = a
		f = base.I64_extend_i32_u(a)
		c = j(v(f)>>9) * 496
		e = a & 511
		if u(e) < 12 {
			d = c
		} else {
			if u(e) < 509 {
				d = f&511 + c + -12
			} else {
				d = c + 496
			}
		}
		atomic.StoreUint64(V(p.Add(b, base.AtomicEA(m, l0, i(136), 8))), v(d))
		return
	}
}
func Fn57365(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, h, j, k, l, c, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		b = e
		for {
			f = b + -48
			*I(p.Add(a, v(u(l0))+8)) = f
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+-13)), 0, 1))))
			if -1 < h {
				c = f
			} else {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
				Fn9018(m, j, k&2147483647)
				a = m.M
				l = *I(p.Add(a, v(u(l0))+8))
				c = l
			}
			if d != c {
				b = c
				continue
			}
			break
			break
		}
	}
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
	} else {
		Fn9058(m, g)
		a = m.M
	}
	return l0
}
func Fn57632(m *base.Module) int32 {
	a := m.M
	var d, h, f, j, k, b, l, n, o, e, q, c, r, s, t, g i
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18424748, 4)))
	Fn53125(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	Fn53127(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18424752, 4)))
	if b == k {
		e = f
		goto b
	}
	Fn53125(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	Fn53127(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n + f
b:
	q = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18424756, 4)))
	if c == q {
		g = e
		goto c
	}
	Fn53125(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	Fn53127(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s + e
c:
	return g
a:
	return 0
}
func Fn57881(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, d, e, l, g, n, h, f, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if j != 4 {
		Fn58989(m, 782663, 513991, 204)
		a = m.M
		o = m.ExcPending
		if o != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
		if k != 0 {
			h = 0
		} else {
			d = 1
			*B(p.Add(a, v(u(c))+52)) = b(d)
			e = *I(p.Add(a, v(u(c))+44))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
			*I(p.Add(a, v(u(e))+44)) = l + d
			g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
			*I(p.Add(a, v(u(g))+96)) = n + d
			h = c
		}
		f = 0
		*I(p.Add(a, v(u(l0))+136)) = f
		*I(p.Add(a, v(u(l0))+100)) = f
		*I(p.Add(a, v(u(c))+48)) = f
		return h
	}
}
func Fn57898(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, g, d, h, j, k, l, n, o, q, r, s, t, f, w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g != 14 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = j
	k = i(*B(p.Add(a, v(u(d))+16)))
	*B(p.Add(a, v(u(c))+16)) = b(k)
	l = i(*B(p.Add(a, v(u(c))+17)))
	n = i(*B(p.Add(a, v(u(d))+17)))
	o = l&252 | n&3
	*B(p.Add(a, v(u(c))+17)) = b(o)
a:
	r = *I(p.Add(a, v(u(e))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t != 0 {
		goto c
	}
	f = 4
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 4)))
	*I(p.Add(a, v(u(l0))+56)) = w
	return l0
b:
	Fn57876(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
	return 0
c:
	f = 40
	goto d
}
func Fn57993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, P, q, g, Q, R, r, T, U, V, W, b, X, s, t, Y i
	var h, c, w, j, Z, d, x, y, z, A, l, C, D, n, E, F i
	var G, J, K, L, e, aa, ab, ac, ad, ae, o, N, O i
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 42, 1))))
	if P < f {
		goto d
	}
	q = 101
e:
	g = l1 + q
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	R = i(*B(p.Add(a, v(u(l1))+54)))
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = r
	*I(p.Add(a, v(u(l0))+16)) = Q | R<<8
	T = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u((r-T)&g)), 42, 1))))
	if -1 < U {
		goto f
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-3)), 0, 1))))
	if V&7 != 2 {
		O = f
		goto g
	}
f:
	W = 0
	b = *I(p.Add(a, v(u(l0))+4))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 1))))
	s = X << 8
	t = -1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 1))))
	h = s | Y
	c = *I(p.Add(a, k[34]))
	w = W - c
	j = w & b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 42, 1))))
	if t < Z {
		goto h
	}
	d = h & 65535
	if d == 0 {
		goto a
	}
	x = 0
	if base.I32_extend16_s(s) < x {
		goto i
	}
	y = base.B2i32(5 < u(d))
j:
	if y != 1 {
		o = x
		goto c
	}
	z = 65535
	A = (c + z) & (b + d)
	n = A & z
	E = A
	F = 112
k:
	if u(c+-8) <= u(n) {
		goto a
	}
	if u(n) < u(F) {
		goto a
	}
	G = 65535
	J = E & G
	K = i(*H(p.Add(a, v(u(j))+40)))
	L = 8
	if u((K<<(uint(L)%32)|i(u(K)>>(uint(L)%32)))&G) < u(J) {
		goto a
	}
	e = j + J
	*I(p.Add(a, v(u(l0))+4)) = e
	if (c+-1)&e&-5 == 112 {
		goto l
	}
	aa = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aa + 1
b:
	ad = *I(p.Add(a, v(u(l0))+20))
	ae = *I(p.Add(a, v(u(l0))+16))
	o = base.B2i32(u(ad) <= u(ae))
c:
	N = o
m:
	O = N
g:
	return O
d:
	q = 99
	goto e
a:
	N = 0
	goto m
h:
	l = h & 65535
	if l == 0 {
		goto a
	}
	C = l - (c+-1)&b
	D = C >> 31
	if u(C^D-D) < 7 {
		goto a
	}
	n = l
	E = h
	F = 116
	goto k
i:
	y = base.B2i32(u(d) < 65531)
	goto j
l:
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(e&w)), 42, 1))))
	if -1 < ab {
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-3)), 0, 1))))
	if ac&7 != 3 {
		o = 0
		goto c
	}
	goto b
	goto b
}
func Fn58107(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, l, n, o i
	_, _ = f, l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if c != 1 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18406892, 4)))
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+376)), 0, 4)))
	f = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(e)))
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	if g|268435456 != -1 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn57688(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = n + 1
c:
	*I(p.Add(a, v(u(l0))+244)) = 0
	return
b:
	Fn58989(m, 891346, 511683, 2690)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn58202(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, j, k, l, n i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = (e + -1) & f
	switch c + -99 {
	case 0, 2:
		goto b
	default:
	}
	if c&-5 != 112 {
		goto c
	}
b:
	Fn58989(m, 1471903, 517356, 396)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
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
	h = *I(p.Add(a, u(l0)))
	Fn54330(m, b, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	Fn57561(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	return
}
func Fn58288(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, d, e, f, g, b, t, h, w, c i
	var x j
	_ = x
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(100), 4)))))
	if k == 0 {
		return 1502
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn57679(m, o, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+8))
	x = Fn57690(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 10
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == d {
		c = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if f == g {
		c = e
		goto b
	}
	b = f
c:
	Fn59064(m, b, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = b + 12
	if h != g {
		b = h
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+12))
	c = w
b:
	return c
a:
	return 0
}
func Fn58442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, e, h, j, k, l, n, o, q, r, s, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	b = g
	e = c
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+41)), 0, 1))))
	if h&32 == 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 68, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+l*40)), 13, 1))))
	if n&4 == 0 {
		goto a
	}
e:
	return 1
b:
	return 0
a:
	f = e + -1
	if f != 0 {
		b = b + 96
		e = f
		goto c
	}
	goto b
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+q*12)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 13, 1))))
	if s&4 != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn58524(m *base.Module) int32 {
	var r u
	a := m.M
	var b, g, s, h, c, d, j, l, n, t, w, x, y, o, e, q i
	var f i
	_ = w
	b = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18514588, 4)))
	if g == b {
		f = b
		goto a
	}
	s = 0
	h = *I(p.Add(a, k[36]))
	if h == s {
		f = b
		goto a
	}
	c = 4
	d = g
	j = h
	l = 0
c:
	r++
	if r&8191 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 4)))
	if n == 0 {
		o = d
		e = j
		goto b
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if t&-2 != 2 {
		goto d
	}
	return 1
a:
	return f
e:
	f = 0
	goto a
b:
	q = l + 1
	if u(q) < u(e) {
		c = c + 12
		d = o
		j = e
		l = q
		goto c
	}
	goto e
d:
	w = 0
	x = *I(p.Add(a, k[36]))
	y = *I(p.Add(a, k[37]))
	o = y
	e = x
	goto b
}
func Fn58598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, k, l, n, d, o, f, g, c, q, r, s i
	var t j
	e = l0 + 12
	Fn53125(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(l)
	Fn53127(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	switch g + -1 {
	case 0:
		c = f
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	if g == 18 {
		c = f
		goto b
	}
c:
	c = 24
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+c)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	Fn57679(m, q, t)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn58593(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, u(l1))) = 0
		return
	}
a:
	return
d:
	c = 28
	goto b
}
func Fn58780(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o, q, r, s i
	var t j
	_, _ = f, k
	b = m.G0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(212), 4)))))
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+376)), 0, 4)))
	if c != e {
		goto b
	}
	f = Fn58781(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	return 10
b:
	Fn52818(m, l0, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn58781(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	Fn52819(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	goto c
a:
	return 0
d:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn52819(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(t)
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
e:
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
}
func Fn58802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+236)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn58884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 292, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+288)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn58961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, c, h, d, e, b, j, k, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	c = f<<8 | g
	if l1-l0+46 == c {
		goto b
	}
	Fn58989(m, 907616, 510481, 787)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l3 == 2 {
		goto c
	}
	d = 140
d:
	if l3 == 1 {
		goto e
	}
	e = d
f:
	b = c + e
	Fn57541(m, l0+40, b, 2, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn57541(m, l0+42, b, 2, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn57541(m, l1+18, b, 2, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	d = 269
	goto d
e:
	e = 205
	goto f
}
func Fn58992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, g, e, j, h, k i
	c = Fn9478(m, l0)
	a = m.M
	d = Fn9478(m, l1)
	a = m.M
	f = Fn9478(m, l2)
	a = m.M
	g = c + d + f
	e = Fn9055(m, g+1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, e, l0, c)
	}
	h = e + c
	if d == 0 {
	} else {
		base.MemoryCopy(m, h, l1, d)
	}
	if f == 0 {
	} else {
		base.MemoryCopy(m, h+d, l2, f)
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 1))) = b(k)
	return e
}
func Fn59001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, k, W, z, X, Y, l, Z, H, A, J, aa, q, n, b, e i
	var r, K, ab, f, B, L, ac, N, C, O, P, ad, h, g, Q, R i
	var D, s, ae, af, c, E, ag, o, ah, ai, S, d, T, j, F, t i
	var aj, U, w, G, V, ak, x, al i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = Fn9055(m, y+19)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
	base.MemoryCopy(m, k+16, l2, y)
d:
	z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = z
	*I(p.Add(a, v(u(k))+4)) = z
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if X != 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(l1))) = Y
e:
	l = Fn58999(m, l0, l1, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
	H = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if l == A {
		x = A
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if aa != 0 {
		x = A
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	n = l
	b = J
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if b != r {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if ab != 0 {
		goto h
	}
	*I(p.Add(a, u(K))) = 1
i:
	*I(p.Add(a, u(b))) = 1
	*I(p.Add(a, u(e))) = 0
	w = e
j:
	G = *I(p.Add(a, v(u(H))+4))
	if w == G {
		x = G
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if ak == 0 {
		n = w
		b = V
		goto f
	}
	x = G
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 1
	al = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = al + 1
	return l
b:
	return 0
c:
	w = U
	goto j
g:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if af != 0 {
		goto k
	}
	*I(p.Add(a, u(r))) = 1
	goto i
h:
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto l
	}
	h = r
	g = e
	Q = n
	R = b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = D
	if D == q {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = g
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if g != ae {
		goto o
	}
	*I(p.Add(a, v(u(s))+8)) = h
p:
	*I(p.Add(a, v(u(g))+12)) = h
	*I(p.Add(a, v(u(h))+8)) = g
	U = Q
	goto c
l:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(b))+8)) = B
	if B == q {
		N = b
		C = e
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4))) = b
	L = *I(p.Add(a, v(u(b))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = ac
	C = L
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = C
	if b == N {
		goto r
	}
	O = 8
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+O)), 0, 4))) = f
	*I(p.Add(a, v(u(b))+12)) = f
	*I(p.Add(a, v(u(f))+4)) = b
	P = *I(p.Add(a, v(u(f))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	h = ad
	g = P
	Q = b
	R = f
	goto m
r:
	O = 4
	goto s
o:
	*I(p.Add(a, v(u(s))+4)) = h
	goto p
k:
	c = *I(p.Add(a, v(u(b))+4))
	if n == c {
		goto t
	}
	S = b
	d = e
	T = n
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, v(u(d))+8)) = F
	if F == q {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = d
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = t
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if d != aj {
		goto w
	}
	*I(p.Add(a, v(u(t))+4)) = j
x:
	*I(p.Add(a, v(u(d))+12)) = j
	*I(p.Add(a, v(u(j))+4)) = d
	U = T
	goto c
t:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = E
	if E == q {
		o = e
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = b
	ag = *I(p.Add(a, v(u(b))+12))
	o = ag
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if b != ah {
		goto z
	}
	*I(p.Add(a, v(u(o))+8)) = c
A:
	*I(p.Add(a, v(u(b))+12)) = c
	*I(p.Add(a, v(u(c))+8)) = b
	ai = *I(p.Add(a, v(u(c))+12))
	S = c
	d = ai
	T = b
	goto u
z:
	*I(p.Add(a, v(u(o))+4)) = c
	goto A
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = j
	goto x
}
func Fn59207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, c, k, l, n, o, q, r, s, e, t, w, f i
	var x j
	_, _ = r, t
	d = 0
	g = m.G0
	b = g - 272
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if d < h {
		f = d
		goto b
	}
	c = Fn59116(m, b, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4)))
	if 0 < l {
		e = 0
		goto c
	}
	n = Fn59176(m, c, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	e = n
c:
	t = Fn59121(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = e
b:
	m.G0 = b + 272
	return f
a:
	return 0
d:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn59121(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn59208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, c, k, l, n, o, q, r, s, e, t, w, f i
	var x j
	_, _ = r, t
	d = 0
	g = m.G0
	b = g - 272
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if d < h {
		f = d
		goto b
	}
	c = Fn59116(m, b, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4)))
	if 0 < l {
		e = 0
		goto c
	}
	n = Fn59177(m, c, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	e = n
c:
	t = Fn59121(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = e
b:
	m.G0 = b + 272
	return f
a:
	return 0
d:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn59121(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn59304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, c, h, j, d, k, l, n, o, q, r, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 1 <= f {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	c = g + (b ^ -1)
	if c < l1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, v(u(l0))+52))
	return h + j
a:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
	return e
b:
	d = 1
	k = Fn59300(m, l0, l1+b+d, l2+b+d, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n + (o ^ -1)
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+52))
	return q + r
c:
	return 0
}
func Fn59468(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var d, a, e, c, h, f, b i
	if l1 < 1 {
		b = l0
		goto a
	}
	d = 1
	a = l0
	e = l1 + d
c:
	c = i(*H(p.Add(g, base.MemoryEA(m, v(u(a)), 0, 2))))
	if 255 < u(c) {
		goto d
	}
	h = i(*B(p.Add(g, base.MemoryEA(m, v(u(c)), 11207952, 1))))
	if h&4 != 0 {
		goto b
	}
	b = a
a:
	return b
e:
	b = l0 + l1<<(uint(d)%32)
	goto a
b:
	f = e + -1
	if 1 < f {
		a = a + 2
		e = f
		goto c
	}
	goto e
d:
	if u((c+-8234)&65535) < 65508 {
		b = a
		goto a
	}
	if u((c+-8208)&65535) < 24 {
		b = a
		goto a
	}
	goto b
	goto b
}
func Fn59501(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, L, f, d, g, e, w, x, h, y, z, j, k, A, C, D i
	var E, F, o, N, l, q, G, J, r, O, s, P, Q, R, n, t i
	var S, K, T, U i
	_, _ = N, Q
	c = 0
	L = m.G0
	f = L - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	g = d + 24
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	w = g + e<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if c < x {
		s = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = g + h<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z < c {
		s = c
		goto a
	}
	if c != x {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = e
	r = w
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = O
	s = 1
a:
	if s != 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(l0))+144))
	Q = Fn59527(m, P, 0, f+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
d:
	n = *I(p.Add(a, v(u(l0))+144))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 136, 4))) = S
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 192, 1))) = b(K)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+T<<1+536)), 0, 2))))
	*I(p.Add(a, v(u(t))+140)) = U
	m.G0 = f + 16
	return K
c:
	if c == z {
		goto f
	}
	if e == h {
		G = e
		goto g
	}
	j = e
	k = h
h:
	if k < j {
		goto i
	}
	A = 0
j:
	C = 2
	D = base.I32_div_s(j+k+A, C)
	E = 127
	F = D & E
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+F<<(uint(C)%32))), 0, 4)))
	N = base.B2i32(c < o)
	if c < o {
		goto k
	}
	l = (D + 1) & E
l:
	if c < o {
		goto m
	}
	q = k
n:
	if l != q {
		j = l
		k = q
		goto h
	}
	G = l
g:
	J = (G + -1) & 127
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = J
	r = g + J<<2
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = h
	r = y
	goto b
i:
	A = 128
	goto j
k:
	l = j
	goto l
m:
	q = F
	goto n
e:
	return 0
}
func Fn59514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, o, h, q, b, c, d, e, j, r, s, k, l, f i
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g < n {
		f = g
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(h+q<<2)), 0, 4)))
		if b <= l2 {
			c = b
		} else {
			*I(p.Add(a, u(l3))) = 15
			c = l2
		}
		if c < 1 {
			f = b
		} else {
			d = l1
			e = h + 4
			j = c
			for {
				r = *I(p.Add(a, v(u(l0))+140))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(e+r<<2)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
				k = 4
				l = j + -1
				if l != 0 {
					d = d + k
					e = e + k
					j = l
					continue
				}
				break
				break
			}
			f = b
		}
	}
	return f
}
func Fn59635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, t, w, x, y, c, z, g, A, h, j, e, k, l, C i
	var f, n, o, D, q, E, r, F, d, G i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 65535 < u(l1) {
		if 1114111 < u(l1) {
			F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			d = F + -1
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if l1 < x {
				c = *I(p.Add(a, u(b)))
				z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 1))))
				if z != 0 {
					g = 128
				} else {
					g = 2040
				}
				A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+l1>>14<<1+g)), 0, 2))))
				h = i(*T(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l1)>>8)&62+A<<1)), 0, 2))))
				j = h & 65535
				e = i(u(l1) >> 4)
				k = e & 31
				if h < 0 {
					f = 1
					n = 2
					o = c + j&32767<<(uint(f)%32) + e&24<<(uint(f)%32) + i(u(k)>>(uint(n)%32))&6
					D = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
					q = e & 7 << (uint(f) % 32)
					E = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+q)), 2, 2))))
					r = D<<(uint(q+n)%32)&196608 | E
				} else {
					l = 1
					C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+k<<(uint(l)%32)+j<<(uint(l)%32))), 0, 2))))
					r = C
				}
				d = r + l1&15
			} else {
				y = *I(p.Add(a, v(u(b))+12))
				d = y + -2
			}
		}
	} else {
		t = *I(p.Add(a, u(b)))
		w = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+i(u(l1)>>5)&134217726)), 0, 2))))
		d = l1&63 + w
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+d<<1)), 0, 2))))
	return G
}
func Fn59638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, t, w, x, y, l, n, f, g, z, A, o, C, D, q i
	var j, r, E, k, e, F, G, s, J i
	c = l1
	d = l2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if t != 0 {
		goto c
	}
	w = Fn59632(m, l0, 1, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w == 0 {
		return 0
	}
c:
	if d == 0 {
		goto e
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if u(d) < u(y&255) {
		goto f
	}
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(d)
	l = *I(p.Add(a, v(u(l0))+16))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(c)
	n = l + 2
	*I(p.Add(a, v(u(l0))+16)) = n
	if 1 < u(d) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = n
b:
	J = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = J + -1
	return 1
d:
	return 0
f:
	f = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	g = f + -2
	*I(p.Add(a, v(u(l0))+28)) = g
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if z&64512 != 56320 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	if u(g) <= u(A) {
		goto a
	}
	o = f + -4
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if C&64512 != 55296 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = o
a:
	D = Fn59629(m, l0)
	a = m.M
	if u(d) < u(D) {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+16))
	if u(c) < 65536 {
		goto g
	}
	j = 2
h:
	r = j << 1
	*I(p.Add(a, v(u(l0))+16)) = q + r
	E = *I(p.Add(a, v(u(l0))+32))
	k = q
i:
	e = k + -2
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 2))) = h(F)
	if e != E {
		k = e
		goto i
	}
	if c <= 65535 {
		s = c
		goto j
	}
	G = c&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(k+0)), 0, 2))) = h(G)
	s = i(u(c)>>10) + -10304
j:
	*H(p.Add(a, u(e))) = h(s)
	if 1 < u(d) {
		goto k
	}
	*I(p.Add(a, v(u(l0))+12)) = e + j<<1
k:
	goto b
g:
	j = 1
	goto h
}
func Fn59702(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, j, d, l, n, o, q, r, s, t, w, x, y, z i
	var e, A, B, C, D, E, f i
	_ = l
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c < g {
		f = c
		goto a
	}
	b = Fn60392(m, 56)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	*I(p.Add(a, u(l0))) = 7
	return 0
a:
	return f
c:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = d
	*J(p.Add(a, v(u(b))+44)) = 0
	*I(p.Add(a, v(u(b))+32)) = d
	*I(p.Add(a, u(b))) = 11257504
	l = 11257584
	n = *I(p.Add(a, base.MemoryEA(m, 11257584, 32, 4)))
	*H(p.Add(a, v(u(b))+4)) = h(n)
	o = *I(p.Add(a, base.MemoryEA(m, 11257584, 36, 4)))
	*H(p.Add(a, v(u(b))+6)) = h(o)
	q = *I(p.Add(a, base.MemoryEA(m, 11257584, 72, 4)))
	*H(p.Add(a, v(u(b))+8)) = h(q)
	r = *I(p.Add(a, k[38]))
	*H(p.Add(a, v(u(b))+10)) = h(r)
	s = *I(p.Add(a, k[39]))
	*H(p.Add(a, v(u(b))+12)) = h(s)
	t = *I(p.Add(a, k[40]))
	*H(p.Add(a, v(u(b))+14)) = h(t)
	w = *I(p.Add(a, k[41]))
	*H(p.Add(a, v(u(b))+16)) = h(w)
	x = *I(p.Add(a, k[42]))
	*H(p.Add(a, v(u(b))+18)) = h(x)
	y = *I(p.Add(a, k[43]))
	*H(p.Add(a, v(u(b))+20)) = h(y)
	z = *I(p.Add(a, k[44]))
	*H(p.Add(a, v(u(b))+22)) = h(z)
	*I(p.Add(a, v(u(b))+32)) = 11257672
	*I(p.Add(a, v(u(b))+36)) = 11257712
	*I(p.Add(a, v(u(b))+40)) = 11273552
	e = i(*H(p.Add(a, base.MemoryEA(m, 11257584, 80, 2))))
	*H(p.Add(a, v(u(b))+26)) = h(e)
	A = *I(p.Add(a, base.MemoryEA(m, 11257584, 84, 4)))
	*H(p.Add(a, v(u(b))+28)) = h(A)
	B = *I(p.Add(a, k[45]))
	*H(p.Add(a, v(u(b))+30)) = h(B)
	C = i(u(e)>>3) + -65
	*H(p.Add(a, v(u(b))+24)) = h(C)
	D = Fn59701(m, b, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = D
		goto a
	}
b:
	return 0
}
func Fn59714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, b, e, c, j, f, g, k, l, n, o i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < h {
		goto a
	}
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if d&17 != 0 {
		goto b
	}
	b = base.I32_extend16_s(d)
	if b&2 == 0 {
		goto c
	}
	c = l1 + 6
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b < 0 {
		goto e
	}
	f = b >> 5
f:
	g = c + f<<1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, c, g, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	return base.B2i32(g == n)
a:
	return 0
b:
	*I(p.Add(a, u(l2))) = 1
	goto a
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if e != 0 {
		c = e
		goto d
	}
	goto b
e:
	f = j
	goto f
g:
	return 0
}
func Fn59808(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	b = m.G0
	Fn60173(m, 18525888)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	m.T0[e].(func(*base.Module, i))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	m.T0[h].(func(*base.Module, i))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	m.T0[t].(func(*base.Module, i))(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn59843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s i
	var t j
	c = m.G0
	b = Fn60392(m, 144)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = Fn59879(m, b, l1, l2, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, e, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
b:
	if l1 == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	return 0
a:
	return 0
c:
	g = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn59921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, b, j, d, k, l, e, f i
	Fn59922(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c < h {
		f = c
		goto b
	}
	b = Fn60392(m, 16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	*I(p.Add(a, u(l2))) = 7
	return 0
a:
	return 0
b:
	return f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, u(b))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*J(p.Add(a, v(u(l0))+84)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	e = d + (k-l)<<1
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = e
	f = b
	goto b
}
func Fn60013(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, e, h, b, j, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f <= d {
		c = 65535
	} else {
		g = 1
		e = d + g
		*I(p.Add(a, v(u(l0))+8)) = e
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		b = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+d<<(uint(g)%32))), 0, 2))))
		if b&64512 != 55296 {
			c = b
		} else {
			if e == f {
				c = b
			} else {
				j = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+e<<1)), 0, 2))))
				if j&64512 != 56320 {
					c = b
				} else {
					*I(p.Add(a, v(u(l0))+8)) = d + 2
					c = b<<10 + j + -56613888
				}
			}
		}
	}
	return c
}
func Fn60200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, l, f, g, n, o, q, h, r, j, k, s, t i
	var w, x, y i
	_, _ = o, x
	c = 2147483647
	if u(l2) < u(c) {
		goto b
	}
	b = c
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto d
	}
	e = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = i(*T(p.Add(a, v(u(l1))+4)))
	if f < e {
		goto e
	}
	g = f >> 5
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = Fn60351(m, l1, e, g, d, n, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return l1
b:
	b = l2
	goto c
d:
	h = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = i(*T(p.Add(a, v(u(l1))+4)))
	if j < h {
		goto g
	}
	k = j >> 5
h:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = Fn60351(m, l1, h, k, s, w, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return l1
e:
	g = l
	goto f
a:
	return 0
g:
	k = r
	goto h
}
func Fn60259(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var h, o, d, a, q, e, k, l, j, r, f, g, n, b i
	_ = r
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 4)))
	if l1 < o {
		b = 0
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
		a = d + -1
		if d < 2 {
			b = a
		} else {
			if d == 2 {
				b = a
			} else {
				q = *I(p.Add(c, base.MemoryEA(m, v(u(h+d<<2+-8)), 0, 4)))
				if q <= l1 {
					b = a
				} else {
					e = i(u(a) >> 1)
					k = a
					l = 0
					for {
						j = *I(p.Add(c, base.MemoryEA(m, v(u(h+e<<2)), 0, 4)))
						r = base.B2i32(l1 < j)
						if l1 < j {
							f = l
						} else {
							f = e
						}
						if l1 < j {
							g = e
						} else {
							g = k
						}
						n = i(u(f+g) >> 1)
						if f != n {
							e = n
							k = g
							l = f
							continue
						}
						break
						break
					}
					b = g
				}
			}
		}
	}
	return b
}
func Fn60282(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, b, j, d, l, n i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if e|f != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+44))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == 0 {
		goto a
	}
	Fn60623(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+36))
	if b == 0 {
		goto a
	}
	if b == 11206224 {
		goto c
	}
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == j {
		goto d
	}
	l = *I(p.Add(a, k[46]))
	m.T0[d].(func(*base.Module, i, i))(m, l, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	*J(p.Add(a, v(u(l0))+36)) = 0
a:
	return l0
b:
	return 0
d:
	Fn9058(m, b)
	a = m.M
	goto c
}
func Fn60349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, j, k i
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(b)
	c = base.I32_extend16_s(b)
	if b&2 == 0 {
		goto b
	}
	if l0 == l1 {
		goto a
	}
	d = c >> 5 << 1
	if d != 0 {
		e = 6
		base.MemoryCopy(m, l0+e, l1+e, d)
		return
	}
a:
	return
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	g = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = g
	if -1 < c {
		goto c
	}
	j = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = j
c:
	if l2 == 0 {
		goto a
	}
	k = 1
	*H(p.Add(a, v(u(l1))+4)) = h(k)
	*J(p.Add(a, v(u(l1))+12)) = 0
	goto a
}
func Fn60378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, A, j, k, q, B, c, r, l, n, s, t, d, w, C i
	var e, D, f, E, x, b, y, z i
	g = l1
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if o&1 != 0 {
		z = -1
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = base.I32_extend16_s(o)
	if j&2 != 0 {
		goto c
	}
	k = A
d:
	q = 0
	B = *I(p.Add(a, v(u(l0))+8))
	if j < q {
		goto e
	}
	c = j >> 5
f:
	if l2 < c {
		goto g
	}
	r = c
h:
	if l2 < 0 {
		goto i
	}
	l = r
j:
	n = k + l<<1
	s = c - l
	if l3 < s {
		goto k
	}
	t = s
l:
	if l3 < 0 {
		goto m
	}
	d = t
n:
	w = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))) = h(g)
	if d < 1 {
		b = w
		goto a
	}
	if g&63488 != 55296 {
		goto o
	}
	D = Fn60550(m, n, d, e+14, 1)
	a = m.M
	b = D
a:
	m.G0 = e + 16
	if b != 0 {
		goto p
	}
	y = -1
q:
	z = y
b:
	return z
c:
	k = l0 + 6
	goto d
e:
	c = B
	goto f
g:
	r = l2
	goto h
i:
	l = q
	goto j
k:
	t = l3
	goto l
m:
	d = 0
	goto n
o:
	f = d << 1
r:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+-2+f)), 0, 2))))
	if E == g {
		goto s
	}
	x = f + -2
	if x != 0 {
		f = x
		goto r
	}
	b = w
	goto a
s:
	b = n + f + -2
	goto a
p:
	y = (b - k) >> 1
	goto q
}
func Fn60409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, c, g, o, q, d, r, b, s, t, w, x, y, z, A i
	var e, B, h, C, j, k, D, l i
	f = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	g = Fn59703(m, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if g == 0 {
		d = f
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		d = q
	}
	r = *I(p.Add(a, v(u(c))+12))
	if 0 < r {
		l = f
	} else {
		if l1&-1024 == 55296 {
			h = 1
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if 65535 < u(l1) {
				if 1114111 < u(l1) {
					A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
					e = A + -1
				} else {
					x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
					if l1 < x {
						z = Fn60021(m, b, l1)
						a = m.M
						e = z
					} else {
						y = *I(p.Add(a, v(u(b))+12))
						e = y + -2
					}
				}
			} else {
				t = *I(p.Add(a, u(b)))
				w = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+i(u(l1)>>5)&134217726)), 0, 2))))
				e = l1&63 + w
			}
			B = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+e<<1)), 0, 2))))
			h = B
		}
		C = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
		j = 65535
		k = h & 65535 & j
		D = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 26, 2))))
		l = base.B2i32(u(C) <= u(k)) & base.B2i32(u(k) < u(D&j))
	}
	m.G0 = c + 16
	return l
}
func Fn60516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, e, c, f, g, l, h, n, o, j, d i
	b = 0
	if l1 < b {
		d = b
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if k <= l1 {
			d = b
		} else {
			e = *I(p.Add(a, u(l0)))
			if e == 0 {
				n = *I(p.Add(a, v(u(l0))+4))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(n+l1<<2)), 0, 4)))
				j = o
			} else {
				c = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+l1<<1)), 0, 2))))
				f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
				g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
				if c < g {
					h = c
				} else {
					l = *I(p.Add(a, v(u(f))+28))
					h = c - g + l
				}
				j = h | 1610612736
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = j
			d = 1
		}
	}
	return d
}
func Fn60635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, g, c, h, q, j, k, r, s, d, l, t, e i
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o < f {
		e = f
		goto a
	}
	g = 0
	c = g
	h = g
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	*I(p.Add(a, v(u(b))+8)) = j
	k = 0
	r = Fn60636(m, l0, b+8, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	d = base.B2i32(-1 < r)
	if d == 0 {
		e = d
		goto a
	}
	l = h + 1
	t = *I(p.Add(a, v(u(l1))+4))
	if l < t {
		c = c + 4
		h = l
		goto b
	}
	e = d
a:
	m.G0 = b + 16
	return e
c:
	return 0
}
func Fn60730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, g, e, h, k, l, n, o, f, q, c, r, s i
	var t j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
		if b == 0 {
		} else {
			t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2048, 8)))
			*J(p.Add(a, v(u(b))+2048)) = t + 1
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = Fn60784(m, g, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if e != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+8))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 332, 4)))
		if n != 0 {
		} else {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
			f = o + 1
			*I(p.Add(a, v(u(l0))+480)) = f
			q = *I(p.Add(a, v(u(l0))+472))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
			if u(f*10) <= u(r) {
			} else {
				s = *I(p.Add(a, v(u(c))+120))
				*I(p.Add(a, v(u(c))+120)) = s + 1
			}
		}
	}
	return e
}
func Fn60912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, q, c i
	d = m.G0
	b = d - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 296, 4)))
	h = Fn60908(m, g, b+28, l1+l2, b+8, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		c = 0
		goto c
	}
	k = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, v(u(l0))+4))
	o = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, k, l, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	c = 1
c:
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn60913(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, j, e, k, c, f, l, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if d != 0 {
		g = d
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 552, 4)))
	e = Fn52206(m, j*72, 48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+144)) = e
	c = 0
	*I(p.Add(a, v(u(l0))+136)) = c
	*J(p.Add(a, v(u(l0))+116)) = 281474976776192
	f = 18399584
	*I(p.Add(a, v(u(l0))+112)) = f
	*I(p.Add(a, v(u(l0))+108)) = f
	*I(p.Add(a, v(u(l0))+104)) = c
	*J(p.Add(a, v(u(l0))+124)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 1))) = b(c)
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18527724, 4)))
	*I(p.Add(a, v(u(l0))+140)) = l
	g = e
a:
	return g
b:
	return 0
}
func Fn60985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, d, f, g, h, c, j, k, l, n i
	e = m.G0
	b = e - 784
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 592, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = d
	if d != 2 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 171, 1))))
		if g&4 == 0 {
		} else {
			h = *I(p.Add(a, v(u(l1))+528))
			*I(p.Add(a, v(u(l0))+44)) = h & 1
			base.MemoryCopy(m, b, l1, i(784))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 4))) = -5
			c = *I(p.Add(a, v(u(b))+528))
			if c&4 == 0 {
				if c&1 == 0 {
					*I(p.Add(a, v(u(b))+492)) = 25291
					*I(p.Add(a, v(u(b))+476)) = 25292
					*I(p.Add(a, v(u(b))+496)) = 25293
					*I(p.Add(a, v(u(b))+488)) = 25294
					*I(p.Add(a, v(u(b))+484)) = 25295
					*I(p.Add(a, v(u(b))+504)) = 25296
					*I(p.Add(a, v(u(b))+480)) = 25297
					*I(p.Add(a, v(u(b))+500)) = 25281
				} else {
					*I(p.Add(a, v(u(b))+492)) = 25282
					*I(p.Add(a, v(u(b))+476)) = 25283
					*I(p.Add(a, v(u(b))+504)) = 25284
					*I(p.Add(a, v(u(b))+496)) = 25285
					*I(p.Add(a, v(u(b))+488)) = 25286
					*I(p.Add(a, v(u(b))+500)) = 25280
					j = *I(p.Add(a, v(u(b))+272))
					k = *I(p.Add(a, v(u(b))+316))
					*I(p.Add(a, v(u(b))+272)) = j + k
					l = *I(p.Add(a, v(u(b))+312))
					if l == 0 {
						*I(p.Add(a, v(u(b))+484)) = 25289
						*I(p.Add(a, v(u(b))+480)) = 25290
					} else {
						*I(p.Add(a, v(u(b))+480)) = 25287
						*I(p.Add(a, v(u(b))+484)) = 25288
					}
				}
			} else {
				*I(p.Add(a, v(u(b))+492)) = 25278
				*I(p.Add(a, v(u(b))+476)) = 25279
				if c&16384 != 0 {
					if c&1 == 0 {
						*I(p.Add(a, v(u(b))+500)) = 25281
					} else {
						*I(p.Add(a, v(u(b))+500)) = 25280
					}
				} else {
					*I(p.Add(a, v(u(b))+500)) = 0
				}
			}
			*I(p.Add(a, v(u(b))+512)) = 25253
			*I(p.Add(a, v(u(b))+508)) = 25254
			if c&32 != 0 {
			} else {
				*I(p.Add(a, v(u(b))+500)) = 0
			}
			n = *I(p.Add(a, v(u(b))+488))
			*I(p.Add(a, v(u(l1))+488)) = n
		}
	}
	m.G0 = b + 784
	return
}
func Fn61343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, h, l, n, c, d, o, f, q, r, s, t, w, b i
	var x j
	e = 131
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if g != 1 {
		b = e
		goto a
	}
	h = i(*B(p.Add(a, k[47])))
	if h != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))))
	if n != 1 {
		b = e
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6321, 1))))
	if o != 0 {
		b = 0
		goto a
	}
	x = *J(p.Add(a, v(u(d))+2128))
	*J(p.Add(a, v(u(d))+2128)) = x + 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i, i) i)(m, f, c, l1, l2, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	b = t
a:
	return b
c:
	return 0
}
func Fn61344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, l, n, b, c, f, o, q, r, s, t, d i
	var w j
	e = 131
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if g != 1 {
		d = e
		goto a
	}
	h = i(*B(p.Add(a, k[47])))
	if h != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))))
	if n != 1 {
		d = e
		goto a
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if c == 0 {
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2048, 8)))
	*J(p.Add(a, v(u(c))+2048)) = w + 1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, f, b, l1, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	d = s
a:
	return d
d:
	return 0
}
func Fn61772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c, j i
	_, _ = e, g
	if l1 == 0 {
		goto c
	}
	base.MemoryFill(m, l0, i(0), l1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	switch d + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
f:
	j = Fn9478(m, l0)
	a = m.M
	return j
a:
	return 0
b:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 2))))
	c = 8
	*I(p.Add(a, u(l2))) = (b<<(uint(c)%32) | i(u(b)>>(uint(c)%32))) & 65535
	goto f
e:
	if u(l1) < 47 {
		goto a
	}
	g = Fn9309(m, 2, l3+8, l0, 46)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	goto b
d:
	if u(l1) < 17 {
		goto a
	}
	e = Fn9309(m, 1, l3+4, l0, 16)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
g:
	return 0
}
func Fn61906(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701376), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701380), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18699104, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699108, 4))) = b
	if l0 == b {
		goto b
	}
	c = Fn61769(m, 18664320, l0, 256, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4))) = c
	if c != 0 {
		e = b
		goto a
	}
	g = 0
	*I(p.Add(a, k[48])) = g
	return 1
a:
	return e
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4))) = d
	e = d
	goto a
c:
	return 0
}
func Fn61925(m *base.Module, l0 int32) {
	b := m.M
	var c, d, a, e, f, k, l, n, g, o, h, j i
	c = 0
	for {
		d = 0
		a = i(base.AtomicRmwXchgU32(U(p.Add(b, base.AtomicEA(m, l0+420+c, i(0), 4))), base.Ui32(d)))
		if a == d {
		} else {
			e = 0
			*I(p.Add(b, base.MemoryEA(m, v(u(a)), 336, 4))) = e
			f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 340, 4)))
			k = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, a, i(0), 4)))))
			l = k & -4
			atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(0), 4))), u(l))
			n = base.AtomicLoad32_8u(m, f, e)
			if n != 1 {
			} else {
				g = 0
				base.AtomicStore32_8(m, f, g, g)
			}
			o = base.AtomicLoad32_8u(m, i(0), i(18609177))
			if o != 1 {
			} else {
				h = 0
				base.AtomicStore32_8(m, h, i(18609177), h)
			}
		}
		j = c + 4
		if j != 260 {
			c = j
			continue
		}
		break
		break
	}
	return
}
func Fn61932(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701396), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701400), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18699112, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699116, 4))) = b
	if l0 == b {
		goto b
	}
	c = Fn61769(m, 18665344, l0, 320, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4))) = c
	if c != 0 {
		e = b
		goto a
	}
	g = 0
	*I(p.Add(a, k[49])) = g
	return 1
a:
	return e
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4))) = d
	e = d
	goto a
c:
	return 0
}
func Fn61934(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701404), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701408), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4))) = l0
	*I(p.Add(a, k[50])) = b
	if l0 == b {
		goto b
	}
	c = Fn61769(m, 18665600, l0, 256, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, k[51])) = c
	if c != 0 {
		e = b
		goto a
	}
	g = 0
	*I(p.Add(a, k[52])) = g
	return 1
a:
	return e
b:
	d = 0
	*I(p.Add(a, k[51])) = d
	e = d
	goto a
c:
	return 0
}
func Fn61936(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701412), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701416), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4))) = l0
	*I(p.Add(a, k[53])) = b
	if l0 == b {
		goto b
	}
	c = Fn61769(m, 18665856, l0, 192, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, k[54])) = c
	if c != 0 {
		e = b
		goto a
	}
	g = 0
	*I(p.Add(a, k[55])) = g
	return 1
a:
	return e
b:
	d = 0
	*I(p.Add(a, k[54])) = d
	e = d
	goto a
c:
	return 0
}
func Fn61938(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701420), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701424), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18699128, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699132, 4))) = b
	if l0 == b {
		goto b
	}
	c = Fn61769(m, 18666112, l0, 320, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4))) = c
	if c != 0 {
		e = b
		goto a
	}
	g = 0
	*I(p.Add(a, k[56])) = g
	return 1
a:
	return e
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4))) = d
	e = d
	goto a
c:
	return 0
}
func Fn62432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	t = base.B2i32(g == f)
	w = l1 + 440
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 540
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn62473(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, c, d, h, j, k, l, n, e, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == f {
		e = b
		goto b
	}
	g = f
c:
	c = g + -4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	*I(p.Add(a, u(c))) = h
	if d == h {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	if c != b {
		g = c
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+12))
	e = n
b:
	*I(p.Add(a, v(u(l0))+16)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn9018(m, e, o-e)
	a = m.M
a:
	return
e:
	return
}
func Fn62599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	t = base.B2i32(g == f)
	w = l1 + 440
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 540
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn62709(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 456)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15042740
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11552108
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 380, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 448, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+440)) = e
	*J(p.Add(c, v(u(a))+432)) = e
	*B(p.Add(c, v(u(a))+124)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 432
	return a
}
func Fn62712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	t = base.B2i32(g == f)
	w = l1 + 440
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 540
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn62811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	var h, l, e, n, f j
	var g d
	b = l1 << 3
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 18691464, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7232, 8))) = h
	*I(p.Add(a, v(u(l0))+v(k[57]))) = l1
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[58]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7240, 8))) = l
	c = l0 + l1<<4
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7256, 8))) = e
	n = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(l0))+v(k[59]))) = n
	f = *J(p.Add(a, v(u(l0))+v(k[60])))
	if base.B2i32(f == 0) == 0 {
		g = base.F64_div(base.F64_convert_i64_u(e), base.F64_convert_i64_u(f))
	} else {
		g = d(0)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 7264, 8))) = g
	return
}
func Fn62819(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 640)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15043636
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11553752
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 380, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 632, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+624)) = e
	*J(p.Add(c, v(u(a))+616)) = e
	*B(p.Add(c, v(u(a))+124)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 616
	return a
}
func Fn62822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	t = base.B2i32(g == f)
	w = l1 + 440
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 540
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn62925(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 560)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15044532
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11555128
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 380, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 552, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+544)) = e
	*J(p.Add(c, v(u(a))+536)) = e
	*B(p.Add(c, v(u(a))+124)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 536
	return a
}
func Fn62928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	t = base.B2i32(g == f)
	w = l1 + 440
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 540
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn63016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 255
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*3904
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(464), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = Fn63011(m, l0, h+3248)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	b = q
a:
	return b
c:
	return 0
}
func Fn63173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	t = base.B2i32(g == f)
	w = l1 + 440
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 540
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn63262(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var S, e, t, w, x, o, y, g, T, h, V, W, z, A, B, X i
	var Y, C, q, j, Z, aa, D, E, F, G, ab, H, c, ac, ad, J i
	var f, r, b, ae, af, K, L, l, s, ag, ah, ai, N, O, aj, ak i
	var P, al, am, an, ao, Q, d, R i
	_, _ = V, ad
	S = m.G0
	e = S - 16
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4)))
	*I(p.Add(a, v(u(l0))+548)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = t
	w = 18548520
	*I(p.Add(a, v(u(e))+8)) = w
	x = e + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if 16777215 < u(o) {
		goto b
	}
	y = o & 4095
	g = i(u(o) >> 12)
f:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	T = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+g<<2, i(0), 4)))))
	if h == T {
		goto b
	}
	V = 68
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	z = 704
	A = y * z
	B = W + A
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	C = X + Y*z
	if u(C) <= u(B) {
		goto d
	}
	q = A
	j = B
g:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if Z&3 != 2 {
		goto h
	}
	aa = base.I32_div_s(q, i(704))
	D = aa + g<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+548)), 0, 4))) = D
	H = D + 1
	c = j
i:
	*I(p.Add(a, u(x))) = H
	if c != 0 {
		goto j
	}
	R = 137
k:
	m.G0 = e + 16
	return R
j:
	ac = *I(p.Add(a, v(u(l0))+548))
	*I(p.Add(a, v(u(l0))+552)) = ac + 1
	ad = 0
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	f = 134
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4)))
	if u(b) < u(r) {
		d = f
		goto a
	}
	ae = *I(p.Add(a, k[49]))
	if u(r+ae*320) <= u(b) {
		d = f
		goto a
	}
	af = base.I32_rem_u_s(b-r, i(320))
	if b == 0 {
		d = f
		goto a
	}
	if af != 0 {
		d = f
		goto a
	}
	K = l0 + 20
	L = c + 24
	if K == L {
		goto c
	}
	l = *I(p.Add(a, v(u(c))+536))
	if 511 < u(l+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+532)) = l
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, K, L, l)
c:
	s = b + 24
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if ag != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+536)) = s
e:
	P = 128
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s+P)), 0, 4)))
	*I(p.Add(a, v(u(l0))+540)) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 4)))
	*I(p.Add(a, v(u(l0))+544)) = am
	if J&3 != 2 {
		d = f
		goto a
	}
	an = 0
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if J == ao {
		goto o
	}
	Q = 134
p:
	d = Q
a:
	R = d
	goto k
b:
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(8), 4)))))
	H = ab
	c = 0
	goto i
d:
	G = g + 1
	if G != 4096 {
		y = 0
		g = G
		goto f
	}
	goto b
h:
	E = 704
	F = j + E
	if u(F) < u(C) {
		q = q + E
		j = F
		goto g
	}
	goto d
l:
	*I(p.Add(a, v(u(l0))+532)) = 0
	goto c
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	ai = Fn27273(m)
	a = m.M
	N = *I(p.Add(a, v(u(b))+156))
	if u(ai+-1) < u(ah) {
		goto q
	}
	O = s
r:
	*I(p.Add(a, v(u(l0))+536)) = O
	if N == 0 {
		goto e
	}
	aj = *I(p.Add(a, v(u(b))+164))
	ak = Fn27273(m)
	a = m.M
	if u(ak+-1) < u(aj) {
		P = 136
		goto n
	}
	goto e
q:
	O = N
	goto r
o:
	Q = an
	goto p
}
func Fn63296(m *base.Module, l0 int32) int32 {
	var o u
	a := m.M
	var T, e, w, x, y, q, z, g, V, h, W, X, A, B, C, Y i
	var Z, D, r, l, aa, ab, E, F, G, H, ac, K, b, ad, ae, L i
	var f, s, c, af, ag, n, N, t, ah, ai, aj, O, P, ak, al, Q i
	var am, an, ao, ap, R, d, S i
	var aq j
	_, _ = W, ae
	T = m.G0
	e = T - 16
	m.G0 = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 756, 4)))
	*I(p.Add(a, v(u(l0))+752)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = w
	x = 18548520
	*I(p.Add(a, v(u(e))+8)) = x
	y = e + 12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if 16777215 < u(q) {
		goto b
	}
	z = q & 4095
	g = i(u(q) >> 12)
f:
	o++
	if o&4095 == 0 {
		base.SpinRelax()
	}
	V = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+g<<2, i(0), 4)))))
	if h == V {
		goto b
	}
	W = 68
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	A = 704
	B = z * A
	C = X + B
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	D = Y + Z*A
	if u(D) <= u(C) {
		goto d
	}
	r = B
	l = C
g:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if aa&3 != 2 {
		goto h
	}
	ab = base.I32_div_s(r, i(704))
	E = ab + g<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+752)), 0, 4))) = E
	K = E + 1
	b = l
i:
	*I(p.Add(a, u(y))) = K
	if b != 0 {
		goto j
	}
	S = 137
k:
	m.G0 = e + 16
	return S
j:
	ad = *I(p.Add(a, v(u(l0))+752))
	*I(p.Add(a, v(u(l0))+756)) = ad + 1
	ae = 0
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	f = 134
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4)))
	if u(c) < u(s) {
		d = f
		goto a
	}
	af = *I(p.Add(a, k[49]))
	if u(s+af*320) <= u(c) {
		d = f
		goto a
	}
	ag = base.I32_rem_u_s(c-s, i(320))
	if c == 0 {
		d = f
		goto a
	}
	if ag != 0 {
		d = f
		goto a
	}
	if l0 == b {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+536))
	if 511 < u(n+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+536)) = n
	if n == 0 {
		goto c
	}
	N = 24
	base.MemoryCopy(m, l0+N, b+N, n)
c:
	t = c + 24
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if ah != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+540)) = t
e:
	Q = 128
n:
	aq = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+552)) = aq
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+Q)), 0, 4)))
	*I(p.Add(a, v(u(l0))+544)) = am
	an = *I(p.Add(a, v(u(l0))+12))
	Fn63281(m, l0+560, an, b+552)
	a = m.M
	if L&3 != 2 {
		d = f
		goto a
	}
	ao = 0
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if L == ap {
		goto o
	}
	R = 134
p:
	d = R
a:
	S = d
	goto k
b:
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(8), 4)))))
	K = ac
	b = 0
	goto i
d:
	H = g + 1
	if H != 4096 {
		z = 0
		g = H
		goto f
	}
	goto b
h:
	F = 704
	G = l + F
	if u(G) < u(D) {
		r = r + F
		l = G
		goto g
	}
	goto d
l:
	*I(p.Add(a, v(u(l0))+536)) = 0
	goto c
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aj = Fn27273(m)
	a = m.M
	O = *I(p.Add(a, v(u(c))+156))
	if u(aj+-1) < u(ai) {
		goto q
	}
	P = t
r:
	*I(p.Add(a, v(u(l0))+540)) = P
	if O == 0 {
		goto e
	}
	ak = *I(p.Add(a, v(u(c))+164))
	al = Fn27273(m)
	a = m.M
	if u(al+-1) < u(ak) {
		Q = 136
		goto n
	}
	goto e
q:
	P = O
	goto r
o:
	R = ao
	goto p
}
func Fn63375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_, _, _ = d, h, n
	switch l1 {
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
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, 782559, 8, 16044356)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, l0, 850853, 11, 16044356)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, 777798, 9, 16044356)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn63432(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, e i
	var d j
	a = Fn9012(m, 328)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = e
	d = 0
	*J(p.Add(c, v(u(a))+20)) = d
	*J(p.Add(c, v(u(a))+12)) = d
	*I(p.Add(c, v(u(a))+4)) = 15048244
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 288, 4))) = e
	*I(p.Add(c, u(a))) = 11562336
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 296, 8))) = d
	*B(p.Add(c, v(u(a))+32)) = b(e)
	*I(p.Add(c, v(u(a))+8)) = a + 20
	*J(p.Add(c, base.MemoryEA(m, v(u(a+304)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+312)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+320)), 0, 8))) = d
	return a
}
func Fn63487(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, w, x, y, z, K, A, j, L, N, O, B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	*I(p.Add(a, v(u(l0))+712)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18570564
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 1048575 < u(g) {
		goto a
	}
	o = g & 1023
	c = i(u(g) >> 10)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18570712+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 9
	r = o << (uint(q) % 32)
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H<<(uint(q)%32)
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	w = h>>9 + c<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+712)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	L = *I(p.Add(a, v(u(l0))+712))
	*I(p.Add(a, v(u(l0))+716)) = L + 1
	N = Fn63489(m, l0, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	B = N
	goto h
a:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = K
	j = 0
	goto f
b:
	z = c + 1
	if z != 1024 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 512
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn63505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	t = base.B2i32(g == f)
	w = l1 + 440
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 540
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn63619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, e, h, j, k, f i
	b = Fn9012(m, 28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, u(b))) = 11564972
	*I(p.Add(a, v(u(b))+20)) = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(b))+16)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if e == c {
		f = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, h, l1, l2, b+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = j
b:
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = b
	return f
a:
	return 0
}
func Fn63720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, e, w, g, x, y, z, A, C, D, h, E, F, f, G i
	var H, l, b, K, n, d, o i
	var q, L, c, r j
	_, _ = y, F
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	e = t + 1140
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if w&15 != 0 {
		goto e
	}
	g = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if x == g {
		goto f
	}
e:
	y = Fn9547(m, e, 0)
	a = m.M
f:
	q = 0
	z = *I(p.Add(a, v(u(l1))+v(k[61])))
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(1500), 4)))))
	if A == 0 {
		c = q
		goto c
	}
	C = *I(p.Add(a, v(u(l1))+v(k[61])))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1492, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(6932), 4)))))
	if h == 0 {
		c = q
		goto c
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 504, 8)))
	c = L
c:
	E = *I(p.Add(a, v(u(l1))+v(k[61])))
	F = Fn9550(m, E+1140)
	a = m.M
	f = l0 + 40
	G = base.B2i32(c == 0)
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if H != 1 {
		goto g
	}
	b = G ^ 1
b:
	K = *I(p.Add(a, v(u(f))+8))
	switch K {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
		n = 0
	}
m:
	d = n
a:
	if d == 0 {
		o = 0
		goto n
	}
d:
	o = 1
n:
	return o
g:
	l = -1
	if c == 0 {
		b = l
		goto b
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if v(c) < v(r) {
		b = l
		goto b
	}
	b = base.B2i32(v(r) < v(c))
	goto b
k:
	n = base.B2i32(0 < b)
	goto m
l:
	d = i(u(b) >> 31)
	goto a
j:
	d = base.B2i32(b < 1)
	goto a
i:
	d = base.B2i32(-1 < b)
	goto a
h:
	d = base.B2i32(b == 0)
	goto a
}
func Fn63786(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var t, h, w, x, y, z, j, l, n, A, C, e, D, o, d, c i
	var E, q, f, r, g, F, G i
	_, _ = z, G
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if h == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, w, l1, h)
c:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	z = Fn9559(m, y+4, x)
	a = m.M
	j = 134
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1632, 4)))
	if 255 < u(l) {
		e = j
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 18381868, 4)))
	if n == 0 {
		e = j
		goto a
	}
	A = Fn63781(m, l0, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	e = A
a:
	D = 0
	o = *I(p.Add(a, k[62]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(D)
	d = o + 4
e:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	f = c & 2147483647
	if f == 1 {
		goto f
	}
	r = c + -1
g:
	if f == 2147483647 {
		goto h
	}
	g = r
i:
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(g)))
	if c != F {
		goto e
	}
	if g != 0 {
		goto b
	}
	if E != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	G = Fn9368(m, d, f)
	a = m.M
b:
	return e
d:
	return 0
f:
	r = q
	goto g
h:
	g = q
	goto i
}
func Fn63884(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 500)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15051956
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 276, 4))) = d
	*I(p.Add(c, u(a))) = 11569312
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 376, 4))) = d
	*B(p.Add(c, v(u(a))+20)) = b(d)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 476, 8))) = e
	*B(p.Add(c, v(u(a))+380)) = b(d)
	*B(p.Add(c, v(u(a))+280)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 488
	*J(p.Add(c, base.MemoryEA(m, v(u(a+484)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+492)), 0, 8))) = e
	return a
}
func Fn63890(m *base.Module, l0 int32) int32 {
	var k u
	a := m.M
	var Q, c, o, q, r, l, s, d, R, e, S, T, t, w, x, V i
	var W, y, n, f, X, z, A, B, C, Y, D, b, Z, E, F, G i
	var H, g, J, h, K, L, j, aa, ab, N, O, P i
	_ = S
	Q = m.G0
	c = Q - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	*I(p.Add(a, v(u(l0))+488)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
	q = 18528096
	*I(p.Add(a, v(u(c))+8)) = q
	r = c + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 131071 < u(l) {
		goto a
	}
	s = l & 127
	d = i(u(l) >> 7)
f:
	k++
	if k&4095 == 0 {
		base.SpinRelax()
	}
	R = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18528244+d<<2, i(0), 4)))))
	if e == R {
		goto a
	}
	S = 68
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	t = 9
	w = s << (uint(t) % 32)
	x = T + w
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	y = V + W<<(uint(t)%32)
	if u(y) <= u(x) {
		goto e
	}
	n = w
	f = x
g:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if X&3 != 2 {
		goto h
	}
	z = n>>9 + d<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 4))) = z
	D = z + 1
	b = f
i:
	*I(p.Add(a, u(r))) = D
	if b != 0 {
		goto j
	}
	P = 137
k:
	m.G0 = c + 16
	return P
j:
	Z = *I(p.Add(a, v(u(l0))+488))
	*I(p.Add(a, v(u(l0))+492)) = Z + 1
	E = l0 + 20
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	G = l0 + 280
	H = b + 4
	if G == H {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if 95 < u(g+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+376)) = g
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, G, H, g)
b:
	J = b + 104
	if E == J {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 360, 4)))
	if 254 < u(h+-1) {
		goto m
	}
	*I(p.Add(a, v(u(l0))+276)) = h
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, E, J, h)
c:
	K = l0 + 380
	L = b + 364
	if K == L {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 460, 4)))
	if 95 < u(j+-1) {
		goto n
	}
	*I(p.Add(a, v(u(l0))+476)) = j
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, K, L, j)
d:
	*I(p.Add(a, v(u(l0))+484)) = b + 465
	*I(p.Add(a, v(u(l0))+480)) = b + 464
	if F&3 != 2 {
		O = 134
		goto o
	}
	aa = 0
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if F == ab {
		goto p
	}
	N = 134
q:
	O = N
o:
	P = O
	goto k
a:
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(8), 4)))))
	D = Y
	b = 0
	goto i
e:
	C = d + 1
	if C != 1024 {
		s = 0
		d = C
		goto f
	}
	goto a
h:
	A = 512
	B = f + A
	if u(B) < u(y) {
		n = n + A
		f = B
		goto g
	}
	goto e
l:
	*I(p.Add(a, v(u(l0))+376)) = 0
	goto b
m:
	*I(p.Add(a, v(u(l0))+276)) = 0
	goto c
n:
	*I(p.Add(a, v(u(l0))+476)) = 0
	goto d
p:
	N = aa
	goto q
}
func Fn63943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, f, q, e, g, r, s, t, h, w, c, k, x, y, z i
	var l, d i
	var A, C j
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if n != 1 {
		d = 137
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
		if f == 0 {
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			base.MemoryCopy(m, q, l1, f)
		}
		e = 134
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, 0, 18699140, 4)))
		if u(r) <= u(g+-1) {
			d = e
		} else {
			s = 0
			t = *I(p.Add(a, base.MemoryEA(m, 0, 18699176, 4)))
			h = t + g<<8
			w = *I(p.Add(a, base.MemoryEA(m, v(u(h+-60)), 0, 4)))
			if w == s {
				d = e
			} else {
				c = h + -256
				if c == 0 {
					d = e
				} else {
					k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(172), 4)))))
					*I(p.Add(a, v(u(l0))+20)) = c
					x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4)))
					*I(p.Add(a, v(u(l0))+24)) = x
					A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8)))
					*J(p.Add(a, v(u(l0))+28)) = A
					C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 8)))
					*J(p.Add(a, v(u(l0))+36)) = C
					y = i(*B(p.Add(a, v(u(c))+4)))
					*B(p.Add(a, v(u(l0))+44)) = b(y)
					if k&3 != 2 {
						l = 1
					} else {
						z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(172), 4)))))
						l = base.B2i32(k != z)
					}
					d = l
				}
			}
		}
	}
	return d
}
func Fn63958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, o, d, f, q, r, s, g, t, b, h, w, x, y i
	var k, c i
	var z, A, C, D j
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if l != 1 {
		c = 137
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
		if e == 0 {
		} else {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			base.MemoryCopy(m, o, l1, e)
		}
		d = 134
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, 0, 18699148, 4)))
		if u(q) <= u(f+-1) {
			c = d
		} else {
			r = 0
			s = *I(p.Add(a, base.MemoryEA(m, 0, 18699180, 4)))
			g = s + f<<8
			t = *I(p.Add(a, base.MemoryEA(m, v(u(g+-40)), 0, 4)))
			if t == r {
				c = d
			} else {
				b = g + -256
				if b == 0 {
					c = d
				} else {
					h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4)))))
					z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 8)))
					*J(p.Add(a, v(u(l0))+52)) = z
					*I(p.Add(a, v(u(l0))+20)) = b
					w = *I(p.Add(a, v(u(b))+176))
					*I(p.Add(a, v(u(l0))+24)) = w
					A = *J(p.Add(a, v(u(b))+180))
					*J(p.Add(a, v(u(l0))+28)) = A
					C = *J(p.Add(a, v(u(b))+188))
					*J(p.Add(a, v(u(l0))+36)) = C
					D = *J(p.Add(a, v(u(b))+196))
					*J(p.Add(a, v(u(l0))+44)) = D
					x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 212, 4)))
					*I(p.Add(a, v(u(l0))+60)) = x
					if h&3 != 2 {
						k = 1
					} else {
						y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4)))))
						k = base.B2i32(h != y)
					}
					c = k
				}
			}
		}
	}
	return c
}
func Fn64040(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var R, e, t, w, x, o, y, g, S, h, T, V, z, A, B, W i
	var X, C, q, l, Y, Z, D, E, F, G, aa, H, c, ab, K, f i
	var r, b, ac, ad, s, ae, af, ag, L, N, ah, ai, O, aj, ak, al i
	var P, d, Q i
	var am j
	_ = T
	R = m.G0
	e = R - 16
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	*I(p.Add(a, v(u(l0))+232)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = t
	w = 18569360
	*I(p.Add(a, v(u(e))+8)) = w
	x = e + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if 65535 < u(o) {
		goto b
	}
	y = o & 255
	g = i(u(o) >> 8)
e:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	S = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+g<<2, i(0), 4)))))
	if h == S {
		goto b
	}
	T = 68
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	z = 224
	A = y * z
	B = V + A
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	C = W + X*z
	if u(C) <= u(B) {
		goto c
	}
	q = A
	l = B
f:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l+4, i(0), 4)))))
	if Y&3 != 2 {
		goto g
	}
	Z = base.I32_div_s(q, i(224))
	D = Z + g<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 4))) = D
	H = D + 1
	c = l
h:
	*I(p.Add(a, u(x))) = H
	if c != 0 {
		goto i
	}
	Q = 137
j:
	m.G0 = e + 16
	return Q
i:
	ab = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+236)) = ab + 1
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	f = 134
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(b) < u(r) {
		d = f
		goto a
	}
	ac = *I(p.Add(a, k[56]))
	if u(r+ac*320) <= u(b) {
		d = f
		goto a
	}
	ad = base.I32_rem_u_s(b-r, i(320))
	if b == 0 {
		d = f
		goto a
	}
	if ad != 0 {
		d = f
		goto a
	}
	s = b + 24
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if ae != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+24)) = s
d:
	O = 128
l:
	am = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(l0))+32)) = am
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s+O)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = aj
	ak = *I(p.Add(a, v(u(l0))+12))
	Fn64026(m, l0+40, ak, c+96)
	a = m.M
	if K&3 != 2 {
		d = f
		goto a
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if K == al {
		goto m
	}
	P = 134
n:
	d = P
a:
	Q = d
	goto j
b:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(8), 4)))))
	H = aa
	c = 0
	goto h
c:
	G = g + 1
	if G != 256 {
		y = 0
		g = G
		goto e
	}
	goto b
g:
	E = 224
	F = l + E
	if u(F) < u(C) {
		q = q + E
		l = F
		goto f
	}
	goto c
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	ag = Fn27273(m)
	a = m.M
	L = *I(p.Add(a, v(u(b))+156))
	if u(ag+-1) < u(af) {
		goto o
	}
	N = s
p:
	*I(p.Add(a, v(u(l0))+24)) = N
	if L == 0 {
		goto d
	}
	ah = *I(p.Add(a, v(u(b))+164))
	ai = Fn27273(m)
	a = m.M
	if u(ai+-1) < u(ah) {
		O = 136
		goto l
	}
	goto d
o:
	N = L
	goto p
m:
	P = 0
	goto n
}
func Fn64054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	t = base.B2i32(g == f)
	w = l1 + 440
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 540
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn64181(m *base.Module, l0 int32) int32 {
	var h u
	a := m.M
	var P, c, o, q, r, k, s, d, Q, e, R, S, t, w, x, T i
	var V, y, l, f, W, X, z, A, B, C, Y, D, b, Z, E, n i
	var aa, F, ab, ac, G, ad, H, g, K i
	var ae, L, af, ag, N, O, ah j
	_ = R
	P = m.G0
	c = P - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	*I(p.Add(a, v(u(l0))+456)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
	q = 18565084
	*I(p.Add(a, v(u(c))+8)) = q
	r = c + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 1048575 < u(k) {
		goto a
	}
	s = k & 1023
	d = i(u(k) >> 10)
d:
	h++
	if h&4095 == 0 {
		base.SpinRelax()
	}
	Q = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18565232+d<<2, i(0), 4)))))
	if e == Q {
		goto a
	}
	R = 68
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	t = 9216
	w = s * t
	x = S + w
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	y = T + V*t
	if u(y) <= u(x) {
		goto c
	}
	l = w
	f = x
e:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+8, i(0), 4)))))
	if W&3 != 2 {
		goto f
	}
	X = base.I32_div_s(l, i(9216))
	z = X + d<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 4))) = z
	D = z + 1
	b = f
g:
	*I(p.Add(a, u(r))) = D
	if b != 0 {
		goto h
	}
	K = 137
i:
	m.G0 = c + 16
	return K
h:
	Z = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+460)) = Z + 1
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	n = 134
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	F = Fn61959(m, 18576044, aa)
	a = m.M
	if F == 0 {
		g = n
		goto b
	}
	ab = Fn63360(m, l0+24, F)
	a = m.M
	if ab != 0 {
		g = n
		goto b
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, v(u(l0))+424)) = ae
	ac = *I(p.Add(a, v(u(b))+12))
	G = Fn61831(m, 18574840, ac)
	a = m.M
	if G != 0 {
		goto j
	}
	L = 0
	N = L
	O = L
k:
	*J(p.Add(a, v(u(l0))+440)) = O
	*J(p.Add(a, v(u(l0))+432)) = N
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 9200, 8)))
	*J(p.Add(a, v(u(l0))+448)) = ah
	if E&3 != 2 {
		g = n
		goto b
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if E == ad {
		goto l
	}
	H = 134
m:
	g = H
b:
	K = g
	goto i
a:
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(8), 4)))))
	D = Y
	b = 0
	goto g
c:
	C = d + 1
	if C != 1024 {
		s = 0
		d = C
		goto d
	}
	goto a
f:
	A = 9216
	B = f + A
	if u(B) < u(y) {
		l = l + A
		f = B
		goto e
	}
	goto c
j:
	af = *J(p.Add(a, v(u(b))+16))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 504, 8)))
	N = ag
	O = af
	goto k
l:
	H = 0
	goto m
}
func Fn64198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, t, w, x, l, n, y, z, G, H, b, h, c, j i
	var A, C, D, o, q, E, F, J, K, d, k, e, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto e
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1508, 4)))
	t = base.B2i32(g == f)
	w = l1 + 1412
	x = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	y = *I(p.Add(a, v(u(l0))+44))
	if y != 0 {
		goto i
	}
	z = t & n
	if g == f {
		h = z
		goto c
	}
	if n != 0 {
		h = z
		goto c
	}
	if l == g {
		goto j
	}
	c = 0
a:
	if c == 0 {
		r = f
		goto f
	}
	if s == 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1768, 4)))
	A = base.B2i32(j == 0)
	C = l1 + 1512
	D = l0 + 549
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	q = i(*B(p.Add(a, v(u(l0))+548)))
	E = *I(p.Add(a, v(u(l0))+544))
	if E != 0 {
		goto k
	}
	F = A & q
	if j == 0 {
		k = F
		goto d
	}
	if q != 0 {
		k = F
		goto d
	}
	if o == j {
		goto l
	}
	e = 0
b:
	if e == 0 {
		r = f
		goto f
	}
e:
	r = 1
f:
	return r
c:
	c = h
	goto a
i:
	if n == 0 {
		goto m
	}
	b = t ^ 1
g:
	switch y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		h = 0
		goto c
	}
j:
	G = Fn9479(m, w, x, l)
	a = m.M
	c = base.B2i32(G == 0)
	goto a
m:
	if g == f {
		b = -1
		goto g
	}
	H = Fn9479(m, w, x, l)
	a = m.M
	b = H
	goto g
p:
	h = base.B2i32(0 < b)
	goto c
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
d:
	e = k
	goto b
k:
	if q == 0 {
		goto r
	}
	d = A ^ 1
h:
	switch E + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		k = 0
		goto d
	}
l:
	J = Fn9479(m, C, D, o)
	a = m.M
	e = base.B2i32(J == 0)
	goto b
r:
	if j == 0 {
		d = -1
		goto h
	}
	K = Fn9479(m, C, D, o)
	a = m.M
	d = K
	goto h
u:
	k = base.B2i32(0 < d)
	goto d
v:
	e = i(u(d) >> 31)
	goto b
t:
	e = base.B2i32(d < 1)
	goto b
s:
	e = base.B2i32(-1 < d)
	goto b
}
func Fn64247(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, K, w, x, y, z, L, A, j, N, O, P i
	var B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	*I(p.Add(a, v(u(l0))+704)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18576044
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 16777215 < u(g) {
		goto a
	}
	o = g & 4095
	c = i(u(g) >> 12)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 704
	r = o * q
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H*q
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	K = base.I32_div_s(h, i(704))
	w = K + c<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+704)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	N = *I(p.Add(a, v(u(l0))+704))
	*I(p.Add(a, v(u(l0))+708)) = N + 1
	O = Fn64249(m, l0, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	B = O
	goto h
a:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = L
	j = 0
	goto f
b:
	z = c + 1
	if z != 4096 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 704
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn64276(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, K, w, x, y, z, L, A, j, N, O, P i
	var B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 948, 4)))
	*I(p.Add(a, v(u(l0))+944)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18576044
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 16777215 < u(g) {
		goto a
	}
	o = g & 4095
	c = i(u(g) >> 12)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 704
	r = o * q
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H*q
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	K = base.I32_div_s(h, i(704))
	w = K + c<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+944)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	N = *I(p.Add(a, v(u(l0))+944))
	*I(p.Add(a, v(u(l0))+948)) = N + 1
	O = Fn64277(m, l0, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	B = O
	goto h
a:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = L
	j = 0
	goto f
b:
	z = c + 1
	if z != 4096 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 704
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn64298(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, e i
	var d j
	a = Fn9012(m, 168)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = e
	d = 0
	*J(p.Add(c, v(u(a))+20)) = d
	*J(p.Add(c, v(u(a))+12)) = d
	*I(p.Add(c, v(u(a))+4)) = 15055424
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 128, 4))) = e
	*I(p.Add(c, u(a))) = 11575984
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 136, 8))) = d
	*B(p.Add(c, v(u(a))+32)) = b(e)
	*I(p.Add(c, v(u(a))+8)) = a + 20
	*J(p.Add(c, base.MemoryEA(m, v(u(a+144)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+160)), 0, 8))) = d
	return a
}
func Fn64370(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, j, k i
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11576896
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 784
	Fn45313(m, b+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 768, 1))))
	if f != 1 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+748)))
	if g&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+744))
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 800)
	a = m.M
	m.G0 = b + 16
	return
b:
	return
}
func Fn64643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, d, j, k, l, e, f, n, o, q i
	_, _ = k, o
	g = m.G0
	b = g - 16
	m.G0 = b
	c = 23987804
	h = i(*B(p.Add(a, base.MemoryEA(m, 23987804, 0, 1))))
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
	if l1 == 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if l == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	if l0 == 2 {
		goto d
	}
	e = 6
e:
	if l0 == 1 {
		goto f
	}
	f = e
g:
	Fn9292(m, f, 202486, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto h
	}
a:
	o = Fn9550(m, 23987804)
	a = m.M
	m.G0 = b + 16
	return 0
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 4
	goto e
f:
	f = 3
	goto g
i:
	return 0
}
func Fn64813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, g, h, j, k, l, n, o, q, r, s, t, w, e i
	var x i
	_, _, _ = h, n, w
	c = 17906692
	f = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if f&15 != 0 {
		goto b
	}
	d = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if g == d {
		goto c
	}
b:
	h = Fn9547(m, c, 0)
	a = m.M
c:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if j&12 == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l1))+12))
	if k == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = l + 1
e:
	n = Fn9550(m, 17906692)
	a = m.M
	o = *I(p.Add(a, v(u(l1))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l2, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))) = b(s)
	e = l1
f:
	Fn26325(m, 0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 1
d:
	w = Fn9550(m, 17906692)
	a = m.M
	e = 0
	goto f
a:
	return 0
}
func Fn64902(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, q, r, b i
	_ = q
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
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, k[63]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	q = Fn22857(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn9018(m, l0, 8)
	a = m.M
	b = base.B2i32(l != 0)
c:
	return b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn64915(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, q, r, b i
	_ = q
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
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, k[64]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	q = Fn22857(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn9018(m, l0, 8)
	a = m.M
	b = base.B2i32(l != 0)
c:
	return b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn65024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o i
	var q, r, s, t j
	c = m.G0
	b = c - 48
	m.G0 = b
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = q
	d = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+8)) = d
	r = *J(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, v(u(b))+12)) = r
	s = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(b))+20)) = s
	t = *J(p.Add(a, v(u(l1))+20))
	*J(p.Add(a, v(u(b))+28)) = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, f, b+8, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	m.G0 = b + 48
	return n
}
func Fn65052(m *base.Module) {
	a := m.M
	var o, q, d, b, e, f, c, r, s, t, g, h, j, l, n, w i
	var x i
	o = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, 0, 23988224, 4)))
	if b == o {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if e == f {
		} else {
			c = f + -16
			for {
				r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
				if -1 < r {
				} else {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					t = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
					Fn9018(m, s, t&2147483647)
					a = m.M
				}
				if c != e {
					c = c + -16
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(b))+4)) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
		g = d + 12
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		if j == 0 {
		} else {
			Fn65053(m, h, j)
			a = m.M
			l = *I(p.Add(a, u(g)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
			Fn9018(m, n, w-n)
			a = m.M
		}
		Fn9018(m, b, 12)
		a = m.M
		x = 0
		*I(p.Add(a, k[65])) = x
	}
	m.G0 = d + 16
	return
}
func Fn65062(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, k, c, l, n, d, o, q, r, s i
	_ = r
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
	Fn25478(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1084, 4)))
	Fn23201(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = 0
	*I(p.Add(a, v(u(b))+1084)) = c
	l = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4))) = n
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1520, 4)))
	if d == c {
		goto c
	}
	o = Fn65047(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9018(m, o, 28)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = 0
c:
	r = Fn25468(m, l0+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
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
func Fn65182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, o, c, g, n, S, e, q, T, U, V, r, W, s, X, k i
	var Y, t, Z, aa, w, ab, ac, ad, x, b, h, y, z, ae, f, A i
	var af, ag, ah, B, ai, C, aj, l, ak, D, al, E, am, F, an, ao i
	var ap, G, d, K, L i
	var N, O, P, Q j
	R = m.G0
	o = 32
	c = R - o
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	n = c + 16
	S = m.G0
	e = S - o
	m.G0 = e
	switch i(2) {
	case 0:
		q = Fn9162(m, g, e+8)
		a = m.M
		if q == 0 {
			U = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 2))))
			b = U & 1
		} else {
			T = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(T+28)), 0, 4))) = q
			b = -1
		}
	case 1:
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = c + 20
		V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		r = Fn9163(m, g, V&1)
		a = m.M
		if r != 0 {
			W = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(W+28)), 0, 4))) = r
			b = -1
		} else {
			b = 0
		}
	case 2:
		s = Fn9120(m, g, e+8)
		a = m.M
		if s == 0 {
			N = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
			O = N & 64
			k = i(*H(p.Add(a, v(u(e))+10)))
			if N&16386 == 0 {
				if O == 0 {
					b = k | 134217728
				} else {
					b = k | 268435456
				}
			} else {
				if O == 0 {
					b = k | 67108864
				} else {
					b = k | 335544320
				}
			}
		} else {
			X = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(X+28)), 0, 4))) = s
			b = -1
		}
	case 3:
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = c + 20
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		t = Fn9121(m, g, Y&4095)
		a = m.M
		if t != 0 {
			Z = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 4))) = t
			b = -1
		} else {
			b = 0
		}
	case 4, 5:
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = c + 20
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		w = Fn9149(m, g, aa, 0, e+4)
		a = m.M
		if w == 0 {
			ac = *I(p.Add(a, v(u(e))+4))
			b = ac
		} else {
			ab = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(ab+28)), 0, 4))) = w
			b = -1
		}
	default:
		ad = m.G1
		x = 28
		*I(p.Add(a, base.MemoryEA(m, v(u(ad+x)), 0, 4))) = x
		b = -1
	}
	m.G0 = e + 32
	if 0 <= b {
		h = *I(p.Add(a, u(l0)))
		if l1 != 0 {
			y = b & 2147483643
		} else {
			y = b | 4
		}
		*I(p.Add(a, u(c))) = y
		z = -1
		ae = m.G0
		f = ae - 32
		m.G0 = f
		switch i(3) {
		case 0:
			A = Fn9162(m, h, f+8)
			a = m.M
			if A == 0 {
				ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 2))))
				d = ag & 1
			} else {
				af = m.G1
				*I(p.Add(a, base.MemoryEA(m, v(u(af+28)), 0, 4))) = A
				d = -1
			}
		case 1:
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = c + 4
			ah = *I(p.Add(a, u(c)))
			B = Fn9163(m, h, ah&1)
			a = m.M
			if B != 0 {
				ai = m.G1
				*I(p.Add(a, base.MemoryEA(m, v(u(ai+28)), 0, 4))) = B
				d = -1
			} else {
				d = 0
			}
		case 2:
			C = Fn9120(m, h, f+8)
			a = m.M
			if C == 0 {
				P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
				Q = P & 64
				l = i(*H(p.Add(a, v(u(f))+10)))
				if P&16386 == 0 {
					if Q == 0 {
						d = l | 134217728
					} else {
						d = l | 268435456
					}
				} else {
					if Q == 0 {
						d = l | 67108864
					} else {
						d = l | 335544320
					}
				}
			} else {
				aj = m.G1
				*I(p.Add(a, base.MemoryEA(m, v(u(aj+28)), 0, 4))) = C
				d = -1
			}
		case 3:
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = c + 4
			ak = *I(p.Add(a, u(c)))
			D = Fn9121(m, h, ak&4095)
			a = m.M
			if D != 0 {
				al = m.G1
				*I(p.Add(a, base.MemoryEA(m, v(u(al+28)), 0, 4))) = D
				d = -1
			} else {
				d = 0
			}
		case 4, 5:
			E = 4
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = c + E
			am = *I(p.Add(a, u(c)))
			F = Fn9149(m, h, am, 0, f+E)
			a = m.M
			if F == 0 {
				ao = *I(p.Add(a, v(u(f))+4))
				d = ao
			} else {
				an = m.G1
				*I(p.Add(a, base.MemoryEA(m, v(u(an+28)), 0, 4))) = F
				d = -1
			}
		default:
			ap = m.G1
			G = 28
			*I(p.Add(a, base.MemoryEA(m, v(u(ap+G)), 0, 4))) = G
			d = z
		}
		m.G0 = f + 32
		if d == -1 {
			K = z
		} else {
			K = 0
		}
		L = K
	} else {
		L = -1
	}
	m.G0 = c + 32
	return L
}
func Fn65268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var c, d, a, e, b i
	c = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((c+127)&255) < 31 {
		goto c
	}
	d = 0
	if l2-l1 < 2 {
		b = d
		goto a
	}
	if 29 <= u((c+32)&255) {
		b = d
		goto a
	}
d:
	a = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if 63 <= u((a+-64)&255) {
		goto e
	}
	return 2
b:
	return 0
a:
	return b
c:
	if l2-l1 < 2 {
		goto b
	}
	goto d
e:
	if -1 < base.I32_extend8_s(a) {
		goto b
	}
	if u(a&255) < 253 {
		goto f
	}
	e = 0
g:
	b = e
	goto a
f:
	e = 2
	goto g
}
func Fn65278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, C, aX, ac, f, D, aY, ad, g, E, b, F, G, h, l, c i
	var ae, d, aZ, H, U, af, ag, ah, n, ai, a0, aj, ak, al, a1, a2 i
	var am, J, K, o, an, ao, L, ap, a3, a4, aq, ar, V, W, q, as i
	var at, au, X, av, aw, ax, ay, r, s, t, j, az, e, a5, N, Y i
	var aA, aB, aC, w, aD, a6, aE, aF, aG, a7, a8, aH, O, P, x, aI i
	var aJ, Q, aK, a9, ba, aL, aM, Z, aa, y, aN, aO, aP, ab, aQ, aR i
	var aS, aT, aU, aV, aW, z, R, S, T i
	A = 0
	if l2 == A {
		f = A
		goto e
	}
	C = l2
m:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-1+C)), 0, 1))))
	if aX == 32 {
		goto n
	}
	f = C
e:
	if l4 == 0 {
		g = A
		goto f
	}
	D = l4
o:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+-1+D)), 0, 1))))
	if aY == 32 {
		goto p
	}
	g = D
f:
	E = 0
	b = E
	F = l1
	G = l3
	h = l1
	l = l3
	c = E
q:
	if F-l1 < f {
		goto r
	}
	aw = F
s:
	if c != 3 {
		goto t
	}
	r = aw
	s = h
	t = 3
	j = 0
a:
	if G-l3 < g {
		goto u
	}
	aR = G
v:
	if b != 3 {
		goto w
	}
	aU = aR
	aV = 0
	aW = 3
x:
	z = aV
	R = aW
	S = aU
	T = l
b:
	if j == 0 {
		goto y
	}
	if j == z {
		b = R
		F = r
		G = S
		h = s
		l = T
		c = t
		goto q
	}
y:
	return j - z
z:
	f = 0
	goto e
n:
	ac = C + -1
	if ac != 0 {
		C = ac
		goto m
	}
	goto z
A:
	g = A
	goto f
p:
	ad = D + -1
	if ad != 0 {
		D = ad
		goto o
	}
	goto A
r:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2+i(k[66]))), 0, 4)))
	d = F
B:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+aZ)), 0, 1))))
	switch H {
	case 0:
		goto C
	case 1:
		J = d
		K = H
		goto c
	case 2:
		goto D
	default:
	}
	if H != 255 {
		J = d
		K = H
		goto c
	}
	U = 0
E:
	af = U << 3
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 11972960, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if ah == 0 {
		al = d
		goto F
	}
	n = 0
	ai = ah
G:
	if f <= E-l1+d+n {
		goto g
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 1))))
	if a0 != ai&255 {
		goto g
	}
	aj = n + 1
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+1+n)), 0, 1))))
	if ak != 0 {
		n = aj
		ai = ak
		goto G
	}
	al = d + aj
F:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(af+i(k[67]))), 4, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1+c)), 0, 1))))
	J = al + -1
	K = a2
c:
	r = J + 1
	s = h
	t = c
	j = K & 255
	goto a
H:
	aw = X
	goto s
h:
	if av < f {
		d = X
		goto B
	}
	goto H
C:
	au = d + 1
	X = au
	av = au - l1
	goto h
D:
	o = d + 1
	an = o - l1
	if an < f {
		goto I
	}
	V = o
	W = o
i:
	if c < 3 {
		goto J
	}
	q = W
K:
	as = q - l1
	if f <= as {
		X = q
		av = as
		goto h
	}
	at = 2
	if c <= 1 {
		goto L
	}
	r = q
	s = h
	t = c
	j = at
	goto a
M:
	J = d
	K = 255
	goto c
g:
	am = U + 1
	if am != 40 {
		U = am
		goto E
	}
	goto M
I:
	ao = l1 + f
	L = o
	ap = an
N:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+a3)), 0, 1))))
	if a4 != 2 {
		V = L
		W = o
		goto i
	}
	aq = 1
	ar = ap + aq
	if ar < f {
		L = L + aq
		ap = ar
		goto N
	}
	V = ao
	W = ao
	goto i
J:
	q = V
	goto K
L:
	r = h
	s = q
	t = 1 - c
	j = at
	goto a
t:
	if c != 0 {
		goto O
	}
	ax = h
P:
	ay = 1
	r = ax
	s = h
	t = c + ay
	j = ay
	goto a
O:
	ax = l1
	goto P
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b<<2+i(k[66]))), 0, 4)))
	e = G
Q:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+a5)), 0, 1))))
	switch N {
	case 0:
		goto R
	case 1:
		O = e
		P = N
		goto d
	case 2:
		goto S
	default:
	}
	if N != 255 {
		O = e
		P = N
		goto d
	}
	Y = 0
T:
	aA = Y << 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 11972960, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if aC == 0 {
		aG = e
		goto U
	}
	w = 0
	aD = aC
V:
	if g <= E-l3+e+w {
		goto j
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 1))))
	if a6 != aD&255 {
		goto j
	}
	aE = w + 1
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB+1+w)), 0, 1))))
	if aF != 0 {
		w = aE
		aD = aF
		goto V
	}
	aG = e + aE
U:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aA+i(k[67]))), 4, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+b)), 0, 1))))
	O = aG + -1
	P = a8
d:
	z = P & 255
	R = b
	S = O + 1
	T = l
	goto b
W:
	aR = ab
	goto v
k:
	if aQ < g {
		e = ab
		goto Q
	}
	goto W
R:
	aP = e + 1
	ab = aP
	aQ = aP - l3
	goto k
S:
	x = e + 1
	aI = x - l3
	if aI < g {
		goto X
	}
	Z = x
	aa = x
l:
	if b < 3 {
		goto Y
	}
	y = aa
Z:
	aN = y - l3
	if g <= aN {
		ab = y
		aQ = aN
		goto k
	}
	aO = 2
	if 1 < b {
		aU = y
		aV = aO
		aW = b
		goto x
	}
	z = aO
	R = 1 - b
	S = l
	T = y
	goto b
aa:
	O = e
	P = 255
	goto d
j:
	aH = Y + 1
	if aH != 40 {
		Y = aH
		goto T
	}
	goto aa
X:
	aJ = l3 + g
	Q = x
	aK = aI
ab:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+a9)), 0, 1))))
	if ba != 2 {
		Z = Q
		aa = x
		goto l
	}
	aL = 1
	aM = aK + aL
	if aM < g {
		Q = Q + aL
		aK = aM
		goto ab
	}
	Z = aJ
	aa = aJ
	goto l
Y:
	y = Z
	goto Z
w:
	if b != 0 {
		goto ac
	}
	aS = l
ad:
	aT = 1
	z = aT
	R = b + aT
	S = aS
	T = l
	goto b
ac:
	aS = l3
	goto ad
}
func Fn65344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var g, a, e, q, r, h, s, j, k, b, l, n, c, d, o i
	g = base.B2i32(l3 != 0)
	if u(l1) < u(l2) {
		goto b
	}
	c = g
	d = l1
a:
	if c != 0 {
		goto c
	}
	o = d
d:
	return o - l1
b:
	if l3 == 0 {
		c = g
		d = l1
		goto a
	}
	a = l3 + -1
	e = l1
e:
	q = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 108, 4)))
	r = *I(p.Add(f, base.MemoryEA(m, v(u(q)), 4, 4)))
	h = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, e, l2)
	f = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	j = 1
	if u(j) < u(h) {
		goto g
	}
	k = j
h:
	b = e + k
	l = 0
	n = base.B2i32(a != l)
	if a == l {
		c = n
		d = b
		goto a
	}
	if u(b) < u(l2) {
		a = a + -1
		e = b
		goto e
	}
	c = n
	d = b
	goto a
f:
	return 0
g:
	k = h
	goto h
c:
	o = l2 + 2
	goto d
}
func Fn65345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var e, k, c, f, a, l, n, g, o, h, j, d i
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4))) = e
	if l3 == e {
		d = l1
		goto a
	}
	f = l3
	a = l1
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 32, 4)))
	g = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, c+12, a, l2)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if 0 < g {
		goto d
	}
	*I(p.Add(b, u(l4))) = base.B2i32(u(a) < u(l2))
	d = a
a:
	m.G0 = c + 16
	return d - l1
e:
	d = h
	goto a
d:
	h = a + g
	j = f + -1
	if j != 0 {
		f = j
		a = h
		goto b
	}
	goto e
c:
	return 0
}
func Fn65399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var c, d, a, e, b i
	c = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((c+127)&255) < 31 {
		goto c
	}
	d = 0
	if l2-l1 < 2 {
		b = d
		goto a
	}
	if 29 <= u((c+32)&255) {
		b = d
		goto a
	}
d:
	a = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if 63 <= u((a+-64)&255) {
		goto e
	}
	return 2
b:
	return 0
a:
	return b
c:
	if l2-l1 < 2 {
		goto b
	}
	goto d
e:
	if -1 < base.I32_extend8_s(a) {
		goto b
	}
	if u(a&255) < 253 {
		goto f
	}
	e = 0
g:
	b = e
	goto a
f:
	e = 2
	goto g
}
func Fn65474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, d i
	var c, h, k j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, v(u(l1))+4)) = b
	*J(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = f
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, v(u(l0))+20)) = k
	g = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(l1))+16)) = b
	*J(p.Add(a, v(u(l1))+20)) = c
	d = 28
	base.MemoryCopy(m, l0+d, l1+d, i(56))
	return l0
}
func Fn65611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, q, al, P, f, r, am, Q, g, s, h, j, d, e, R, w i
	var x, b, y, an, S, z, T, U, V, k, W, ao, X, Y, Z, ap i
	var aa, A, C, D, E, l, ab, F, G, c, H, aq, ac, J, ad, ae i
	var af, n, ag, ar, ah, ai, aj, as, ak, K, L, t, N, O i
	o = 0
	if l2 == o {
		f = o
		goto a
	}
	q = l2
l:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-1+q)), 0, 1))))
	if al == 32 {
		goto m
	}
	f = q
a:
	if l4 == 0 {
		g = o
		goto b
	}
	r = l4
n:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+-1+r)), 0, 1))))
	if am == 32 {
		goto o
	}
	g = r
b:
	s = 0
	h = s
	j = s
	d = l1
	e = l3
p:
	if d-l1 < f {
		goto q
	}
	R = 0
	if f < 1 {
		D = h
		E = d
		l = R
		goto c
	}
	if h != 0 {
		D = h
		E = d
		l = R
		goto c
	}
	w = 14719360
	x = 1
	b = l1
	y = 5
d:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+an)), 0, 1))))
	if S != 255 {
		A = S
		C = b
		goto e
	}
	z = 0
r:
	T = z << 3
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 14719616, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if V == 0 {
		Z = b
		goto s
	}
	k = 0
	W = V
t:
	if f <= s-l1+b+k {
		goto f
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 1))))
	if W&255 != ao {
		goto f
	}
	X = k + 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+1+k)), 0, 1))))
	if Y != 0 {
		k = X
		W = Y
		goto t
	}
	Z = b + X
s:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+14719616+y)), 0, 1))))
	A = ap
	C = Z + -1
e:
	D = x
	E = C + 1
	l = A & 255
c:
	if e-l3 < g {
		goto u
	}
	ab = 0
	if g < 1 {
		t = ab
		N = j
		O = e
		goto g
	}
	if j != 0 {
		t = ab
		N = j
		O = e
		goto g
	}
	F = 14719360
	G = 1
	c = l3
	H = 5
h:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+aq)), 0, 1))))
	if ac != 255 {
		K = ac
		L = c
		goto i
	}
	J = 0
v:
	ad = J << 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 14719616, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if af == 0 {
		aj = c
		goto w
	}
	n = 0
	ag = af
x:
	if g <= s-l3+c+n {
		goto j
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 1))))
	if ag&255 != ar {
		goto j
	}
	ah = n + 1
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+1+n)), 0, 1))))
	if ai != 0 {
		n = ah
		ag = ai
		goto x
	}
	aj = c + ah
w:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+14719616+H)), 0, 1))))
	K = as
	L = aj + -1
i:
	t = K & 255
	N = G
	O = L + 1
g:
	if l == 0 {
		goto y
	}
	if l == t {
		h = D
		j = N
		d = E
		e = O
		goto p
	}
y:
	return l - t
z:
	f = 0
	goto a
m:
	P = q + -1
	if P != 0 {
		q = P
		goto l
	}
	goto z
A:
	g = o
	goto b
o:
	Q = r + -1
	if Q != 0 {
		r = Q
		goto n
	}
	goto A
q:
	if h == 0 {
		w = 14719104
		x = 0
		b = d
		y = 4
		goto d
	}
	w = 14719360
	x = 1
	b = d
	y = 5
	goto d
B:
	A = 255
	C = b
	goto e
f:
	aa = z + 1
	if aa != 40 {
		z = aa
		goto r
	}
	goto B
u:
	if j == 0 {
		F = 14719104
		G = 0
		c = e
		H = 4
		goto h
	}
	F = 14719360
	G = 1
	c = e
	H = 5
	goto h
k:
	K = 255
	L = c
	goto i
j:
	ak = J + 1
	if ak != 40 {
		J = ak
		goto v
	}
	goto k
	goto k
}
func Fn65669(m *base.Module, l0 int32) {
	a := m.M
	var f, b, d, h, j, g, e, c, k, l i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(b) <= u(f) {
		e = f
		goto a
	}
	d = f
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 14720720, 1))))
	if j&8 == 0 {
		e = d
		goto a
	}
	g = d + 1
	*I(p.Add(a, u(l0))) = g
	if g != b {
		d = g
		goto c
	}
	e = b
a:
	if u(b) <= u(e) {
		goto b
	}
	c = b + -1
d:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 14720720, 1))))
	if l&8 == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	if u(e) < u(c) {
		c = c + -1
		goto d
	}
b:
	return
}
func Fn65694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, b, c, f, n, o, q, r, g, s, t, d, w, h, j i
	var x, y, z, k, A, B i
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 14721184, 4)))
	if l2 == e {
		g = b + 12
		if u(c) < 500 {
		} else {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			t = base.I32_div_u_s(c+500, i(1000))
			d = s + t
			*I(p.Add(a, v(u(l0))+24)) = d
			if u(d) < 1000000 {
			} else {
				w = base.I32_rem_u_s(d, i(1000000))
				*I(p.Add(a, v(u(l0))+24)) = w
				h = *I(p.Add(a, v(u(l0))+20))
				if 58 < u(h) {
					*I(p.Add(a, v(u(l0))+20)) = 0
					j = *I(p.Add(a, v(u(l0))+16))
					if 58 < u(j) {
						*I(p.Add(a, v(u(l0))+16)) = 0
						x = *I(p.Add(a, v(u(l0))+12))
						*I(p.Add(a, v(u(l0))+12)) = x + 1
					} else {
						*I(p.Add(a, v(u(l0))+16)) = j + 1
					}
				} else {
					*I(p.Add(a, v(u(l0))+20)) = h + 1
				}
			}
			y = Fn65671(m, l0)
			a = m.M
			if y == 0 {
			} else {
				*J(p.Add(a, v(u(l0))+16)) = 253403070523
				*J(p.Add(a, v(u(l0))+8)) = 3599182594048
				*I(p.Add(a, v(u(l0))+24)) = 0
				z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				*I(p.Add(a, u(g))) = z | 2
			}
		}
	} else {
		f = b + 12
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		if n != 0 {
		} else {
			o = base.I32_div_u_s(c, i(1000))
			*I(p.Add(a, v(u(l0))+24)) = o
		}
		q = Fn65671(m, l0)
		a = m.M
		if q == 0 {
		} else {
			*J(p.Add(a, v(u(l0))+16)) = 253403070523
			*J(p.Add(a, v(u(l0))+8)) = 3599182594048
			*I(p.Add(a, v(u(l0))+24)) = 0
			r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			*I(p.Add(a, u(f))) = r | 2
		}
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u((6-l1)<<3)), 14720976, 4)))
	B = base.I32_rem_s(k, A)
	*I(p.Add(a, v(u(l0))+24)) = k - B
	m.G0 = b + 16
	return 0
}
func Fn65729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, K, l, e, t, c, L, f, N, w, n, o, O, g, P, h i
	var Q, x, R, y, z, q, A, C, D, T, E, d, F, G, U i
	var V, W, r, H, k j
	_ = P
	s = 0
	K = m.G0
	l = 16
	e = K - l
	m.G0 = e
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = W
	t = l1 + l
	c = l0 + 20
	L = m.G0
	f = L - l
	m.G0 = f
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if w < s {
		n = N
	} else {
		n = w
	}
	if 32 < u(n) {
		q = s
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = n
		o = Fn44712(m, t, f+12)
		a = m.M
		O = *I(p.Add(a, v(u(c))+4))
		g = i(*S(p.Add(a, v(u(c))+11)))
		P = base.B2i32(g < 0)
		if g < 0 {
			h = O
		} else {
			h = g
		}
		if h == 0 {
			q = o
		} else {
			if h == 0 {
			} else {
				Q = *I(p.Add(a, u(c)))
				if g < 0 {
					x = Q
				} else {
					x = c
				}
				base.MemoryCopy(m, t+o, x, h)
			}
			R = *I(p.Add(a, v(u(c))+4))
			y = i(*S(p.Add(a, v(u(c))+11)))
			if y < 0 {
				z = R
			} else {
				z = y
			}
			q = z + o
		}
	}
	m.G0 = f + 16
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	H = 63
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = (r>>(uint(H)%64)^r)<<1 | j(v(r)>>(uint(H)%64))
	A = 16
	C = q + A
	D = l1 + C
	T = m.G0
	E = T - A
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	d = i(u((64-base.I32_wrap_i64(base.I64_clz(k)))*575) >> 12)
	F = d + 1
	G = -1
	U = base.I32_wrap_i64(k<<(uint(base.I64_extend_i32_u(F))%64)) | i(j(G<<(uint(d)%32))^j(G))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(U)
	if v(k) < 128 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = j(v(k) >> (uint(base.I64_extend_i32_u(i(u(d+8)>>4)-d+7)) % 64))
		if d == 0 {
		} else {
			base.MemoryCopy(m, D+1, E+8, d)
		}
	}
	m.G0 = e + 16
	return F + C
}
func Fn65816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, a, e, j, f, k, g i
	if 31 < u(l3) {
		d = 2
	} else {
		d = 1
	}
	a = d + base.B2i32(4095 < u(l3))
	e = a + l3
	if u(l1) < u(e) {
		g = -70
	} else {
		switch a + -1 {
		default:
			j = l3 << 3
			*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(j)
		case 1:
			f = 4
			k = l3<<(uint(f)%32) | f
			*H(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(k)
		case 2:
			*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4))) = l3<<4 | 12
		}
		if l3 == 0 {
		} else {
			base.MemoryCopy(m, l0+a, l2, l3)
		}
		g = e
	}
	return g
}
func Fn66024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, c, j, k, l, e, n, f, o, q, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if d < 0 {
		goto a
	}
	c = d
b:
	if 127 < c {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c <= j-l3+14 {
		goto d
	}
c:
	k = Fn66234(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	return k
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))) = b(c)
	e = 2
	n = l1<<3 | e
	*B(p.Add(a, u(l3))) = b(n)
	f = l3 + e
	if c == 0 {
		goto f
	}
	o = *I(p.Add(a, u(l2)))
	q = i(*S(p.Add(a, v(u(l2))+11)))
	if q < 0 {
		goto g
	}
	g = l2
h:
	base.MemoryCopy(m, f, g, c)
f:
	return f + c
a:
	c = h
	goto b
e:
	return 0
g:
	g = o
	goto h
}
func Fn66098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, e, g, b, c i
	if l1 != 0 {
		goto a
	}
	d = Fn9012(m, 48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	b = d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14733660
	base.MemoryFill(m, b+8, i(0), i(40))
	c = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+16)) = c
	return b
a:
	e = Fn66126(m, l1, 48)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l1
		b = e
		goto c
	}
b:
	return 0
}
func Fn66124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, g, h, k, b, c, l, n, o, e i
	var q, r j
	f = m.G1
	d = f + 576
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if q != r {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	b = g
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	l = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if l2 == l {
		goto a
	}
	if 7 < u(c-n) {
		goto a
	}
	Fn66121(m, b, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	return
b:
	h = Fn66114(m, l0, 16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = h
		goto c
	}
d:
	return
a:
	e = c + -8
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l1
	return
}
func Fn66425(m *base.Module, l0 int32) {
	b := m.M
	var d, a, c, e, f i
	var g j
	d = m.G0
	a = d - 544
	m.G0 = a
	base.MemoryFill(m, a+16, i(0), i(512))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 536, 4))) = 128
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 540, 4))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, v(u(a))+12)) = c
	*I(p.Add(b, v(u(a))+532)) = a + 16
	g = *J(p.Add(b, v(u(a))+532))
	*J(p.Add(b, u(a))) = g
	m.T0[e].(func(*base.Module, i, i))(m, a+12, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 544
	return
}
func Fn66426(m *base.Module, l0 int32) {
	b := m.M
	var d, a, c, e, f i
	var g j
	d = m.G0
	a = d - 1056
	m.G0 = a
	base.MemoryFill(m, a+16, i(0), i(1024))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 1048, 4))) = 256
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 1052, 4))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, v(u(a))+12)) = c
	*I(p.Add(b, v(u(a))+1044)) = a + 16
	g = *J(p.Add(b, v(u(a))+1044))
	*J(p.Add(b, u(a))) = g
	m.T0[e].(func(*base.Module, i, i))(m, a+12, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 1056
	return
}
func Fn66427(m *base.Module, l0 int32) {
	b := m.M
	var d, a, c, e, f i
	var g j
	d = m.G0
	a = d - 1568
	m.G0 = a
	base.MemoryFill(m, a+16, i(0), i(1536))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 1560, 4))) = 384
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 1564, 4))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, v(u(a))+12)) = c
	*I(p.Add(b, v(u(a))+1556)) = a + 16
	g = *J(p.Add(b, v(u(a))+1556))
	*J(p.Add(b, u(a))) = g
	m.T0[e].(func(*base.Module, i, i))(m, a+12, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 1568
	return
}
func Fn66428(m *base.Module, l0 int32) {
	b := m.M
	var d, a, c, e, f i
	var g j
	d = m.G0
	a = d - 2080
	m.G0 = a
	base.MemoryFill(m, a+16, i(0), i(2048))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2072, 4))) = 512
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2076, 4))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, v(u(a))+12)) = c
	*I(p.Add(b, v(u(a))+2068)) = a + 16
	g = *J(p.Add(b, v(u(a))+2068))
	*J(p.Add(b, u(a))) = g
	m.T0[e].(func(*base.Module, i, i))(m, a+12, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 2080
	return
}
func Fn66429(m *base.Module, l0 int32) {
	b := m.M
	var d, a, c, e, f i
	var g j
	d = m.G0
	a = d - 2592
	m.G0 = a
	base.MemoryFill(m, a+16, i(0), i(2560))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2584, 4))) = 640
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2588, 4))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, v(u(a))+12)) = c
	*I(p.Add(b, v(u(a))+2580)) = a + 16
	g = *J(p.Add(b, v(u(a))+2580))
	*J(p.Add(b, u(a))) = g
	m.T0[e].(func(*base.Module, i, i))(m, a+12, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 2592
	return
}
func Fn66430(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, k, q, d i
	var l, r, n, o j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != 0 {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		c = b<<2 + e + -4
		l = 0
		f = b
		for {
			r = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
			n = r*10 + l
			*U(p.Add(a, u(c))) = u(n)
			o = j(v(n) >> 32)
			g = f + -1
			if g != 0 {
				c = c + -4
				l = o
				f = g
				continue
			}
			break
			break
		}
		h = base.I32_wrap_i64(o)
		k = b + -1
		q = *I(p.Add(a, base.MemoryEA(m, v(u(e+k<<2)), 0, 4)))
		if q != 0 {
			d = h
		} else {
			*I(p.Add(a, v(u(l0))+4)) = k
			d = h
		}
	} else {
		d = 0
	}
	return base.I32_extend8_s(d)
}
