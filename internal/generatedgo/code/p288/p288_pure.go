package p288

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p287"
	"sync/atomic"
	p "unsafe"
)

func Fn96(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	if c == 0 {
		goto c
	}
	Fn97(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+924))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	Fn127(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+924))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 276, 4)))
	Fn127(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn604(m, l0+2312)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn147(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+924))
	Fn3734(m, o, 531756, 168)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+924)) = 0
b:
	return
a:
	return
}
func Fn128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, d, e, f, g, k, l, n, o, q, h, r i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == 0 {
		goto b
	}
	c = j
	e = 0
	b = c
	d = e
c:
	if b == 0 {
		goto d
	}
	f = b
	g = l1
	k = 8
e:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if l != n {
		goto f
	}
	o = 1
	q = k + -1
	if q != 0 {
		f = f + o
		g = g + o
		k = q
		goto e
	}
	h = 0
g:
	if h < 1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = b
	if d != 0 {
		goto a
	}
b:
	*I(p.Add(a, u(l0))) = l1
	return l1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	return l1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 0
	goto a
h:
	if h != 0 {
		goto i
	}
	return 0
f:
	h = l - n
	goto g
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = r
	e = b
	b = c
	d = e
	goto c
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b i
	if l1 == 79 {
		goto b
	}
	if l1 == 53 {
		goto c
	}
	if l1 == 63 {
		goto d
	}
	if l1 == 72 {
		goto e
	}
	if l1 != 6 {
		b = 0
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
a:
	b = 1
f:
	return b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 4))) = l2
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4))) = l2
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4))) = l2
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4))) = l2
	goto a
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, b, c, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l1 == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if l1 != e {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			*I(p.Add(a, u(l0))) = f
		}
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
		}
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
		}
		g = *I(p.Add(a, u(l2)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l1
		h = *I(p.Add(a, u(l2)))
		*I(p.Add(a, v(u(l1))+12)) = 0
		*I(p.Add(a, v(u(l1))+16)) = h
		*I(p.Add(a, u(l2))) = l1
	}
	return
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, b, c, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if l1 != e {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			*I(p.Add(a, u(l2))) = f
		}
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		c = *I(p.Add(a, v(u(l1))+12))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
		}
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
		}
		g = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = l1
		h = *I(p.Add(a, u(l0)))
		*I(p.Add(a, v(u(l1))+16)) = 0
		*I(p.Add(a, v(u(l1))+12)) = h
		*I(p.Add(a, u(l0))) = l1
	}
	return
}
func Fn440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, j, d, k, e, l, n, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < 4 {
		f = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		c = h << 24
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = j<<16 | c
		*I(p.Add(a, u(l1))) = d
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		e = k<<8 | d
		*I(p.Add(a, u(l1))) = e
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		*I(p.Add(a, u(l1))) = e | l
		*I(p.Add(a, u(l0))) = b + 4
		n = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = n + -4
		f = 1
	}
	return f
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, b, o, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2288, 4)))
	if d == 0 {
		return 2
	}
	e = Fn3788(m, l1, 49, 2)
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
	j = Fn3775(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 522350, 1293, 328691)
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
	return 0
c:
	c = 1
	*I(p.Add(a, v(u(l0))+2284)) = c
	return c
a:
	return 0
}
func Fn909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, j, d, k, e, l, n, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < 4 {
		f = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		c = h << 24
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = j<<16 | c
		*I(p.Add(a, u(l1))) = d
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		e = k<<8 | d
		*I(p.Add(a, u(l1))) = e
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		*I(p.Add(a, u(l1))) = e | l
		*I(p.Add(a, u(l0))) = b + 4
		n = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = n + -4
		f = 1
	}
	return f
}
func Fn1021(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	e := m.M
	var s, a, k, l, f, n, o, g, q, h, r, t, w i
	var c, d j
	s = m.G0
	a = s - 16
	m.G0 = a
	if -1 < l1 {
		n = 8
		d = l1
		o = n
		for {
			g = o + -1
			*B(p.Add(e, base.MemoryEA(m, v(u(g+(a+n))), 0, 1))) = b(d)
			if 255 < v(d) {
				d = j(v(d) >> 8)
				o = g
				continue
			}
			break
			break
		}
		q = l2
		h = g
	} else {
		k = 8
		c = 0 - l1
		l = k
		for {
			f = l + -1
			*B(p.Add(e, base.MemoryEA(m, v(u(f+(a+k))), 0, 1))) = b(c)
			if 255 < v(c) {
				c = j(v(c) >> 8)
				l = f
				continue
			}
			break
			break
		}
		q = l2 | 256
		h = f
	}
	*I(p.Add(e, base.MemoryEA(m, v(u(l0)), 4, 4))) = q
	r = 8
	t = Fn1068(m, l0, a+r+h, r-h)
	e = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	m.G0 = a + 16
	return t
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, d, k, l, c, e, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch h + -1 {
	case 0, 4:
		c = l0
		goto a
	default:
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
		c = l0
		goto a
	}
	d = 0
	Fn1132(m, b+12, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(b))+12))
	c = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	if l2 != 0 {
		goto c
	}
	e = 0
d:
	if l1 == 1 {
		goto e
	}
	f = l2
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	m.G0 = b + 16
	return
b:
	return
c:
	e = 255
	goto d
e:
	f = e
	goto f
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, d, b, s, t, w, x, y, e, z, A, c, j, B, k, C i
	var f, l, n, o, g, h, D, E, q i
	Fn1421(m, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	b = Fn1423(m, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	if l2 != 0 {
		goto f
	}
	e = l1
c:
	z = Fn1663(m, 0, l0, e, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
b:
	if l4 == 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if j == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l4))+36)) = j + -1
h:
	return c
a:
	return 0
f:
	if l1 != l2 {
		goto i
	}
	t = Fn1479(m, b, l1, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = b
		goto c
	}
	c = d
	goto b
i:
	x = Fn1471(m, b, l1, l2, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
	e = b
	goto c
d:
	goto h
g:
	B = *I(p.Add(a, v(u(l4))+24))
	k = B + -1
	*I(p.Add(a, v(u(l4))+24)) = k
	C = *I(p.Add(a, v(u(l4))+20))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C+k<<2)), 0, 4)))
	l = *I(p.Add(a, v(u(l4))+32))
	if u(l) <= u(f) {
		goto e
	}
	n = *I(p.Add(a, v(u(l4))+12))
	o = f - l
	*I(p.Add(a, v(u(l4))+12)) = n + o
	g = o
	h = (n + -1) & 15
j:
	if g == 0 {
		goto e
	}
	if h != 0 {
		goto k
	}
	D = *I(p.Add(a, v(u(l4))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = E
	q = 15
l:
	g = g + 1
	h = q
	goto j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = f
	goto d
k:
	q = h + -1
	goto l
}
func Fn2405(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, b, 520464, 685)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, d, 520464, 686)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, f, 520464, 687)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3734(m, h, 520464, 688)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn2384(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3734(m, l0, 520464, 690)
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
func Fn2430(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, l, n, o, e, q, b i
	_ = l
	if l0 == 0 {
		return 1
	}
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	g = Fn9564(m, f)
	a = m.M
	if base.B2i32(g == c) == 0 {
		b = c
		goto b
	}
	d = Fn2428(m, l0, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, k[0]))
	l = Fn9562(m, j)
	a = m.M
	if d != 0 {
		b = d
		goto b
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 522873, 117, 333245)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 38, 106, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, j, k i
	b = Fn2550(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 576, 4)))
	Fn2535(m, b, e, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+576))
	c = b + g<<2
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 1))))
	if h&1 == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(c))+192))
	Fn3734(m, j, 339693, 79)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 4))) = l2
	*I(p.Add(a, v(u(c))+256)) = l1
	*I(p.Add(a, v(u(c))+192)) = l0
	return 1
a:
	return 0
}
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, e, f, g, a, h, b, j, k, l, d i
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	j = Fn2760(m, l0, b, l2, l3)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 1
		goto b
	}
	Fn4415(m, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	return d
c:
	c = Fn4413(m, l0, l1, 1)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		b = c
		goto d
	}
	Fn2571(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528027, 517, 77295)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 6, 210, a, a)
	h = m.ExcPending
	if h == 0 {
		d = a
		goto b
	}
a:
	return 0
}
func Fn2792(m *base.Module, l0 int32, l1 int32) int32 {
	var g, a, b, h, j, k, e, c, l, n, f, d i
	g = m.G0
	a = g - 16
	m.G0 = a
	if l1 != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = a + 16
	return d
c:
	b = Fn2793(m, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 16 < u(b) {
		goto d
	}
	j = Fn2780(m, l1, a, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == b {
		goto e
	}
d:
	d = -1
	goto b
e:
	e = -1
	c = 0
	l = Fn2723(m, l0, c, c, c, a, e)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	f = e
g:
	d = f
	goto b
a:
	return 0
f:
	f = b
	goto g
}
func Fn2853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, j i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 531123, 173, 270450)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 59, 786690, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531123, 178, 270450)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 59, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	return 1
}
func Fn3221(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, h, j, b, k, l, c, n, g i
	if l0 == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	e = *I(p.Add(a, v(u(l0))+8))
	if e == 0 {
		b = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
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
	Fn2573(m, 531237, 87, 111947)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 168, c, c)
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
func Fn3950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, g, b, r, l, h, j, s, t, w, c, n, e, f, o, x i
	var d, y, z, A, q, B i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if k == 0 {
		return 1
	}
	g = k
	b = 0
d:
	if g != 0 {
		goto e
	}
	l = -1
f:
	if l <= b {
		q = 1
		goto g
	}
	h = *I(p.Add(a, v(u(l0))+36))
	j = 0
	if h == j {
		c = j
		goto a
	}
	if b < 0 {
		c = j
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if s <= b {
		c = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+b<<2)), 0, 4)))
	c = w
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	if l1 == e {
		d = e
		goto b
	}
	if n == 0 {
		d = e
		goto b
	}
	f = l1
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o == 0 {
		d = e
		goto b
	}
	x = Fn9471(m, n, o)
	a = m.M
	if x != 0 {
		goto i
	}
	d = f
b:
	if d == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = Fn3867(m, d, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	if z != 0 {
		goto c
	}
	q = 0
g:
	return q
c:
	B = *I(p.Add(a, v(u(l0))+36))
	g = B
	b = b + 1
	goto d
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = r
	goto f
i:
	f = f + 20
	goto h
j:
	return 0
}
func Fn3956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, j, k, l, f, b, n, o, q, r, s, t, g, h, w i
	var c i
	_ = t
	d = 0
	e = Fn3934(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	k = Fn3954(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	f = 0
	b = Fn3936(m, l0, l1, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		c = f
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = Fn9558(m, o)
	a = m.M
	if q == 0 {
		goto c
	}
	h = 0
d:
	Fn3930(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = h
b:
	return c
a:
	return 0
c:
	r = i(*B(p.Add(a, u(b))))
	s = *I(p.Add(a, v(u(b))+4))
	t = Fn9562(m, s)
	a = m.M
	g = 1
	h = i(u(r)>>(uint(g)%32)) & g
	goto d
}
func Fn4024(m *base.Module, l0 int32) {
	var b u
	a := m.M
	var B, C, D, E, F, G, l, H, J, c, e, K, f, g, L, n i
	var N, o, q, r, s, t, O, P, d, h, Q, j, k, R, w, S i
	var x, y, z, A, T i
	_, _, _, _, _ = E, F, G, N, S
	if l0 == 0 {
		goto d
	}
	Fn4018(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, C, 530620, 605)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 4)))
	l = l0 + 156
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if H == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if J == 0 {
		goto b
	}
	c = l0 + 168
e:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(e), base.Ui32(e|-2147483648)))
	if e != K {
		goto e
	}
	f = l0 + 164
f:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(g), base.Ui32(g+1)))
	if g != L {
		goto f
	}
	n = 2147483647
	N = Fn9368(m, f, n)
	a = m.M
	o = *I(p.Add(a, u(c)))
	if o&n == 0 {
		goto b
	}
	q = o
g:
	r = 0
	Fn9503(m, c, r, q, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&2147483647 != 0 {
		q = s
		goto g
	}
b:
	t = l0 + 84
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if O == 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if P == 0 {
		goto c
	}
	d = l0 + 96
h:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(h), base.Ui32(h|-2147483648)))
	if h != Q {
		goto h
	}
	j = l0 + 92
i:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(k), base.Ui32(k+1)))
	if k != R {
		goto i
	}
	w = 2147483647
	S = Fn9368(m, j, w)
	a = m.M
	x = *I(p.Add(a, u(d)))
	if x&w == 0 {
		goto c
	}
	y = x
j:
	z = 0
	Fn9503(m, d, z, y, z)
	a = m.M
	A = *I(p.Add(a, u(d)))
	if A&2147483647 != 0 {
		y = A
		goto j
	}
c:
	Fn3734(m, l0, 530620, 618)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	return
a:
	return
}
func Fn4450(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_ = e
	b = l0
c:
	if b == 0 {
		goto b
	}
	c = 1
	d = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(c)))
	if d != c {
		goto d
	}
	e = base.AtomicFence(m)
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	m.T0[j].(func(*base.Module, i))(m, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	l = *I(p.Add(a, u(b)))
	Fn4447(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3734(m, b, 530216, 399)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = f
	goto c
b:
	return
d:
	if 1 < d {
		goto b
	}
	goto e
a:
	return
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, d, j, k, l i
	c = Fn4488(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = Fn4465(m, l2, l1, l2, l3, l4, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	b = Fn3730(m, l2, 530485, 111)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	d = 0
	j = Fn4454(m, c, b, l2, d, d, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	Fn3734(m, b, 530485, 115)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	return l2
}
func Fn4878(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if b&1 == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, c, 531401, 53)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	if e != 3 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+20))
	Fn3734(m, f, 531401, 56)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+24))
	Fn3734(m, h, 531401, 57)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+28))
	Fn3734(m, k, 531401, 58)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	Fn3734(m, l0, 531401, 68)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
}
func Fn5215(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, f, g, b, h, c, j, d i
	_ = h
	a = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 132, 4)))
	f = a & 2
	if f == 0 {
		goto c
	}
	g = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 136, 1))))
	if g&4 == 0 {
		goto a
	}
c:
	if a&1 == 0 {
		goto d
	}
	return i(u(a)>>4) & 1
b:
	return d
a:
	d = 0
	goto b
d:
	b = 8256
	h = base.B2i32(a&b == b)
	if a&b == b {
		goto e
	}
	c = 4
f:
	if a&b == b {
		d = c
		goto b
	}
	if f != 0 {
		d = c
		goto b
	}
	if a&8 == 0 {
		goto a
	}
	j = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if j&7 == 0 {
		goto a
	}
	return 5
e:
	c = 3
	goto f
}
func Fn5347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 524585, 232, 105693)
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
	d = c
c:
	m.G0 = b + 16
	return d
b:
	j = Fn5348(m, b+12, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
a:
	return 0
}
func Fn5444(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, d, l, e, n, o, f, q, g, h, c i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = l0 + -1
	if u(d) < 8 {
		c = d
		goto a
	}
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17638568, 4)))
	if e == l {
		c = -1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	Fn4800(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, k[1]))
	f = Fn4789(m, o, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = -1
	if g < f {
		goto c
	}
	h = g
d:
	c = h
a:
	m.G0 = b + 32
	return c
b:
	return 0
c:
	h = f + 8
	goto d
}
func Fn5470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j, k, l, n i
	b = Fn5349(m, l0)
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
	Fn2573(m, 520340, 109, 475219)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 11, 108, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	return -1
d:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 133, 1))))
	if k&32 != 0 {
		goto e
	}
	return 0
b:
	h = Fn5206(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	goto c
a:
	return 0
e:
	if l1 == 0 {
		return 1
	}
	l = Fn5564(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
}
func Fn5783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, b, e, j, l, n, d, o, q, r, s, f, t i
	c = Fn3819(m, l1, 428097)
	a = m.M
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g != 4 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	b = -32
d:
	e = b + 8
	if e != 0 {
		goto e
	}
	d = -1
f:
	if d < 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = d
c:
	o = Fn6050(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
b:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 499239, 85, 132351)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 104, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	d = n
	goto f
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
	l = Fn3764(m, h, j)
	a = m.M
	if l != 0 {
		b = e
		goto d
	}
	goto g
a:
	return 0
}
func Fn5884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, aG, e, c, r, f, g, h, s, t, N, w, O, x, P, ah i
	var Q, R, j, q, S, aH, aI, ai, aJ, aK, aL, T, aM, aj, aN, ak i
	var al, y, z, A, C, D, am, E, an, ao, ap, aq, l, U, k, V i
	var aO, aP, aQ, aR, aS, W, X, Y, Z, aT, ar, as, F, G, H, J i
	var K, at, L, au, av, aw, ax, n, aa, d, ab, aU, aV, aW, aX, aY i
	var ac, ad, ae, o, af, aZ, a0, a1, a2, a3, ay, a4, az, a5, aA, aB i
	var aC, a6, aD, a7, a8, aE, a9, ba, aF i
	_ = a6
	ag = l0 + 624
	Fn4106(m, ag)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	e = l2 << 3
	c = l0 + 128
	if l1 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if e == 128 {
		goto b
	}
	if e == 256 {
		goto b
	}
	if e == 192 {
		goto b
	}
e:
	aC = l0 + 376
	a6 = Fn2638(m, l1, e, aC)
	a = m.M
	aD = 0
	a7 = Fn4092(m, ag, c, aC, 793, 794, aD)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if a7 == 0 {
		aF = aD
		goto f
	}
	aE = 1
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 1))))
	ba = a9 | aE
	*B(p.Add(a, v(u(l0))+780)) = b(ba)
	aF = aE
f:
	return aF
c:
	return 0
a:
	goto e
b:
	if e != 128 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 10
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 24
	g = 65280
	h = 8
	s = r<<(uint(f)%32) | r&g<<(uint(h)%32) | (i(u(r)>>(uint(h)%32))&g | i(u(r)>>(uint(f)%32)))
	*I(p.Add(a, u(c))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = t<<(uint(f)%32) | t&g<<(uint(h)%32) | (i(u(t)>>(uint(h)%32))&g | i(u(t)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+4)) = N
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = w<<(uint(f)%32) | w&g<<(uint(h)%32) | (i(u(w)>>(uint(h)%32))&g | i(u(w)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+8)) = O
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = x<<(uint(f)%32) | x&g<<(uint(h)%32) | (i(u(x)>>(uint(h)%32))&g | i(u(x)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+12)) = P
	if e != 128 {
		goto h
	}
	ah = s
	Q = 9479440
	R = -160
i:
	j = c + R
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j+172)), 0, 4)))
	S = 1020
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>14)&S)), 9475347, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>6)&S)), 9476370, 1))))
	ai = 16
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&255<<2)), 9477393, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>22)&S)), 9478416, 1))))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = aH<<24 ^ ah ^ aI<<(uint(ai)%32) ^ aJ<<8 ^ aK ^ aL
	*I(p.Add(a, base.MemoryEA(m, v(u(j+176)), 0, 4))) = T
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(j+164)), 0, 4)))
	aj = aM ^ T
	*I(p.Add(a, base.MemoryEA(m, v(u(j+180)), 0, 4))) = aj
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(j+168)), 0, 4)))
	ak = aN ^ aj
	*I(p.Add(a, base.MemoryEA(m, v(u(j+184)), 0, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(j+188)), 0, 4))) = ak ^ q
	al = R + ai
	if al != 0 {
		ah = T
		Q = Q + 4
		R = al
		goto i
	}
j:
	goto a
g:
	if e == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 12
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 14
	goto d
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = 24
	A = 65280
	C = 8
	*I(p.Add(a, v(u(c))+16)) = y<<(uint(z)%32) | y&A<<(uint(C)%32) | (i(u(y)>>(uint(C)%32))&A | i(u(y)>>(uint(z)%32)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	am = D<<(uint(z)%32) | D&A<<(uint(C)%32) | (i(u(D)>>(uint(C)%32))&A | i(u(D)>>(uint(z)%32)))
	*I(p.Add(a, v(u(c))+20)) = am
	if e != 192 {
		goto k
	}
	E = -168
	an = s
	ao = P
	ap = N
	aq = O
	l = am
	U = 9479440
l:
	k = c + E
	V = 1020
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&V)), 9475347, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&V)), 9476370, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&V)), 9478416, 1))))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = aO<<24 ^ an ^ aP<<16 ^ aQ<<8 ^ aR ^ aS
	*I(p.Add(a, base.MemoryEA(m, v(u(k+192)), 0, 4))) = W
	X = ap ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(k+196)), 0, 4))) = X
	Y = aq ^ X
	*I(p.Add(a, base.MemoryEA(m, v(u(k+200)), 0, 4))) = Y
	Z = ao ^ Y
	*I(p.Add(a, base.MemoryEA(m, v(u(k+204)), 0, 4))) = Z
	if E == 0 {
		goto j
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(k+184)), 0, 4)))
	ar = aT ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(k+208)), 0, 4))) = ar
	as = ar ^ l
	*I(p.Add(a, base.MemoryEA(m, v(u(k+212)), 0, 4))) = as
	E = E + 24
	an = W
	ao = Z
	ap = X
	aq = Y
	l = as
	U = U + 4
	goto l
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	G = 24
	H = 65280
	J = 8
	*I(p.Add(a, v(u(c))+24)) = F<<(uint(G)%32) | F&H<<(uint(J)%32) | (i(u(F)>>(uint(J)%32))&H | i(u(F)>>(uint(G)%32)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	at = K<<(uint(G)%32) | K&H<<(uint(J)%32) | (i(u(K)>>(uint(J)%32))&H | i(u(K)>>(uint(G)%32)))
	*I(p.Add(a, v(u(c))+28)) = at
	if e != 256 {
		goto a
	}
	L = -192
	au = s
	av = P
	aw = N
	ax = O
	n = at
	aa = 9479440
m:
	d = c + L
	ab = 1020
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&ab)), 9475347, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&ab)), 9476370, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9477393, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&ab)), 9478416, 1))))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = aU<<24 ^ au ^ aV<<16 ^ aW<<8 ^ aX ^ aY
	*I(p.Add(a, base.MemoryEA(m, v(u(d+224)), 0, 4))) = ac
	ad = aw ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(d+228)), 0, 4))) = ad
	ae = ax ^ ad
	*I(p.Add(a, base.MemoryEA(m, v(u(d+232)), 0, 4))) = ae
	o = av ^ ae
	*I(p.Add(a, base.MemoryEA(m, v(u(d+236)), 0, 4))) = o
	if L == 0 {
		goto a
	}
	af = 1020
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&af)), 9475347, 1))))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&af)), 9476370, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&af)), 9477393, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9478416, 1))))
	ay = aZ<<24 ^ a0 ^ a1<<16 ^ a2<<8 ^ a3
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = ay
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d+212)), 0, 4)))
	az = a4 ^ ay
	*I(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 4))) = az
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d+216)), 0, 4)))
	aA = a5 ^ az
	*I(p.Add(a, base.MemoryEA(m, v(u(d+248)), 0, 4))) = aA
	aB = aA ^ n
	*I(p.Add(a, base.MemoryEA(m, v(u(d+252)), 0, 4))) = aB
	L = L + 32
	au = ac
	av = o
	aw = ad
	ax = ae
	n = aB
	aa = aa + 4
	goto m
}
func Fn6917(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, c, h, k, l, d, n, o i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn5708(m, l0+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = l0 + 20
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn3736(m, g, h, 528996, 89)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = l0 + 28
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn3736(m, l, n, 528996, 90)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, u(d))) = 0
		b = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
		*J(p.Add(a, v(u(l0))+4)) = b
		*I(p.Add(a, u(l0))) = e
		return
	}
a:
	return
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, g, e, a, h, f, j, k, l, c i
	d = 0
	if l0 != 0 {
		goto c
	}
	e = 0
d:
	if l1&135 == 0 {
		c = d
		goto a
	}
	a = Fn3731(m, 80, 522644, 978)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if a == 0 {
		c = d
		goto a
	}
	f = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 64, 4))) = f
	*I(p.Add(b, v(u(a))+60)) = l1
	*I(p.Add(b, u(a))) = e
	j = Fn7127(m, a, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto e
	}
	return a
c:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = g
	goto d
a:
	return c
b:
	return 0
e:
	Fn7128(m, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = f
	goto a
}
func Fn7209(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3742(m, e, f, 522500, 97)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3734(m, h, 522500, 98)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn5708(m, l0+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, l0, 522500, 101)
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
func Fn7223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, g, d, h, j, e, k, l, n, o, f, q, c i
	a = 0
	if l1&1 == a {
		c = a
		goto b
	}
	if l0 == 0 {
		c = a
		goto b
	}
	b = Fn3798(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		c = a
		goto b
	}
	d = 0
	h = Fn7214(m, l0, b, d)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		f = d
		goto c
	}
	e = Fn3811(m, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto c
	}
	l = m.T0[l2].(func(*base.Module, i, i) i)(m, e, l3)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3882(m, e)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = l
c:
	Fn3799(m, b)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
b:
	return c
a:
	return 0
}
func Fn7545(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	Fn2608(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+332))
	Fn2603(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, f, 528320, 620)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	Fn3734(m, h, 528320, 621)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+8))
	Fn1987(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	Fn1360(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	Fn1360(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn3734(m, l0, 528320, 625)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn8053(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n i
	var o j
	_ = f
	b = m.G0
	c = base.AtomicLoad32_8u(m, i(0), i(17640056))
	if c&1 != 0 {
		goto b
	}
	d = Fn8947(m, 17640056)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn8054(m, 17640048)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640052, 4))) = 17640048
	Fn8949(m, 17640056)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17640052, 4)))
	return n
a:
	return 0
c:
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640056)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn8417(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n j
	_ = f
	b = m.G0
	c = base.AtomicLoad32_8u(m, i(0), i(17640392))
	if c&1 != 0 {
		goto b
	}
	d = Fn8947(m, 17640392)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn8384(m, 17640232, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640388, 4))) = 17640232
	Fn8949(m, 17640392)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return 17640388
a:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640392)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn9029(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, c, g, h, j, k i
	_, _ = g, j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn9025(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	g = Fn9386(m, c, 9330755, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9376(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	if l1 != 1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
c:
	m.G0 = b + 16
	return
a:
	return
}
func Fn9044(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g, h, j i
	_ = e
	b = m.G0
	if l0 == 0 {
		goto a
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0+-36, i(0), 4))), base.Ui32(i(-1))))
	if d != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-76)), 0, 4)))
	if c == 0 {
		goto c
	}
	e = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	Fn9023(m, l0+-80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
a:
	return
d:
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
	return
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	c = Fn9128(m, l0, a+8, 1, a+4)
	b = m.M
	if c == 0 {
		h = *I(p.Add(b, v(u(a))+4))
		e = h
	} else {
		g = m.G1
		if c == 76 {
			d = 8
		} else {
			d = c
		}
		*I(p.Add(b, base.MemoryEA(m, v(u(g+28)), 0, 4))) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	c = Fn9133(m, l0, a+8, 1, a+4)
	b = m.M
	if c == 0 {
		h = *I(p.Add(b, v(u(a))+4))
		e = h
	} else {
		g = m.G1
		if c == 76 {
			d = 8
		} else {
			d = c
		}
		*I(p.Add(b, base.MemoryEA(m, v(u(g+28)), 0, 4))) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, b, f, g, k, h, c, l, n, o, q, d i
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l2
	f = -1
	g = Fn9444(m, e, e, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g < 0 {
		d = f
		goto b
	}
	h = g + 1
	c = Fn9055(m, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	if c == 0 {
		d = f
		goto b
	}
	n = *I(p.Add(a, v(u(b))+12))
	o = Fn9444(m, c, h, l1, n)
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
func Fn9611(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	k := m.M
	var a, c, d, b, e, f, g, h, i j
	a = 32
	c = j(v(l3) >> (uint(a) % 64))
	d = j(v(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = j(v(g)>>(uint(a)%64)) + e*d
	i = h&b + c*f
	*J(p.Add(k, base.MemoryEA(m, v(u(l0)), 8, 8))) = l4*l1 + l2*l3 + c*d + j(v(h)>>(uint(a)%64)) + j(v(i)>>(uint(a)%64))
	*J(p.Add(k, u(l0))) = i<<(uint(a)%64) | g&b
	return
}
func Fn9755(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, e, j, k, l, f, n i
	_, _ = k, n
	c = Fn15887(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = 17706144
	h = i(*B(p.Add(a, base.MemoryEA(m, 17706144, 0, 1))))
	if h&15 != 0 {
		goto c
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto d
	}
c:
	k = Fn9547(m, d, 0)
	a = m.M
d:
	l = 0
	f = 1
	base.AtomicStore32_8(m, l, i(17692616), f)
	*B(p.Add(a, base.MemoryEA(m, 0, 17706172, 1))) = b(f)
	n = Fn9550(m, 17706144)
	a = m.M
b:
	return c
a:
	return 0
}
func Fn9821(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var d, o, f, q, e, r, g, s, k, t, w, x, y i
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = l1
	*I(p.Add(a, u(l0))) = 9948728
	w = 8
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	*I(p.Add(a, v(u(l0))+80)) = l2
	if l1 < n {
	} else {
		x = i(*B(p.Add(a, v(u(l0))+107)))
		if x&1 != 0 {
		} else {
			*I(p.Add(a, v(u(l0))+80)) = l2 + 1
		}
	}
	y = 1
	*B(p.Add(a, v(u(l0))+103)) = b(y)
	return l0
}
func Fn9846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, d, k, l, n, e, o, c i
	var q j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(g) < 3 {
		c = l0
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 188, 4)))
	q = m.T0[l].(func(*base.Module, i) j)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if q&-2305843009213693953 == 0 {
		c = l0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 924724
	e = 0
	Fn52178(m, 1210, e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = e
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn10090(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var g, h, b, j, k, l, n i
	var c, o f
	var e d
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 161, 1))))
	if g != 1 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 162, 1))))
	if h != 0 {
		goto c
	}
	c = f(0)
d:
	return c
b:
	b = Fn12029(m, l0, l1, l3, l2, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	return f(1)
c:
	c = f(1)
	goto d
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	e = Fn9879(m, l1, k, 3, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if base.F64_ne(e, d(-1)) != 0 {
		goto f
	}
	o = Fn13329(m, b, l5, f(0.1))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return o
	}
a:
	return f(0)
f:
	return base.F32_demote_f64(e)
}
func Fn10119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, q, h, r, j, f, g, c, s, t, w, k, l, n, d i
	e = 0
	if l2 != 7 {
		d = e
		goto a
	}
	o = Fn10083(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		d = e
		goto a
	}
	h = Fn9798(m, 200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	s = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(s)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(g)
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9762024
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(g)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(c))+172)) = k
	if k != 0 {
		goto c
	}
	l = c + j
d:
	*I(p.Add(a, v(u(c))+168)) = l
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = n
	*I(p.Add(a, u(c))) = 9761284
	*I(p.Add(a, v(u(c))+188)) = 14814388
	*I(p.Add(a, v(u(c))+184)) = n
	*I(p.Add(a, v(u(c))+192)) = c + 188
	d = c
a:
	return d
b:
	return 0
c:
	l = w
	goto d
}
func Fn10816(m *base.Module, l0 int32) int64 {
	b := m.M
	var f, a, g, h, k, c, l, d, n, o, q, r i
	var e j
	f = m.G0
	a = f - 48
	m.G0 = a
	g = Fn10812(m, l0, a+8)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g != 0 {
		e = 0
	} else {
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		c = 100
		l = *I(p.Add(b, v(u(a))+8))
		d = 10000
		n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
		o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
		q = *I(p.Add(b, v(u(a))+20))
		r = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
		e = base.I64_extend_i32_u(k*c+l*d+n)*1000000 + base.I64_extend_i32_u(o*c+q*d+r)
	}
	m.G0 = a + 48
	return e
}
func Fn12955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, g, h, j, k, l, b, n, o, q, r, s, c i
	_ = r
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if e != 0 {
		goto d
	}
	d = 0
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 672, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+106)))
	if k&1 != 0 {
		c = d
		goto a
	}
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if b == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	r = Fn28815(m, 30, n, o, q, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return l1
a:
	return c
c:
	c = 0
	goto a
d:
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		goto c
	}
	goto e
b:
	return 0
}
func Fn13752(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, f, g, k, h, l, n, c, o, q, d, r i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	j = *I(p.Add(a, v(u(l0))+120))
	f = 8
	g = 9
	k = base.I32_div_s(j+f, g)
	h = 2
	l = *I(p.Add(a, v(u(l0))+124))
	n = base.I32_div_s(l+f, g)
	c = e
a:
	if u(e+k<<(uint(h)%32)+n<<(uint(h)%32)) <= u(c) {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == 0 {
		c = c + 4
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+132)))
	d = q ^ 1
c:
	*B(p.Add(a, v(u(l0))+132)) = b(d)
	r = (d ^ -1) & 1
	*B(p.Add(a, v(u(l0))+107)) = b(r)
	return l0
b:
	d = 0
	goto c
}
func Fn13811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, c, f, g, h, j, k, l, n, o i
	_ = n
	d = 0
	e = m.G0
	c = e - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(d)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, l1, c+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l2, h)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 64
		return
	}
a:
	return
}
func Fn13926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, e, f, g, n, o, q, c, r, d, h, k i
	var s, t, w j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != l {
		c = b
		goto a
	}
	e = b << 1
	f = 20
	if u(f) < u(e) {
		goto b
	}
	g = f
c:
	n = Fn13947(m, l0, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+8))
	c = q
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	r = *I(p.Add(a, v(u(l0))+4))
	d = r + c*24
	h = 16
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = s
	k = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
e:
	return
b:
	g = e
	goto c
d:
	return
}
func Fn13929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, e, f, g, n, o, q, c, r, d, h, k i
	var s, t, w j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != l {
		c = b
		goto a
	}
	e = b << 1
	f = 20
	if u(f) < u(e) {
		goto b
	}
	g = f
c:
	n = Fn13947(m, l0, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+8))
	c = q
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	r = *I(p.Add(a, v(u(l0))+4))
	d = r + c*24
	h = 16
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = s
	k = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
e:
	return
b:
	g = e
	goto c
d:
	return
}
func Fn14693(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, d, e, h, j, k, f, l, n i
	_, _ = h, l
	g = m.G0
	a = g - 16
	m.G0 = a
	d = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 7, 1))) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*I(p.Add(c, v(u(a))+8)) = 8478
	e = 8
	h = Fn26360(m, l0, a+e, d, e, a+7)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(c, v(u(a))+7)))
	if k != 1 {
		goto b
	}
	f = 0
	l = Fn24115(m, l0, 1105, f, 1, 395886, f)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return 0
a:
	return 0
}
func Fn14813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, b, g, e, c, h, k, l i
	var n j
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = l1
	n = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = n
	if l3 != 0 {
		e = l3
	} else {
		e = 16043876
	}
	c = Fn12941(m, l0, b, d, d, e, 4, 3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9946712
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = l * l2
	m.G0 = b + 16
	return c
}
func Fn14993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, d, g, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = *I(p.Add(a, v(u(l1))+12))
	if c == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	f = l0 + 4
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if g != e {
		f = d + 12
		goto c
	}
e:
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	goto b
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))))
	k = j & base.I32_rotl(i(-2), e)
	*H(p.Add(a, v(u(l0))+8)) = h(k)
	goto e
}
func Fn15070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, L, N, aM, O, ak, al, aN, aO, P, am, an, Q, ao, t, ap i
	var aP, R, S, aq, e, w, x, ar, as, aQ, y, T, aR, A, aS, at i
	var U, aT, au, V, n, g, av, c, o, aU, aw, q, W, C, aV, ax i
	var ay, aW, X, d, h, aX, Y, aY, aZ, D, a0, a1, Z, a2, az, a3 i
	var aA, aa, E, a4, aB, ab, k, a5, aC, r, ac, F, a6, a7, aD, ad i
	var G, a8, aE, aF, a9, ae, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, af, J, bh, aH, ag, aI, bi, aJ, bj, bk, aK, ah, l, bl i
	var aL, s, ai, K, bm i
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aj != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	al = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = al
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	P = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		R = l1
		S = am
		goto c
	}
	Q = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if ao != 0 {
		Q = ao
		goto p
	}
	t = Q
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		R = t
		S = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != P {
		goto s
	}
	y = w
	T = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		V = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	U = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = U
	if U == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	V = au
t:
	if V == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = V
	g = T
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		X = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = W
	if W == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	X = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Y == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 1))))
	if aY != 1 {
		az = Y
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == X {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = X
		ag = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return
k:
	O = aj
M:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if ak != 0 {
		O = ak
		goto M
	}
	al = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4))) = aq
	e = R
	w = S
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = P
	T = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = P
	T = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = ai
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if ai == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ah = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ag == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		ae = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ad
	if ad == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	ae = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != ae {
		aH = ae
		ag = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ac
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ac == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	aa = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = aa
	if aa == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ab = h
	goto i
e:
	aB = az
	ab = d
	goto i
J:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = Z
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	af = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = af
	if af == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ah = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn15143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, k, b, l, n, o, q, f, d, g, h, r, s, c i
	e = 1
	j = Fn15144(m, l0, l1, l2, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = e
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 172, 4)))
	if l == 0 {
		d = b
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 4)))
	if n != l2 {
		d = b
		goto d
	}
	o = Fn15144(m, l0, l1, b, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = e
		goto b
	}
	f = *I(p.Add(a, v(u(b))+4))
	if f == 0 {
		goto c
	}
	d = f
d:
	g = 1
	h = 0
	r = Fn15133(m, l0, g, d, h, -1, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = g
		goto b
	}
c:
	c = 0
b:
	return c
a:
	return 0
}
func Fn15148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, h, j, k, d, e, l, n, f, g, b i
	if u(l1) < 2 {
		b = 1
		goto a
	}
	a = 1
d:
	if a&l1 == 0 {
		goto b
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	j = Fn15060(m, l0, a, h, l2+452, l2+456, 0, 1)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		goto b
	}
	d = 0
	e = 1
	l = Fn15134(m, l0, a, l2, d, e, e)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		b = d
		goto a
	}
b:
	f = 1
	g = a << (uint(f) % 32)
	if u(g) < u(l1) {
		a = g
		goto d
	}
	b = f
a:
	return b
c:
	return 0
}
func Fn15177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, j, c, k, d, l, e, n, o, q, r, f i
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if h != 0 {
		f = 0
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	k = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = l1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	l = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto d
	}
	e = c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	q = Fn16317(m, n, o, l2, b+8, l3, base.B2i32(l4 == 1))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	f = q
a:
	m.G0 = b + 16
	return f
b:
	d = j
	goto c
d:
	e = l
	goto e
f:
	return 0
}
func Fn15218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, d, k, n, l, e, c, f, o, A, q, C, r, s, h, g i
	var t, D, E, j, F, w, G, H, K, x, y i
	z = m.G0
	d = z - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		x = t
		y = 0
		goto d
	}
	Fn15371(m, d, l1, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	x = K
	y = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(y)
	*I(p.Add(a, u(l0))) = x
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	A = Fn15126(m, l2, o)
	a = m.M
	if -1 < base.I32_extend8_s(A) {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	C = Fn15126(m, o, l2)
	a = m.M
	if -1 < base.I32_extend8_s(C) {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn15332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, d, h, j, k, e, f i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == c {
		goto a
	}
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if l1 == g {
		goto b
	}
	h = Fn28756(m, l0, l1, l2, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return
a:
	return
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if k != 1 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	*B(p.Add(a, v(u(l0))+16)) = b(e)
	Fn9058(m, c)
	a = m.M
d:
	f = 0
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	*I(p.Add(a, v(u(l0))+12)) = f
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, v(u(l0))+8)) = d
	goto a
c:
	return
}
func Fn15638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, d, h, j, k, e, f i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l1 == c {
		goto a
	}
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if l1 == g {
		goto b
	}
	h = Fn28756(m, l0+40, l1, l2, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return
a:
	return
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if k != 1 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(l0))+52)) = e
	*B(p.Add(a, v(u(l0))+56)) = b(e)
	Fn9058(m, c)
	a = m.M
d:
	f = 0
	*B(p.Add(a, v(u(l0))+56)) = b(f)
	*I(p.Add(a, v(u(l0))+52)) = f
	*J(p.Add(a, v(u(l0))+40)) = 0
	*I(p.Add(a, v(u(l0))+48)) = d
	goto a
c:
	return
}
func Fn15651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, c i
	var n j
	d = m.G0
	b = d - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 840, 4)))
	f = *I(p.Add(a, v(u(l1))+836))
	if e == f {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l6
	*I(p.Add(a, v(u(b))+8)) = l5
	n = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = n
	g = Fn15650(m, l1, b, l7)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = g
c:
	m.G0 = b + 16
	return c
a:
	k = Fn15796(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
b:
	return 0
}
func Fn15725(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, d, e, l, f, g, n, b, o, q, r, s, t, w i
	var x, y, z, c, A, B, C, D, E, F, G, H, J i
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+132))
		k = *I(p.Add(a, v(u(l0))+140))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		l = Fn15674(m, e)
		a = m.M
		Fn9018(m, l, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		n = Fn15674(m, g)
		a = m.M
		Fn9018(m, n, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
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
	x = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, u(b)))
		z = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	c = l0 + 4
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+24))
		C = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, v(u(c))+12))
		F = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	G = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < G {
	} else {
		H = *I(p.Add(a, u(c)))
		J = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, H, J&2147483647)
		a = m.M
	}
	return l0
}
func Fn15727(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, d, e, l, f, g, n, b, o, q, r, s, t, w i
	var x, y, z, c, A, B, C, D, E, F, G, H, J i
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+132))
		k = *I(p.Add(a, v(u(l0))+140))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		l = Fn15674(m, e)
		a = m.M
		Fn9018(m, l, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		n = Fn15674(m, g)
		a = m.M
		Fn9018(m, n, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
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
	x = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, u(b)))
		z = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	c = l0 + 4
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+24))
		C = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, v(u(c))+12))
		F = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	G = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < G {
	} else {
		H = *I(p.Add(a, u(c)))
		J = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, H, J&2147483647)
		a = m.M
	}
	return l0
}
func Fn15813(m *base.Module) {
	a := m.M
	var c, r, d, g, h, l, n, s, t, w, o, x, f, y, q i
	var e j
	_ = x
	c = Fn9012(m, 160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = d
	*J(p.Add(a, v(u(c))+120)) = e
	*I(p.Add(a, v(u(c))+76)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	*J(p.Add(a, v(u(c))+60)) = e
	*J(p.Add(a, u(c))) = e
	g = c + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = e
	h = 8
	l = c + h
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = e
	n = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = e
	s = 28
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(d))
	t = 40
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(40), 4))), u(d))
	w = 64
	*I(p.Add(a, v(u(c))+44)) = w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4))), u(d))
	*I(p.Add(a, v(u(c))+52)) = c + s
	*I(p.Add(a, v(u(c))+48)) = 8650
	*I(p.Add(a, v(u(c))+56)) = h
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(d))
	*J(p.Add(a, v(u(c))+80)) = e
	*I(p.Add(a, v(u(c))+72)) = t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(d))
	*I(p.Add(a, v(u(c))+24)) = 4
	o = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(120), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(124), 4))), u(d))
	*I(p.Add(a, v(u(c))+116)) = o
	*J(p.Add(a, v(u(c))+108)) = 103079215104
	*J(p.Add(a, v(u(c))+100)) = e
	*I(p.Add(a, v(u(c))+88)) = 8917
	*I(p.Add(a, v(u(c))+96)) = 8918
	*I(p.Add(a, v(u(c))+156)) = d
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+92)) = 15060140
	x = Fn9545(m, c+132, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, 0, 17821820, 4))) = c
	f = Fn9012(m, 12)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		q = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = q
		*J(p.Add(a, u(f))) = 0
		*I(p.Add(a, base.MemoryEA(m, 0, 17822380, 4))) = f
		*B(p.Add(a, k[4])) = b(q)
		return
	}
a:
	return
}
func Fn15884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, e, f, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g == 0 {
		if b == 0 {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			return base.B2i32(u(l) < u(k))
		}
		return 0
	}
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
		if c == d {
			e = *I(p.Add(a, v(u(l1))+12))
			f = *I(p.Add(a, v(u(l2))+12))
			if e == f {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
				return base.B2i32(u(j) < u(h))
			}
			return base.B2i32(f < e)
		}
		return base.B2i32(c < d)
	}
	return 1
}
func Fn15885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, e, f, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g == 0 {
		if b == 0 {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			return base.B2i32(u(l) < u(k))
		}
		return 0
	}
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
		if c == d {
			e = *I(p.Add(a, v(u(l1))+12))
			f = *I(p.Add(a, v(u(l2))+12))
			if e != f {
				return base.B2i32(f < e)
			}
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
			return base.B2i32(u(j) < u(h))
		}
		return base.B2i32(c < d)
	}
	return 1
}
func Fn15925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16049(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e, h, f, g, j, l i
	a = 0
a:
	d = l0 + a
	if a == 507 {
		goto b
	}
	e = i(*B(p.Add(c, base.MemoryEA(m, v(u(a+i(k[5]))), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	if e != 0 {
		a = a + 1
		goto a
	}
c:
	if l1 == 1 {
		goto d
	}
	f = 9359917
e:
	if l1 == 2 {
		goto f
	}
	g = f
g:
	j = Fn52070(m, l0, l0, 17820240, g, 6)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto h
	}
	return j
b:
	h = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(h)
	goto c
d:
	f = 342631
	goto e
f:
	g = 342676
	goto g
h:
	return 0
}
func Fn16054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, k, c, l, d, f, n, o, q, r, s i
	var t, w j
	_, _, _ = k, o, r
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 920, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	c = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, v(u(l0))+912))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	f = base.B2i32(u(d) < u(c))
	if !(u(d) < u(c)) {
		n = *I(p.Add(a, v(u(l0))+920))
		o = Fn9550(m, n)
		a = m.M
		return f
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	t = *J(p.Add(a, v(u(l0))+904))
	w = *J(p.Add(a, v(u(l0))+896))
	q = *I(p.Add(a, v(u(l0))+920))
	r = Fn9550(m, q)
	a = m.M
	Fn16052(m, l0, l1, c-d, t, w)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return f
	}
	return 0
}
func Fn16194(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, k, l, n, o i
	var q, r j
	d = m.G0
	b = Fn9012(m, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		goto b
	}
	q = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = q
	c = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = g
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	return b
a:
	return 0
b:
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	Fn7948(m, b, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, b, 16)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn16251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, f, k, s, t, l, w, x, c, y, g, d, e, z, h, n i
	var o, A, q, j, C, D, E i
	_ = y
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		k = r
	} else {
		k = f
	}
	if u(k) < u(l1) {
		Fn15192(m)
		a = m.M
		E = m.ExcPending
		if E != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if l2 != -1 {
			if l2 == 0 {
			} else {
				x = *I(p.Add(a, v(u(l0))+4))
				c = i(*S(p.Add(a, v(u(l0))+11)))
				y = base.B2i32(c < 0)
				if c < 0 {
					g = x
				} else {
					g = c
				}
				d = g - l1
				if u(d) < u(l2) {
					e = d
				} else {
					e = l2
				}
				z = *I(p.Add(a, u(l0)))
				if c < 0 {
					h = z
				} else {
					h = l0
				}
				if u(d) <= u(l2) {
					q = c
				} else {
					n = d - e
					if n == 0 {
					} else {
						o = h + l1
						base.MemoryCopy(m, o, o+e, n)
					}
					A = i(*B(p.Add(a, v(u(l0))+11)))
					q = A
				}
				j = g - e
				if -1 < base.I32_extend8_s(q) {
					C = j & 127
					*B(p.Add(a, v(u(l0))+11)) = b(C)
				} else {
					*I(p.Add(a, v(u(l0))+4)) = j
				}
				D = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(h+j)), 0, 1))) = b(D)
			}
			return l0
		}
		if -1 < f {
			t = l1 & 127
			*B(p.Add(a, v(u(l0))+11)) = b(t)
			l = l0
		} else {
			*I(p.Add(a, v(u(l0))+4)) = l1
			s = *I(p.Add(a, u(l0)))
			l = s
		}
		w = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l+l1)), 0, 1))) = b(w)
		return l0
	}
}
func Fn16309(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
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
	*I(p.Add(a, v(u(l0))+28)) = 0
	f = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < f {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, g, h&2147483647)
	a = m.M
c:
	j = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < j {
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, k, l&2147483647)
	a = m.M
d:
	return l0
b:
	return 0
}
func Fn16320(m *base.Module) {
	a := m.M
	var d, e, f, g, h, l i
	var b, c j
	_, _ = e, h
	d = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17823792, 8))) = b
	*J(p.Add(a, k[6])) = b
	*I(p.Add(a, base.MemoryEA(m, 0, 17823800, 4))) = 1065353216
	e = Fn9255(m, 9054, d, 1024)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17823812, 8))) = c
	*J(p.Add(a, k[7])) = c
	*I(p.Add(a, base.MemoryEA(m, 0, 17823820, 4))) = 1065353216
	h = Fn9255(m, 9055, g, 1024)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn16359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, e, f, g, n, o, q, c, r, d, h, s, k i
	var t, w j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != l {
		c = b
		goto a
	}
	e = b << 1
	f = 20
	if u(f) < u(e) {
		goto b
	}
	g = f
c:
	n = Fn16358(m, l0, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+8))
	c = q
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	r = *I(p.Add(a, v(u(l0))+4))
	d = r + c*20
	h = 16
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 4))) = s
	k = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
e:
	return
b:
	g = e
	goto c
d:
	return
}
func Fn16468(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, h, n, j, c, k, o, q, r, s, t, d, l i
	_ = r
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = 0
	g = e
	b = f
	h = f
b:
	n = *I(p.Add(a, v(u(l0))+4))
	j = n + b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = 0
	*I(p.Add(a, u(j))) = k
	if c == k {
		d = g
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	d = t
c:
	l = h + 1
	if u(l) < u(d) {
		g = d
		b = b + 56
		h = l
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
d:
	return
}
func Fn17288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, d, f, g, h, j, k i
	e = m.G0
	c = e - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 9359917
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = f + 1
	Fn52178(m, 3141, 0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = *I(p.Add(a, u(d)))
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(k)
	m.G0 = c + 32
	return
}
func Fn17616(m *base.Module, l0 int32, l1 int32) {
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
	h = l1*24 - g + q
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
func Fn17632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, d, g, b, h, s, j, k, t, w, x, l, n, o, e i
	var q, f i
	c = 0
	if l1 == c {
		f = c
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	b = (l1 + 7) & -8
	h = g + b
	s = *I(p.Add(a, u(d)))
	if u(h) <= u(s) {
		o = h
		e = d
		q = g
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	if u(b) < u(j) {
		goto c
	}
	k = b
d:
	t = Fn17633(m, l0, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if t == 0 {
		f = c
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = n + b
	e = l
	q = n
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = o
	f = e + q + 16
a:
	return f
c:
	k = j
	goto d
e:
	return 0
}
func Fn17652(m *base.Module, l0 int32, l1 int32) {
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
	h = l1*36 - g + q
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
func Fn17654(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824016))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824016)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824008, 8))) = b
	*J(p.Add(a, k[8])) = b
	*J(p.Add(a, k[9])) = 2
	g = 1029
	*H(p.Add(a, k[10])) = h(g)
	*I(p.Add(a, k[11])) = 10037326
	Fn8949(m, 17824016)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17823992
b:
	return 0
}
func Fn17657(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824048))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824048)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824040, 8))) = b
	*J(p.Add(a, k[12])) = b
	*J(p.Add(a, k[13])) = 4
	g = 1029
	*H(p.Add(a, k[14])) = h(g)
	*I(p.Add(a, k[15])) = 10037329
	Fn8949(m, 17824048)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824024
b:
	return 0
}
func Fn17659(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824272))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824272)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824264, 8))) = b
	*J(p.Add(a, k[16])) = b
	*J(p.Add(a, k[17])) = 4
	g = 1029
	*H(p.Add(a, k[18])) = h(g)
	*I(p.Add(a, k[19])) = 10037377
	Fn8949(m, 17824272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824248
b:
	return 0
}
func Fn17662(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824304))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824304)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824296, 8))) = b
	*J(p.Add(a, k[20])) = b
	*J(p.Add(a, k[21])) = 5
	g = 1029
	*H(p.Add(a, k[22])) = h(g)
	*I(p.Add(a, k[23])) = 10037382
	Fn8949(m, 17824304)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824280
b:
	return 0
}
func Fn17664(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824336))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824336)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824328, 8))) = b
	*J(p.Add(a, k[24])) = b
	*J(p.Add(a, k[25])) = 5
	g = 1029
	*H(p.Add(a, k[26])) = h(g)
	*I(p.Add(a, k[27])) = 10037388
	Fn8949(m, 17824336)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824312
b:
	return 0
}
func Fn17665(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824368))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824368)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824360, 8))) = b
	*J(p.Add(a, k[28])) = b
	*J(p.Add(a, k[29])) = 5
	g = 1029
	*H(p.Add(a, k[30])) = h(g)
	*I(p.Add(a, k[31])) = 10037394
	Fn8949(m, 17824368)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824344
b:
	return 0
}
func Fn17666(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824400))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824400)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824392, 8))) = b
	*J(p.Add(a, k[32])) = b
	*J(p.Add(a, k[33])) = 3
	g = 1029
	*H(p.Add(a, k[34])) = h(g)
	*I(p.Add(a, k[35])) = 10037400
	Fn8949(m, 17824400)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824376
b:
	return 0
}
func Fn17668(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824432))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824432)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824424, 8))) = b
	*J(p.Add(a, k[36])) = b
	*J(p.Add(a, k[37])) = 10
	g = 1029
	*H(p.Add(a, k[38])) = h(g)
	*I(p.Add(a, k[39])) = 10037404
	Fn8949(m, 17824432)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824408
b:
	return 0
}
func Fn17669(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824464))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824464)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824456, 8))) = b
	*J(p.Add(a, k[40])) = b
	*J(p.Add(a, k[41])) = 8
	g = 1029
	*H(p.Add(a, k[42])) = h(g)
	*I(p.Add(a, k[43])) = 10037415
	Fn8949(m, 17824464)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824440
b:
	return 0
}
func Fn17670(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824496))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824496)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824488, 8))) = b
	*J(p.Add(a, k[44])) = b
	*J(p.Add(a, k[45])) = 12
	g = 1029
	*H(p.Add(a, k[46])) = h(g)
	*I(p.Add(a, k[47])) = 10037424
	Fn8949(m, 17824496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824472
b:
	return 0
}
func Fn17674(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824528))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824528)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824520, 8))) = b
	*J(p.Add(a, k[48])) = b
	*J(p.Add(a, k[49])) = 17
	g = 1029
	*H(p.Add(a, k[50])) = h(g)
	*I(p.Add(a, k[51])) = 10037440
	Fn8949(m, 17824528)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824504
b:
	return 0
}
func Fn17676(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824560))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824560)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824552, 8))) = b
	*J(p.Add(a, k[52])) = b
	*J(p.Add(a, k[53])) = 20
	g = 1029
	*H(p.Add(a, k[54])) = h(g)
	*I(p.Add(a, k[55])) = 10039504
	Fn8949(m, 17824560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824536
b:
	return 0
}
func Fn17677(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824592))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824592)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824584, 8))) = b
	*J(p.Add(a, k[56])) = b
	*J(p.Add(a, k[57])) = 13
	g = 1029
	*H(p.Add(a, k[58])) = h(g)
	*I(p.Add(a, k[59])) = 10039525
	Fn8949(m, 17824592)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824568
b:
	return 0
}
func Fn17679(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824624))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824624)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824616, 8))) = b
	*J(p.Add(a, k[60])) = b
	*J(p.Add(a, k[61])) = 13
	g = 1029
	*H(p.Add(a, k[62])) = h(g)
	*I(p.Add(a, k[63])) = 10039539
	Fn8949(m, 17824624)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824600
b:
	return 0
}
func Fn17680(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824656))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824656)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824648, 8))) = b
	*J(p.Add(a, k[64])) = b
	*J(p.Add(a, k[65])) = 5
	g = 1029
	*H(p.Add(a, k[66])) = h(g)
	*I(p.Add(a, k[67])) = 10039553
	Fn8949(m, 17824656)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824632
b:
	return 0
}
func Fn17682(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824688))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824688)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824680, 8))) = b
	*J(p.Add(a, k[68])) = b
	*J(p.Add(a, k[69])) = 8
	g = 1029
	*H(p.Add(a, k[70])) = h(g)
	*I(p.Add(a, k[71])) = 10039768
	Fn8949(m, 17824688)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824664
b:
	return 0
}
func Fn17683(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824720))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824720)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824712, 8))) = b
	*J(p.Add(a, k[72])) = b
	*J(p.Add(a, k[73])) = 8
	g = 1029
	*H(p.Add(a, k[74])) = h(g)
	*I(p.Add(a, k[75])) = 10039777
	Fn8949(m, 17824720)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824696
b:
	return 0
}
func Fn17684(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824752))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824752)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824744, 8))) = b
	*J(p.Add(a, k[76])) = b
	*J(p.Add(a, k[77])) = 15
	g = 1029
	*H(p.Add(a, k[78])) = h(g)
	*I(p.Add(a, k[79])) = 10039792
	Fn8949(m, 17824752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824728
b:
	return 0
}
func Fn17685(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824784))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824784)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824776, 8))) = b
	*J(p.Add(a, k[80])) = b
	*J(p.Add(a, k[81])) = 11
	g = 1029
	*H(p.Add(a, k[82])) = h(g)
	*I(p.Add(a, k[83])) = 10039808
	Fn8949(m, 17824784)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824760
b:
	return 0
}
func Fn17687(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824816))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824816)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824808, 8))) = b
	*J(p.Add(a, k[84])) = b
	*J(p.Add(a, k[85])) = 9
	g = 1029
	*H(p.Add(a, k[86])) = h(g)
	*I(p.Add(a, k[87])) = 10039820
	Fn8949(m, 17824816)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824792
b:
	return 0
}
func Fn17688(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824848))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824848)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824840, 8))) = b
	*J(p.Add(a, k[88])) = b
	*J(p.Add(a, k[89])) = 9
	g = 1029
	*H(p.Add(a, k[90])) = h(g)
	*I(p.Add(a, k[91])) = 10039830
	Fn8949(m, 17824848)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824824
b:
	return 0
}
func Fn17689(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824880))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824880)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824872, 8))) = b
	*J(p.Add(a, k[92])) = b
	*J(p.Add(a, k[93])) = 7
	g = 1029
	*H(p.Add(a, k[94])) = h(g)
	*I(p.Add(a, k[95])) = 10039840
	Fn8949(m, 17824880)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824856
b:
	return 0
}
func Fn17690(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824912))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824912)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824904, 8))) = b
	*J(p.Add(a, k[96])) = b
	*J(p.Add(a, k[97])) = 7
	g = 1029
	*H(p.Add(a, k[98])) = h(g)
	*I(p.Add(a, k[99])) = 10039848
	Fn8949(m, 17824912)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824888
b:
	return 0
}
func Fn17692(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824944))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824944)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824936, 8))) = b
	*J(p.Add(a, k[100])) = b
	*J(p.Add(a, k[101])) = 7
	g = 1029
	*H(p.Add(a, k[102])) = h(g)
	*I(p.Add(a, k[103])) = 10039856
	Fn8949(m, 17824944)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824920
b:
	return 0
}
func Fn17693(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824976))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824976)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824968, 8))) = b
	*J(p.Add(a, k[104])) = b
	*J(p.Add(a, k[105])) = 16
	g = 1029
	*H(p.Add(a, k[106])) = h(g)
	*I(p.Add(a, k[107])) = 10039872
	Fn8949(m, 17824976)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824952
b:
	return 0
}
func Fn17694(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825008))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825008)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825000, 8))) = b
	*J(p.Add(a, k[108])) = b
	*J(p.Add(a, k[109])) = 16
	g = 1029
	*H(p.Add(a, k[110])) = h(g)
	*I(p.Add(a, k[111])) = 10039904
	Fn8949(m, 17825008)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824984
b:
	return 0
}
func Fn17695(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825040))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825032, 8))) = b
	*J(p.Add(a, k[112])) = b
	*J(p.Add(a, k[113])) = 10
	g = 1029
	*H(p.Add(a, k[114])) = h(g)
	*I(p.Add(a, k[115])) = 10039921
	Fn8949(m, 17825040)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825016
b:
	return 0
}
func Fn17697(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825072))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825072)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825064, 8))) = b
	*J(p.Add(a, k[116])) = b
	*J(p.Add(a, k[117])) = 7
	g = 1029
	*H(p.Add(a, k[118])) = h(g)
	*I(p.Add(a, k[119])) = 10039932
	Fn8949(m, 17825072)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825048
b:
	return 0
}
func Fn17698(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825104))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825104)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825096, 8))) = b
	*J(p.Add(a, k[120])) = b
	*J(p.Add(a, k[121])) = 8
	g = 1029
	*H(p.Add(a, k[122])) = h(g)
	*I(p.Add(a, k[123])) = 10039940
	Fn8949(m, 17825104)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825080
b:
	return 0
}
func Fn17699(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825136))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825136)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825128, 8))) = b
	*J(p.Add(a, k[124])) = b
	*J(p.Add(a, k[125])) = 9
	g = 1029
	*H(p.Add(a, k[126])) = h(g)
	*I(p.Add(a, k[127])) = 10039949
	Fn8949(m, 17825136)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825112
b:
	return 0
}
func Fn17701(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825552))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825552)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825544, 8))) = b
	*J(p.Add(a, k[128])) = b
	*J(p.Add(a, k[129])) = 8
	g = 1029
	*H(p.Add(a, k[130])) = h(g)
	*I(p.Add(a, k[131])) = 10040218
	Fn8949(m, 17825552)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825528
b:
	return 0
}
func Fn17702(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825584))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825584)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825576, 8))) = b
	*J(p.Add(a, k[132])) = b
	*J(p.Add(a, k[133])) = 4
	g = 1029
	*H(p.Add(a, k[134])) = h(g)
	*I(p.Add(a, k[135])) = 10040227
	Fn8949(m, 17825584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825560
b:
	return 0
}
func Fn17715(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824080))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824080)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824072, 8))) = b
	*J(p.Add(a, k[136])) = b
	*J(p.Add(a, k[137])) = 7
	g = 1029
	*H(p.Add(a, k[138])) = h(g)
	*I(p.Add(a, k[139])) = 10037334
	Fn8949(m, 17824080)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824056
b:
	return 0
}
func Fn17716(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824112))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824112)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824104, 8))) = b
	*J(p.Add(a, k[140])) = b
	*J(p.Add(a, k[141])) = 6
	g = 1029
	*H(p.Add(a, k[142])) = h(g)
	*I(p.Add(a, k[143])) = 10037342
	Fn8949(m, 17824112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824088
b:
	return 0
}
func Fn17717(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824144))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824144)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824136, 8))) = b
	*J(p.Add(a, k[144])) = b
	*J(p.Add(a, k[145])) = 5
	g = 1029
	*H(p.Add(a, k[146])) = h(g)
	*I(p.Add(a, k[147])) = 10037349
	Fn8949(m, 17824144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824120
b:
	return 0
}
func Fn17718(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824176))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824176)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824168, 8))) = b
	*J(p.Add(a, k[148])) = b
	*J(p.Add(a, k[149])) = 6
	g = 1029
	*H(p.Add(a, k[150])) = h(g)
	*I(p.Add(a, k[151])) = 10037355
	Fn8949(m, 17824176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824152
b:
	return 0
}
func Fn17719(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824208))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824208)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824200, 8))) = b
	*J(p.Add(a, k[152])) = b
	*J(p.Add(a, k[153])) = 7
	g = 1029
	*H(p.Add(a, k[154])) = h(g)
	*I(p.Add(a, k[155])) = 10037362
	Fn8949(m, 17824208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824184
b:
	return 0
}
func Fn17720(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17824240))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17824240)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17824232, 8))) = b
	*J(p.Add(a, k[156])) = b
	*J(p.Add(a, k[157])) = 6
	g = 1029
	*H(p.Add(a, k[158])) = h(g)
	*I(p.Add(a, k[159])) = 10037370
	Fn8949(m, 17824240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17824216
b:
	return 0
}
func Fn17771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, a, d, j, e, k, f, l, g, c, n i
	if l1 == l2 {
		goto b
	}
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if h != 92 {
		goto b
	}
	a = l1 + 1
	if a == l2 {
		goto d
	}
	d = Fn17821(m, l0, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != a {
		c = d
		goto c
	}
	e = Fn17822(m, l0, a, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != a {
		c = e
		goto c
	}
	f = Fn17823(m, l0, a, l2, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == a {
		goto e
	}
	g = f
f:
	c = g
c:
	return c
b:
	return l1
d:
	Fn17824(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	g = l1
	goto f
}
func Fn17784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c != d {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	if e&2 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = -994
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = b
	return
a:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if g != 1 {
		goto c
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch h + -10 {
	case 0, 3:
		goto d
	default:
	}
c:
	*I(p.Add(a, u(l1))) = -993
	b = 0
	goto b
d:
	*I(p.Add(a, u(l1))) = -994
	j = *I(p.Add(a, v(u(l0))+4))
	b = j
	goto b
}
func Fn17937(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825616))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825616)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825608, 8))) = b
	*J(p.Add(a, k[160])) = b
	*J(p.Add(a, k[161])) = 7
	g = 1029
	*H(p.Add(a, k[162])) = h(g)
	*I(p.Add(a, k[163])) = 10040573
	Fn8949(m, 17825616)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825592
b:
	return 0
}
func Fn17939(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825664))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825664)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825656, 8))) = b
	*J(p.Add(a, k[164])) = b
	*J(p.Add(a, k[165])) = 7
	g = 1029
	*H(p.Add(a, k[166])) = h(g)
	*I(p.Add(a, k[167])) = 10040595
	Fn8949(m, 17825664)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825640
b:
	return 0
}
func Fn17940(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825696))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825696)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825688, 8))) = b
	*J(p.Add(a, k[168])) = b
	*J(p.Add(a, k[169])) = 7
	g = 1029
	*H(p.Add(a, k[170])) = h(g)
	*I(p.Add(a, k[171])) = 10040603
	Fn8949(m, 17825696)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825672
b:
	return 0
}
func Fn17943(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, l i
	var b j
	_ = f
	c = base.AtomicLoad32_8u(m, i(0), i(17825728))
	if c&1 != 0 {
		goto a
	}
	d = Fn8947(m, 17825728)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	f = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825720, 8))) = b
	*J(p.Add(a, k[172])) = b
	*J(p.Add(a, k[173])) = 4
	g = 1029
	*H(p.Add(a, k[174])) = h(g)
	*I(p.Add(a, k[175])) = 10040611
	Fn8949(m, 17825728)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 17825704
b:
	return 0
}
func Fn17944(m *base.Module, l0 int32, l1 int32) {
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
	h = l1<<2 - g + q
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
func Fn18082(m *base.Module, l0 int32, l1 int32) {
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
	h = l1<<3 - g + q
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
func Fn18084(m *base.Module, l0 int32, l1 int32) {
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
	h = l1*104 - g + q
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
func Fn18155(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var h, d, k, l, e, n, c, o, q, r i
	var f, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	f = l1 * base.I64_extend_i32_u(d)
	if v(f) < 16777217 {
		g = f
	} else {
		k = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(k)
		g = 16777216
	}
	l = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(l)
	e = base.I32_wrap_i64(g)
	n = base.I32_rem_u_s(e, d)
	c = e - n
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			r = 251
			*B(p.Add(a, v(u(l0))+98)) = b(r)
			return
		}
		q = 250
		*B(p.Add(a, v(u(l0))+98)) = b(q)
		return
	}
	o = 15
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	return
}
func Fn18687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, j, g, e, k, h, c, l, n, o, q, r, s, t, w i
	var x, y, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	j = base.B2i32(f == d)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = *I(p.Add(a, v(u(l1))+16))
	k = base.B2i32(g == e)
	h = j & k
	if f == d {
		b = h
		goto a
	}
	if g == e {
		b = h
		goto a
	}
	c = 0
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, u(l1)))
	if l != n {
		b = c
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l1))+4))
	if o != q {
		b = c
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l1))+8))
	if r != s {
		b = c
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, v(u(l1))+12))
	if t != w {
		b = c
		goto a
	}
	x = Fn18688(m, d, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = base.B2i32(x == 0)
a:
	return b
b:
	return 0
}
func Fn18741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, d, j, k, l, n, e, o, q, r, s, t, b i
	c = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 17707657, 1))))
	if f != 0 {
		b = c
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6232, 1))))
	if g != 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 332, 4)))
	if j != 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if k != 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(d))+152))
	if l == 0 {
		goto b
	}
	n = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	o = *I(p.Add(a, v(u(d))+148))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, e, 298090, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 0 {
		b = n
		goto a
	}
b:
	b = 1
a:
	return b
c:
	return 0
}
func Fn18829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, j, l, n, o, q, r, s, f, t, w, g, h i
	var k i
	_ = w
	if l1 == l0 {
		k = l0
		goto a
	}
	b = l0
	c = (l1 - l0) >> 5
b:
	d = i(u(c) >> 1)
	e = b + d<<5
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, v(u(l2))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	f = m.T0[s].(func(*base.Module, i, i, i, i, i) i)(m, j, l, n, o, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	g = e + 32
e:
	if f < 0 {
		goto f
	}
	h = c + (d ^ -1)
g:
	if h != 0 {
		b = g
		c = h
		goto b
	}
	k = g
a:
	return k
c:
	return 0
d:
	g = b
	goto e
f:
	h = d
	goto g
}
func Fn18955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, d, j, e, k, o, q, r, s, t, w, f, x, y i
	var g, h, l i
	_ = y
	if l1 == l0 {
		l = l0
		goto a
	}
	n = base.I32_div_s(l1-l0, i(56))
	b = l0
	c = n
b:
	d = i(u(c) >> 1)
	j = 56
	e = b + d*j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	f = m.T0[w].(func(*base.Module, i, i, i, i, i) i)(m, k, o, q, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	g = e + j
e:
	if f < 0 {
		goto f
	}
	h = c + (d ^ -1)
g:
	if h != 0 {
		b = g
		c = h
		goto b
	}
	l = g
a:
	return l
c:
	return 0
d:
	g = b
	goto e
f:
	h = d
	goto g
}
func Fn19850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, j, d, k, l, n, f, o, g, e i
	c = 1
	h = Fn12006(m, l0, l1, 0, c, c, 255)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		e = c
		goto b
	}
	d = 1
	k = Fn12006(m, l0, l1, d, 2, d, 5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	n = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(n)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	o = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if o&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(l0))+52)) = g
	e = 0
b:
	return e
a:
	return 0
c:
	g = f
	goto d
}
func Fn19862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, j, d, k, l, n, f, o, g, e i
	c = 1
	h = Fn12006(m, l0, l1, 0, c, c, 255)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		e = c
		goto b
	}
	d = 1
	k = Fn12006(m, l0, l1, d, 2, d, 5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	n = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(n)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	o = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if o&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(l0))+52)) = g
	e = 0
b:
	return e
a:
	return 0
c:
	g = f
	goto d
}
func Fn20476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, y, x, d, b, e, c, k, X, l, Y, z, Z, n, aa, A i
	var ab, f, ac, g, B, C, D, E, F, G, H, J, o, ad, q, ae i
	var K, af, r, ag, L, ah, h, ai, j, N, O, P, Q, R, T, U i
	var V, W, s, t i
	_, _, _, _ = Y, aa, ae, ag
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
	k = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	Y = base.B2i32(l < k)
	if l < k {
		goto f
	}
	z = l2
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aa = base.B2i32(n < 0)
	if n < 0 {
		goto h
	}
	A = c
i:
	ab = *I(p.Add(a, v(u(c))+4))
	if n < 0 {
		goto j
	}
	f = n
k:
	ac = *I(p.Add(a, v(u(l2))+4))
	if l < k {
		goto l
	}
	g = l
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		goto p
	}
	if g == f {
		G = k
		goto c
	}
	if u(g) < u(f) {
		goto q
	}
	D = 1
r:
	H = D
s:
	if -1 < base.I32_extend8_s(H) {
		goto t
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if J != 0 {
		d = b
		e = J
		x = d
		b = e
		goto b
	}
	s = b
	t = b
	goto a
u:
	s = b
	t = V
	goto a
t:
	o = 0
	ad = *I(p.Add(a, u(c)))
	q = i(*S(p.Add(a, v(u(c))+11)))
	ae = base.B2i32(q < o)
	if q < o {
		goto v
	}
	K = c
w:
	af = *I(p.Add(a, u(l2)))
	r = i(*S(p.Add(a, v(u(l2))+11)))
	ag = base.B2i32(r < 0)
	if r < 0 {
		goto x
	}
	L = l2
y:
	ah = *I(p.Add(a, v(u(l2))+4))
	if r < 0 {
		goto z
	}
	h = r
A:
	ai = *I(p.Add(a, v(u(c))+4))
	if q < o {
		goto B
	}
	j = q
C:
	if u(h) < u(j) {
		goto D
	}
	N = j
E:
	O = Fn9463(m, K, L, N)
	a = m.M
	if O != 0 {
		goto F
	}
	if j == h {
		T = o
		goto d
	}
	if u(j) < u(h) {
		goto G
	}
	P = 1
H:
	U = P
I:
	if -1 < base.I32_extend8_s(U) {
		s = b
		t = x
		goto a
	}
	V = b + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if W != 0 {
		d = V
		e = W
		x = d
		b = e
		goto b
	}
	goto u
c:
	H = G
	goto s
p:
	E = -1
	if E < C {
		goto J
	}
	F = E
K:
	G = F
	goto c
f:
	z = X
	goto g
h:
	A = Z
	goto i
j:
	f = ab
	goto k
l:
	g = ac
	goto m
n:
	B = f
	goto o
q:
	D = -1
	goto r
J:
	F = 1
	goto K
d:
	U = T
	goto I
F:
	Q = -1
	if Q < O {
		goto L
	}
	R = Q
M:
	T = R
	goto d
v:
	K = ad
	goto w
x:
	L = af
	goto y
z:
	h = ah
	goto A
B:
	j = ai
	goto C
D:
	N = h
	goto E
G:
	P = -1
	goto H
L:
	R = 1
	goto M
}
func Fn20500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn20736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, b, j, k, f, l, n, o, g i
	_ = n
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
	n = Fn12335(m, l0, l+b&255<<(uint(f)%32))
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn20741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, b, j, k, f, l, n, o, g i
	_ = n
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
	n = Fn20742(m, l0, l+b&255<<(uint(f)%32))
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn20953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, k, l, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	g = Fn16390(m, f, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, v(u(l1))+72))
	if j == 65535 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 834070
	Fn52178(m, 1527, 0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l1))+72)) = l
	c = 0
	goto b
}
func Fn21299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g, h, j i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
		goto a
	}
	b = c + -16
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[d].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	if b != l1 {
		b = b + -16
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
d:
	m.ExcPending = 0
	m.G0 = e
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
	return
}
func Fn21448(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, c, b, e, g, h, j, k i
	d = 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4300, 4)))
	switch c + -4 {
	case 0:
		b = d
		goto a
	case 1, 2:
		goto c
	case 3:
		goto b
	default:
	}
	if u(c+-40) < 2 {
		goto d
	}
	switch c + -74 {
	case 0:
		goto b
	case 1:
		b = d
		goto a
	default:
	}
e:
	return 0
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 300, 4))) = b
	goto e
d:
	b = 4
	goto a
c:
	b = 1
	goto a
b:
	b = 3
	goto a
f:
	return 0
}
func Fn21485(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, h, j, k, l, n, f, o, q, g, r, s, t, w i
	_ = t
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if e == -2 {
		goto a
	}
	h = *I(p.Add(a, u(d)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+e*88)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	if u(n) < 4 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+20))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	g = m.T0[q].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 12
c:
	return 0
a:
	t = Fn21439(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto c
	}
b:
	return 0
}
func Fn21553(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, j, c, k, l, n, o, q, d, r, s, e, t i
	var w, x, y i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if c == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
c:
	q = *I(p.Add(a, v(u(l0))+112))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	e = d + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
}
func Fn21555(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, j, c, k, l, n, o, q, d, r, s, e, t i
	var w, x, y i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if c == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
c:
	q = *I(p.Add(a, v(u(l0))+112))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	e = d + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
}
func Fn22164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn22165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn22206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, c, d, b, l, n, e, o, q, r, s, f i
	var g j
	_, _ = l, q
	h = m.G0
	Fn16436(m, l0+16, l1)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 10266512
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
func Fn22605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, c, k, d, l, n, o, q, r, s, t i
	var w, x, y, z, A i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	b = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	c = m.T0[j].(func(*base.Module, i) i)(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 384, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, d, o, t)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return base.B2i32(0 < z)
	}
a:
	return 0
}
func Fn22729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn22846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn23067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn23071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn23082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, k i
	var l j
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(e-c) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 16
	b = c
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10274436
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(b))+4)) = l
c:
	return b
a:
	f = Fn52150(m, l1, 16)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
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
	return 0
}
func Fn23106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn23130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn23201(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, g, h, j, b, f i
	_ = h
	if l0 == 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4))) = c
	d = 18399584
	*I(p.Add(a, v(u(l0))+1308)) = d
	*I(p.Add(a, v(u(l0))+1304)) = d
	e = *I(p.Add(a, v(u(l0))+1300))
	*I(p.Add(a, v(u(l0))+1300)) = c
	g = *I(p.Add(a, v(u(l0))+1316))
	*I(p.Add(a, v(u(l0))+1312)) = g
	h = Fn23202(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	b = e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, b)
	a = m.M
	if f != 0 {
		b = f
		goto c
	}
a:
	return
b:
	return
}
func Fn23225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, d, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11011844
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
	} else {
		g = i(*B(p.Add(a, v(u(l0))+8)))
		if g != 1 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0
}
func Fn23474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, k, l, e, b, n, o, q, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if c == d {
		j = 0
	} else {
		k = *I(p.Add(a, u(l2)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = j
	return 0
}
func Fn23583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, w, L, x, y, h, z, k, N, A, O, l, n, o, B i
	var q, C, P, b, E, F, G, r, H, c, e i
	var f, g, Q, R, S, T d
	var J, K j
	s = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = t + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(L) < u(w) {
		e = s
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(l2))) = w
	if x == 0 {
		e = s
		goto a
	}
	y = x + 1
c:
	h = y + -1
	z = 0
	k = base.B2i32(h != z)
	if h == z {
		e = k
		goto a
	}
	N = *I(p.Add(a, u(l2)))
	A = N + 5
	O = *I(p.Add(a, v(u(l2))+4))
	if u(O) < u(A) {
		e = k
		goto a
	}
	*I(p.Add(a, u(l2))) = A
	l = 1
	n = *I(p.Add(a, u(l2)))
	o = n + 4
	B = *I(p.Add(a, v(u(l2))+4))
	if u(B) < u(o) {
		c = l
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(l2))) = o
	if q == 0 {
		c = l
		goto b
	}
	C = 16
	P = base.I32_div_u_s(B-o, C)
	if u(P) < u(q) {
		c = l
		goto b
	}
	b = n + 20
	E = q
d:
	F = b + -16
	*I(p.Add(a, u(l2))) = F
	f = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	G = b + -8
	*I(p.Add(a, u(l2))) = G
	g = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*I(p.Add(a, u(l2))) = b
	J = 9223372036854775807
	K = 9218868437227405311
	r = base.B2i32(K < base.I64_reinterpret_f64(f)&J) | base.B2i32(K < base.I64_reinterpret_f64(g)&J)
	if r != 0 {
		c = r
		goto b
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_lt(f, Q) == 0 {
		goto e
	}
	*D(p.Add(a, u(l1))) = f
e:
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_gt(f, R) == 0 {
		goto f
	}
	*D(p.Add(a, v(u(l1))+16)) = f
f:
	S = *D(p.Add(a, v(u(l1))+8))
	if base.F64_lt(g, S) == 0 {
		goto g
	}
	*D(p.Add(a, v(u(l1))+8)) = g
g:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_gt(g, T) == 0 {
		goto h
	}
	*D(p.Add(a, v(u(l1))+24)) = g
h:
	H = E + -1
	if H != 0 {
		b = b + C
		E = H
		goto d
	}
	c = r
b:
	if c == 0 {
		y = h
		goto c
	}
	e = k
a:
	return e
}
func Fn23952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn23963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, f, h, c, b, j, k, l, n, o, q, d i
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if f == e {
		c = e
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = h
c:
	if l1 == 0 {
		goto b
	}
	if l1 == c {
		goto b
	}
	b = l1
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+120))
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1070, 1))))
	if n != 0 {
		goto a
	}
	o = Fn23961(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	if o == 0 {
		goto a
	}
	return 1
b:
	return 0
a:
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
		goto b
	}
	if d != c {
		b = d
		goto d
	}
	goto b
e:
	return 0
}
func Fn24036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn24069(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, e, f, h, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		d = 0
		*I(p.Add(a, v(u(c))+16)) = d
		if b == d {
		} else {
			if b == 0 {
			} else {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				Fn15338(m, b, g)
				a = m.M
				e = *I(p.Add(a, u(b)))
				f = 0
				*I(p.Add(a, u(b))) = f
				if e == f {
				} else {
					Fn9058(m, e)
					a = m.M
				}
				Fn9018(m, b, 28)
				a = m.M
			}
		}
		Fn9018(m, c, 60)
		a = m.M
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
		Fn9058(m, j)
		a = m.M
	}
	k = *I(p.Add(a, v(u(l0))+12))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, l)
		a = m.M
	}
	return l0
}
func Fn24109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g, h, j i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
		goto a
	}
	b = c + -16
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[d].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	if b != l1 {
		b = b + -16
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
d:
	m.ExcPending = 0
	m.G0 = e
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
	return
}
func Fn24226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn24227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g, h, j i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
		goto a
	}
	b = c + -16
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[d].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	if b != l1 {
		b = b + -16
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
d:
	m.ExcPending = 0
	m.G0 = e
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
	return
}
func Fn24238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn24305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var f, n, g j
	var a, e, d, o, k, l i
	f = 0
	a = Fn12992(m, l0, l1)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = f
	e = 1
	*I(p.Add(c, v(u(a))+136)) = e
	*B(p.Add(c, v(u(a))+132)) = b(e)
	*I(p.Add(c, v(u(a))+128)) = e
	d = 0
	*I(p.Add(c, v(u(a))+112)) = d
	*I(p.Add(c, v(u(a))+120)) = l2
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 210, 1))) = b(d)
	*H(p.Add(c, v(u(a))+208)) = h(d)
	*B(p.Add(c, v(u(a))+198)) = b(e)
	*I(p.Add(c, v(u(a))+180)) = d
	*B(p.Add(c, v(u(a))+170)) = b(d)
	*H(p.Add(c, v(u(a))+168)) = h(d)
	*I(p.Add(c, v(u(a))+164)) = l3
	*I(p.Add(c, v(u(a))+160)) = d
	*I(p.Add(c, u(a))) = 9978124
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = f
	o = 8
	*B(p.Add(c, v(u(a))+98)) = b(o)
	k = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 211, 1))) = b(k)
	*B(p.Add(c, v(u(a))+104)) = b(k)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 216, 8))) = 0
	*I(p.Add(c, u(a))) = 9987748
	n = j(*U(p.Add(c, base.MemoryEA(m, 88, 15078284, 4))))
	g = n * 21
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		l = -1
	} else {
		l = base.I32_wrap_i64(g)
	}
	*I(p.Add(c, v(u(a))+80)) = l
	return a
}
func Fn24306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, n, g j
	var d, a, e, o, k, l i
	f = 0
	d = 0
	a = Fn12992(m, l0, l1)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = f
	e = 1
	*I(p.Add(c, v(u(a))+136)) = e
	*B(p.Add(c, v(u(a))+132)) = b(e)
	*I(p.Add(c, v(u(a))+128)) = e
	*I(p.Add(c, v(u(a))+112)) = d
	*I(p.Add(c, v(u(a))+120)) = d
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 210, 1))) = b(d)
	*H(p.Add(c, v(u(a))+208)) = h(d)
	*B(p.Add(c, v(u(a))+198)) = b(e)
	*I(p.Add(c, v(u(a))+180)) = d
	*B(p.Add(c, v(u(a))+170)) = b(d)
	*H(p.Add(c, v(u(a))+168)) = h(d)
	*I(p.Add(c, v(u(a))+164)) = l2
	*I(p.Add(c, v(u(a))+160)) = d
	*I(p.Add(c, u(a))) = 9978124
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = f
	o = 8
	*B(p.Add(c, v(u(a))+98)) = b(o)
	k = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 211, 1))) = b(k)
	*B(p.Add(c, v(u(a))+104)) = b(k)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 216, 8))) = 0
	*I(p.Add(c, u(a))) = 10257452
	n = j(*U(p.Add(c, base.MemoryEA(m, 88, 15078284, 4))))
	g = n * 21
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		l = -1
	} else {
		l = base.I32_wrap_i64(g)
	}
	*I(p.Add(c, v(u(a))+80)) = l
	return a
}
func Fn24317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, g, d, e i
	var f j
	a = Fn19406(m, l0, l1, l2, l3, l4)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 176, 1))) = b(d)
	*I(p.Add(c, v(u(a))+172)) = d
	e = 15060140
	*I(p.Add(c, v(u(a))+168)) = e
	f = 0
	*J(p.Add(c, v(u(a))+160)) = f
	*I(p.Add(c, v(u(a))+52)) = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 196, 1))) = b(d)
	*I(p.Add(c, v(u(a))+192)) = d
	*I(p.Add(c, v(u(a))+188)) = e
	*J(p.Add(c, v(u(a))+180)) = f
	*I(p.Add(c, u(a))) = 10067880
	return a
}
func Fn24337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, c, d, g, e i
	f = m.G0
	c = f - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	d = Fn19549(m, l0, l1, l2, c+12, c+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(e)
	*I(p.Add(a, v(u(d))+952)) = e
	*I(p.Add(a, v(u(d))+948)) = 15060140
	*J(p.Add(a, v(u(d))+940)) = 0
	*I(p.Add(a, u(d))) = 10019576
	m.G0 = c + 16
	return d
}
func Fn24456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, d, g, h, j, k, l, n, o, q, e i
	f = m.G0
	c = f - 16
	m.G0 = c
	d = 1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if g != d {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 916463
	Fn24163(m, h, l0+4, 3834, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = d
c:
	m.G0 = c + 16
	return e
a:
	k = 1
	*B(p.Add(a, u(l3))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = Fn26157(m, l, n, l2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto c
	}
b:
	return 0
}
func Fn24596(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn24597(m, c+16, b+8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto c
	}
a:
	return 0
}
func Fn24606(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn24597(m, c+16, b+8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto c
	}
a:
	return 0
}
func Fn25558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b, g, d, e, h i
	var k, l j
	c = 0
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
	if b == c {
	} else {
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			Fn15338(m, b, g)
			a = m.M
			d = *I(p.Add(a, u(b)))
			e = 0
			*I(p.Add(a, u(b))) = e
			if d == e {
			} else {
				Fn9058(m, d)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
	}
	base.MemoryCopy(m, l1+20, l0+24, i(38))
	Fn25473(m, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn25573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, j, k, c, l, e, n, o, q, r, f, g i
	_ = q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 0 {
		goto a
	}
	f = 9359917
	g = 0
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 650, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+640)) = f
	return 0
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn52155(m, j, d, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		return 1
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, e, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = c
		g = 1
		goto b
	}
c:
	return 0
}
func Fn25592(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, e, f, b, j, g, k, l, n, o, q, r, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = h + -71
	if 6 < u(e) {
		goto a
	}
	if i(1)<<(uint(e)%32)&81 == 0 {
		goto a
	}
	f = 1
	b = d + f
	*I(p.Add(a, v(u(l0))+28)) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = j + f
	g = 1036
	k = *I(p.Add(a, v(u(l0))+24))
	if u(k) <= u(b) {
		c = g
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+16))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))))
	switch o + -4 {
	case 0, 4:
		goto a
	default:
		c = g
	}
b:
	return c
a:
	q = Fn25586(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	return 0
}
func Fn25703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, j, c, k, l, n, o, q, e, r, s, t, w i
	var f i
	if l1 == 0 {
		goto b
	}
	b = l1
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 280, 4)))
	c = m.T0[j].(func(*base.Module, i) i)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, e, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	return 1
b:
	return 0
c:
	f = *I(p.Add(a, u(b)))
	if f != 0 {
		b = f
		goto d
	}
	goto b
a:
	return 0
}
func Fn25833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, l, n, b, o, d, e i
	var c, q, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if k != 1 {
		e = 0
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
		b = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 2))))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		if c&1 == 0 {
			q = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(c)+i(u(b)>>3)&8184)), 8, 8)))
			d = b & 63
			f = q
		} else {
			d = b + 1
			f = c
		}
		e = base.B2i32(j(v(f)>>(uint(base.I64_extend_i32_u(d))%64))&1 == 0)
	}
	return e
}
func Fn25834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, l, n, b, o, d, e i
	var c, q, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if k != 1 {
		e = 0
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
		b = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 2))))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		if c&1 == 0 {
			q = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(c)+i(u(b)>>3)&8184)), 8, 8)))
			d = b & 63
			f = q
		} else {
			d = b + 1
			f = c
		}
		e = base.B2i32(j(v(f)>>(uint(base.I64_extend_i32_u(d))%64))&1 == 0)
	}
	return e
}
func Fn26022(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, F, c, t, w, b, e, n, G, g, o, q, H, x, y, h i
	var r, z, k, A, B, s, l, f, K, C, L, N, O i
	var D, E, P j
	d = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	t = 8
	w = l0 + t
	D = base.I64_extend_i32_u(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = D
	b = c + 16
	e = c + t
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n != 0 {
		goto d
	}
	G = *I(p.Add(a, u(e)))
	h = d
	r = G
e:
	if u(h) < 32 {
		l = h
		f = r
		goto b
	}
	z = h
	k = r
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if A == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = base.I32_ctz(A)
a:
	L = *I(p.Add(a, v(u(c))+16))
	if w != L {
		goto h
	}
	N = *I(p.Add(a, v(u(c))+20))
	if N == 0 {
		goto i
	}
h:
	Fn26032(m, 211210)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 32 - n
	if u(d) < u(g) {
		goto k
	}
	o = g
l:
	q = *I(p.Add(a, u(e)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	x = i(base.Ui32(i(-1))>>(uint(g-o)%32)) & (i(-1) << (uint(n) % 32)) & H
	if x != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = q
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = base.I32_ctz(x)
		goto a
	}
	if u(g) < u(d) {
		goto m
	}
	E = *J(p.Add(a, u(e)))
	y = d + base.I32_wrap_i64(j(v(E)>>32))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y & 31
	*I(p.Add(a, u(b))) = base.I32_wrap_i64(E) + i(u(y)>>5)<<2
	goto a
k:
	o = d
	goto l
m:
	h = d - o
	r = q + 4
	goto e
b:
	*I(p.Add(a, u(e))) = f
	if l == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = K & i(base.Ui32(i(-1))>>(uint(32-l)%32))
	if C == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = base.I32_ctz(C)
	goto a
n:
	l = s
	f = B
	goto b
g:
	B = k + 4
	s = z + -32
	if 31 < u(s) {
		z = s
		k = B
		goto f
	}
	goto n
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	*I(p.Add(a, u(b))) = f
	goto a
i:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	m.G0 = c + 32
	return P
j:
	return 0
}
func Fn26050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, e, b, j, f, g, h, k i
	var n, o d
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+l1<<2)), 0, 4)))
	e = l
	b = l1
b:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	j = b + -1
	f = i(u(j) >> 1)
	g = c + f<<2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(n, o) != 0 {
		goto a
	}
	*I(p.Add(a, u(g))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+b<<2)), 0, 4))) = h
	k = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = b
	if 1 < u(j) {
		e = k
		b = f
		goto b
	}
a:
	return
}
func Fn26209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, r, d, e, s, b, f, c, t, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn26252(m, j, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+64))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+80))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+116))
	b = s
	f = e
	c = d + 4
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = t
	g = 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = b + g
		f = h
		c = c + g
		goto c
	}
b:
	return q
a:
	return 0
}
func Fn26266(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, k, d, l, n, o, q i
	_, _, _ = f, h, n
	c = 0
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	if b == c {
		goto b
	}
	f = Fn28317(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn28314(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 308, 4)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = Fn23836(m, b+6388, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = e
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
func Fn26560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, d, k, l, e i
	var n, o, q, r j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 188, 4)))
	n = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = n | o
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if d == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 432, 4)))
	if l != 1 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	*J(p.Add(a, u(e))) = q | r
a:
	return 0
c:
	return 0
}
func Fn26738(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, l, d, g, n, b, h, j, o, q, r, s, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if f == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(e))+12))
	d = l
	g = f
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if b == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(h) < u(j) {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+8))
	if u(o+j) <= u(h) {
		goto b
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 520, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	return s
a:
	return 0
b:
	k = g + -1
	if k != 0 {
		d = d + 88
		g = k
		goto c
	}
	goto a
	goto a
}
func Fn26816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, k, f, l, n, o, g, q, b, r, h, s, t, j, w i
	var x, c i
	d = 0
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = Fn15133(m, l1, e, f, d, -1, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = e
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if o != 0 {
		c = 0
		goto b
	}
	g = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = 0
	s = Fn15060(m, l1, g, r, b+452, b+456, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = g
		goto b
	}
	j = 1
	w = Fn15134(m, l1, j, b, j, -1, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	return c
a:
	return 0
}
func Fn26986(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+20))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+16))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+4))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn27091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, c, n, o, q, r, s, f, d, t, w i
	var x, y, z i
	var A j
	g = m.G0
	b = g - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	*I(p.Add(a, v(u(b))+4)) = b + 8
	h = Fn18752(m, l0, l1, l2, l3, l4, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		A = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		e = b + 4
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if c == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18742(m, e, n)
			a = m.M
			o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn18742(m, e, o)
			a = m.M
			q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < q {
			} else {
				r = *I(p.Add(a, v(u(c))+16))
				s = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, r, s&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(A)
			m.ExcPending = 1
		}
		return 0
	}
	f = b + 4
	d = *I(p.Add(a, v(u(b))+8))
	if d == 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn18742(m, f, t)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn18742(m, f, w)
		a = m.M
		x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < x {
		} else {
			y = *I(p.Add(a, v(u(d))+16))
			z = *I(p.Add(a, v(u(d))+24))
			Fn9018(m, y, z&2147483647)
			a = m.M
		}
		Fn9058(m, d)
		a = m.M
	}
	m.G0 = b + 16
	return h
}
func Fn27110(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b, r, s, t i
	var w i
	_, _, _ = f, j, s
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn28317(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	j = Fn28315(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 308, 4)))
	m.T0[o].(func(*base.Module, i))(m, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if r == 0 {
		goto b
	}
	s = Fn23836(m, b+6388, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn27209(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, b, n, c, o, q, r i
	_, _ = g, k
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = Fn28317(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	k = Fn28314(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 193, 1))))
	if n&16 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	if c == 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	m.T0[c].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn27376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, k, d, e i
	f = m.G0
	c = 1
	if l4 != 0 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if l5 != 0 {
		goto a
	}
	if l6 == 0 {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l5
	*I(p.Add(a, v(u(b))+12)) = 2
	*I(p.Add(a, v(u(b))+36)) = l6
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
func Fn27441(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, b, n, o, e, q, f, r, s, t, g i
	var h, w, k, l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		l = 0
		goto a
	}
	h = 0
	b = c
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<(uint(e)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q+b&255<<(uint(e)%32))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 188, 4)))
	w = m.T0[s].(func(*base.Module, i) j)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	k = w | h
	g = b + 1
	if d != g {
		h = k
		b = g
		goto b
	}
	l = k
a:
	return l
c:
	return 0
}
func Fn27526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, e, k, l, b, n, o, q, r, s, t i
	var d, f, w j
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	e = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(l1)))
	if e == g {
		goto b
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if k < 1 {
		goto c
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 10000000
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if d < 1 {
		goto a
	}
	f = base.I64_div_u_s(d, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	w = f*3294967296 + d
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(w)
	n = m.G1
e:
	o = Fn9094(m, b, b)
	a = m.M
	if o != -1 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4)))
	if q == 27 {
		goto e
	}
a:
	m.G0 = b + 16
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if 0 < r {
		goto d
	}
c:
	s = Fn27521(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	Fn9018(m, s, 172)
	a = m.M
b:
	m.G0 = c + 16
	return 0
f:
	return 0
}
func Fn28172(m *base.Module, l0 int32) {
	a := m.M
	var c, j, d, w, x, y, e, k, l, z, g, f, n, o, q, A i
	var C, D, E, r, s, t i
	if l0 == 0 {
		goto a
	}
	c = l0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 4)))
	d = c + 648
	w = 4
	x = *I(p.Add(a, v(u(c))+12))
	y = *I(p.Add(a, v(u(c))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(w)
	e = 0
c:
	k = d + e
	if e == 192 {
		goto d
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(l)
	if l != 0 {
		e = e + 1
		goto c
	}
e:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	g = 0
	f = e + 8
f:
	n = d + f
	if g == 192 {
		goto g
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		g = g + q
		f = f + q
		goto f
	}
h:
	C = f + -5
	*H(p.Add(a, u(d))) = h(C)
	D = i(*H(p.Add(a, v(u(d))+2)))
	E = f - D + -8
	*H(p.Add(a, v(u(d))+4)) = h(E)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1048, 4))) = 6564
	*I(p.Add(a, v(u(c))+1044)) = 515285
	*I(p.Add(a, v(u(c))+644)) = 0
	*I(p.Add(a, v(u(c))+632)) = 1
	if j == 10 {
		goto i
	}
	r = 4
j:
	if 5 < j {
		goto k
	}
	s = 3
l:
	*I(p.Add(a, v(u(c))+628)) = s
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		c = t
		goto b
	}
a:
	return
d:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(z)
	goto e
g:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(A)
	goto h
i:
	r = 5
	goto j
k:
	s = r
	goto l
}
func Fn28279(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, d, j, k, l i
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10831568
	c = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	m.T0[e].(func(*base.Module, i))(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if d == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[d].(func(*base.Module, i))(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, k i
	var l j
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(e-c) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 16
	b = c
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10831796
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(b))+4)) = l
c:
	return b
a:
	f = Fn52150(m, l1, 16)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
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
	return 0
}
func Fn28415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, b, h, k, l, n, g i
	var o, q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = d
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if h != f {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(b))+20)) = k
e:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, v(u(b))+48)) = o + q
a:
	return
b:
	*I(p.Add(a, v(u(b))+16)) = f
	goto e
d:
	l = *I(p.Add(a, v(u(b))+16))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l == n {
		goto b
	}
	g = c + 4
	if g == e {
		goto a
	}
	c = g
	goto c
	goto b
}
func Fn28479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, e, b, c, h, f, j, k, l, n, d i
	g = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == e {
		goto a
	}
	b = e
b:
	c = b + -16
	*I(p.Add(a, v(u(l0))+8)) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if f != 0 {
		goto c
	}
	d = c
d:
	if l1 != d {
		b = d
		goto b
	}
a:
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[f].(func(*base.Module, i))(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		n = *I(p.Add(a, v(u(l0))+8))
		d = n
		goto d
	}
	m.ExcPending = 0
	m.G0 = g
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
	return
}
func Fn28651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, h, d, f, j, k, e, g, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if b != 0 {
		if l1 != 0 {
			c = Fn290(m, b)
			a = m.M
			if c == 0 {
				d = c
			} else {
				h = Fn5418(m, c)
				a = m.M
				if h != 0 {
					d = c
				} else {
					d = 0
				}
			}
			if d != 0 {
				f = 0
				if b == f {
					e = f
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					if j != 0 {
						e = f
					} else {
						k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1968, 4)))
						e = k
					}
				}
				if e != 0 {
					g = 378808
				} else {
					g = 115975
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
				Fn5659(m, d)
				a = m.M
				l = m.ExcPending
				if l != 0 {
					return 0
				}
				return base.B2i32(e != 0)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 378775
			return 1
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 482345
		return 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 445114
	return 1
}
func Fn28685(m *base.Module, l0 int32) {
	a := m.M
	var c, g, h, j, s, e, k, d, l, n, t, b, w, x, y, o i
	var f, q, z, A, r, B, C i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 8))) = 0
	c = *I(p.Add(a, v(u(l0))+652))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, u(c))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
	j = 18399584
	*I(p.Add(a, v(u(c))+8)) = j
	*I(p.Add(a, v(u(c))+4)) = j
	s = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = s
	e = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if k != 0 {
		e = k
		goto b
	}
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = d
	*I(p.Add(a, v(u(l0))+704)) = d
	*I(p.Add(a, v(u(l0))+648)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4))) = d
	*I(p.Add(a, v(u(l0))+636)) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 4)))
	if l != 0 {
		b = l
		goto c
	}
	n = Fn28607(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+896)) = n
	b = n
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if w == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	Fn9058(m, x)
	a = m.M
	y = *I(p.Add(a, v(u(b))+68))
	if y == 0 {
		goto f
	}
	o = 0
	f = o
	q = o
g:
	z = *I(p.Add(a, v(u(b))+72))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+f)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	r = q + 1
	B = *I(p.Add(a, v(u(b))+68))
	if u(r) < u(B) {
		f = f + 4
		q = r
		goto g
	}
f:
	C = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, C)
	a = m.M
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4))) = 0
	return
d:
	return
}
func Fn28824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == d {
		goto b
	}
	b = d + -92
c:
	e = b + 88
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 0
	*I(p.Add(a, u(e))) = f
	if c == f {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	k = Fn17281(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1 != k {
		b = b + -92
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
a:
	return
}
func Fn28859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn28866(m *base.Module, l0 int32) int32 {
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
func Fn28971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn29033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, b, r, s, f, c, k, g, l, t, d, n, o, w, j i
	e = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	r = Fn9303(m, l0, l1, l2, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	f = *I(p.Add(a, v(u(b))+12))
	if r != 0 {
		if f == 0 {
			j = e
		} else {
			c = f
			k = 0
			for {
				g = k + 1
				l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
				if l != 0 {
					c = l
					k = g
					continue
				}
				break
				break
			}
			t = i(*T(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 2))))
			d = c + (0-t)*80
			n = d + 64
			Fn9501(m, n)
			a = m.M
			o = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 70, 2))))
			w = o - g
			*H(p.Add(a, v(u(d))+70)) = h(w)
			if o != g&65535 {
				Fn9502(m, n)
				a = m.M
			} else {
				Fn9058(m, d)
				a = m.M
			}
			j = e
		}
	} else {
		j = f
	}
	m.G0 = b + 16
	return j
}
func Fn29094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, k i
	var l j
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(e-c) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 16
	b = c
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10839912
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(b))+4)) = l
c:
	return b
a:
	f = Fn52150(m, l1, 16)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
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
	return 0
}
func Fn29280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, d, n, f, o, c, e, q, g, r, h, s, j, t i
	k = l1
	l = m.G0
	d = l - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(k)
	if l0 == -1 {
		goto a
	}
	n = m.G4
b:
	f = 1
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = d + 15
	e = Fn9133(m, l0, c+8, f, c+4)
	a = m.M
	if e == 0 {
		goto c
	}
	q = m.G1
	if e == 76 {
		goto d
	}
	g = e
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = g
	h = -1
f:
	m.G0 = c + 16
	if h != -1 {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if s == 27 {
		goto b
	}
g:
	j = Fn9118(m, l0)
	a = m.M
	if j != 0 {
		goto h
	}
a:
	m.G0 = d + 16
	return
c:
	r = *I(p.Add(a, v(u(c))+4))
	h = r
	goto f
d:
	g = 8
	goto e
h:
	t = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = j
	goto a
}
func Fn29574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, c, g d
	var f, a i
	b = *D(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c = *D(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_eq(b, c) != 0 {
		a = 1
	} else {
		f = 0
		if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
			a = f
		} else {
			if 9218868437227405312 <= base.I64_reinterpret_f64(c)&9223372036854775807 {
				a = f
			} else {
				g = *D(p.Add(e, base.MemoryEA(m, v(u(l2)), 0, 8)))
				a = base.F64_le(base.F64_abs(base.F64_sub(b, c)), base.F64_mul(g, d(2.220446049250313e-16)))
			}
		}
	}
	return a
}
func Fn29658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, f, d, g, h, k, l, n i
	var o j
	_, _ = l, n
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	c = 4
	b = Fn29653(m, l0+c, l1+c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 20
	g = Fn29669(m, l0+d, l1+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10840932
	*I(p.Add(a, u(l0))) = 10840908
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10840956
	return l0
a:
	return 0
b:
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10840972
	l = Fn7946(m, b+4)
	a = m.M
	n = Fn8959(m, b)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn29683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == c {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if d == e {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			if f == g {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				if h == j {
					k = *I(p.Add(a, v(u(l0))+12))
					l = *I(p.Add(a, v(u(l1))+12))
					return base.B2i32(k < l)
				}
				return base.B2i32(h < j)
			}
			return base.B2i32(f < g)
		}
		return base.B2i32(d < e)
	}
	return base.B2i32(b < c)
}
func Fn29790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, g, c, r, h, j, k, s, l, e, t, b, n, o, w, f i
	var x i
	var y, z, A, B, C, E, F, G d
	q = m.G0
	g = 16
	c = q - g
	m.G0 = c
	r = Fn29441(m, l0, l1, c+15)
	a = m.M
	m.G0 = c + g
	if r == 0 {
		F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		return base.F64_lt(F, G)
	}
	h = 8
	j = l0 + h
	k = l1 + h
	s = m.G0
	l = 16
	e = s - l
	m.G0 = e
	t = Fn29441(m, j, k, e+15)
	a = m.M
	m.G0 = e + l
	if t == 0 {
		C = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
		E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		return base.F64_lt(C, E)
	}
	b = 16
	n = l0 + b
	o = l1 + b
	w = m.G0
	f = w - b
	m.G0 = f
	x = Fn29441(m, n, o, f+15)
	a = m.M
	m.G0 = f + b
	if x == 0 {
		A = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
		B = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		return base.F64_lt(A, B)
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	return base.F64_lt(y, z)
}
func Fn29856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, e, b, r, s, f, t, c, g, h, w, x, j, k i
	var y, z, A, B, l, n, o d
	q = m.G0
	e = 16
	b = q - e
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = y
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*D(p.Add(a, u(b))) = z
	f = 8
	t = m.G0
	c = t - e
	m.G0 = c
	A = *D(p.Add(a, u(b)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(A, B)
	Fn29844(m, c+f)
	a = m.M
	l = *D(p.Add(a, v(u(c))+8))
	m.G0 = c + e
	if base.F64_lt(l, d(0)) != 0 {
		g = -1
	} else {
		g = 0
	}
	if base.F64_gt(l, d(0)) != 0 {
		h = 1
	} else {
		h = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	w = *I(p.Add(a, v(u(l0))+4))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	x = *I(p.Add(a, u(l0)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	if base.F64_lt(n, o) != 0 {
		j = -1
	} else {
		j = 0
	}
	if base.F64_gt(n, o) != 0 {
		k = 1
	} else {
		k = j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = k
	m.G0 = b + 16
	return
}
func Fn30085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	r := m.M
	var U, B, V, C, E, w, c, e, F, a, G, h, H, I, l, J d
	var x, K, L, s, f, g, N, b, O, k, P, Q, n, R, y, S d
	var T, t, W, X d
	var z, A j
	var o, q i
	U = *D(p.Add(r, base.MemoryEA(m, v(u(l0)), 0, 8)))
	B = d(-1)
	V = *D(p.Add(r, base.MemoryEA(m, v(u(l1)), 0, 8)))
	C = *D(p.Add(r, base.MemoryEA(m, v(u(l3)), 0, 8)))
	E = base.F64_div(V, C)
	if base.F64_lt(E, B) != 0 {
		goto e
	}
	w = E
f:
	if base.F64_gt(w, d(1)) != 0 {
		goto g
	}
	c = w
h:
	z = base.I64_reinterpret_f64(c)
	o = base.I32_wrap_i64(j(v(z)>>32)) & 2147483647
	if u(o) < 1072693248 {
		goto i
	}
	if o+-1072693248|base.I32_wrap_i64(z) != 0 {
		goto j
	}
	s = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	f = base.F64_div(U, C)
	A = base.I64_reinterpret_f64(f)
	q = base.I32_wrap_i64(j(v(A)>>32)) & 2147483647
	if u(q) < 1072693248 {
		goto k
	}
	if q+-1072693248|base.I32_wrap_i64(A) != 0 {
		goto l
	}
	t = base.F64_add(base.F64_mul(f, d(1.5707963267948966)), d(7.52316384526264e-37))
b:
	W = *D(p.Add(r, base.MemoryEA(m, v(u(l4)), 0, 8)))
	X = *D(p.Add(r, base.MemoryEA(m, v(u(l2)), 0, 8)))
	return base.F64_mul(base.F64_mul(W, X), base.F64_mul(base.F64_sub(s, t), d(-0.5)))
e:
	w = B
	goto f
g:
	c = d(1)
	goto h
i:
	if 1071644671 < u(o) {
		goto m
	}
	if u(o+-1048576) < 1044381696 {
		L = c
		goto c
	}
	e = base.F64_mul(c, c)
	s = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto a
j:
	s = base.F64_div(d(0), base.F64_sub(c, c))
	goto a
c:
	s = L
	goto a
m:
	F = d(1)
	a = base.F64_mul(base.F64_sub(F, base.F64_abs(c)), d(0.5))
	G = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), F))
	h = base.F64_sqrt(a)
	if u(o) < 1072640819 {
		goto n
	}
	H = base.F64_add(base.F64_mul(h, G), h)
	x = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(H, H), d(-6.123233995736766e-17)))
o:
	if z < 0 {
		goto p
	}
	K = x
q:
	L = K
	goto c
n:
	I = d(0.7853981633974483)
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(h) & -4294967296)
	J = base.F64_div(base.F64_sub(a, base.F64_mul(l, l)), base.F64_add(h, l))
	x = base.F64_add(base.F64_sub(base.F64_sub(I, base.F64_add(l, l)), base.F64_sub(base.F64_mul(base.F64_add(h, h), G), base.F64_sub(d(6.123233995736766e-17), base.F64_add(J, J)))), I)
	goto o
p:
	K = base.F64_neg(x)
	goto q
k:
	if 1071644671 < u(q) {
		goto r
	}
	if u(q+-1048576) < 1044381696 {
		T = f
		goto d
	}
	g = base.F64_mul(f, f)
	t = base.F64_add(base.F64_mul(f, base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), f)
	goto b
l:
	t = base.F64_div(d(0), base.F64_sub(f, f))
	goto b
d:
	t = T
	goto b
r:
	N = d(1)
	b = base.F64_mul(base.F64_sub(N, base.F64_abs(f)), d(0.5))
	O = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), N))
	k = base.F64_sqrt(b)
	if u(q) < 1072640819 {
		goto s
	}
	P = base.F64_add(base.F64_mul(k, O), k)
	y = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(P, P), d(-6.123233995736766e-17)))
t:
	if A < 0 {
		goto u
	}
	S = y
v:
	T = S
	goto d
s:
	Q = d(0.7853981633974483)
	n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(k) & -4294967296)
	R = base.F64_div(base.F64_sub(b, base.F64_mul(n, n)), base.F64_add(k, n))
	y = base.F64_add(base.F64_sub(base.F64_sub(Q, base.F64_add(n, n)), base.F64_sub(base.F64_mul(base.F64_add(k, k), O), base.F64_sub(d(6.123233995736766e-17), base.F64_add(R, R)))), Q)
	goto t
u:
	S = base.F64_neg(y)
	goto v
}
func Fn30095(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var e, c, a i
	var f, g, h, j, k d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, v(u(a))+24)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, v(u(a))+16)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, v(u(a))+8)) = j
	Fn30096(m, a+40, a+32, a+24, a+16, a+8, l2)
	b = m.M
	k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8)))
	m.G0 = a + c
	return k
}
func Fn30295(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var e, c, a i
	var f, g, h, j, k d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, v(u(a))+24)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(b, v(u(a))+16)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, v(u(a))+8)) = j
	Fn30096(m, a+40, a+32, a+24, a+16, a+8, l2)
	b = m.M
	k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8)))
	m.G0 = a + c
	return k
}
func Fn30887(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, x, y, b, j, z, A, B, C, g, E, F, G, h, k, H i
	var J, K, l, L, N, O, P, Q, n, R, o, S, q, T, c, U i
	var r, s, t, e i
	var V, W, X, Y, Z, w d
	f = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = Fn30901(m, x)
	a = m.M
	if y != 0 {
		e = f
	} else {
		b = l0 + 8
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
		B = Fn30920(m, b)
		a = m.M
		C = Fn29558(m, z, A, B)
		a = m.M
		if C != 0 {
			e = f
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
			E = *I(p.Add(a, v(u(l0))+212))
			F = *I(p.Add(a, v(u(l0))+216))
			if E|F != 0 {
				h = base.B2i32(g == 1)
			} else {
				G = *I(p.Add(a, v(u(l0))+32))
				if G != 2 {
					h = base.B2i32(g == 0)
				} else {
					h = base.B2i32(g != -1)
				}
			}
			if h == 0 {
				e = f
			} else {
				k = *I(p.Add(a, v(u(b))+4))
				H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
				J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
				K = Fn30921(m, b)
				a = m.M
				l = Fn29558(m, H, J, K)
				a = m.M
				L = *I(p.Add(a, v(u(b))+4))
				N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
				O = Fn30920(m, b)
				a = m.M
				P = Fn30921(m, b)
				a = m.M
				Q = Fn29558(m, N, O, P)
				a = m.M
				if l != 0-Q {
					e = 0
				} else {
					if l != 0 {
						e = 1
					} else {
						n = *I(p.Add(a, v(u(l0))+12))
						R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
						o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
						S = *I(p.Add(a, v(u(b))+4))
						q = Fn30923(m, S)
						a = m.M
						T = m.G0
						c = T - 32
						m.G0 = c
						Fn29647(m, c, R, o, o)
						a = m.M
						U = Fn29648(m, c)
						a = m.M
						if U != 0 {
							t = 0
						} else {
							V = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
							W = *D(p.Add(a, u(c)))
							X = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
							Y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
							Z = *D(p.Add(a, v(u(c))+8))
							w = base.F64_add(V, base.F64_add(base.F64_mul(W, X), base.F64_mul(Y, Z)))
							if base.F64_gt(w, d(0)) != 0 {
								r = 1
							} else {
								r = -1
							}
							if base.F64_eq(w, d(0)) != 0 {
								s = 0
							} else {
								s = r
							}
							t = s
						}
						m.G0 = c + 32
						e = base.B2i32(t == -1)
					}
				}
			}
		}
	}
	return e
}
func Fn31437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, e, r, s, t, h, j, w, c, x, k, l, f, g, y i
	var z, n, A, C, o i
	q = m.G0
	d = q - 16
	m.G0 = d
	e = Fn9012(m, 20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(t)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto e
	}
	j = l0 + 4
	f = j
	g = j
a:
	*I(p.Add(a, u(d))) = f
	y = *I(p.Add(a, u(d)))
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, v(u(e))+8)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = e
	z = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if n == 0 {
		goto f
	}
	*I(p.Add(a, u(l0))) = n
f:
	A = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, A, e)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = C + 1
	o = 0
	*I(p.Add(a, v(u(d))+4)) = o
	Fn31420(m, d+4, o)
	a = m.M
	m.G0 = d + 16
	return e
d:
	return 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	c = h
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if x <= w {
		goto g
	}
	k = *I(p.Add(a, u(c)))
	if k != 0 {
		c = k
		goto b
	}
	f = c
	g = c
	goto a
c:
	f = c
	g = c + 4
	goto a
g:
	l = *I(p.Add(a, v(u(c))+4))
	if l != 0 {
		c = l
		goto b
	}
	goto c
	goto c
}
func Fn31675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, d, o, g, h, j, b i
	if l1 != -1 {
		c = 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
		f = l + l1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>2)&1073741820)), 0, 4)))
		d = n + f&15*248
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		if 0 < o {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if g == 2 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
				if h == 2 {
					b = c
				} else {
					j = 4
					b = base.B2i32(g == j) | base.B2i32(h == j)
				}
			}
		}
		return b
	}
	return 0
}
func Fn31774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10841976
	*I(p.Add(a, u(l0))) = 9962936
	b = 8
	d = Fn29669(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+4)) = 10841940
	*I(p.Add(a, u(l0))) = 10841916
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10841960
	return l0
}
func Fn31914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10842216
	*I(p.Add(a, u(l0))) = 9962936
	b = 8
	d = Fn29669(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+4)) = 10842180
	*I(p.Add(a, u(l0))) = 10842156
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842200
	return l0
}
func Fn32084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, d, o, g, h, j, b i
	if l1 != -1 {
		c = 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
		f = l + l1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>2)&1073741820)), 0, 4)))
		d = n + f&15*248
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		if 0 < o {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if g == 2 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
				if h == 2 {
					b = c
				} else {
					j = 4
					b = base.B2i32(g == j) | base.B2i32(h == j)
				}
			}
		}
		return b
	}
	return 0
}
func Fn32172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, e, f i
	var k, l, n, o, g, h d
	j = m.G0
	b = j - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, u(b))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = o
	g = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = g
	h = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = h
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = h
	*D(p.Add(a, v(u(l1))+32)) = g
	Fn30812(m, l1, b+24)
	a = m.M
	m.G0 = b + 48
	return
}
func Fn32255(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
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
			c = c + 16
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn32574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, d, o, g, h, j, b i
	if l1 != -1 {
		c = 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
		f = l + l1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>2)&1073741820)), 0, 4)))
		d = n + f&15*248
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		if 0 < o {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if g == 2 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
				if h == 2 {
					b = c
				} else {
					j = 4
					b = base.B2i32(g == j) | base.B2i32(h == j)
				}
			}
		}
		return b
	}
	return 0
}
func Fn32719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, d, o, g, h, j, b i
	if l1 != -1 {
		c = 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
		f = l + l1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>2)&1073741820)), 0, 4)))
		d = n + f&15*248
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		if 0 < o {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if g == 2 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
				if h == 2 {
					b = c
				} else {
					j = 4
					b = base.B2i32(g == j) | base.B2i32(h == j)
				}
			}
		}
		return b
	}
	return 0
}
func Fn32846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, e, b, r, s, f, t, c, g, h, w, x, j, k i
	var y, z, A, B, l, n, o d
	q = m.G0
	e = 16
	b = q - e
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = y
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, u(b))) = z
	f = 8
	t = m.G0
	c = t - e
	m.G0 = c
	A = *D(p.Add(a, u(b)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(A, B)
	Fn29844(m, c+f)
	a = m.M
	l = *D(p.Add(a, v(u(c))+8))
	m.G0 = c + e
	if base.F64_lt(l, d(0)) != 0 {
		g = -1
	} else {
		g = 0
	}
	if base.F64_gt(l, d(0)) != 0 {
		h = 1
	} else {
		h = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	w = *I(p.Add(a, v(u(l0))+4))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	x = *I(p.Add(a, u(l0)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	if base.F64_lt(n, o) != 0 {
		j = -1
	} else {
		j = 0
	}
	if base.F64_gt(n, o) != 0 {
		k = 1
	} else {
		k = j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = k
	m.G0 = b + 16
	return
}
func Fn32936(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, g, o, q, r, s, e, t, w, x, f, h, y i
	var z, A, j, B, C, D, E, F, k, G, H, J, K, L, N, c i
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = Fn32951(m, l)
	a = m.M
	if n != 0 {
		c = d
		goto a
	}
	b = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	r = Fn32970(m, b)
	a = m.M
	s = Fn30039(m, b, o, q, r)
	a = m.M
	if s != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	t = *I(p.Add(a, v(u(l0))+236))
	w = *I(p.Add(a, v(u(l0))+240))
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
	h = *I(p.Add(a, v(u(b))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	A = Fn32971(m, b)
	a = m.M
	j = Fn30039(m, b, y, z, A)
	a = m.M
	B = *I(p.Add(a, v(u(b))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	D = Fn32970(m, b)
	a = m.M
	E = Fn32971(m, b)
	a = m.M
	F = Fn30039(m, b, C, D, E)
	a = m.M
	if j != 0-F {
		c = 0
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	J = *I(p.Add(a, v(u(b))+16))
	K = Fn32973(m, J)
	a = m.M
	L = Fn30036(m, G, H, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	c = base.B2i32(L == -1)
a:
	return c
c:
	f = base.B2i32(e == 1)
	goto b
d:
	f = base.B2i32(e == 0)
	goto b
e:
	return 0
}
func Fn33610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, d, o, g, h, j, b i
	if l1 != -1 {
		c = 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
		f = l + l1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>2)&1073741820)), 0, 4)))
		d = n + f&15*248
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		if 0 < o {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if g == 2 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
				if h == 2 {
					b = c
				} else {
					j = 4
					b = base.B2i32(g == j) | base.B2i32(h == j)
				}
			}
		}
		return b
	}
	return 0
}
func Fn33748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, e, h, k, l, f, c, n, o i
	var q j
	_ = o
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	d = 4
	b = Fn7941(m, l0+d, l1+d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9707120
	e = 12
	h = Fn29669(m, l0+e, l1+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		q = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706800
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = -1
		n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(c)))
		if c < n+c {
		} else {
			Fn9016(m, f+-12)
			a = m.M
		}
		o = Fn8959(m, b)
		a = m.M
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(q)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, u(b))) = 10842356
	*I(p.Add(a, u(l0))) = 10842332
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10842376
	return l0
}
func Fn33762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, e, h, k, l, f, c, n, o i
	var q j
	_ = o
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	d = 4
	b = Fn7938(m, l0+d, l1+d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706820
	e = 12
	h = Fn29669(m, l0+e, l1+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		q = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706780
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = -1
		n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(c)))
		if c < n+c {
		} else {
			Fn9016(m, f+-12)
			a = m.M
		}
		o = Fn8959(m, b)
		a = m.M
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(q)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, u(b))) = 10842496
	*I(p.Add(a, u(l0))) = 10842472
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10842516
	return l0
}
func Fn34034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, d, o, g, h, j, b i
	if l1 != -1 {
		c = 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
		f = l + l1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>2)&1073741820)), 0, 4)))
		d = n + f&15*248
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		if 0 < o {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if g == 2 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
				if h == 2 {
					b = c
				} else {
					j = 4
					b = base.B2i32(g == j) | base.B2i32(h == j)
				}
			}
		}
		return b
	}
	return 0
}
func Fn34215(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if j != 0 {
		goto b
	}
	e = 24
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	Fn34190(m, l2, l0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = c + 16
	goto a
b:
	e = 0
	goto c
d:
	return
}
func Fn34558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, d, o, g, h, j, b i
	if l1 != -1 {
		c = 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
		f = l + l1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>2)&1073741820)), 0, 4)))
		d = n + f&15*248
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		if 0 < o {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if g == 2 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
				if h == 2 {
					b = c
				} else {
					j = 4
					b = base.B2i32(g == j) | base.B2i32(h == j)
				}
			}
		}
		return b
	}
	return 0
}
func Fn34703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, d, o, g, h, j, b i
	if l1 != -1 {
		c = 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
		f = l + l1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>2)&1073741820)), 0, 4)))
		d = n + f&15*248
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		if 0 < o {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if g == 2 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
				if h == 2 {
					b = c
				} else {
					j = 4
					b = base.B2i32(g == j) | base.B2i32(h == j)
				}
			}
		}
		return b
	}
	return 0
}
func Fn35410(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, x, y, b, j, z, A, B, C, g, E, F, G, h, k, H i
	var J, K, l, L, N, O, P, Q, n, R, o, S, q, T, c, U i
	var r, s, t, e i
	var V, W, X, Y, Z, w d
	f = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = Fn29539(m, x)
	a = m.M
	if y != 0 {
		e = f
	} else {
		b = l0 + 8
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
		B = Fn35440(m, b)
		a = m.M
		C = Fn29558(m, z, A, B)
		a = m.M
		if C != 0 {
			e = f
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
			E = *I(p.Add(a, v(u(l0))+196))
			F = *I(p.Add(a, v(u(l0))+200))
			if E|F != 0 {
				h = base.B2i32(g == 1)
			} else {
				G = *I(p.Add(a, v(u(l0))+32))
				if G != 2 {
					h = base.B2i32(g == 0)
				} else {
					h = base.B2i32(g != -1)
				}
			}
			if h == 0 {
				e = f
			} else {
				k = *I(p.Add(a, v(u(b))+4))
				H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
				J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
				K = Fn35441(m, b)
				a = m.M
				l = Fn29558(m, H, J, K)
				a = m.M
				L = *I(p.Add(a, v(u(b))+4))
				N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
				O = Fn35440(m, b)
				a = m.M
				P = Fn35441(m, b)
				a = m.M
				Q = Fn29558(m, N, O, P)
				a = m.M
				if l != 0-Q {
					e = 0
				} else {
					if l != 0 {
						e = 1
					} else {
						n = *I(p.Add(a, v(u(l0))+12))
						R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
						o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
						S = *I(p.Add(a, v(u(b))+4))
						q = Fn29560(m, S)
						a = m.M
						T = m.G0
						c = T - 32
						m.G0 = c
						Fn29647(m, c, R, o, o)
						a = m.M
						U = Fn29648(m, c)
						a = m.M
						if U != 0 {
							t = 0
						} else {
							V = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
							W = *D(p.Add(a, u(c)))
							X = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
							Y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
							Z = *D(p.Add(a, v(u(c))+8))
							w = base.F64_add(V, base.F64_add(base.F64_mul(W, X), base.F64_mul(Y, Z)))
							if base.F64_gt(w, d(0)) != 0 {
								r = 1
							} else {
								r = -1
							}
							if base.F64_eq(w, d(0)) != 0 {
								s = 0
							} else {
								s = r
							}
							t = s
						}
						m.G0 = c + 32
						e = base.B2i32(t == -1)
					}
				}
			}
		}
	}
	return e
}
func Fn35669(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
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
			c = c + 16
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn35804(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, g, o, q, r, s, e, t, w, x, f, h, y i
	var z, A, j, B, C, D, E, F, k, G, H, J, K, L, N, c i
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
	r = Fn35833(m, b)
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
	h = *I(p.Add(a, v(u(b))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	A = Fn35834(m, b)
	a = m.M
	j = Fn30039(m, b, y, z, A)
	a = m.M
	B = *I(p.Add(a, v(u(b))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	D = Fn35833(m, b)
	a = m.M
	E = Fn35834(m, b)
	a = m.M
	F = Fn30039(m, b, C, D, E)
	a = m.M
	if j != 0-F {
		c = 0
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	J = *I(p.Add(a, v(u(b))+16))
	K = Fn30041(m, J)
	a = m.M
	L = Fn30036(m, G, H, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	c = base.B2i32(L == -1)
a:
	return c
c:
	f = base.B2i32(e == 1)
	goto b
d:
	f = base.B2i32(e == 0)
	goto b
e:
	return 0
}
func Fn36009(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if j != 0 {
		goto b
	}
	e = 24
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	Fn36000(m, l2, l0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = c + 16
	goto a
b:
	e = 0
	goto c
d:
	return
}
func Fn36061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, b i
	var z, A, B, C d
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if base.F64_lt(z, A) != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	if base.F64_gt(B, C) != 0 {
		b = c
		goto b
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn36062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, b i
	var z, A, B, C d
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if base.F64_lt(z, A) != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	if base.F64_gt(B, C) != 0 {
		b = c
		goto b
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn36183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k, l j
	c = m.G0
	b = c - 32
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn30550(m, l1, l0, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 32
		return g
	}
a:
	return 0
}
func Fn36185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k, l j
	c = m.G0
	b = c - 32
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn30648(m, l1, l0, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 32
		return g
	}
a:
	return 0
}
func Fn36357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k, l j
	c = m.G0
	b = c - 32
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn30552(m, l1, l0, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 32
		return g
	}
a:
	return 0
}
func Fn36359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k, l j
	c = m.G0
	b = c - 32
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn30589(m, l1, l0, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 32
		return g
	}
a:
	return 0
}
func Fn36599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, j, k, c, d, e, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < u(b+4) {
		goto b
	}
	if l1 != 1 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = g
	d = b
d:
	*I(p.Add(a, u(l0))) = d + 4
	return c
b:
	e = Fn9036(m, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = Fn9317(m, h)
	a = m.M
	k = *I(p.Add(a, u(l0)))
	c = j
	d = k
	goto d
a:
	return 0
}
func Fn36606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, j, k, c, d, e, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < u(b+4) {
		goto b
	}
	if l1 != 1 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = g
	d = b
d:
	*I(p.Add(a, u(l0))) = d + 4
	return c
b:
	e = Fn9036(m, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = Fn9317(m, h)
	a = m.M
	k = *I(p.Add(a, u(l0)))
	c = j
	d = k
	goto d
a:
	return 0
}
func Fn37000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10887952
	*I(p.Add(a, u(l0))) = 9962936
	b = 8
	d = Fn29669(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+4)) = 10887916
	*I(p.Add(a, u(l0))) = 10887892
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10887936
	return l0
}
func Fn37172(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, e, k i
	var d, l, n, o, q j
	f = m.G0
	c = f - 48
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if g != 0 {
	} else {
		h = *I(p.Add(a, u(l0)))
		d = 9221120237041090560
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = d
		*J(p.Add(a, v(u(c))+8)) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
		*J(p.Add(a, v(u(c))+32)) = d
		e = 10841320
		*I(p.Add(a, u(c))) = e
		*I(p.Add(a, v(u(c))+24)) = e
		Fn31838(m, h, c)
		a = m.M
		l = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = l
		n = *J(p.Add(a, v(u(c))+8))
		*J(p.Add(a, v(u(l0))+16)) = n
		o = *J(p.Add(a, v(u(c))+32))
		*J(p.Add(a, v(u(l0))+40)) = o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = q
		k = 1
		*B(p.Add(a, v(u(l0))+56)) = b(k)
	}
	m.G0 = c + 48
	return l0 + 8
}
func Fn37312(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, e, k i
	var d, l, n, o, q j
	f = m.G0
	c = f - 48
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if g != 0 {
	} else {
		h = *I(p.Add(a, u(l0)))
		d = 9221120237041090560
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = d
		*J(p.Add(a, v(u(c))+8)) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
		*J(p.Add(a, v(u(c))+32)) = d
		e = 10841320
		*I(p.Add(a, u(c))) = e
		*I(p.Add(a, v(u(c))+24)) = e
		Fn31838(m, h, c)
		a = m.M
		l = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = l
		n = *J(p.Add(a, v(u(c))+8))
		*J(p.Add(a, v(u(l0))+16)) = n
		o = *J(p.Add(a, v(u(c))+32))
		*J(p.Add(a, v(u(l0))+40)) = o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = q
		k = 1
		*B(p.Add(a, v(u(l0))+56)) = b(k)
	}
	m.G0 = c + 48
	return l0 + 8
}
func Fn37786(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, h, j, c, e, f, g, a i
	d = 0
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if h != 0 {
		a = d
	} else {
		j = i(*B(p.Add(b, u(l0))))
		if j&255 != 70 {
			a = d
		} else {
			c = 1
			e = i(*B(p.Add(b, v(u(l0))+1)))
			if e == 84 {
				a = c
			} else {
				if u((e+-48)&255) < 10 {
					a = c
				} else {
					f = i(*B(p.Add(b, v(u(l0))+3)))
					if f == 84 {
						a = c
					} else {
						if u((f+-48)&255) < 10 {
							a = c
						} else {
							g = i(*B(p.Add(b, v(u(l0))+4)))
							a = base.B2i32(g == 84) | base.B2i32(u((g+-48)&255) < 10)
						}
					}
				}
			}
		}
	}
	return a
}
func Fn37956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10889136
	*I(p.Add(a, u(l0))) = 9962936
	b = 8
	d = Fn29669(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+4)) = 10889100
	*I(p.Add(a, u(l0))) = 10889076
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10889120
	return l0
}
func Fn37991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, h, j, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, D, d, E, F, G, H, J, K, L, N, O, P, e, Q i
	var R, S, T, f, U, V, W i
	c = Fn30711(m, l0, l1, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	if c < 1 {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if j != 70 {
		goto g
	}
	k = 1
	*B(p.Add(a, v(u(l2))+9)) = b(k)
a:
	C = *I(p.Add(a, v(u(l2))+12))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	d = D + -48
	if 22 < u(d) {
		goto c
	}
	if i(1)<<(uint(d)%32)&4194307 == 0 {
		goto c
	}
	E = 1
	*B(p.Add(a, v(u(l2))+9)) = b(E)
h:
	H = i(*B(p.Add(a, v(u(l2))+9)))
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(l2))+12))
	K = Fn37993(m, J, l2)
	a = m.M
	if K != 0 {
		goto i
	}
	L = *I(p.Add(a, v(u(l2))+12))
	N = Fn37994(m, L, l2)
	a = m.M
	if N == 0 {
		goto b
	}
i:
	O = *I(p.Add(a, v(u(l2))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 6, 1))))
	e = P + -48
	if 22 < u(e) {
		goto d
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto d
	}
	Q = 1
	*B(p.Add(a, v(u(l2))+9)) = b(Q)
j:
	T = *I(p.Add(a, v(u(l2))+12))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 7, 1))))
	if f == 70 {
		goto k
	}
	if f != 48 {
		goto l
	}
k:
	U = 1
	*B(p.Add(a, v(u(l2))+9)) = b(U)
b:
	return
f:
	if c != 0 {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	if q != 70 {
		goto n
	}
	r = 1
	*B(p.Add(a, v(u(l2))+9)) = b(r)
o:
	goto a
e:
	return
g:
	l = i(*B(p.Add(a, u(l2))))
	if 245 < u((l+-58)&255) {
		goto p
	}
	n = 48
	*B(p.Add(a, u(l2))) = b(n)
p:
	goto a
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if x != 70 {
		goto q
	}
	y = 1
	*B(p.Add(a, v(u(l2))+9)) = b(y)
r:
	goto a
n:
	s = i(*B(p.Add(a, v(u(l2))+1)))
	if 245 < u((s+-58)&255) {
		goto s
	}
	t = 48
	*B(p.Add(a, v(u(l2))+1)) = b(t)
s:
	goto o
q:
	z = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((z+-58)&255) {
		goto t
	}
	A = 48
	*B(p.Add(a, v(u(l2))+2)) = b(A)
t:
	goto r
c:
	F = i(*B(p.Add(a, v(u(l2))+8)))
	if 247 < u((F+-58)&255) {
		goto u
	}
	G = 50
	*B(p.Add(a, v(u(l2))+8)) = b(G)
u:
	goto h
d:
	R = i(*B(p.Add(a, v(u(l2))+6)))
	if 247 < u((R+-58)&255) {
		goto v
	}
	S = 50
	*B(p.Add(a, v(u(l2))+6)) = b(S)
v:
	goto j
l:
	V = i(*B(p.Add(a, v(u(l2))+7)))
	if 246 < u((V+-58)&255) {
		goto w
	}
	W = 49
	*B(p.Add(a, v(u(l2))+7)) = b(W)
w:
	goto b
}
func Fn38276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g i
	var h, k j
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	c = l2
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	if l3 <= c {
		goto b
	}
	Fn38305(m, l0, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(b))+16))
	c = g + 1
	goto a
b:
	m.G0 = b + 32
	return
c:
	return
}
func Fn38319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, h, j, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, D, d, E, F, G, H, J, K, L, N, O, P, e, Q i
	var R, S, T, f, U, V, W i
	c = Fn32750(m, l0, l1, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	if c < 1 {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if j != 70 {
		goto g
	}
	k = 1
	*B(p.Add(a, v(u(l2))+9)) = b(k)
a:
	C = *I(p.Add(a, v(u(l2))+12))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	d = D + -48
	if 22 < u(d) {
		goto c
	}
	if i(1)<<(uint(d)%32)&4194307 == 0 {
		goto c
	}
	E = 1
	*B(p.Add(a, v(u(l2))+9)) = b(E)
h:
	H = i(*B(p.Add(a, v(u(l2))+9)))
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(l2))+12))
	K = Fn37993(m, J, l2)
	a = m.M
	if K != 0 {
		goto i
	}
	L = *I(p.Add(a, v(u(l2))+12))
	N = Fn37994(m, L, l2)
	a = m.M
	if N == 0 {
		goto b
	}
i:
	O = *I(p.Add(a, v(u(l2))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 6, 1))))
	e = P + -48
	if 22 < u(e) {
		goto d
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto d
	}
	Q = 1
	*B(p.Add(a, v(u(l2))+9)) = b(Q)
j:
	T = *I(p.Add(a, v(u(l2))+12))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 7, 1))))
	if f == 70 {
		goto k
	}
	if f != 48 {
		goto l
	}
k:
	U = 1
	*B(p.Add(a, v(u(l2))+9)) = b(U)
b:
	return
f:
	if c != 0 {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	if q != 70 {
		goto n
	}
	r = 1
	*B(p.Add(a, v(u(l2))+9)) = b(r)
o:
	goto a
e:
	return
g:
	l = i(*B(p.Add(a, u(l2))))
	if 245 < u((l+-58)&255) {
		goto p
	}
	n = 48
	*B(p.Add(a, u(l2))) = b(n)
p:
	goto a
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if x != 70 {
		goto q
	}
	y = 1
	*B(p.Add(a, v(u(l2))+9)) = b(y)
r:
	goto a
n:
	s = i(*B(p.Add(a, v(u(l2))+1)))
	if 245 < u((s+-58)&255) {
		goto s
	}
	t = 48
	*B(p.Add(a, v(u(l2))+1)) = b(t)
s:
	goto o
q:
	z = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((z+-58)&255) {
		goto t
	}
	A = 48
	*B(p.Add(a, v(u(l2))+2)) = b(A)
t:
	goto r
c:
	F = i(*B(p.Add(a, v(u(l2))+8)))
	if 247 < u((F+-58)&255) {
		goto u
	}
	G = 50
	*B(p.Add(a, v(u(l2))+8)) = b(G)
u:
	goto h
d:
	R = i(*B(p.Add(a, v(u(l2))+6)))
	if 247 < u((R+-58)&255) {
		goto v
	}
	S = 50
	*B(p.Add(a, v(u(l2))+6)) = b(S)
v:
	goto j
l:
	V = i(*B(p.Add(a, v(u(l2))+7)))
	if 246 < u((V+-58)&255) {
		goto w
	}
	W = 49
	*B(p.Add(a, v(u(l2))+7)) = b(W)
w:
	goto b
}
func Fn38478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, t, q, b, r, w, c, x, y, z, A, g, n, B, e, C i
	var E, F, G, h, o, H, f, I, K, L, N, k, s i
	var O, P j
	var Q, R, S, T, U, V d
	l = 0
	t = m.G0
	q = 16
	b = t - q
	m.G0 = b
	r = 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l6+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = P
	w = m.G0
	c = w - q
	m.G0 = c
	x = Fn29296(m, l2, l0)
	a = m.M
	if x != 0 {
		g = l
	} else {
		y = Fn30018(m, l2, l1)
		a = m.M
		if y != 0 {
			g = l
		} else {
			z = Fn30018(m, l0, l1)
			a = m.M
			if z != 0 {
				g = l
			} else {
				Q = Fn30095(m, l0, l2, b)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Q
				R = Fn30295(m, l0, l1, b)
				a = m.M
				*D(p.Add(a, u(c))) = R
				A = Fn30049(m, c+8, c)
				a = m.M
				g = A
			}
		}
	}
	m.G0 = c + 16
	n = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	C = Fn29296(m, l5, l0)
	a = m.M
	if C != 0 {
		h = n
	} else {
		E = Fn30018(m, l5, l1)
		a = m.M
		if E != 0 {
			h = n
		} else {
			F = Fn30018(m, l0, l1)
			a = m.M
			if F != 0 {
				h = n
			} else {
				S = Fn30095(m, l0, l5, b)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = S
				T = Fn30295(m, l0, l1, b)
				a = m.M
				*D(p.Add(a, u(e))) = T
				G = Fn30049(m, e+8, e)
				a = m.M
				h = G
			}
		}
	}
	m.G0 = e + 16
	if g*h == -1 {
		s = g
	} else {
		o = 0
		H = m.G0
		f = H - 16
		m.G0 = f
		I = Fn29296(m, l2, l4)
		a = m.M
		if I != 0 {
			k = o
		} else {
			K = Fn29296(m, l2, l5)
			a = m.M
			if K != 0 {
				k = o
			} else {
				L = Fn29296(m, l4, l5)
				a = m.M
				if L != 0 {
					k = o
				} else {
					U = Fn30095(m, l4, l2, b)
					a = m.M
					*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = U
					V = Fn30095(m, l4, l5, b)
					a = m.M
					*D(p.Add(a, u(f))) = V
					N = Fn30049(m, f+8, f)
					a = m.M
					k = N
				}
			}
		}
		m.G0 = f + 16
		s = k
	}
	m.G0 = b + 16
	return base.B2i32(s == -1)
}
func Fn38479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, t, q, b, r, w, c, x, y, z, A, g, n, B, e, C i
	var E, F, G, h, o, H, f, I, K, L, N, k, s i
	var O, P j
	var Q, R, S, T, U, V d
	l = 0
	t = m.G0
	q = 16
	b = t - q
	m.G0 = b
	r = 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l6+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = P
	w = m.G0
	c = w - q
	m.G0 = c
	x = Fn29296(m, l2, l0)
	a = m.M
	if x != 0 {
		g = l
	} else {
		y = Fn30018(m, l2, l1)
		a = m.M
		if y != 0 {
			g = l
		} else {
			z = Fn30018(m, l0, l1)
			a = m.M
			if z != 0 {
				g = l
			} else {
				Q = Fn30095(m, l0, l2, b)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Q
				R = Fn30295(m, l0, l1, b)
				a = m.M
				*D(p.Add(a, u(c))) = R
				A = Fn30049(m, c+8, c)
				a = m.M
				g = A
			}
		}
	}
	m.G0 = c + 16
	n = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	C = Fn29296(m, l5, l0)
	a = m.M
	if C != 0 {
		h = n
	} else {
		E = Fn30018(m, l5, l1)
		a = m.M
		if E != 0 {
			h = n
		} else {
			F = Fn30018(m, l0, l1)
			a = m.M
			if F != 0 {
				h = n
			} else {
				S = Fn30095(m, l0, l5, b)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = S
				T = Fn30295(m, l0, l1, b)
				a = m.M
				*D(p.Add(a, u(e))) = T
				G = Fn30049(m, e+8, e)
				a = m.M
				h = G
			}
		}
	}
	m.G0 = e + 16
	if g*h == -1 {
		s = g
	} else {
		o = 0
		H = m.G0
		f = H - 16
		m.G0 = f
		I = Fn30018(m, l2, l4)
		a = m.M
		if I != 0 {
			k = o
		} else {
			K = Fn29296(m, l2, l5)
			a = m.M
			if K != 0 {
				k = o
			} else {
				L = Fn30294(m, l4, l5)
				a = m.M
				if L != 0 {
					k = o
				} else {
					U = Fn38482(m, l4, l2, b)
					a = m.M
					*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = U
					V = Fn38482(m, l4, l5, b)
					a = m.M
					*D(p.Add(a, u(f))) = V
					N = Fn30049(m, f+8, f)
					a = m.M
					k = N
				}
			}
		}
		m.G0 = f + 16
		s = k
	}
	m.G0 = b + 16
	return base.B2i32(s == -1)
}
func Fn38482(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var e, c, a i
	var f, g, h, j, k d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, v(u(a))+24)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, v(u(a))+16)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, v(u(a))+8)) = j
	Fn30096(m, a+40, a+32, a+24, a+16, a+8, l2)
	b = m.M
	k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8)))
	m.G0 = a + c
	return k
}
func Fn38590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g i
	var h, k j
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	c = l2
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	if l3 <= c {
		goto b
	}
	Fn38615(m, l0, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(b))+16))
	c = g + 1
	goto a
b:
	m.G0 = b + 32
	return
c:
	return
}
func Fn40152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, af, C, E, ag, ah, ai, aj, h, ak, F, G, al, am, an d
	var ao, k, ap, aq, e, ar, H, I, as, at, au, av, l, aw, K, L d
	var ax, ay, az, aA, n, aB, N, O, aC, aD, aE, aF, o, aG, P, Q d
	var aH, aI, aJ, aK, q, g, r, aL, aM, aN, s, aO, T, f d
	var aP, t, U, aQ, aR, w, V, aS, aT, x, W, aU, aV, y, X, aW i
	var aX, z, Y, aY, aZ, A, Z, a0, aa, ac, ad, R, B, S i
	var ae, ab j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	aP = m.G0
	t = aP - 16
	m.G0 = t
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto i
	}
	if u(U) < 1044816030 {
		h = d(1)
		goto b
	}
	af = Fn11982(m, c, d(0))
	a = m.M
	h = af
b:
	m.G0 = t + 16
	aR = m.G0
	w = aR - 16
	m.G0 = w
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto j
	}
	if u(V) < 1045430272 {
		k = b
		goto c
	}
	ak = Fn11985(m, b, d(0), 0)
	a = m.M
	k = ak
c:
	m.G0 = w + 16
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = base.F64_sub(ap, aq)
	aT = m.G0
	x = aT - 16
	m.G0 = x
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto k
	}
	if u(W) < 1044816030 {
		l = d(1)
		goto d
	}
	ar = Fn11982(m, e, d(0))
	a = m.M
	l = ar
d:
	m.G0 = x + 16
	aV = m.G0
	y = aV - 16
	m.G0 = y
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto l
	}
	if u(X) < 1044816030 {
		n = d(1)
		goto e
	}
	aw = Fn11982(m, b, d(0))
	a = m.M
	n = aw
e:
	m.G0 = y + 16
	aX = m.G0
	z = aX - 16
	m.G0 = z
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto m
	}
	if u(Y) < 1045430272 {
		o = c
		goto f
	}
	aB = Fn11985(m, c, d(0), 0)
	a = m.M
	o = aB
f:
	m.G0 = z + 16
	aZ = m.G0
	A = aZ - 16
	m.G0 = A
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto n
	}
	if u(Z) < 1045430272 {
		q = e
		goto g
	}
	aG = Fn11985(m, e, d(0), 0)
	a = m.M
	q = aG
g:
	m.G0 = A + 16
	g = base.F64_mul(h, q)
	r = base.F64_sub(base.F64_mul(n, o), base.F64_mul(l, base.F64_mul(k, h)))
	if base.F64_eq(r, r)&base.F64_eq(g, g) != 0 {
		goto o
	}
	f = base.F64_add(g, r)
a:
	*D(p.Add(a, u(l0))) = f
	return
i:
	if !(u(U) < 2146435072) {
		h = base.F64_sub(c, c)
		goto b
	}
	aQ = Fn11984(m, c, t)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	E = *D(p.Add(a, u(t)))
	switch aQ & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	ag = Fn11982(m, E, C)
	a = m.M
	h = ag
	goto b
r:
	aj = Fn11985(m, E, C, 1)
	a = m.M
	h = aj
	goto b
q:
	ai = Fn11982(m, E, C)
	a = m.M
	h = base.F64_neg(ai)
	goto b
p:
	ah = Fn11985(m, E, C, 1)
	a = m.M
	h = base.F64_neg(ah)
	goto b
j:
	if !(u(V) < 2146435072) {
		k = base.F64_sub(b, b)
		goto c
	}
	aS = Fn11984(m, b, w)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	G = *D(p.Add(a, u(w)))
	switch aS & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	al = Fn11985(m, G, F, 1)
	a = m.M
	k = al
	goto c
u:
	ao = Fn11982(m, G, F)
	a = m.M
	k = base.F64_neg(ao)
	goto c
t:
	an = Fn11985(m, G, F, 1)
	a = m.M
	k = base.F64_neg(an)
	goto c
s:
	am = Fn11982(m, G, F)
	a = m.M
	k = am
	goto c
k:
	if !(u(W) < 2146435072) {
		l = base.F64_sub(e, e)
		goto d
	}
	aU = Fn11984(m, e, x)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	I = *D(p.Add(a, u(x)))
	switch aU & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	as = Fn11982(m, I, H)
	a = m.M
	l = as
	goto d
x:
	av = Fn11985(m, I, H, 1)
	a = m.M
	l = av
	goto d
w:
	au = Fn11982(m, I, H)
	a = m.M
	l = base.F64_neg(au)
	goto d
v:
	at = Fn11985(m, I, H, 1)
	a = m.M
	l = base.F64_neg(at)
	goto d
l:
	if !(u(X) < 2146435072) {
		n = base.F64_sub(b, b)
		goto e
	}
	aW = Fn11984(m, b, y)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	L = *D(p.Add(a, u(y)))
	switch aW & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	ax = Fn11982(m, L, K)
	a = m.M
	n = ax
	goto e
A:
	aA = Fn11985(m, L, K, 1)
	a = m.M
	n = aA
	goto e
z:
	az = Fn11982(m, L, K)
	a = m.M
	n = base.F64_neg(az)
	goto e
y:
	ay = Fn11985(m, L, K, 1)
	a = m.M
	n = base.F64_neg(ay)
	goto e
m:
	if !(u(Y) < 2146435072) {
		o = base.F64_sub(c, c)
		goto f
	}
	aY = Fn11984(m, c, z)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	O = *D(p.Add(a, u(z)))
	switch aY & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	aC = Fn11985(m, O, N, 1)
	a = m.M
	o = aC
	goto f
D:
	aF = Fn11982(m, O, N)
	a = m.M
	o = base.F64_neg(aF)
	goto f
C:
	aE = Fn11985(m, O, N, 1)
	a = m.M
	o = base.F64_neg(aE)
	goto f
B:
	aD = Fn11982(m, O, N)
	a = m.M
	o = aD
	goto f
n:
	if !(u(Z) < 2146435072) {
		q = base.F64_sub(e, e)
		goto g
	}
	a0 = Fn11984(m, e, A)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	Q = *D(p.Add(a, u(A)))
	switch a0 & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	aH = Fn11985(m, Q, P, 1)
	a = m.M
	q = aH
	goto g
G:
	aK = Fn11982(m, Q, P)
	a = m.M
	q = base.F64_neg(aK)
	goto g
F:
	aJ = Fn11985(m, Q, P, 1)
	a = m.M
	q = base.F64_neg(aJ)
	goto g
E:
	aI = Fn11982(m, Q, P)
	a = m.M
	q = aI
	goto g
o:
	ae = base.I64_reinterpret_f64(r)
	aa = base.I32_wrap_i64(j(v(ae) >> 32))
	ac = base.I32_wrap_i64(ae)
	if aa+-1072693248|ac == 0 {
		aL = Fn11980(m, g)
		a = m.M
		f = aL
		goto a
	}
	ad = i(u(aa)>>30) & 2
	ab = base.I64_reinterpret_f64(g)
	R = ad | base.I32_wrap_i64(j(v(ab)>>63))
	B = base.I32_wrap_i64(j(v(ab)>>32)) & 2147483647
	if B|base.I32_wrap_i64(ab) != 0 {
		goto H
	}
	switch R {
	default:
		T = g
	case 2:
		goto I
	case 3:
		goto J
	}
h:
	f = T
	goto a
H:
	S = aa & 2147483647
	if S|ac != 0 {
		goto K
	}
	f = base.F64_copysign(d(1.5707963267948966), g)
	goto a
J:
	f = d(-3.141592653589793)
	goto a
I:
	f = d(3.141592653589793)
	goto a
K:
	if S != 2146435072 {
		goto L
	}
	if B == 2146435072 {
		aM = *D(p.Add(a, base.MemoryEA(m, v(u(R<<3)), 9826144, 8)))
		f = aM
		goto a
	}
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(R<<3)), 9826176, 8)))
	T = aO
	goto h
L:
	if B == 2146435072 {
		goto M
	}
	if u(B) <= u(S+67108864) {
		goto N
	}
M:
	f = base.F64_copysign(d(1.5707963267948966), g)
	goto a
N:
	if ad == 0 {
		goto O
	}
	if u(B+67108864) < u(S) {
		s = d(0)
		goto P
	}
O:
	aN = Fn11980(m, base.F64_abs(base.F64_div(g, r)))
	a = m.M
	s = aN
P:
	switch R {
	default:
		T = s
		goto h
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
	}
	f = base.F64_add(base.F64_add(s, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
R:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(s, d(-1.2246467991473532e-16)))
	goto a
Q:
	f = base.F64_neg(s)
	goto a
}
func Fn40317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10890480
	*I(p.Add(a, u(l0))) = 9962936
	b = 8
	d = Fn29669(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+4)) = 10890444
	*I(p.Add(a, u(l0))) = 10890420
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10890464
	return l0
}
func Fn40341(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, j, k, l, n, o, c, e, q, r i
	var b, f, g d
	Fn40303(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn40340(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = d(0)
	c = 0
	e = n
b:
	if e != 0 {
		goto c
	}
	return b
a:
	return d(0)
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = Fn40335(m, l0, q+c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_gt(f, b) != 0 {
		goto d
	}
	g = b
e:
	b = g
	c = c + 20
	e = e + -1
	goto b
d:
	g = f
	goto e
}
func Fn40559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10890952
	*I(p.Add(a, u(l0))) = 9962936
	b = 8
	d = Fn29669(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+4)) = 10890916
	*I(p.Add(a, u(l0))) = 10890892
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10890936
	return l0
}
func Fn40739(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var e, c, a i
	var f, g, h, j, k d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, v(u(a))+24)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, v(u(a))+16)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, v(u(a))+8)) = j
	Fn30096(m, a+40, a+32, a+24, a+16, a+8, l2)
	b = m.M
	k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8)))
	m.G0 = a + c
	return k
}
func Fn41281(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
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
			c = c + 16
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn41311(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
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
			c = c + 16
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn41388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, P, Q, e, h, R i
	var S, T, U, V, W, X, Y, Z, aa, f, y, j, k, z, ab, A i
	var ac, B, g, C, ad, E, F, G, ae, af, H, ag, ah, J, ai, aj i
	var K, ak, L i
	var al, am, N, O d
	l = 44
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto d
	}
	e = base.B2i32(n < o)
a:
	if e != 0 {
		return 1
	}
	h = 0
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, u(c)))
	if R != S {
		f = h
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if T != U {
		f = h
		goto b
	}
	V = *I(p.Add(a, v(u(b))+8))
	W = *I(p.Add(a, v(u(c))+8))
	if V != W {
		f = h
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if X != Y {
		f = h
		goto b
	}
	Z = *I(p.Add(a, v(u(b))+4))
	aa = *I(p.Add(a, v(u(c))+4))
	f = base.B2i32(Z == aa)
b:
	if f != 0 {
		goto e
	}
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if q != r {
		e = base.B2i32(q < r)
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s != t {
		e = base.B2i32(s < t)
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w != x {
		e = base.B2i32(w < x)
		goto a
	}
	P = *I(p.Add(a, v(u(b))+12))
	Q = *I(p.Add(a, v(u(c))+12))
	e = base.B2i32(P < Q)
	goto a
e:
	y = 64
	j = l0 + y
	k = l1 + y
	z = 0
	al = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(al, am)), d(50)) == z {
		A = z
		goto f
	}
	ab = Fn29690(m, j, k)
	a = m.M
	A = ab
f:
	if A == 0 {
		goto c
	}
	ac = m.G0
	B = 32
	g = ac - B
	m.G0 = g
	C = g + 16
	Fn29839(m, l0, C)
	a = m.M
	Fn29839(m, l1, g)
	a = m.M
	ad = Fn29840(m, C, g)
	a = m.M
	m.G0 = g + B
	if ad == 0 {
		goto c
	}
	E = 40
	F = l1 + E
	G = l0 + E
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	if ae != af {
		goto g
	}
	H = 18367781
	ag = Fn33039(m, H, G)
	a = m.M
	ah = Fn33039(m, H, F)
	a = m.M
	K = base.B2i32(ag < ah)
h:
	return K
c:
	N = *D(p.Add(a, v(u(j))+16))
	O = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(N, O)), d(50)) == 0 {
		goto i
	}
	ak = Fn29607(m, j, k)
	a = m.M
	L = ak
j:
	return L
g:
	J = 18367782
	ai = Fn33040(m, J, G)
	a = m.M
	aj = Fn33040(m, J, F)
	a = m.M
	K = base.B2i32(ai < aj)
	goto h
i:
	L = base.F64_lt(N, O)
	goto j
}
func Fn41489(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if j != 0 {
		goto b
	}
	e = 24
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	Fn41480(m, l2, l0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = c + 16
	goto a
b:
	e = 0
	goto c
d:
	return
}
func Fn41525(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if j != 0 {
		goto b
	}
	e = 24
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	Fn41053(m, l2, l0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = c + 16
	goto a
b:
	e = 0
	goto c
d:
	return
}
func Fn41662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, j, k, f, g, l, b, n, o, q, r, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = c - d
	if d <= c {
		h = e
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	f = j + k*44
	g = *I(p.Add(a, v(u(l1))+8))
	if -1 < g {
		goto b
	}
	b = f + 4
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	h = e + q + -1
a:
	return h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	b = l + g*24
	goto c
d:
	return 0
}
func Fn41751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, j, k, f, g, l, b, n, o, q, r, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = c - d
	if d <= c {
		h = e
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	f = j + k*44
	g = *I(p.Add(a, v(u(l1))+8))
	if -1 < g {
		goto b
	}
	b = f + 4
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	h = e + q + -1
a:
	return h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	b = l + g*24
	goto c
d:
	return 0
}
func Fn41835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, b, g, h, d, k, l, n, o, q, e i
	var r j
	_, _, _ = h, o, q
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	c = 4
	b = l0 + c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	e = 12
	h = Fn7941(m, l0+e, l1+e)
	a = m.M
	d = 20
	k = Fn29669(m, l0+d, l1+d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		r = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
		o = Fn8971(m, l0+12)
		a = m.M
		q = Fn8959(m, b)
		a = m.M
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(r)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, u(b))) = 10891884
	*I(p.Add(a, u(l0))) = 10891860
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10891904
	return l0
}
func Fn41921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, e, h, k, l, f, c, n, o i
	var q j
	_ = o
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	d = 4
	b = Fn7941(m, l0+d, l1+d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10892444
	e = 12
	h = Fn29669(m, l0+e, l1+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		q = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706800
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = -1
		n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(c)))
		if c < n+c {
		} else {
			Fn9016(m, f+-12)
			a = m.M
		}
		o = Fn8959(m, b)
		a = m.M
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(q)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, u(b))) = 10892408
	*I(p.Add(a, u(l0))) = 10892384
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10892428
	return l0
}
func Fn41933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10892660
	*I(p.Add(a, u(l0))) = 9962936
	b = 8
	d = Fn29669(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+4)) = 10892624
	*I(p.Add(a, u(l0))) = 10892600
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10892644
	return l0
}
func Fn41979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, d, f, g, h, k, l i
	var n j
	_, _ = k, l
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	c = 4
	b = Fn41833(m, l0+c, l1+c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10894216
	d = 20
	f = Fn29669(m, l0+d, l1+d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
		k = Fn8971(m, b+8)
		a = m.M
		l = Fn8959(m, b)
		a = m.M
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, u(b))) = 10894180
	*I(p.Add(a, u(l0))) = 10894156
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10894200
	return l0
}
func Fn42076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, C, g, n, E, F, o, q, G, H, I, K, c, b, L, r d
	var s, N, O, P, Q, e, R, t, w, S, T, U, V, f, W d
	var X, h, x, Y, Z, k, y, aa, ab, l, z, ac i
	var A j
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	C = *D(p.Add(a, v(u(l0))+296))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = base.F64_sub(base.F64_add(B, C), g)
	if base.F64_gt(base.F64_abs(n), d(1e-10)) == 0 {
		A = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = A
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = A
		return
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	X = m.G0
	h = X - 16
	m.G0 = h
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(x) {
		if u(x) < 2146435072 {
			Y = Fn11984(m, g, h)
			a = m.M
			o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			q = *D(p.Add(a, u(h)))
			switch Y & 3 {
			default:
				G = Fn11982(m, q, o)
				a = m.M
				c = G
			case 1:
				H = Fn11985(m, q, o, 1)
				a = m.M
				c = base.F64_neg(H)
			case 2:
				I = Fn11982(m, q, o)
				a = m.M
				c = base.F64_neg(I)
			case 3:
				K = Fn11985(m, q, o, 1)
				a = m.M
				c = K
			}
		} else {
			c = base.F64_sub(g, g)
		}
	} else {
		if u(x) < 1044816030 {
			c = d(1)
		} else {
			F = Fn11982(m, g, d(0))
			a = m.M
			c = F
		}
	}
	m.G0 = h + 16
	b = base.F64_div(base.F64_mul(E, c), n)
	Z = m.G0
	k = Z - 16
	m.G0 = k
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(y) {
		if u(y) < 2146435072 {
			aa = Fn11984(m, b, k)
			a = m.M
			r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			s = *D(p.Add(a, u(k)))
			switch aa & 3 {
			default:
				N = Fn11985(m, s, r, 1)
				a = m.M
				e = N
			case 1:
				O = Fn11982(m, s, r)
				a = m.M
				e = O
			case 2:
				P = Fn11985(m, s, r, 1)
				a = m.M
				e = base.F64_neg(P)
			case 3:
				Q = Fn11982(m, s, r)
				a = m.M
				e = base.F64_neg(Q)
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(y) < 1045430272 {
			e = b
		} else {
			L = Fn11985(m, b, d(0), 0)
			a = m.M
			e = L
		}
	}
	m.G0 = k + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(n, e)
	ab = m.G0
	l = ab - 16
	m.G0 = l
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(z) {
		if u(z) < 2146435072 {
			ac = Fn11984(m, b, l)
			a = m.M
			t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			w = *D(p.Add(a, u(l)))
			switch ac & 3 {
			default:
				S = Fn11982(m, w, t)
				a = m.M
				f = S
			case 1:
				T = Fn11985(m, w, t, 1)
				a = m.M
				f = base.F64_neg(T)
			case 2:
				U = Fn11982(m, w, t)
				a = m.M
				f = base.F64_neg(U)
			case 3:
				V = Fn11985(m, w, t, 1)
				a = m.M
				f = V
			}
		} else {
			f = base.F64_sub(b, b)
		}
	} else {
		if u(z) < 1044816030 {
			f = d(1)
		} else {
			R = Fn11982(m, b, d(0))
			a = m.M
			f = R
		}
	}
	m.G0 = l + 16
	W = *D(p.Add(a, v(u(l0))+304))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(W, base.F64_mul(n, f))
	return
}
func Fn42702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = 4615926724536045307
		*J(p.Add(a, v(u(b))+296)) = 4606047860668847969
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10955952
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 312)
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
func Fn42709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = 4616688259913394788
		*J(p.Add(a, v(u(b))+296)) = 4607182418800017408
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10956564
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 312)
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
func Fn42714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = 4607182418800017408
		*J(p.Add(a, v(u(b))+296)) = 4611686018427387904
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10957072
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 312)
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
func Fn42721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = 4602678819172646912
		*J(p.Add(a, v(u(b))+296)) = 4609434218613702656
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10957680
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 312)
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
func Fn42921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = 4608605889606969728
		*J(p.Add(a, v(u(b))+296)) = 4605975682916830378
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10975528
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 312)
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
func Fn42979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, d, f, g, h, k, l i
	var n j
	_, _ = k, l
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	c = 4
	b = Fn41833(m, l0+c, l1+c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10980936
	d = 20
	f = Fn29669(m, l0+d, l1+d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
		k = Fn8971(m, b+8)
		a = m.M
		l = Fn8959(m, b)
		a = m.M
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, u(b))) = 10980900
	*I(p.Add(a, u(l0))) = 10980876
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10980920
	return l0
}
func Fn42989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, d, f, g, h, k, l i
	var n j
	_, _ = k, l
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	c = 4
	b = Fn41833(m, l0+c, l1+c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10981192
	d = 20
	f = Fn29669(m, l0+d, l1+d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
		k = Fn8971(m, b+8)
		a = m.M
		l = Fn8959(m, b)
		a = m.M
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, u(b))) = 10981156
	*I(p.Add(a, u(l0))) = 10981132
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10981176
	return l0
}
func Fn43567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, z, n, A, d, b, C, e, D, o, E, q, f, g, h i
	var r, s, t, w, x, j, k, l i
	_, _ = z, D
	if l0 == l1 {
		l = l0
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	z = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	n = l2
d:
	A = *I(p.Add(a, v(u(l2))+4))
	if c < 0 {
		goto e
	}
	d = c
f:
	b = l0
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	o = e
i:
	if o != d {
		goto j
	}
	E = *I(p.Add(a, v(u(b))+8))
	if e < 0 {
		goto k
	}
	q = b + 8
l:
	f = 0
	if d == f {
		j = f
		goto b
	}
	g = q
	h = n
	r = d
m:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s != t {
		goto n
	}
	w = 1
	x = r + -1
	if x != 0 {
		g = g + w
		h = h + w
		r = x
		goto m
	}
	j = f
b:
	if j == 0 {
		l = b
		goto a
	}
j:
	k = *I(p.Add(a, v(u(b))+4))
	if k != l1 {
		b = k
		goto g
	}
	l = k
a:
	return l
c:
	n = y
	goto d
e:
	d = A
	goto f
h:
	o = C
	goto i
k:
	q = E
	goto l
n:
	j = s - t
	goto b
}
func Fn43692(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+16))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn43740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, d, g, h, b, l, n, o, q, r, s i
	var t, c j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	f = *I(p.Add(a, v(u(l0))+v(k[176])))
	if f < 0 {
		d = e
	} else {
		d = l0 + 4604
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+h*36)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 432, 4)))
	if l != 2 {
		t = *J(p.Add(a, v(u(b))+344))
		c = t
	} else {
		n = *I(p.Add(a, v(u(b))+384))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		q = *I(p.Add(a, v(u(b))+336))
		r = *I(p.Add(a, v(u(b))+364))
		c = base.I64_extend_i32_s(o + q - r)
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
	Fn43627(m, b+280, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return
	}
	return
}
func Fn43832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn43917(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, k, l, n i
	var e, o j
	f = m.G0
	b = Fn9012(m, 16)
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
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 16)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn44076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, l, n, o, q, r, s, c i
	var t, w j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))))
	if e&64 != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14164, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	m.T0[g].(func(*base.Module, i))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	l = 0
	n = *I(p.Add(a, v(u(l0))+192))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	if n != o {
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6328, 8)))
	*J(p.Add(a, v(u(l1))+v(k[177]))) = t
	return 0
a:
	return 0
c:
	if l1 == 0 {
		c = l
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+216))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 8)))
	r = Fn45647(m, l1, w)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
d:
	return c
}
func Fn44417(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if c == 0 {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))))
		if d != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 11147356
	b = *I(p.Add(a, v(u(l0))+160))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+164)) = b
		e = *I(p.Add(a, v(u(l0))+168))
		Fn9018(m, b, e-b)
		a = m.M
	}
	return l0
}
func Fn44635(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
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
	*I(p.Add(a, u(l0))) = 11010248
	d = i(*S(p.Add(a, v(u(l0))+103)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+92))
		f = *I(p.Add(a, v(u(l0))+100))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn44675(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn44676(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn44677(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn44678(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn44679(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn44680(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn44799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, e, q, h, d, l, n, x, r, y, z, o, A, C, f i
	var D, g, E, F, s i
	var G, H, K, L, N, O, t j
	w = m.G0
	c = w - 16
	m.G0 = c
	if l1 != 0 {
		goto a
	}
	s = 0
b:
	m.G0 = c + 16
	return s
a:
	e = l0 + 488
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = l0 + 492
	if q == h {
		goto c
	}
	d = q
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = *I(p.Add(a, u(d)))
	if n == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l
e:
	if l == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
f:
	*J(p.Add(a, u(d))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, x)
	a = m.M
	Fn9018(m, d, 12)
	a = m.M
	r = *I(p.Add(a, u(e)))
	if r != h {
		d = r
		goto d
	}
c:
	*I(p.Add(a, u(e))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = 18777
	G = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = G
	y = Fn44798(m, l0, l1, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	o = l0 + 104
	H = 0
	A = m.G0
	C = 16
	f = A - C
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l2
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(16), 8))), v(H))
	D = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	if g != 0 {
		goto h
	}
i:
	E = Fn9091(m, f, 0)
	a = m.M
	if E != 0 {
		goto i
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	t = K*1000000 + L
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = t
	m.G0 = f + 16
	s = y
	goto b
g:
	return 0
h:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6326, 1))) = b(F)
	N = *J(p.Add(a, v(u(g))+v(k[178])))
	O = *J(p.Add(a, v(u(g))+v(k[179])))
	t = N*1000000 + O
	goto j
}
func Fn44800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, e, q, h, d, l, n, x, r, y, z, o, A, C, f i
	var D, g, E, F, s i
	var G, H, K, L, N, O, t j
	w = m.G0
	c = w - 16
	m.G0 = c
	if l1 != 0 {
		goto a
	}
	s = 0
b:
	m.G0 = c + 16
	return s
a:
	e = l0 + 500
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = l0 + 504
	if q == h {
		goto c
	}
	d = q
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = *I(p.Add(a, u(d)))
	if n == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l
e:
	if l == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
f:
	*J(p.Add(a, u(d))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, x)
	a = m.M
	Fn9018(m, d, 12)
	a = m.M
	r = *I(p.Add(a, u(e)))
	if r != h {
		d = r
		goto d
	}
c:
	*I(p.Add(a, u(e))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = 18778
	G = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = G
	y = Fn44798(m, l0, l1, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	o = l0 + 128
	H = 0
	A = m.G0
	C = 16
	f = A - C
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l2
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(16), 8))), v(H))
	D = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	if g != 0 {
		goto h
	}
i:
	E = Fn9091(m, f, 0)
	a = m.M
	if E != 0 {
		goto i
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	t = K*1000000 + L
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = t
	m.G0 = f + 16
	s = y
	goto b
g:
	return 0
h:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6326, 1))) = b(F)
	N = *J(p.Add(a, v(u(g))+v(k[178])))
	O = *J(p.Add(a, v(u(g))+v(k[179])))
	t = N*1000000 + O
	goto j
}
func Fn44850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != 0 {
	} else {
		b = 0
		e = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(b), base.Ui32(i(1))))
		if e == b {
		} else {
			for {
				c = Fn9143(m)
				a = m.M
				if c != 0 {
					f = m.G1
					*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = c
				} else {
				}
				g = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
				if g != 0 {
					continue
				}
				break
				break
			}
		}
	}
	h = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, l1, h, i(1120))
	j = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, l2, j, i(1120))
	k = *I(p.Add(a, v(u(l0))+8))
	if k != 0 {
	} else {
		l = 0
		base.AtomicStore32_8(m, l0, i(12), l)
	}
	return
}
func Fn44879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn44910(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	_ = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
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
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	}
	g = *I(p.Add(a, v(u(l0))+40))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, h)
		a = m.M
	}
	return l0
}
func Fn44944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn45067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, f, o, g, c, q, d, r, h, s, j, l, t, w, x i
	var y i
	_ = r
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8260, 1))) = b(e)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l0 + 8
	o = *I(p.Add(a, v(u(l0))+4))
	if o < e {
		goto a
	}
	g = f
b:
	c = g
c:
	q = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, v(u(l0))+4))
	r = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	h = f
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d < 0 {
		goto f
	}
	j = d
g:
	l = base.B2i32(c != h+j<<2)
	if l == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = Fn44036(m, t, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	if w == 0 {
		c = c + 4
		goto c
	}
h:
	y = 1
	*B(p.Add(a, v(u(l1))+v(k[180]))) = b(y)
	return l
a:
	g = n
	goto b
d:
	h = q
	goto e
f:
	j = s
	goto g
i:
	return 0
}
func Fn45181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn45214(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+16))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn45400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn45591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn45610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn45634(m *base.Module, l0 int32) {
	a := m.M
	var n, o, q, c, r, e, f, s, g, d, t, w, h, x, j, y i
	var l i
	_ = r
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12912, 4)))
	if n == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12960, 4)))
		if o != 0 {
		} else {
			q = *I(p.Add(a, v(u(l0))+v(k[181])))
			c = *I(p.Add(a, v(u(l0))+v(k[182])))
			r = base.B2i32(c < 0)
			if c < 0 {
				e = q
			} else {
				e = c
			}
			if e == 0 {
			} else {
				f = l0 + 8272
				s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[183]))), 0, 4)))
				if c < 0 {
					g = s
				} else {
					g = f
				}
				d = g
				for {
					t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					w = 0
					*B(p.Add(a, base.MemoryEA(m, v(u(t)), 14973, 1))) = b(w)
					h = d + 4
					x = *I(p.Add(a, v(u(l0))+v(k[183])))
					if c < 0 {
						j = x
					} else {
						j = f
					}
					y = *I(p.Add(a, v(u(l0))+v(k[181])))
					if c < 0 {
						l = y
					} else {
						l = c
					}
					if h != j+l<<2 {
						d = h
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
func Fn45664(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, d, j, l, e, f, n i
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6915, 1))))
	if -1 < g {
		d = 0
		*B(p.Add(a, v(u(l0))+v(k[184]))) = b(d)
		*B(p.Add(a, v(u(l0))+v(k[185]))) = b(d)
	} else {
		h = *I(p.Add(a, v(u(l0))+v(k[185])))
		c = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(c)
		*I(p.Add(a, v(u(l0))+v(k[186]))) = c
	}
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6927, 1))))
	if -1 < j {
		f = 0
		*B(p.Add(a, v(u(l0))+v(k[187]))) = b(f)
		*B(p.Add(a, v(u(l0))+v(k[188]))) = b(f)
	} else {
		l = *I(p.Add(a, v(u(l0))+v(k[188])))
		e = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(e)
		*I(p.Add(a, v(u(l0))+v(k[189]))) = e
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6928, 1))) = b(n)
	return
}
func Fn46005(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, e, h, j, k, g, l, b, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		b = c
		goto a
	}
	d = c
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	g = d + 4
	if g != f {
		d = g
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	b = l
a:
	if b == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, n-b)
	a = m.M
e:
	return l0
d:
	return 0
}
func Fn46207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46208(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46209(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46210(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46212(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46213(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46214(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46216(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46217(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46218(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46220(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn49447(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46221(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46223(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46224(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46225(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46227(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn49799(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46228(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46230(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46231(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46232(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46234(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46235(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46236(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46238(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46239(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46240(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46238(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46242(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46240(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46244(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn50244(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46245(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46247(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46248(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46249(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46251(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46252(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46253(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46255(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46256(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46257(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46259(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46260(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46261(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46262(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46263(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46264(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46265(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, k, d, e, c, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	Fn46267(m, l0, (h-j)>>2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	if d == e {
		goto b
	}
	c = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = Fn46268(m, l, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	Fn46269(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn46322(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, l1, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn46320(m, base.I32_wrap_i64(l3))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, l1, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 228, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 224, 4)))
	m.T0[r].(func(*base.Module, i, j))(m, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	w = Fn47021(m, t, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
}
func Fn46404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, l, aF, aG, z, n, aH, Z, e, c, b, f, aa, ab, ac, A i
	var ad, ae, af, aI, C, o, ag, D, q, E, r, aJ, ah, F, G, s i
	var H, K, t, aK, ai, aj, L, d, g, ak, N, al, O, P, am, aL i
	var an, k, w, x, Q, ao, aM, R, ap, T, aN, aq, V, aO, ar, y i
	var as, at, W, au, av, aw, X i
	var aP, ax, ay, az, aA, Y, aB, aC, aD, h j
	aE = m.G0
	l = aE - 16
	m.G0 = l
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if aG < 0 {
		goto m
	}
	z = l0
n:
	n = l + 12
	aH = m.G0
	Z = aH - 16
	e = z
o:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if c == 9 {
		goto d
	}
	if c == 32 {
		goto d
	}
	if c == 0 {
		goto p
	}
	b = e + 65535
	f = Z + 12
	if c != 45 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = -1
	aa = e + 1
	if aa == b {
		y = f
		goto c
	}
	A = aa
	ad = 8
	ae = 368547758
	af = 92233720
r:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	C = aI
	o = A
	ag = ad
	D = ae
	q = af
s:
	if C&255 != 48 {
		goto t
	}
	E = o
u:
	r = E + 1
	if r != b {
		goto v
	}
	W = 0
	au = b
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = au
	if c == 45 {
		goto x
	}
	aD = base.I64_extend_i32_u(W)
y:
	h = aD
a:
	av = 1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if u(aw+-1) < 4294967294 {
		X = av
		goto e
	}
	if -1 < h {
		goto z
	}
	if aw == 0 {
		X = av
		goto e
	}
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = h
	X = 0
e:
	m.G0 = l + 16
	return X
m:
	z = aF
	goto n
f:
	W = as
	au = at
	goto w
b:
	*I(p.Add(a, u(n))) = 34
	if c == 45 {
		goto A
	}
	aC = -1
B:
	h = aC
	goto a
g:
	h = aB
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 33
	aB = 0
	goto g
p:
	y = Z + 12
	goto c
d:
	e = e + 1
	goto o
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	ab = i(*B(p.Add(a, u(e))))
	if ab != 43 {
		C = ab
		o = e
		ag = 15
		D = 737095516
		q = 184467440
		goto s
	}
	ac = e + 1
	if ac == b {
		y = f
		goto c
	}
	A = ac
	ad = 15
	ae = 737095516
	af = 184467440
	goto r
h:
	if u(b) < u(G) {
		goto C
	}
	H = G
D:
	if s == H {
		d = F
		g = s
		goto E
	}
	K = F
	t = s
F:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ai = (aK + -48) & 255
	if 9 < u(ai) {
		as = K
		at = t
		goto f
	}
	aj = K*10 + ai
	L = t + 1
	if L != H {
		K = aj
		t = L
		goto F
	}
	d = aj
	g = L
E:
	if g == b {
		as = d
		at = g
		goto f
	}
	ak = g + 9
	if u(b) < u(ak) {
		goto G
	}
	N = ak
H:
	al = 0
	O = al
	P = al
I:
	am = g + O
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	an = (aL + -48) & 255
	if 9 < u(an) {
		Q = am
		ao = P
		goto J
	}
	k = P*10 + an
	w = O + 1
	x = g + w
	if x != N {
		O = w
		P = k
		goto I
	}
	if N != b {
		goto K
	}
	if w == 9 {
		goto i
	}
	Q = x
	ao = k
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = Q
	aP = j(*U(p.Add(a, base.MemoryEA(m, v(u((Q-g)<<2)), 14720672, 4))))
	ax = aP*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(ao)
	if c == 45 {
		goto L
	}
	ay = ax
M:
	h = ay
	goto a
t:
	ah = C + -48
	if 9 < u(ah&255) {
		y = f
		goto c
	}
	F = ah & 255
	G = o + 9
	s = o + 1
	goto h
N:
	F = 0
	G = E + 10
	s = r
	goto h
v:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aJ == 48 {
		E = r
		goto u
	}
	goto N
C:
	H = b
	goto D
G:
	N = b
	goto H
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = T
	Y = base.I64_extend_i32_u(k)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(R)&255
	if c != 45 {
		aB = Y
		goto g
	}
	if 9223372036854775808 < v(Y) {
		goto b
	}
	h = 0 - Y
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = x
	az = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(k)
	if c == 45 {
		goto O
	}
	aA = az
P:
	h = aA
	goto a
K:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	R = aM + -48
	if 9 < u(R&255) {
		goto i
	}
	ap = g + w
	T = ap + 1
	if T == b {
		goto j
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aq = aN + -48
	if 9 < u(aq&255) {
		goto j
	}
	V = ap + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = V
	if V == b {
		goto Q
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if u((aO+-48)&255) < 10 {
		goto b
	}
	if u(d) <= u(q) {
		goto k
	}
	goto b
L:
	ay = 0 - ax
	goto M
k:
	ar = aq + R*10
	if d != q {
		goto l
	}
	if u(D) < u(k) {
		goto b
	}
	if k != D {
		goto l
	}
	if u(ag) < u(ar&255) {
		goto b
	}
l:
	h = base.I64_extend_i32_u(k)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(ar)&255
	goto a
Q:
	if u(q) < u(d) {
		goto b
	}
	goto k
O:
	aA = 0 - az
	goto P
A:
	aC = j(-9223372036854775807 - 1)
	goto B
x:
	aD = base.I64_extend_i32_s(0 - W)
	goto y
}
func Fn46556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, c, k, d, e, f, l, n, o, q i
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA32(m, u(l1), 4, 8)))
	j = *I(p.Add(a, u(l1)))
	c = i(*S(p.Add(a, base.MemoryEA32(m, u(l1), 11, 12))))
	k = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = l1
c:
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = d
	if c < 0 {
		goto d
	}
	e = c
e:
	f = Fn46673(m, b+12, d+e, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA32(m, u(n), 32, 36)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return f
b:
	d = j
	goto c
d:
	e = h
	goto e
a:
	return 0
}
func Fn46620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn25398(m, l2, k)
	b = m.M
	if l&255 != 0 {
		n = l
		goto e
	}
	w = Fn25398(m, l2+12, a+28)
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
	q = Fn25398(m, k, l2)
	b = m.M
	if q&255 != 0 {
		r = q
		goto g
	}
	x = Fn25398(m, a+28, l2+12)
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
func Fn46645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn46774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, t, b, w, c, j, x, y, z, k, d, e, f, l, n, o i
	var q, r, g, s i
	h = 0
	t = m.G0
	b = Fn9478(m, l1)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < h {
		goto c
	}
	j = c
d:
	if b != j {
		s = h
		goto a
	}
	if b != -1 {
		goto e
	}
	Fn12959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return s
c:
	j = w
	goto d
e:
	z = *I(p.Add(a, u(l0)))
	if c < 0 {
		goto g
	}
	k = l0
h:
	d = 0
	if b == d {
		g = d
		goto b
	}
	e = k
	f = l1
	l = b
i:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if n != o {
		goto j
	}
	q = 1
	r = l + -1
	if r != 0 {
		e = e + q
		f = f + q
		l = r
		goto i
	}
	g = d
b:
	s = base.B2i32(g == 0)
	goto a
f:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	return 0
g:
	k = z
	goto h
j:
	g = n - o
	goto b
}
func Fn47151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47300(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47301(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, d, n, t, w, k, f, c, g, G, H, x, y, z, h, e i
	var A, K, L, l, N, C, O, P, Q, D, E i
	var o, q, R, S, r, s j
	F = m.G0
	d = F - 16
	m.G0 = d
	n = l1 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if t != 0 {
		goto d
	}
	h = n
	e = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if A != 0 {
		D = A
		E = 0
		goto e
	}
	Fn47308(m, d, l1, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	l = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = L
	*I(p.Add(a, u(e))) = l
	N = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if C == 0 {
		goto g
	}
	*I(p.Add(a, u(l1))) = C
g:
	O = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, O, l)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = P + 1
	Q = *I(p.Add(a, u(d)))
	D = Q
	E = 1
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(E)
	*I(p.Add(a, u(l0))) = D
	m.G0 = d + 16
	return
d:
	w = l2 + 12
	f = n
	g = t
	k = f
	c = g
b:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(o) < v(q) {
		goto c
	}
	if v(q) < v(o) {
		r = o
		s = q
		goto h
	}
	G = Fn25398(m, w, c+28)
	a = m.M
	if base.I32_extend8_s(G) < 0 {
		goto c
	}
	R = *J(p.Add(a, v(u(l2))+32))
	S = *J(p.Add(a, v(u(c))+48))
	r = R
	s = S
h:
	if v(s) < v(r) {
		goto i
	}
	if v(r) < v(s) {
		h = c
		e = k
		goto a
	}
	H = Fn25398(m, c+28, w)
	a = m.M
	if -1 < base.I32_extend8_s(H) {
		h = c
		e = k
		goto a
	}
i:
	x = c + 4
	y = *I(p.Add(a, v(u(c))+4))
	if y != 0 {
		f = x
		g = y
		k = f
		c = g
		goto b
	}
	h = c
	e = x
	goto a
j:
	h = c
	e = c
	goto a
c:
	z = *I(p.Add(a, u(c)))
	if z != 0 {
		f = c
		g = z
		k = f
		c = g
		goto b
	}
	goto j
f:
	return
}
func Fn47190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47324(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47325(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47343(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47344(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47362(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47363(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47381(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47382(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47400(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47401(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47419(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47420(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47438(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47439(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47457(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47458(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47476(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47477(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c i
	var l, n j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = l0 + 8
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if e < 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	c = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	return 0
}
func Fn47331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c i
	var l, n j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = l0 + 8
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if e < 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	c = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	return 0
}
func Fn47350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c i
	var l, n j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = l0 + 8
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if e < 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	c = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	return 0
}
func Fn47407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 53687092 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*80, 1040)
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
func Fn47426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c i
	var l, n j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = l0 + 8
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if e < 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	c = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	return 0
}
func Fn47483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47773(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47774(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47799(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47800(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, n, o, d, q, g, r, s, t, h, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = Fn47782(m, l1, c+12, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		h = f
		j = 0
		goto b
	}
	Fn47783(m, c, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	*I(p.Add(a, u(e))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = g
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, r, d)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	t = *I(p.Add(a, u(c)))
	h = t
	j = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
	*I(p.Add(a, u(l0))) = h
	m.G0 = c + 16
	return
a:
	return
}
func Fn47768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 59652324 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*72, 1040)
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
func Fn47804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn47968(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027720
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+60))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, g)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, j)
		a = m.M
	}
	return l0
}
func Fn48404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn48420(m *base.Module, l0 int32) {
	a := m.M
	var d, l, n, o, q, j, e, r, s, t, w, k, f, x, y, b i
	var z, g, A, B, C, D, E, F, G, H, J, K, L, N, O, P i
	var c, Q, h, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11045408
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	if d == 0 {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn48407(m, l)
		a = m.M
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn48407(m, n)
		a = m.M
		o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < o {
		} else {
			q = *I(p.Add(a, v(u(d))+16))
			Fn9058(m, q)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+312)) = 11021644
	j = l0 + 328
	e = *I(p.Add(a, v(u(l0))+332))
	if e == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn46572(m, j, r)
		a = m.M
		s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn46572(m, j, s)
		a = m.M
		t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
		if -1 < t {
		} else {
			w = *I(p.Add(a, v(u(e))+16))
			Fn9058(m, w)
			a = m.M
		}
		Fn9018(m, e, 28)
		a = m.M
	}
	k = l0 + 316
	f = *I(p.Add(a, v(u(l0))+320))
	if f == 0 {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		Fn46564(m, k, x)
		a = m.M
		y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn46564(m, k, y)
		a = m.M
		Fn46582(m, f+16)
		a = m.M
		Fn9018(m, f, 40)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11045540
	b = l0 + 160
	z = m.G0
	g = z - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l0 + 296
	Fn23093(m, g+12)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+284, A)
	a = m.M
	B = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+272, B)
	a = m.M
	C = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+260, C)
	a = m.M
	D = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+248, D)
	a = m.M
	E = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+236, E)
	a = m.M
	F = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+224, F)
	a = m.M
	G = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+212, G)
	a = m.M
	H = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+200, H)
	a = m.M
	J = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < J {
	} else {
		K = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, K)
		a = m.M
	}
	L = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < L {
	} else {
		N = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, N)
		a = m.M
	}
	O = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < O {
	} else {
		P = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, P)
		a = m.M
	}
	m.G0 = g + 16
	c = l0 + 8
	Q = m.G0
	h = Q - 16
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l0 + 144
	Fn23093(m, h+12)
	a = m.M
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+132, R)
	a = m.M
	T = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+120, T)
	a = m.M
	U = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+108, U)
	a = m.M
	V = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+96, V)
	a = m.M
	W = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+84, W)
	a = m.M
	X = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+72, X)
	a = m.M
	Y = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+60, Y)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+48, Z)
	a = m.M
	aa = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < aa {
	} else {
		ab = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, ab)
		a = m.M
	}
	ac = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ac {
	} else {
		ad = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, ad)
		a = m.M
	}
	ae = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < ae {
	} else {
		af = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, af)
		a = m.M
	}
	m.G0 = h + 16
	Fn9018(m, l0, 356)
	a = m.M
	return
}
func Fn48851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn50858(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 280)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11085076
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(152))
	return a
}
func Fn50861(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 280)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11085184
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(152))
	return a
}
func Fn51154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, j, e, f, k, c, l, n, o, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if j == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	l = Fn51155(m, k, e, f, c, c, c)
	a = m.M
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	n = Fn51157(m, d+16, e, f, b+4, b+3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		g = 0
		goto d
	}
a:
	g = 1
d:
	m.G0 = b + 16
	return g
c:
	return 0
}
func Fn51250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, d, e, l, n, f, g, o, q i
	var r, h, s j
	c = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(k)
	d = 12
	e = l1 + d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = l
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	*I(p.Add(a, u(e))) = c
	h = 0
	*J(p.Add(a, v(u(l1))+4)) = h
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(n)
	f = 28
	g = l1 + f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = o
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = s
	*J(p.Add(a, v(u(l1))+20)) = h
	*I(p.Add(a, u(g))) = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(q)
	return l0
}
func Fn51886(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, h, j, l, n, d, o i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18389928, 4)))
	*I(p.Add(a, k[190])) = f + -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == e {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		*I(p.Add(a, u(c))) = g + -1
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, 0, 18389943, 1))))
	if -1 < h {
		n = 0
		*B(p.Add(a, k[191])) = b(n)
		d = 18389932
	} else {
		j = 0
		*I(p.Add(a, k[192])) = j
		l = *I(p.Add(a, k[193]))
		d = l
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(o)
	return
}
func Fn51896(m *base.Module, l0 int32) {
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
	g = 8
	c = n
d:
	q = *I(p.Add(a, v(u(l0))+12))
	h = g + q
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
	g = 8 - b
	c = i(u(e+f)>>(uint(f)%32)) + e
	goto d
a:
	return
e:
	j = c
	goto f
}
func Fn51938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, j, g, e, k, h, c, l, n, o, q, r, s, t, w i
	var x, y, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	j = base.B2i32(f == d)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = *I(p.Add(a, v(u(l1))+16))
	k = base.B2i32(g == e)
	h = j & k
	if f == d {
		b = h
		goto a
	}
	if g == e {
		b = h
		goto a
	}
	c = 0
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, u(l1)))
	if l != n {
		b = c
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l1))+4))
	if o != q {
		b = c
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l1))+8))
	if r != s {
		b = c
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, v(u(l1))+12))
	if t != w {
		b = c
		goto a
	}
	x = Fn51939(m, d, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = base.B2i32(x == 0)
a:
	return b
b:
	return 0
}
func Fn51983(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var c, d, e, f, g, h, i, k, l, n, b j
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	default:
		b = 0
	}
k:
	return b
j:
	n = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))))
	b = n
	goto k
i:
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4))))
	return l
h:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	return k
g:
	i = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	return i
f:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	return h
e:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	return g
d:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	return f
c:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	return e
b:
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))))
	return d
a:
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	return c
}
func Fn51987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, g, h, j, k, c, d, l i
	base.MemoryCopy(m, l0+40, l4+48, i(104))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 360, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = base.I64_extend_i32_u(g)
	j = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < j {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+12))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = c
c:
	Fn51989(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
b:
	d = 0
	*B(p.Add(a, v(u(l0))+23)) = b(d)
	*B(p.Add(a, v(u(l0))+12)) = b(d)
	goto c
}
func Fn52024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, k, f, g, e, l, h, n, j i
	b = 8
	c = 9
	d = base.I32_div_s(l0+b, c)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = base.I32_div_s(k+b, c)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = base.I32_div_s(g+b, c)
	if l0 < g {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if l < f+d {
		} else {
			if d <= e {
			} else {
				h = (d - e) << 2
				if h == 0 {
				} else {
					n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					j = 2
					base.MemoryFill(m, n+f<<(uint(j)%32)+e<<(uint(j)%32), i(0), h)
				}
			}
			*I(p.Add(a, v(u(l1))+4)) = l0
		}
	}
	return
}
func Fn52079(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, e, j, f, g i
	_ = j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch b + -3 {
	case 0:
		d = 0
		e = 22526
		goto a
	default:
	case 2:
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+84))
	if h != 0 {
		goto c
	}
	c = 22528
d:
	d = 22529
	e = c
a:
	*I(p.Add(a, v(u(l0))+92)) = d
	*I(p.Add(a, v(u(l0))+88)) = e
b:
	j = base.B2i32(b == 2)
	if b == 2 {
		goto e
	}
	f = 20
f:
	*I(p.Add(a, v(u(l0))+52)) = l0 + f
	if b == 2 {
		goto g
	}
	g = 16
h:
	*I(p.Add(a, v(u(l0))+48)) = l0 + g
	return
c:
	c = 22527
	goto d
e:
	f = 44
	goto f
g:
	g = 40
	goto h
}
func Fn52188(m *base.Module) {
	a := m.M
	var h, b, c, e, f, d, j, k, g i
	h = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18399588, 4)))
	if b == h {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if c == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if c == e {
				g = c
			} else {
				f = e
				for {
					d = f + -8
					j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					Fn9058(m, j)
					a = m.M
					if d != c {
						f = d
						continue
					}
					break
					break
				}
				k = *I(p.Add(a, u(b)))
				g = k
			}
			*I(p.Add(a, v(u(b))+4)) = c
			Fn9058(m, g)
			a = m.M
		}
		Fn9018(m, b, 16)
		a = m.M
	}
	return
}
func Fn52346(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, s, g, t, h, O, j, P, w, Q, k, R, x, T, b, U i
	var c, y, z, A, l, B, C, d, D, n, V, o, W, E, X, q i
	var Y, F, Z, e, aa, f, G, H, J, r, K, L i
	_, _, _, _ = P, R, W, Y
	N = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18401016, 4)))
	if s == N {
		goto a
	}
	g = s
	t = 18401016
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	w = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	x = l0
h:
	T = *I(p.Add(a, v(u(l0))+4))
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
	y = c
n:
	z = Fn9463(m, w, x, y)
	a = m.M
	if z != 0 {
		l = z
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	A = 1
p:
	l = A
b:
	B = 0
	C = base.I32_extend8_s(base.B2i32(B < l) - base.B2i32(l < B))
	if C < 0 {
		goto q
	}
	d = g
r:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		g = D
		t = d
		goto d
	}
	if d == 18401016 {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l0)))
	o = i(*S(p.Add(a, v(u(l0))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	E = l0
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	F = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l0))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	G = f
B:
	H = Fn9463(m, E, F, G)
	a = m.M
	if H != 0 {
		r = H
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	J = 1
D:
	r = J
c:
	K = 0
	if -1 < base.I32_extend8_s(base.B2i32(K < r)-base.B2i32(r < K)) {
		L = d
		goto E
	}
a:
	L = 18401016
E:
	return L
e:
	w = O
	goto f
g:
	x = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	y = b
	goto n
o:
	A = -1
	goto p
q:
	d = t
	goto r
s:
	E = V
	goto t
u:
	F = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	G = e
	goto B
C:
	J = -1
	goto D
}
func Fn52475(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, s, g, t, h, O, j, P, w, Q, k, R, x, T, b, U i
	var c, y, z, A, l, B, C, d, D, n, V, o, W, E, X, q i
	var Y, F, Z, e, aa, f, G, H, J, r, K, L i
	_, _, _, _ = P, R, W, Y
	N = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18402848, 4)))
	if s == N {
		goto a
	}
	g = s
	t = 18402848
d:
	h = g + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	P = base.B2i32(j < 0)
	if j < 0 {
		goto e
	}
	w = h
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	x = l0
h:
	T = *I(p.Add(a, v(u(l0))+4))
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
	y = c
n:
	z = Fn9463(m, w, x, y)
	a = m.M
	if z != 0 {
		l = z
		goto b
	}
	if c == b {
		l = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	A = 1
p:
	l = A
b:
	B = 0
	C = base.I32_extend8_s(base.B2i32(B < l) - base.B2i32(l < B))
	if C < 0 {
		goto q
	}
	d = g
r:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		g = D
		t = d
		goto d
	}
	if d == 18402848 {
		goto a
	}
	n = d + 16
	V = *I(p.Add(a, u(l0)))
	o = i(*S(p.Add(a, v(u(l0))+11)))
	W = base.B2i32(o < 0)
	if o < 0 {
		goto s
	}
	E = l0
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	F = n
v:
	Z = *I(p.Add(a, v(u(n))+4))
	if q < 0 {
		goto w
	}
	e = q
x:
	aa = *I(p.Add(a, v(u(l0))+4))
	if o < 0 {
		goto y
	}
	f = o
z:
	if u(e) < u(f) {
		goto A
	}
	G = f
B:
	H = Fn9463(m, E, F, G)
	a = m.M
	if H != 0 {
		r = H
		goto c
	}
	if f == e {
		r = 0
		goto c
	}
	if u(f) < u(e) {
		goto C
	}
	J = 1
D:
	r = J
c:
	K = 0
	if -1 < base.I32_extend8_s(base.B2i32(K < r)-base.B2i32(r < K)) {
		L = d
		goto E
	}
a:
	L = 18402848
E:
	return L
e:
	w = O
	goto f
g:
	x = Q
	goto h
i:
	b = T
	goto j
k:
	c = U
	goto l
m:
	y = b
	goto n
o:
	A = -1
	goto p
q:
	d = t
	goto r
s:
	E = V
	goto t
u:
	F = X
	goto v
w:
	e = Z
	goto x
y:
	f = aa
	goto z
A:
	G = e
	goto B
C:
	J = -1
	goto D
}
func Fn52544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn52546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn52611(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn52612(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn52613(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn52614(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn52615(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn52616(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+24))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn52740(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, k, l, n i
	var e, o j
	f = m.G0
	b = Fn9012(m, 16)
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
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 16)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn52742(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n i
	b = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+16))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return l0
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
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
func Fn52767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, g, x, y, h, z, A, j, k, l, n, o, d, C, q i
	var r, e, s, t, f i
	w = m.G0
	c = w - 16
	m.G0 = c
d:
	g = Fn52766(m, l1, c+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		f = g
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = Fn65781(m, y, c+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if u(h) < 4294967177 {
		goto e
	}
	f = 2
b:
	m.G0 = c + 16
	return f
c:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(t)
	f = t
	goto b
a:
	return 0
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if j != -1 {
		s = j
		goto f
	}
	k = 0
	l = *I(p.Add(a, v(u(l1))+8))
	n = *I(p.Add(a, v(u(l1))+12))
	if l == n {
		e = k
		goto g
	}
	o = k
	d = l
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	q = C + o
	r = d + 12
	if r != n {
		o = q
		d = r
		goto h
	}
	e = q
g:
	*I(p.Add(a, v(u(l1))+16)) = e
	s = e
f:
	Fn24207(m, s+A, l1+4, l1+20)
	a = m.M
	if h != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn52823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var A, W, h, C, D, j, X, k, E, F, l, Y, n, G, H, J i
	var o, Z, K, e, a, c, aa, q, x, ab, L, N, O, y, z, r i
	var f, g, s, P, ac, Q, t, ad, ae, R, w, af, S, ag, T, U i
	var ah, ai, V i
	A = 0
	if l2&3 == A {
		goto e
	}
	if l3 == 0 {
		goto e
	}
	W = i(*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if W != 47 {
		goto g
	}
	f = l2
	g = l3
b:
	s = f
	P = g
h:
	ac = i(*B(p.Add(d, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ac != 47 {
		goto i
	}
	t = s
j:
	if t != 0 {
		goto k
	}
	ad = Fn52824(m, l0, l1, l2, l3, l4)
	d = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	return ad
k:
	R = t - l2
	w = Fn52824(m, l0, l1, l2, R, l4)
	d = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	S = l0 + l1
	if u(S) <= u(w) {
		V = w
		goto l
	}
	ag = 46
	*B(p.Add(d, base.MemoryEA(m, v(u(w)), 0, 1))) = b(ag)
	T = 1
	U = w + T
	ah = Fn52824(m, U, S-U, t+T, l3+(R^-1), l4)
	d = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	V = ah
l:
	return V
d:
	t = 0
	goto j
a:
	if e == 0 {
		goto d
	}
	aa = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if aa == 47 {
		z = a
		r = c
		goto f
	}
	if u(c) < 4 {
		z = a
		r = c
		goto f
	}
	q = a
	x = c
m:
	ab = *I(p.Add(d, base.MemoryEA(m, v(u(q)), 0, 4)))
	L = ab ^ 791621423
	N = -2139062144
	if (16843008-L|L)&N != N {
		f = q
		g = x
		goto b
	}
	O = q + 4
	y = x + -4
	if 3 < u(y) {
		q = O
		x = y
		goto m
	}
	z = O
	r = y
f:
	if r == 0 {
		goto d
	}
	f = z
	g = r
	goto b
e:
	e = base.B2i32(l3 != A)
	a = l2
	c = l3
	goto a
g:
	h = l3 + -1
	C = 0
	D = base.B2i32(h != C)
	j = l2 + 1
	if j&3 == C {
		e = D
		a = j
		c = h
		goto a
	}
	if h == 0 {
		e = D
		a = j
		c = h
		goto a
	}
	X = i(*B(p.Add(d, base.MemoryEA(m, v(u(j)), 0, 1))))
	if X == 47 {
		f = j
		g = h
		goto b
	}
	k = l3 + -2
	E = 0
	F = base.B2i32(k != E)
	l = l2 + 2
	if l&3 == E {
		e = F
		a = l
		c = k
		goto a
	}
	if k == 0 {
		e = F
		a = l
		c = k
		goto a
	}
	Y = i(*B(p.Add(d, base.MemoryEA(m, v(u(l)), 0, 1))))
	if Y == 47 {
		f = l
		g = k
		goto b
	}
	n = l3 + -3
	G = 0
	H = base.B2i32(n != G)
	J = 3
	o = l2 + J
	if o&J == G {
		e = H
		a = o
		c = n
		goto a
	}
	if n == 0 {
		e = H
		a = o
		c = n
		goto a
	}
	Z = i(*B(p.Add(d, base.MemoryEA(m, v(u(o)), 0, 1))))
	if Z == 47 {
		f = o
		g = n
		goto b
	}
	K = l3 + -4
	e = base.B2i32(K != 0)
	a = l2 + 4
	c = K
	goto a
i:
	Q = P + -1
	if Q != 0 {
		s = s + 1
		P = Q
		goto h
	}
	goto d
c:
	return 0
}
func Fn52896(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var d, e, f, c, b, g, h, l, n, o, q, r i
	var s j
	_ = q
	d = Fn52895(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 10 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 8)))
	if v(l1) <= v(s) {
		goto c
	}
	*J(p.Add(a, v(u(c))+288)) = l1
c:
	b = *I(p.Add(a, v(u(c))+284))
	g = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(g))
	h = base.AtomicLoad32_8u(m, b, i(28))
	if h != 1 {
		goto b
	}
	l = 0
	base.AtomicStore32_8(m, b, i(28), l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn57688(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[194])) = r + 1
b:
	return d
a:
	return 0
}
func Fn53156(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, j, c, k, d, l, f, a, g, h i
	_ = k
	b = 0
	j = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(e, base.MemoryEA(m, v(u(l0)), 11, 1))))
	k = base.B2i32(c < b)
	if c < b {
		goto c
	}
	d = c
d:
	if d == 0 {
		return 3
	}
	l = *I(p.Add(e, u(l0)))
	if c < b {
		goto e
	}
	f = l0
f:
	a = b
g:
	g = i(*B(p.Add(e, base.MemoryEA(m, v(u(f+a)), 0, 1))))
	if g == 47 {
		goto a
	}
	if g == 92 {
		goto a
	}
	h = a + 1
	if d != h {
		a = h
		goto g
	}
b:
	return 2
c:
	d = j
	goto d
e:
	f = l
	goto f
a:
	if d == a {
		goto b
	}
	if a == -1 {
		goto b
	}
	return base.B2i32(a != 0)
}
func Fn53194(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, l, f, b, c, g, h, n, o, q, r, j, k i
	d = 37
	e = Fn9470(m, l0, d)
	a = m.M
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if l == d {
		goto a
	}
	f = 0
b:
	if f != 0 {
		return 338
	}
	b = 14862384
	c = 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, h, l0, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q == 0 {
		k = c
		goto f
	}
d:
	j = c + 1
	if j != 337 {
		b = b + 24
		c = j
		goto c
	}
	k = 339
f:
	return k
a:
	f = e
	goto b
e:
	return 0
}
func Fn53240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn53316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	c = 24
	d = 65280
	e = 8
	if u(b<<(uint(c)%32)|b&d<<(uint(e)%32)|(i(u(b)>>(uint(e)%32))&d|i(u(b)>>(uint(c)%32)))) <= u(l1) {
		goto b
	}
	Fn58989(m, 366747, 509650, 1246)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = Fn53481(m, l0, l1+1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Fn57541(m, l2+8, j, 4, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(l0))+88))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = l
		return g
	}
a:
	return 0
}
func Fn53748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, d, e, k, b, c, f, l, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	j = *I(p.Add(a, v(u(l0))+224))
	if u(h) < u(j) {
		goto a
	}
	d = 224
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4)))
	if e == 0 {
		return 0
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	b = k
	c = e + -1
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = base.B2i32(u(f) <= u(l1)) & base.B2i32(u(l1) < u(f+l*264))
	if g != 0 {
		goto d
	}
	if c != 0 {
		b = b + 12
		c = c + -1
		goto c
	}
d:
	return g
a:
	d = 228
	goto b
}
func Fn53821(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, k, n, o, e, f, c, g i
	var q, l, r j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	q = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(h)+40) <= v(q) {
		e = d
		f = h
		goto a
	}
	k = Fn59052(m, l0, 40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	e = k
	f = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 40
	c = e + f
	g = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	l = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c, i(8), 8))), v(l))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c, i(24), 8))), v(l))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(g)
	r = 281479271677952
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c, i(32), 8))), v(r))
	return c
b:
	return 0
}
func Fn53866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, c, h, j, k, l, n, o, q i
	_, _ = f, o
	d = m.G0
	b = d - 32
	m.G0 = b
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	f = Fn9386(m, l0, 44963, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	if c == 0 {
		goto b
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4)))))
	j = *I(p.Add(a, v(u(l1))+52))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	l = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	*I(p.Add(a, u(b))) = h - base.B2i32(n == l)
	o = Fn9386(m, l0, 9330960, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn53928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn53929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, h, k, n, D, o, l, e, c, f, E, q, F, r, G, s i
	var t, j, g, w, x, d, H, K, L, N, y, O, P, z, A i
	C = m.G0
	h = C - 16
	m.G0 = h
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	j = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	x = 1
	d = Fn54030(m, l1, x, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = L
	*I(p.Add(a, u(g))) = d
	N = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if y == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	O = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, O, d)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = P + 1
	z = d
	A = x
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = h + 16
	return
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = Fn9471(m, o, q)
	a = m.M
	if -1 < F {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	j = c
	g = c
	goto a
h:
	j = c
	g = s
	goto a
g:
	G = Fn9471(m, q, o)
	a = m.M
	if -1 < G {
		j = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn54011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, h, j, k, l, c, d i
	_ = f
	e = m.G0
	a = e - 224
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l1
	f = Fn9423(m, a+16, 193, 50724, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 1500, 4)))
	j = Fn46533(m, l0, 4, 534672, a+16, 0, h, 2, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 35
		goto b
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l != 0 {
		goto c
	}
	c = 35
d:
	d = c
b:
	m.G0 = a + 224
	return d
a:
	return 0
c:
	c = 10
	goto d
}
func Fn54371(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	b := m.M
	var l, n i
	var a, c, d, e, f, g, h, k j
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 184, 4)))
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 56, 8)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	k = 8
	if v(l2) <= v(a<<(uint(c)%64)|a&d<<(uint(e)%64)|(a&f<<(uint(g)%64)|a&h<<(uint(k)%64))|(j(v(a)>>(uint(k)%64))&h|j(v(a)>>(uint(g)%64))&f|(j(v(a)>>(uint(e)%64))&d|j(v(a)>>(uint(c)%64))))) {
		goto a
	}
	Fn57718(m, l0, l1, l2, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn55065(m *base.Module) {
	a := m.M
	var d, b, e, f, g, h, j, c, l, n, o, q i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	if b == d {
		goto b
	}
	e = Fn55066(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9058(m, e)
	a = m.M
	g = 0
	*I(p.Add(a, k[196])) = g
	Fn57691(m, 18408976)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	if c == j {
		goto c
	}
	l = Fn55029(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	o = 0
	*I(p.Add(a, k[195])) = o
	Fn57691(m, 18408952)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn55160(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, o, q, e, r, f, s, c, g, h, t, j, w, k i
	var b i
	d = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if l != 0 {
		b = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+28))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 33, 1))))
	if q&32 != 0 {
		b = d
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+64))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 364, 4)))
	if f == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	c = s
	g = f
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	if t == 0 {
		goto d
	}
	j = 1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 136, 1))))
	if w != j {
		b = j
		goto a
	}
d:
	k = g + -1
	if k != 0 {
		c = c + 4
		g = k
		goto c
	}
b:
	b = 0
a:
	return b
}
func Fn55169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if d == 0 {
		goto b
	}
	Fn58989(m, 203901, 503434, 508)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, v(u(l0))+120)) = l1
	Fn55164(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(l0))+96)))
	if h != 1 {
		b = 10
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+112))
	k = Fn55167(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
d:
	return b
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
func Fn55184(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, e, h, c, f, j, d, k i
	g = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto c
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	Fn9058(m, d)
	a = m.M
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = g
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
func Fn55532(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, j, c, d, b, k, e i
	f = m.G0
	Fn55740(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn57691(m, l0+56)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 24
c:
	d = l0 + c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	Fn9018(m, b, k-b)
	a = m.M
d:
	e = c + -12
	if e != 0 {
		c = e
		goto c
	}
	return l0
b:
	m.ExcPending = 0
	m.G0 = f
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
func Fn55565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn55707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, j, k, l, n, o, q, r i
	d = m.G0
	b = d - 144
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	base.MemoryCopy(m, b+8, l1+24, i(136))
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 2))) = h(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = Fn55708(m, e, j, b+8, l, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	m.G0 = b + 144
	return q
}
func Fn55870(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e i
	if l0 != 0 {
		b = Fn9055(m, 92)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
		if b != 0 {
			base.MemoryFill(m, b, i(0), i(92))
			return 0
		}
		e = m.G4
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 48
		return 1
	}
	c = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 28
	return 1
}
func Fn55883(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e i
	if l0 != 0 {
		b = Fn9055(m, 92)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
		if b != 0 {
			base.MemoryFill(m, b, i(0), i(92))
			return 0
		}
		e = m.G4
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 48
		return 1
	}
	c = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 28
	return 1
}
func Fn56053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, r, s, f, e, t, w, g, x, h, d, c, y, z i
	var A, C, k, D, E, F, G, H, l, K, L, N i
	var O, P j
	Fn56006(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 1))))
	if o != 1 {
		goto c
	}
	q = Fn52918(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, v(u(l0))+536)) = b(s)
	g = q
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(x) <= u(l1) {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = h + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = z
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = P
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = A
	C = i(*B(p.Add(a, v(u(l0))+624)))
	if C != 0 {
		goto f
	}
	k = 0
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+k<<5)), 8, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = E
	F = *I(p.Add(a, v(u(l0))+504))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 1))))
	if G&1 != 0 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	l = H + i(u(l1)>>3)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	L = K & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(l))) = b(L)
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(N)
h:
	*I(p.Add(a, v(u(l0))+576)) = l1
e:
	return g
a:
	return 0
c:
	f = *I(p.Add(a, v(u(l0))+8))
	if f == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if e == 0 {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 2104, 8)))
	*J(p.Add(a, v(u(e))+2104)) = O + 1
b:
	t = Fn52914(m, l0, l2, 1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = t
	goto d
f:
	k = l1
	goto g
}
func Fn56622(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	b := m.M
	var l, n i
	var a, c, d, e, f, g, h, k j
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 184, 4)))
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 56, 8)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	k = 8
	if v(l2) <= v(a<<(uint(c)%64)|a&d<<(uint(e)%64)|(a&f<<(uint(g)%64)|a&h<<(uint(k)%64))|(j(v(a)>>(uint(k)%64))&h|j(v(a)>>(uint(g)%64))&f|(j(v(a)>>(uint(e)%64))&d|j(v(a)>>(uint(c)%64))))) {
		goto a
	}
	Fn57718(m, l0, l1, l2, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn56733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, d, l, e, b, f, g, h, j, c, n, o, q i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 54, 4)))
	f = 24
	g = 65280
	h = 8
	j = b<<(uint(f)%32) | b&g<<(uint(h)%32) | (i(u(b)>>(uint(h)%32))&g | i(u(b)>>(uint(f)%32))) - l1
	if u(e) < u(j) {
		c = e
	} else {
		c = j
	}
	Fn57543(m, d+l1+696, l, c, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	o = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = o + c
	q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = q - c
	return
}
func Fn56753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, d, l, e, b, f, g, h, j, c, n, o, q i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 39, 4)))
	f = 24
	g = 65280
	h = 8
	j = b<<(uint(f)%32) | b&g<<(uint(h)%32) | (i(u(b)>>(uint(h)%32))&g | i(u(b)>>(uint(f)%32))) - l1
	if u(e) < u(j) {
		c = e
	} else {
		c = j
	}
	Fn57543(m, d+l1+49, l, c, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	o = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = o + c
	q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = q - c
	return
}
func Fn56910(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, d, h, c, e, k, f i
	var l j
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto a
	}
	h = *I(p.Add(b, u(l0)))
	c = h
	e = d * 136
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 82
	*I(p.Add(b, v(u(a))+8)) = 337664
	l = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = l
	Fn58606(m, c, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	f = e + -136
	if f != 0 {
		c = c + 136
		e = f
		goto b
	}
a:
	m.G0 = a + 16
	return
c:
	return
}
func Fn57032(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18411420, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c&240 != 32 {
		goto c
	}
	Fn57001(m, b, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459670, 1))))
	if e != 1 {
		goto b
	}
	f = *I(p.Add(a, k[197]))
	Fn57001(m, f, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	return
c:
	Fn57002(m, b, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459670, 1))))
	if j != 1 {
		goto b
	}
	l = *I(p.Add(a, k[197]))
	Fn57002(m, l, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
}
func Fn57223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn57231(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, h, s, k, l j
	var n, o, b, q, c, r, d, e, t, f i
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = l0 + 8
	if n == o {
		l = g
	} else {
		h = g
		b = n
		for {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if q == 0 {
				d = b
				for {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					if d != t {
						d = e
						continue
					}
					break
					break
				}
				f = e
			} else {
				c = q
				for {
					r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if r != 0 {
						c = r
						continue
					}
					break
					break
				}
				f = c
			}
			s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
			k = s + h
			if f != o {
				h = k
				b = f
				continue
			}
			break
			break
		}
		l = k
	}
	return l
}
func Fn57566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, o, b, h, d, c, j, q, e, f, r, s, t, k, l, n i
	var w, x, y i
	g = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, v(u(b))+4)) = g
	if l1 == g {
		goto b
	}
	*I(p.Add(a, u(b))) = b + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 0 {
		goto c
	}
	d = *I(p.Add(a, u(b)))
	c = h
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	if j == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = j
f:
	f = c + e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 4)))
	if q != r {
		goto g
	}
	s = *I(p.Add(a, v(u(d))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	if s == t {
		goto h
	}
g:
	k = e + -8
	if k != 0 {
		e = k
		goto f
	}
e:
	l = *I(p.Add(a, v(u(c))+512))
	if l != 0 {
		c = l
		goto d
	}
c:
	n = 1
i:
	if n != 0 {
		goto j
	}
	w = *I(p.Add(a, v(u(b))+4))
	Fn57568(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
j:
	m.G0 = b + 16
	return
b:
	Fn58989(m, 205266, 507321, 101)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, u(d))) = f + -8
	n = 0
	goto i
a:
	return
}
func Fn57606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g i
	var h, k, l, c j
	d = m.G0
	b = d - 144
	m.G0 = b
	e = Fn9213(m, l1, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	if e != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = -1
		g = m.G4
		l = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
		c = l
	} else {
		h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
		k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
		c = k << 9
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	m.G0 = b + 144
	return
}
func Fn57813(m *base.Module, l0 int32) {
	a := m.M
	var d, c, b, e, f, g, h, j, k, l i
	_, _, _ = f, h, k
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn52838(m, c, 1, 12742)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 1680
	*I(p.Add(a, v(u(b))+152)) = 506371
	*I(p.Add(a, u(b))) = 11200404
	f = Fn9639(m, b+4, 349166, 34)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = Fn59017(m, b)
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
b:
	m.ExcPending = 0
	m.G0 = c
	h = Fn59017(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57887(m *base.Module, l0 int32) {
	a := m.M
	var e, h, b, j, k, l, c, f, n, d, g, o i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if e == 0 {
		goto c
	}
	Fn57863(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if b == 0 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if j != 1 {
		goto b
	}
	Fn57817(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	Fn57884(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	d = f
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto e
	}
d:
	return
a:
	return
}
func Fn57964(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, e, h, c, j, f, k, l i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 1))))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	b = i(u(g<<8|d)>>1) & 1023
	if b != 0 {
		e = -6
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
		if h&64 != 0 {
			c = -7
		} else {
			c = e
		}
		if d&1 == 0 {
			f = l0 + (c - b<<1)
			k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
			return k<<8&16128 | l
		}
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+(c-b))), 0, 1))))
		return j & 127
	}
	return 0
}
func Fn58156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, e, g, h, c, k, f, q, b, l, n, r i
	var s j
	_ = q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if o != 10 {
	} else {
		e = *I(p.Add(a, v(u(d))+36))
		if e == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			if g == 0 {
			} else {
				h = e + 4
				c = g
				k = h
				for {
					f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					q = base.B2i32(u(f) < u(l1))
					if u(f) < u(l1) {
						b = k
					} else {
						b = c
					}
					if u(f) < u(l1) {
						l = 4
					} else {
						l = 0
					}
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
					if n != 0 {
						c = n
						k = b
						continue
					}
					break
					break
				}
				if b == h {
				} else {
					r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
					if u(l1) < u(r) {
					} else {
						s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 65624, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = s
					}
				}
			}
		}
	}
	return
}
func Fn58209(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, g, h, j, k, l, n, f i
	_ = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == e {
		f = b
		goto c
	}
	c = e + -8
d:
	g = Fn58207(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn58207(m, c+-8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != j {
		c = c + -16
		goto d
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	f = n
c:
	*I(p.Add(a, v(u(d))+4)) = b
	Fn9058(m, f)
	a = m.M
b:
	return
a:
	return
}
func Fn58441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, b, c, d, k, f, l, n, g, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = l0 + 28
	c = j
	d = 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l1 != k {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	if f != 0 {
		goto d
	}
	return 11179840
a:
	return 0
c:
	g = 4
	h = d + 1
	if e != h {
		b = b + g
		c = c + g
		d = h
		goto b
	}
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	return l + n*d
}
func Fn58657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn59020(m *base.Module) int32 {
	a := m.M
	var c, f, e, g, h, k, l, n i
	var d j
	c = Fn9055(m, 56)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	d = 0
	*J(p.Add(a, u(c))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 8))) = d
	Fn53123(m, c, 93, 514036, 59)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9060(m, 1, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = h
	l = Fn57687(m, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l
		return c
	}
a:
	return 0
}
func Fn59097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var j, a, e, d, f, g, k, l, h, n i
	_ = k
	j = m.G0
	a = j - 16
	m.G0 = a
	if l2 == 0 {
		goto b
	}
	e = l2
	d = l1
c:
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(f+-32) < 95 {
		goto d
	}
	g = 32
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 15, 1))) = b(g)
	k = Fn9639(m, l0, a+15, 1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = e + -1
	if h != 0 {
		e = h
		d = d + 1
		goto c
	}
b:
	Fn59096(m, l0, l1, l2)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = a + 16
	return
d:
	g = f
	goto e
a:
	return
}
func Fn59266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c, k i
	d = m.G0
	b = d - 16
	m.G0 = b
	if l0 == l1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn59359(m, f, l0+8, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn59359(m, e, l0+4, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = 12
	Fn59359(m, j, l0+c, b+c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return l0
a:
	return 0
}
func Fn60000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, f, h, j, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b <= l1 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = b
	f = g
c:
	if f <= d {
		e = 65535
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+d<<1)), 0, 2))))
	e = j
a:
	return e & 65535
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if !(l1 <= c) {
		*I(p.Add(a, v(u(l0))+8)) = c
		e = 65535
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = l1
	d = l1
	f = c
	goto c
}
func Fn60031(m *base.Module) int32 {
	a := m.M
	var j, c, l, n, d, b, e, o, f, g, h i
	j = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18526216, 4)))
	if c == j {
		goto b
	}
	Fn60054(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*I(p.Add(a, k[198])) = n
b:
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18526220), 4))), u(d))
	b = -40
c:
	h = b + i(k[198])
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
		goto d
	}
	Fn60048(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(h))) = 0
	f = b + 4
	if f != 0 {
		b = f
		goto c
	}
d:
	g = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18526228), 4))), u(g))
	return 1
a:
	return 0
}
func Fn60368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, d, j, e, f, k, l, g i
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = i(*T(p.Add(a, v(u(l0))+4)))
	if b < c {
		goto b
	}
	d = b >> 5
c:
	if u(d) <= u(l1) {
		g = c
		goto d
	}
	if l1 < 1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b&2 != 0 {
		goto e
	}
	e = j
f:
	f = e + l1<<1
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if k&-1024&65535 != 56320 {
		goto a
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	g = l1 - base.B2i32(l&64512 == 55296)
d:
	return g
a:
	return l1
b:
	d = h
	goto c
e:
	e = l0 + 6
	goto f
}
func Fn60447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, f, g, h, j, k, a i
	d = 0
	e = m.G0
	c = e - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	f = Fn60402(m, c+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f == 0 {
		a = d
	} else {
		switch l1 + -4118 {
		case 0:
			h = *I(p.Add(b, base.MemoryEA(m, 0, 18527448, 4)))
			a = h
		case 1:
			j = *I(p.Add(b, base.MemoryEA(m, 0, 18527452, 4)))
			a = j
		case 2:
			k = *I(p.Add(b, base.MemoryEA(m, 0, 18527456, 4)))
			a = k
		default:
			a = d
		}
	}
	m.G0 = c + 16
	return a
}
func Fn60493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	b = l1 & 268435455
	switch i(u(l1) >> 28) {
	case 0, 1, 3, 6, 7, 14:
		c = 1
		goto b
	case 2:
		goto c
	case 4, 8:
		goto d
	case 5, 9:
		goto e
	default:
	}
a:
	c = 0
b:
	return c
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+b<<1)), 0, 2))))
	return j
c:
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+b<<2)), 0, 2))))
	return g
d:
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+b<<2)), 0, 4)))
	return e
}
func Fn60616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, f, s, d, g, t, l, h, n, b, o, e, w, q, c i
	var r i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	f = base.I32_extend16_s(k)
	if k&17 != 0 {
		d = 0
		goto c
	}
	if f&2 == 0 {
		goto d
	}
	d = l0 + 6
c:
	g = d + j<<1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f < 0 {
		goto e
	}
	l = f >> 5
f:
	h = l - j
	if h < 1 {
		c = g
		goto a
	}
	n = 1
	b = g
	o = h + n
g:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if 255 < u(e) {
		goto h
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11207952, 1))))
	if w&4 != 0 {
		goto b
	}
	c = b
a:
	r = (c - d) >> 1
	if l2 == 0 {
		goto i
	}
	*I(p.Add(a, u(l1))) = r
i:
	return r
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = s
	goto c
e:
	l = t
	goto f
j:
	c = g + h<<(uint(n)%32)
	goto a
b:
	q = o + -1
	if 1 < q {
		b = b + 2
		o = q
		goto g
	}
	goto j
h:
	if u((e+-8234)&65535) < 65508 {
		c = b
		goto a
	}
	if u((e+-8208)&65535) < 24 {
		c = b
		goto a
	}
	goto b
	goto b
}
func Fn60729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, g, e, h, k, f, l, c, n, o i
	var q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
		if b == 0 {
		} else {
			q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2128, 8)))
			*J(p.Add(a, v(u(b))+2128)) = q + 1
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = Fn60814(m, g, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if e != 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
		f = k + 1
		*I(p.Add(a, v(u(l0))+480)) = f
		l = *I(p.Add(a, v(u(l0))+472))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
		if u(f*10) <= u(n) {
		} else {
			o = *I(p.Add(a, v(u(c))+120))
			*I(p.Add(a, v(u(c))+120)) = o + 1
		}
	}
	return e
}
func Fn60755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, k, a, d, l, n, o, q, e i
	var f, g, h j
	c = 0
	k = m.G0
	a = k - 64
	m.G0 = a
	d = Fn60724(m, l2, c, c, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 96, 8)))
	g = f + -1
	if v(f) < v(g) {
		goto c
	}
	h = g
d:
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = h
	n = Fn60779(m, l1, a, l0+476, a+63)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(b, u(a)))
	Fn9058(m, q)
	b = m.M
	e = n
b:
	m.G0 = a + 64
	return e
a:
	return 0
c:
	h = 0
	goto d
}
func Fn60797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, l, n, g, h, o, d, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		k = l1
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = f
	c = l1
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	if l != 0 {
		goto c
	}
	h = c
d:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 2))))
	d = h + o
e:
	j = b + 28
	if u(j) < u(f+e*28) {
		b = j
		c = d
		goto b
	}
	k = d
a:
	return k - l1
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	g = c + 1
	if n == 0 {
		d = g
		goto e
	}
	h = g
	goto d
}
func Fn60933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l5
	*I(p.Add(a, v(u(l0))+8)) = 0
	*I(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l6
	if l4 != 0 {
		goto b
	}
	b = 1
c:
	*I(p.Add(a, v(u(l0))+20)) = b
	f = *I(p.Add(a, v(u(l0))+12))
	if f == l2 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	c = Fn52207(m, l1, g, l2<<2+4, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, u(l0))) = c
	d = *I(p.Add(a, v(u(l0))+8))
	if u(l2) < u(d) {
		goto e
	}
	e = d
f:
	*I(p.Add(a, v(u(l0))+8)) = e
a:
	return 0
b:
	b = -1
	goto c
d:
	return 0
e:
	e = l2
	goto f
}
func Fn61107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, at, O, q, au, h, P, Q, R, S, av, U, V, W, X, Y i
	var r, aw, k, l, ax, g, ay, az, aA, aB, aC, Z, aa, s, t, ab i
	var ac, w, ad, ae, x, n, o, aD, aE, aF, af, ag, y, c, z, d i
	var ah, A, ai, C, aj, D, ak, E, al, am, F, an, ao, G, ap, J i
	var aq, ar, K, e, f, L, as i
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if N == 0 {
		goto d
	}
	at = *I(p.Add(a, u(l1)))
	O = N + -1
	U = O
	V = at & (i(1) << (uint(O) % 32))
e:
	*I(p.Add(a, v(u(l1))+4)) = U
	if V == 0 {
		goto f
	}
	W = l3 - l2
	if W == 0 {
		goto b
	}
	base.MemoryFill(m, l2, i(0), W)
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(q) < u(au) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	S = 0
h:
	*I(p.Add(a, u(l1))) = S
	av = *I(p.Add(a, u(l1)))
	U = 31
	V = av & -2147483648
	goto e
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = q + 4
	P = 24
	Q = 65280
	R = 8
	S = h<<(uint(P)%32) | h&Q<<(uint(R)%32) | (i(u(h)>>(uint(R)%32))&Q | i(u(h)>>(uint(P)%32)))
	goto h
b:
	return
f:
	X = -1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	aw = *I(p.Add(a, v(u(l1))+4))
	k = l2
	l = aw
i:
	if u(l) < u(r) {
		goto j
	}
	ax = *I(p.Add(a, u(l1)))
	s = l
	t = ax
k:
	ab = *I(p.Add(a, u(Y)))
	ac = s - r
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(t)>>(uint(ac)%32))&i(j(X<<(uint(r)%32))^j(X))<<1)), 0, 2))))
	ad = base.I32_extend16_s(w)
	if -1 < ad {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(ad)
	L = s - i(u(w)>>8)&31
m:
	as = k + 1
	if as != l3 {
		k = as
		l = L
		goto i
	}
	*I(p.Add(a, v(u(l1))+4)) = L
n:
	goto b
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(g) <= u(ay+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto n
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	aB = i(*B(p.Add(a, v(u(g))+1)))
	*I(p.Add(a, v(u(l1))+8)) = g + 3
	aC = *I(p.Add(a, u(l1)))
	Z = 24
	aa = aA | aC<<(uint(Z)%32) | aB<<8 | az<<16
	*I(p.Add(a, u(l1))) = aa
	s = l + Z
	t = aa
	goto k
l:
	ae = ab + w<<1
	x = t
	n = ac
o:
	if u(n) <= 7 {
		goto p
	}
	y = x
	c = n
q:
	z = c + -8
	d = i(u(y) >> (uint(z) % 32))
	ah = ae + i(u(d)>>6)&2
	A = i(*T(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 2))))
	if -1 < A {
		goto r
	}
	e = A
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	L = f
	goto m
c:
	e = K
	f = z
	goto a
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = o + 3
	af = 24
	ag = aE<<8 | (aF | x<<(uint(af)%32)) | aD<<16
	*I(p.Add(a, u(l1))) = ag
	y = ag
	c = n | af
	goto q
r:
	ai = ah + A<<1 + i(u(d)>>5)&2
	C = i(*T(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if !(-1 < C) {
		e = C
		f = c + -2
		goto a
	}
	aj = ai + C<<1 + i(u(d)>>4)&2
	D = i(*T(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	if !(-1 < D) {
		e = D
		f = c + -3
		goto a
	}
	ak = aj + D<<1 + i(u(d)>>3)&2
	E = i(*T(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	if !(-1 < E) {
		e = E
		f = c + -4
		goto a
	}
	al = 2
	am = ak + E<<1 + i(u(d)>>(uint(al)%32))&al
	F = i(*T(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	if !(-1 < F) {
		e = F
		f = c + -5
		goto a
	}
	an = 1
	ao = am + F<<(uint(an)%32) + i(u(d)>>(uint(an)%32))&2
	G = i(*T(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 2))))
	if !(-1 < G) {
		e = G
		f = c + -6
		goto a
	}
	ap = ao + G<<1 + d&2
	J = i(*T(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	if !(-1 < J) {
		e = J
		f = c + -7
		goto a
	}
	aq = 1
	ar = ap + J<<(uint(aq)%32) + d<<(uint(aq)%32)&2
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 2))))
	if K < 0 {
		goto c
	}
	ae = ar + K<<1
	x = y
	n = z
	goto o
	goto c
}
func Fn61108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, at, O, q, au, h, P, Q, R, S, av, U, V, W, X, Y i
	var r, aw, k, l, ax, g, ay, az, aA, aB, aC, Z, aa, s, t, ab i
	var ac, w, ad, ae, x, n, o, aD, aE, aF, af, ag, y, c, z, d i
	var ah, A, ai, C, aj, D, ak, E, al, am, F, an, ao, G, ap, J i
	var aq, ar, K, e, f, L, as i
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if N == 0 {
		goto d
	}
	at = *I(p.Add(a, u(l1)))
	O = N + -1
	U = O
	V = at & (i(1) << (uint(O) % 32))
e:
	*I(p.Add(a, v(u(l1))+4)) = U
	if V == 0 {
		goto f
	}
	W = l3 - l2
	if W == 0 {
		goto b
	}
	base.MemoryFill(m, l2, i(32), W)
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(q) < u(au) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	S = 0
h:
	*I(p.Add(a, u(l1))) = S
	av = *I(p.Add(a, u(l1)))
	U = 31
	V = av & -2147483648
	goto e
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = q + 4
	P = 24
	Q = 65280
	R = 8
	S = h<<(uint(P)%32) | h&Q<<(uint(R)%32) | (i(u(h)>>(uint(R)%32))&Q | i(u(h)>>(uint(P)%32)))
	goto h
b:
	return
f:
	X = -1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	aw = *I(p.Add(a, v(u(l1))+4))
	k = l2
	l = aw
i:
	if u(l) < u(r) {
		goto j
	}
	ax = *I(p.Add(a, u(l1)))
	s = l
	t = ax
k:
	ab = *I(p.Add(a, u(Y)))
	ac = s - r
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(t)>>(uint(ac)%32))&i(j(X<<(uint(r)%32))^j(X))<<1)), 0, 2))))
	ad = base.I32_extend16_s(w)
	if -1 < ad {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(ad)
	L = s - i(u(w)>>8)&31
m:
	as = k + 1
	if as != l3 {
		k = as
		l = L
		goto i
	}
	*I(p.Add(a, v(u(l1))+4)) = L
n:
	goto b
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(g) <= u(ay+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto n
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	aB = i(*B(p.Add(a, v(u(g))+1)))
	*I(p.Add(a, v(u(l1))+8)) = g + 3
	aC = *I(p.Add(a, u(l1)))
	Z = 24
	aa = aA | aC<<(uint(Z)%32) | aB<<8 | az<<16
	*I(p.Add(a, u(l1))) = aa
	s = l + Z
	t = aa
	goto k
l:
	ae = ab + w<<1
	x = t
	n = ac
o:
	if u(n) <= 7 {
		goto p
	}
	y = x
	c = n
q:
	z = c + -8
	d = i(u(y) >> (uint(z) % 32))
	ah = ae + i(u(d)>>6)&2
	A = i(*T(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 2))))
	if -1 < A {
		goto r
	}
	e = A
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	L = f
	goto m
c:
	e = K
	f = z
	goto a
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = o + 3
	af = 24
	ag = aE<<8 | (aF | x<<(uint(af)%32)) | aD<<16
	*I(p.Add(a, u(l1))) = ag
	y = ag
	c = n | af
	goto q
r:
	ai = ah + A<<1 + i(u(d)>>5)&2
	C = i(*T(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if !(-1 < C) {
		e = C
		f = c + -2
		goto a
	}
	aj = ai + C<<1 + i(u(d)>>4)&2
	D = i(*T(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	if !(-1 < D) {
		e = D
		f = c + -3
		goto a
	}
	ak = aj + D<<1 + i(u(d)>>3)&2
	E = i(*T(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	if !(-1 < E) {
		e = E
		f = c + -4
		goto a
	}
	al = 2
	am = ak + E<<1 + i(u(d)>>(uint(al)%32))&al
	F = i(*T(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	if !(-1 < F) {
		e = F
		f = c + -5
		goto a
	}
	an = 1
	ao = am + F<<(uint(an)%32) + i(u(d)>>(uint(an)%32))&2
	G = i(*T(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 2))))
	if !(-1 < G) {
		e = G
		f = c + -6
		goto a
	}
	ap = ao + G<<1 + d&2
	J = i(*T(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	if !(-1 < J) {
		e = J
		f = c + -7
		goto a
	}
	aq = 1
	ar = ap + J<<(uint(aq)%32) + d<<(uint(aq)%32)&2
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 2))))
	if K < 0 {
		goto c
	}
	ae = ar + K<<1
	x = y
	n = z
	goto o
	goto c
}
func Fn61331(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, b, g, j, l, c, e, n, h i
	_, _, _ = j, l, n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = 834
	*I(p.Add(a, v(u(l0))+156)) = 25376
	*I(p.Add(a, v(u(l0))+104)) = 25377
	*I(p.Add(a, v(u(l0))+84)) = 25378
	*I(p.Add(a, base.MemoryEA(m, 0, 18527752, 4))) = l0
	*J(p.Add(a, u(l0))) = 120259084288
	f = 15054192
	d = 11541684
	for {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
		base.MemoryFill(m, b, i(0), i(100))
		g = 0
		j = Fn9545(m, b+12, g)
		a = m.M
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = b + 64
		*I(p.Add(a, v(u(b))+60)) = b + 56
		*I(p.Add(a, v(u(b))+44)) = b + 40
		*I(p.Add(a, v(u(b))+52)) = b + 48
		l = Fn9546(m, 18400844)
		a = m.M
		*I(p.Add(a, v(u(b))+8)) = b
		c = *I(p.Add(a, k[199]))
		if c == g {
			*I(p.Add(a, u(b))) = 0
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if e == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = b
			}
			*I(p.Add(a, u(b))) = e
			*I(p.Add(a, u(c))) = b
		}
		*I(p.Add(a, k[199])) = b
		*I(p.Add(a, v(u(b))+4)) = c
		n = Fn9550(m, 18400844)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if h != 0 {
			f = h
			d = d + 4
			continue
		}
		break
		break
	}
	return 0
}
func Fn61601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x i
	_, _, _, _, _, _, _, _ = e, g, j, l, o, r, t, x
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if b != 1 {
	} else {
		c = 1
		base.AtomicStore32_8(m, l1, i(0), c)
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(d)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(f)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(h)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(k)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(n)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(q)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		t = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(s)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(w)))
	}
	return
}
func Fn61667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var f, e, b, g, c, a i
	if l1&233125904 != 0 {
		a = 1
		goto a
	}
	if l1&32 == 0 {
		a = 2
		goto a
	}
	f = m.G1
	e = *I(p.Add(d, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	if e == 0 {
		goto b
	}
	b = 2
	g = *I(p.Add(d, base.MemoryEA(m, v(u(e)), 1024, 4)))
	c = *I(p.Add(d, base.MemoryEA(m, v(u(g)), 4, 4)))
	if u(c+-8) < u(b) {
		a = b
		goto a
	}
	if c == 34 {
		a = b
		goto a
	}
	if c == 44 {
		a = b
		goto a
	}
b:
	a = 1
a:
	return a
}
func Fn61722(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, g, h, f i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18689856, 4))) = l0
	*B(p.Add(a, k[200])) = b(c)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18689600), 4))), u(c))
	if l0 != 0 {
		e = Fn61769(m, 18660224, l0, 96, 32)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		*I(p.Add(a, k[201])) = e
		if e != 0 {
			f = c
		} else {
			h = 0
			*I(p.Add(a, k[202])) = h
			f = 1
		}
		return f
	}
	d = 0
	*I(p.Add(a, k[201])) = d
	return d
}
func Fn61743(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, g, h, f i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18690880, 4))) = l0
	*B(p.Add(a, k[203])) = b(c)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18690624), 4))), u(c))
	if l0 != 0 {
		e = Fn61769(m, 18661248, l0, 400, 32)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		*I(p.Add(a, k[204])) = e
		if e != 0 {
			f = c
		} else {
			h = 0
			*I(p.Add(a, k[205])) = h
			f = 1
		}
		return f
	}
	d = 0
	*I(p.Add(a, k[204])) = d
	return d
}
func Fn61752(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, g, h, f i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4))) = l0
	*B(p.Add(a, k[206])) = b(c)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18691008), 4))), u(c))
	if l0 != 0 {
		e = Fn61769(m, 18661504, l0, 136, 32)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		*I(p.Add(a, k[207])) = e
		if e != 0 {
			f = c
		} else {
			h = 0
			*I(p.Add(a, k[208])) = h
			f = 1
		}
		return f
	}
	d = 0
	*I(p.Add(a, k[207])) = d
	return d
}
func Fn61762(m *base.Module) {
	var y u
	a := m.M
	var ay, T, cE, bJ, cF, cG, bK, l, cH, bL, bM, az, aA, cI, c, cJ i
	var bN, aB, cK, V, bO, bP, bQ, bR, d, cL, bS, aC, bT, cM, cN, cO i
	var cP, cQ, bU, bV i
	var e, W, z, A, n, C, o, D, q, E, r, s, F, t, G, w j
	var H, x, bW, bX, bY, bZ, b0, cR, aD, aE, aF, aG, b1, b2, b3, b4 j
	var b5, cS, aH, aI, aJ, aK, b6, b7, b8, b9, ca, cT, aL, aM, aN, aO j
	var cb, cc, cd, ce, cf, cU, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	var aZ, a0, a1, a2, a3, a4, f, X, Y, Z, aa, ab, ac, ad, ae, af j
	var ag, ah, ai, aj, ak, al, am, an, ao, g, ap, aq, K, ar, L, as j
	var N, at, O, P, au, Q, av, R, aw, S, cg, ch, ci, cj, ck, cV j
	var a5, a6, a7, a8, cl, cm, cn, co, cp, cW, a9, ba, bb, bc, cq, cr j
	var cs, ct, cu, cX, bd, be, bf, bg, cv, cw, cx, cy, cz, cY, bh, bi j
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, h, ax j
	var bx, cA, by, cB, bz, cC, bA, cD, bB, bC, bD, bE, bF, bG, bH, bI j
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de j
	_, _, _, _, _ = cE, cN, cO, cP, cQ
	ay = 0
j:
	y++
	if y&511 == 0 {
		base.SpinRelax()
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ay<<2, i(18576192), 4)))))
	if T == 0 {
		goto b
	}
	cE = 68
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(68), 4)))))
	cF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(68), 4)))))
	cG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(72), 4)))))
	bK = cF + cG*704
	if u(bK) <= u(bJ) {
		goto b
	}
	l = bJ
k:
	y++
	if y&511 == 0 {
		base.SpinRelax()
	}
	cH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if cH&3 != 2 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 404, 4)))
	if 63 < u(bL+-1) {
		goto l
	}
	e = 0
	W = -1
	bM = bL
	az = l + 420
	aA = 0
	z = e
	A = e
	n = W
	C = e
	o = W
	D = e
	q = W
	E = e
	r = W
	s = e
	F = e
	t = e
	G = e
	w = e
	H = e
	x = e
m:
	y++
	if y&1023 == 0 {
		base.SpinRelax()
	}
	cI = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, az, i(0), 4)))))
	if c == cI {
		V = aA
		Y = z
		Z = A
		aa = n
		ab = C
		ac = o
		ad = D
		ae = q
		af = E
		ag = r
		ah = s
		ai = F
		aj = t
		ak = G
		al = w
		am = H
		an = x
		goto n
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))))
	if cJ != 1 {
		aB = aA
		aP = z
		aQ = A
		aR = n
		aS = C
		aT = o
		aU = D
		aV = q
		aW = E
		aX = r
		aY = s
		aZ = F
		a0 = t
		a1 = G
		a2 = w
		a3 = H
		a4 = x
		goto c
	}
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8)))
	if bW == 0 {
		aD = z
		aE = A
		aF = n
		aG = x
		goto o
	}
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8)))
	if v(bX) < v(x) {
		goto p
	}
	bY = bX
q:
	bZ = *J(p.Add(a, v(u(c))+224))
	if v(n) < v(bZ) {
		goto r
	}
	b0 = bZ
s:
	cR = *J(p.Add(a, v(u(c))+216))
	aD = bW + z
	aE = cR + A
	aF = b0
	aG = bY
o:
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8)))
	if b1 == 0 {
		aH = C
		aI = o
		aJ = w
		aK = H
		goto t
	}
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8)))
	if v(b2) < v(w) {
		goto u
	}
	b3 = b2
v:
	b4 = *J(p.Add(a, v(u(c))+256))
	if v(o) < v(b4) {
		goto w
	}
	b5 = b4
x:
	cS = *J(p.Add(a, v(u(c))+248))
	aH = cS + C
	aI = b5
	aJ = b3
	aK = b1 + H
t:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 8)))
	if b6 == 0 {
		aL = D
		aM = q
		aN = t
		aO = G
		goto y
	}
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8)))
	if v(b7) < v(t) {
		goto z
	}
	b8 = b7
A:
	b9 = *J(p.Add(a, v(u(c))+288))
	if v(q) < v(b9) {
		goto B
	}
	ca = b9
C:
	cT = *J(p.Add(a, v(u(c))+280))
	aL = cT + D
	aM = ca
	aN = b8
	aO = b6 + G
y:
	bN = 1
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8)))
	if cb == 0 {
		aB = bN
		aP = aD
		aQ = aE
		aR = aF
		aS = aH
		aT = aI
		aU = aL
		aV = aM
		aW = E
		aX = r
		aY = s
		aZ = F
		a0 = aN
		a1 = aO
		a2 = aJ
		a3 = aK
		a4 = aG
		goto c
	}
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 8)))
	if v(cc) < v(s) {
		goto D
	}
	cd = cc
E:
	ce = *J(p.Add(a, v(u(c))+320))
	if v(r) < v(ce) {
		goto F
	}
	cf = ce
G:
	cU = *J(p.Add(a, v(u(c))+312))
	aB = bN
	aP = aD
	aQ = aE
	aR = aF
	aS = aH
	aT = aI
	aU = aL
	aV = aM
	aW = cU + E
	aX = cf
	aY = cd
	aZ = cb + F
	a0 = aN
	a1 = aO
	a2 = aJ
	a3 = aK
	a4 = aG
c:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = f
	cK = 0
	*B(p.Add(a, v(u(c))+200)) = b(cK)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = f
	X = -1
	*J(p.Add(a, v(u(c))+224)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = f
	*J(p.Add(a, v(u(c))+256)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = f
	*J(p.Add(a, v(u(c))+288)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = f
	V = aB
	Y = aP
	Z = aQ
	aa = aR
	ab = aS
	ac = aT
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
	al = a2
	am = a3
	an = a4
n:
	bO = bM + -1
	if bO != 0 {
		bM = bO
		az = az + 4
		aA = V
		z = Y
		A = Z
		n = aa
		C = ab
		o = ac
		D = ad
		q = ae
		E = af
		r = ag
		s = ah
		F = ai
		t = aj
		G = ak
		w = al
		H = am
		x = an
		goto m
	}
	bP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(676), 4)))))
	if bP != 0 {
		bR = V
		ap = Y
		aq = Z
		K = aa
		ar = ab
		L = ac
		as = ad
		N = ae
		at = af
		O = ag
		P = ah
		au = ai
		Q = aj
		av = ak
		R = al
		aw = am
		S = an
		d = bP
		goto d
	}
	if V&1 != 0 {
		bx = Y
		cA = Z
		by = aa
		cB = ab
		bz = ac
		cC = ad
		bA = ae
		cD = af
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		bF = ak
		bG = al
		bH = am
		bI = an
		goto e
	}
a:
	bU = l + 704
	if u(bU) < u(bK) {
		l = bU
		goto k
	}
b:
	bV = ay + 1
	if bV != 4096 {
		ay = bV
		goto j
	}
	return
e:
	cM = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18699264, 1))) = b(cM)
	if bx == 0 {
		goto f
	}
	cN = 0
	cZ = *J(p.Add(a, base.MemoryEA(m, 0, 18699272, 8)))
	*J(p.Add(a, k[209])) = cZ + bx
	c0 = *J(p.Add(a, base.MemoryEA(m, 0, 18699280, 8)))
	*J(p.Add(a, k[210])) = c0 + cA
	c1 = *J(p.Add(a, base.MemoryEA(m, 0, 18699288, 8)))
	if v(c1) <= v(by) {
		goto H
	}
	*J(p.Add(a, k[211])) = by
H:
	c2 = *J(p.Add(a, base.MemoryEA(m, 0, 18699296, 8)))
	if v(bI) <= v(c2) {
		goto f
	}
	*J(p.Add(a, k[212])) = bI
f:
	if bH == 0 {
		goto g
	}
	cO = 0
	c3 = *J(p.Add(a, base.MemoryEA(m, 0, 18699304, 8)))
	*J(p.Add(a, k[213])) = c3 + bH
	c4 = *J(p.Add(a, base.MemoryEA(m, 0, 18699312, 8)))
	*J(p.Add(a, k[214])) = c4 + cB
	c5 = *J(p.Add(a, base.MemoryEA(m, 0, 18699320, 8)))
	if v(c5) <= v(bz) {
		goto I
	}
	*J(p.Add(a, k[215])) = bz
I:
	c6 = *J(p.Add(a, base.MemoryEA(m, 0, 18699328, 8)))
	if v(bG) <= v(c6) {
		goto g
	}
	*J(p.Add(a, k[216])) = bG
g:
	if bF == 0 {
		goto h
	}
	cP = 0
	c7 = *J(p.Add(a, base.MemoryEA(m, 0, 18699336, 8)))
	*J(p.Add(a, k[217])) = c7 + bF
	c8 = *J(p.Add(a, base.MemoryEA(m, 0, 18699344, 8)))
	*J(p.Add(a, k[218])) = c8 + cC
	c9 = *J(p.Add(a, base.MemoryEA(m, 0, 18699352, 8)))
	if v(c9) <= v(bA) {
		goto J
	}
	*J(p.Add(a, k[219])) = bA
J:
	da = *J(p.Add(a, base.MemoryEA(m, 0, 18699360, 8)))
	if v(bE) <= v(da) {
		goto h
	}
	*J(p.Add(a, k[220])) = bE
h:
	if bD == 0 {
		goto a
	}
	cQ = 0
	db = *J(p.Add(a, base.MemoryEA(m, 0, 18699368, 8)))
	*J(p.Add(a, k[221])) = db + bD
	dc = *J(p.Add(a, base.MemoryEA(m, 0, 18699376, 8)))
	*J(p.Add(a, k[222])) = dc + cD
	dd = *J(p.Add(a, base.MemoryEA(m, 0, 18699384, 8)))
	if v(dd) <= v(bB) {
		goto K
	}
	*J(p.Add(a, k[223])) = bB
K:
	de = *J(p.Add(a, base.MemoryEA(m, 0, 18699392, 8)))
	if v(bC) <= v(de) {
		goto a
	}
	*J(p.Add(a, k[224])) = bC
	goto a
d:
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	if cL != 1 {
		aC = bR
		bh = ap
		bi = aq
		bj = K
		bk = ar
		bl = L
		bm = as
		bn = N
		bo = at
		bp = O
		bq = P
		br = au
		bs = Q
		bt = av
		bu = R
		bv = aw
		bw = S
		goto i
	}
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 8)))
	if cg == 0 {
		a5 = ap
		a6 = aq
		a7 = K
		a8 = S
		goto L
	}
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 8)))
	if v(ch) < v(S) {
		goto M
	}
	ci = ch
N:
	cj = *J(p.Add(a, v(u(d))+224))
	if v(K) < v(cj) {
		goto O
	}
	ck = cj
P:
	cV = *J(p.Add(a, v(u(d))+216))
	a5 = cg + ap
	a6 = cV + aq
	a7 = ck
	a8 = ci
L:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 8)))
	if cl == 0 {
		a9 = ar
		ba = L
		bb = R
		bc = aw
		goto Q
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 8)))
	if v(cm) < v(R) {
		goto R
	}
	cn = cm
S:
	co = *J(p.Add(a, v(u(d))+256))
	if v(L) < v(co) {
		goto T
	}
	cp = co
U:
	cW = *J(p.Add(a, v(u(d))+248))
	a9 = cW + ar
	ba = cp
	bb = cn
	bc = cl + aw
Q:
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 272, 8)))
	if cq == 0 {
		bd = as
		be = N
		bf = Q
		bg = av
		goto V
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 296, 8)))
	if v(cr) < v(Q) {
		goto W
	}
	cs = cr
X:
	ct = *J(p.Add(a, v(u(d))+288))
	if v(N) < v(ct) {
		goto Y
	}
	cu = ct
Z:
	cX = *J(p.Add(a, v(u(d))+280))
	bd = cX + as
	be = cu
	bf = cs
	bg = cq + av
V:
	bS = 1
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 8)))
	if cv == 0 {
		aC = bS
		bh = a5
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bd
		bn = be
		bo = at
		bp = O
		bq = P
		br = au
		bs = bf
		bt = bg
		bu = bb
		bv = bc
		bw = a8
		goto i
	}
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 328, 8)))
	if v(cw) < v(P) {
		goto aa
	}
	cx = cw
ab:
	cy = *J(p.Add(a, v(u(d))+320))
	if v(O) < v(cy) {
		goto ac
	}
	cz = cy
ad:
	cY = *J(p.Add(a, v(u(d))+312))
	aC = bS
	bh = a5
	bi = a6
	bj = a7
	bk = a9
	bl = ba
	bm = bd
	bn = be
	bo = cY + at
	bp = cz
	bq = cx
	br = cv + au
	bs = bf
	bt = bg
	bu = bb
	bv = bc
	bw = a8
i:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 8))) = h
	bT = 0
	*B(p.Add(a, v(u(d))+200)) = b(bT)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 8))) = h
	ax = -1
	*J(p.Add(a, v(u(d))+224)) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 8))) = h
	*J(p.Add(a, v(u(d))+256)) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296, 8))) = h
	*J(p.Add(a, v(u(d))+288)) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 320, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 328, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+216)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+248)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+272)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+280)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+304)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+312)), 0, 8))) = h
	if aC&1 == bT {
		goto a
	}
	bx = bh
	cA = bi
	by = bj
	cB = bk
	bz = bl
	cC = bm
	bA = bn
	cD = bo
	bB = bp
	bC = bq
	bD = br
	bE = bs
	bF = bt
	bG = bu
	bH = bv
	bI = bw
	goto e
l:
	bQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(676), 4)))))
	if bQ == 0 {
		goto a
	}
	ao = -1
	g = 0
	bR = 0
	ap = g
	aq = g
	K = ao
	ar = g
	L = ao
	as = g
	N = ao
	at = g
	O = ao
	P = g
	au = g
	Q = g
	av = g
	R = g
	aw = g
	S = g
	d = bQ
	goto d
p:
	bY = x
	goto q
r:
	b0 = n
	goto s
u:
	b3 = w
	goto v
w:
	b5 = o
	goto x
z:
	b8 = t
	goto A
B:
	ca = q
	goto C
D:
	cd = s
	goto E
F:
	cf = r
	goto G
M:
	ci = S
	goto N
O:
	ck = K
	goto P
R:
	cn = R
	goto S
T:
	cp = L
	goto U
W:
	cs = Q
	goto X
Y:
	cu = N
	goto Z
aa:
	cx = P
	goto ab
ac:
	cz = O
	goto ad
}
func Fn61763(m *base.Module) {
	var h u
	a := m.M
	var l, c, E, q, F, G, r, d, H, n, b, e, s, f, g, t i
	var w, x, y, z, A i
	var B, I, K, L, N, C, O, D, o j
	_ = E
	l = 0
	for {
		h++
		if h&2047 == 0 {
			base.SpinRelax()
		}
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l<<2, i(18576192), 4)))))
		if c == 0 {
		} else {
			E = 68
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
			r = F + G*704
			if u(r) <= u(q) {
			} else {
				d = q
				for {
					h++
					if h&2047 == 0 {
						base.SpinRelax()
					}
					H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
					if H&3 != 2 {
					} else {
						n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(416), 4)))))
						if n == 0 {
						} else {
							b = -32
							for {
								e = n + b
								B = *J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8)))
								if B == 0 {
								} else {
									x = b + i(k[225])
									I = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
									*J(p.Add(a, u(x))) = I + B
									y = b + i(k[226])
									K = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
									L = *J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8)))
									*J(p.Add(a, u(y))) = K + L
									z = b + i(k[227])
									N = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
									C = *J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8)))
									if v(N) <= v(C) {
									} else {
										*J(p.Add(a, u(z))) = C
									}
									A = b + i(k[228])
									O = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
									D = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
									if v(D) <= v(O) {
									} else {
										*J(p.Add(a, u(A))) = D
									}
								}
								s = b + 32
								if u(s) < 288 {
									b = s
									continue
								}
								break
								break
							}
							f = 32
							for {
								g = n + f
								o = 0
								*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = o
								*J(p.Add(a, base.MemoryEA(m, v(u(g+-24)), 0, 8))) = o
								*J(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8))) = -1
								*J(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8))) = o
								if u(f+-32) < 288 {
									f = f + 32
									continue
								}
								break
								break
							}
						}
					}
					t = d + 704
					if u(t) < u(r) {
						d = t
						continue
					}
					break
					break
				}
			}
		}
		w = l + 1
		if w != 4096 {
			l = w
			continue
		}
		break
		break
	}
	return
}
func Fn61770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a, c, d, b, e, f, g, h, j, k i
	_, _, _, _, _ = c, d, e, f, h
	if l3 == 0 {
	} else {
		Fn9058(m, l3)
		a = 1
		base.AtomicStore32_8(m, l0, i(192), a)
		c = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(200), 4))), base.Ui32(a)))
		d = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(212), 4))), base.Ui32(a)))
		b = l2 * l1
		e = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(208), 4))), base.Ui32(b)))
		f = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(220), 4))), base.Ui32(b)))
		g = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(216), 4))), base.Ui32(a)))
		if g != 0 {
		} else {
			h = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(216), 4))), base.Ui32(i(1))))
		}
		j = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(224), 4))), base.Ui32(b)))
		if u(b) <= u(j) {
		} else {
			k = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(224), 4))), u(k))
		}
	}
	return
}
func Fn61909(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701384), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18699140, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699144, 4))) = b
	if l0 == b {
		goto b
	}
	c = Fn61769(m, 18664576, l0, 256, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18699176, 4))) = c
	if c != 0 {
		e = b
		goto a
	}
	g = 0
	*I(p.Add(a, k[229])) = g
	return 1
a:
	return e
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699176, 4))) = d
	e = d
	goto a
c:
	return 0
}
func Fn61911(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701388), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18699148, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699152, 4))) = b
	if l0 == b {
		goto b
	}
	c = Fn61769(m, 18664832, l0, 256, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18699180, 4))) = c
	if c != 0 {
		e = b
		goto a
	}
	g = 0
	*I(p.Add(a, k[230])) = g
	return 1
a:
	return e
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699180, 4))) = d
	e = d
	goto a
c:
	return 0
}
func Fn61913(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701392), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18699156, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699160, 4))) = b
	if l0 == b {
		goto b
	}
	c = Fn61769(m, 18665088, l0, 1344, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18699184, 4))) = c
	if c != 0 {
		e = b
		goto a
	}
	g = 0
	*I(p.Add(a, k[231])) = g
	return 1
a:
	return e
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699184, 4))) = d
	e = d
	goto a
c:
	return 0
}
func Fn61976(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn61981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, d, h, k, l, n, o, q, r, c i
	var s j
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
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	s = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(s)
	c = 0
	goto b
c:
	d = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != d {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto a
	}
	c = d
	goto b
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		c = d
		goto b
	}
	goto a
d:
	return
}
func Fn61982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, d, h, k, l, n, o, q, r, c i
	var s j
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
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	s = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(s)
	c = 0
	goto b
c:
	d = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != d {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto a
	}
	c = d
	goto b
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		c = d
		goto b
	}
	goto a
d:
	return
}
func Fn62013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, d, h, k, l, n, o, q, r, c i
	var s j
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
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(c)
	return
a:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	s = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = s
	c = 0
	goto b
c:
	d = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != d {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto a
	}
	c = d
	goto b
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		c = d
		goto b
	}
	goto a
d:
	return
}
func Fn62014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, d, h, k, l, n, o, q, r, c i
	var s j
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
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(c)
	return
a:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	s = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = s
	c = 0
	goto b
c:
	d = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != d {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto a
	}
	c = d
	goto b
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		c = d
		goto b
	}
	goto a
d:
	return
}
func Fn62248(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = 11546804
	Fn61961(m, 18576044, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, u(b))) = 11546860
	Fn62249(m, 18565084, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn62291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, c, q, d, r j
	var e, f, g, h, k, l i
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = 1
	*J(p.Add(a, v(u(l0))+8)) = n + b
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = o + b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3872, 4)))
	f = *I(p.Add(a, v(u(l1))+3864))
	if u(f) < u(e) {
		g = e
	} else {
		g = f
	}
	c = base.I64_extend_i32_u(g)
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	h = *I(p.Add(a, v(u(l1))+3856))
	k = *I(p.Add(a, v(u(l1))+3848))
	if u(k) < u(h) {
		l = h
	} else {
		l = k
	}
	d = base.I64_extend_i32_u(l)
	if v(d) <= v(q) {
	} else {
		*J(p.Add(a, v(u(l0))+24)) = d
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(c) <= v(r) {
	} else {
		*J(p.Add(a, v(u(l0))+32)) = c
	}
	return
}
func Fn62430(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 424)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = d
	e = 0
	*J(p.Add(c, v(u(a))+20)) = e
	*J(p.Add(c, v(u(a))+12)) = e
	*I(p.Add(c, v(u(a))+4)) = 15041484
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 128, 4))) = d
	*I(p.Add(c, u(a))) = 11547236
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 132, 1))) = b(d)
	*B(p.Add(c, v(u(a))+32)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 20
	base.MemoryFill(m, a+388, i(0), i(36))
	return a
}
func Fn62480(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f, g, h i
	base.MemoryFill(m, l0+24, i(0), i(280))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4))) = d
	Fn62547(m, l0+328)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18527936, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, c, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+360)) = 0
b:
	return
a:
	return
}
func Fn62567(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f, g, h i
	base.MemoryFill(m, l0+24, i(0), i(148))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4))) = d
	Fn62547(m, l0+196)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18527936, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, c, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+228)) = 0
b:
	return
a:
	return
}
func Fn62726(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 360)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15042868
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 280, 4))) = d
	*I(p.Add(c, u(a))) = 11552376
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 352, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+344)) = e
	*J(p.Add(c, v(u(a))+336)) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 336
	return a
}
func Fn62756(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 200)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15043124
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11552784
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 192, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+184)) = e
	*J(p.Add(c, v(u(a))+176)) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 176
	return a
}
func Fn62773(m *base.Module) int32 {
	var h u
	a := m.M
	var L, N, l, e, O, r, P, Q, s, f, R, S, t, w, b, x i
	var y, z, n, g, T, A, V, W, C, d, X, Y, D, Z, E, F i
	var aa, G, H, c, K i
	var o, q j
	_, _ = O, T
	Fn61725(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn61727(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	l = 0
f:
	h++
	if h&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l<<2, i(18541796), 4)))))
	if e == 0 {
		goto c
	}
	O = 68
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	s = P + Q*576
	if u(s) <= u(r) {
		goto c
	}
	f = r
g:
	h++
	if h&4095 == 0 {
		base.SpinRelax()
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(436), 4)))))
	if R&3 != 2 {
		goto d
	}
	S = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if t == S {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	b = w
h:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
	x = b + 32
	if u(x) < u(w+t<<5) {
		b = x
		goto h
	}
d:
	y = f + 576
	if u(y) < u(s) {
		f = y
		goto g
	}
c:
	z = l + 1
	if z != 128 {
		l = z
		goto f
	}
	n = 0
i:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n<<2, i(18542488), 4)))))
	if g == 0 {
		goto e
	}
	T = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	C = V + W*768
	if u(C) <= u(A) {
		goto e
	}
	d = A
j:
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
	if X&3 != 2 {
		goto a
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	if Y != 1 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	if D == 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	Fn61864(m, D, Z)
	a = m.M
a:
	E = d + 768
	if u(E) < u(C) {
		d = E
		goto j
	}
e:
	F = n + 1
	if F != 128 {
		n = F
		goto i
	}
	aa = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if G == aa {
		goto k
	}
	H = *I(p.Add(a, k[232]))
	c = H
l:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = -1
	K = c + 32
	if u(K) < u(H+G<<5) {
		c = K
		goto l
	}
k:
	return 0
b:
	return 0
}
func Fn62842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, e, l, n, o, b, q, r, c i
	var s j
	_ = l
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18666888, 4)))
	if f == 0 {
		return 137
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, h, l1, d)
b:
	e = 134
	l = 0
	n = *I(p.Add(a, k[233]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4)))
	b = n + o*4160
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if q&3 != 2 {
		c = e
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 544, 8)))
	if s == 0 {
		c = e
		goto a
	}
	Fn62841(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = 0
a:
	return c
c:
	return 0
}
func Fn62850(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 544)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15043892
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 280, 4))) = d
	*I(p.Add(c, u(a))) = 11554140
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 536, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+528)) = e
	*J(p.Add(c, v(u(a))+520)) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 520
	return a
}
func Fn62866(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d i
	a = Fn9012(m, 704)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15044020
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 4))) = d
	*I(p.Add(c, u(a))) = 11554344
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 416, 4))) = d
	*B(p.Add(c, v(u(a))+28)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 696, 4))) = d
	*J(p.Add(c, v(u(a))+688)) = 0
	*B(p.Add(c, v(u(a))+224)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 688
	return a
}
func Fn62894(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 384)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15044276
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11554724
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 376, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+368)) = e
	*J(p.Add(c, v(u(a))+360)) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 360
	return a
}
func Fn62941(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 464)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15044660
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 280, 4))) = d
	*I(p.Add(c, u(a))) = 11555340
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 456, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+448)) = e
	*J(p.Add(c, v(u(a))+440)) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 440
	return a
}
func Fn62971(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 304)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15044916
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11555740
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 296, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+288)) = e
	*J(p.Add(c, v(u(a))+280)) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 280
	return a
}
func Fn63315(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, x, f, y, h, z, j, o, c, A, e, q, l, r, C, D i
	var s, n, E, g, t, w i
	_ = y
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297220, 4)))
	x = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	y = base.B2i32(f < 0)
	if f < 0 {
		goto b
	}
	h = f
c:
	if u(d) < u(h) {
		goto d
	}
	w = d
e:
	*I(p.Add(a, v(u(l0))+v(k[234]))) = w
	return 137
d:
	z = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto f
	}
	j = l0 + 64
g:
	if j == 0 {
		w = h
		goto e
	}
	*I(p.Add(a, v(u(l0))+v(k[234]))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+v(k[235]))) = d + o
	c = j + d*1056
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1052, 1))))
	if A != o {
		t = 134
		goto h
	}
	e = *I(p.Add(a, v(u(c))+4))
	q = 64
	if u(e) < u(q) {
		goto i
	}
	l = q
j:
	*I(p.Add(a, v(u(l0))+v(k[236]))) = l
	r = l0 + 296112
	if e == 0 {
		s = l
		goto k
	}
	if e == 0 {
		goto l
	}
	C = *I(p.Add(a, u(c)))
	base.MemoryCopy(m, r, C, e)
l:
	D = *I(p.Add(a, v(u(l0))+v(k[236])))
	s = D
k:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(n)
	E = *I(p.Add(a, v(u(c))+1048))
	g = *I(p.Add(a, v(u(c))+1036))
	if g == n {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+296184, c+8, g)
a:
	*I(p.Add(a, v(u(l0))+v(k[237]))) = E
	*I(p.Add(a, v(u(l0))+v(k[238]))) = g
	t = n
h:
	return t
b:
	h = x
	goto c
f:
	j = z
	goto g
i:
	l = e
	goto j
}
func Fn63331(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, c, h, d, j, e, l, n, f i
	_ = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004468, 4)))
	g = *I(p.Add(a, v(u(l0))+68))
	c = *I(p.Add(a, v(u(l0))+60))
	h = base.B2i32(c < 0)
	if c < 0 {
		goto a
	}
	d = c
b:
	if u(b) < u(d) {
		goto c
	}
	f = b
d:
	*I(p.Add(a, v(u(l0))+v(k[239]))) = f
	return 137
c:
	j = *I(p.Add(a, v(u(l0))+64))
	if c < 0 {
		goto e
	}
	e = l0 + 64
f:
	if e == 0 {
		f = d
		goto d
	}
	*I(p.Add(a, v(u(l0))+v(k[239]))) = b
	*I(p.Add(a, v(u(l0))+v(k[240]))) = b + 1
	l = Fn63332(m, l0, e+b*4592)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	return l
a:
	d = g
	goto b
e:
	e = j
	goto f
g:
	return 0
}
func Fn63388(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var d, f, t, e, w, k, x, y, z, l, g, h, A, C, b, D i
	var n, c, o i
	var q, r j
	_ = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	f = 0
d:
	s++
	if s&8191 == 0 {
		base.SpinRelax()
	}
	t = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+f, i(0), 4)))))
	if e == t {
		goto b
	}
	w = 68
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(k) {
		goto b
	}
	if u(x+y*3904) <= u(d) {
		goto b
	}
	z = base.I32_rem_u_s(d-k, i(3904))
	if z == 0 {
		g = d
		goto e
	}
b:
	l = f + 4
	if l != 1024 {
		f = l
		goto d
	}
	g = 0
e:
	if g != 0 {
		goto f
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	A = *I(p.Add(a, v(u(l0))+8))
	switch A {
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
	return o
f:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 504, 8)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if C != 1 {
		goto l
	}
	b = 1
c:
	D = *I(p.Add(a, v(u(l0))+8))
	switch D {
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
		n = 0
	}
r:
	c = n
a:
	o = c
	goto k
j:
	return base.B2i32(h&255 == 0)
i:
	return 1
h:
	return base.B2i32(h&255 != 0)
g:
	return base.B2i32(h&255 != 0)
l:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(q) < v(r) {
		b = -1
		goto c
	}
	b = base.B2i32(v(r) < v(q))
	goto c
p:
	n = base.B2i32(0 < b)
	goto r
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
m:
	c = base.B2i32(b == 0)
	goto a
}
func Fn63389(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var d, f, t, e, w, k, x, y, z, l, g, h, A, C, b, D i
	var n, c, o i
	var q, r j
	_ = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	f = 0
d:
	s++
	if s&8191 == 0 {
		base.SpinRelax()
	}
	t = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+f, i(0), 4)))))
	if e == t {
		goto b
	}
	w = 68
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(k) {
		goto b
	}
	if u(x+y*3904) <= u(d) {
		goto b
	}
	z = base.I32_rem_u_s(d-k, i(3904))
	if z == 0 {
		g = d
		goto e
	}
b:
	l = f + 4
	if l != 1024 {
		f = l
		goto d
	}
	g = 0
e:
	if g != 0 {
		goto f
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	A = *I(p.Add(a, v(u(l0))+8))
	switch A {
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
	return o
f:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 504, 8)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if C != 1 {
		goto l
	}
	b = 1
c:
	D = *I(p.Add(a, v(u(l0))+8))
	switch D {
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
		n = 0
	}
r:
	c = n
a:
	o = c
	goto k
j:
	return base.B2i32(h&255 == 0)
i:
	return 1
h:
	return base.B2i32(h&255 != 0)
g:
	return base.B2i32(h&255 != 0)
l:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(q) < v(r) {
		b = -1
		goto c
	}
	b = base.B2i32(v(r) < v(q))
	goto c
p:
	n = base.B2i32(0 < b)
	goto r
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
m:
	c = base.B2i32(b == 0)
	goto a
}
func Fn63390(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var d, f, t, e, w, k, x, y, z, l, g, h, A, C, b, D i
	var n, c, o i
	var q, r j
	_ = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	f = 0
d:
	s++
	if s&8191 == 0 {
		base.SpinRelax()
	}
	t = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+f, i(0), 4)))))
	if e == t {
		goto b
	}
	w = 68
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(k) {
		goto b
	}
	if u(x+y*3904) <= u(d) {
		goto b
	}
	z = base.I32_rem_u_s(d-k, i(3904))
	if z == 0 {
		g = d
		goto e
	}
b:
	l = f + 4
	if l != 1024 {
		f = l
		goto d
	}
	g = 0
e:
	if g != 0 {
		goto f
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	A = *I(p.Add(a, v(u(l0))+8))
	switch A {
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
	return o
f:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 504, 8)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if C != 1 {
		goto l
	}
	b = 1
c:
	D = *I(p.Add(a, v(u(l0))+8))
	switch D {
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
		n = 0
	}
r:
	c = n
a:
	o = c
	goto k
j:
	return base.B2i32(h&255 == 0)
i:
	return 1
h:
	return base.B2i32(h&255 != 0)
g:
	return base.B2i32(h&255 != 0)
l:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(q) < v(r) {
		b = -1
		goto c
	}
	b = base.B2i32(v(r) < v(q))
	goto c
p:
	n = base.B2i32(0 < b)
	goto r
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
m:
	c = base.B2i32(b == 0)
	goto a
}
func Fn63391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var l, c, g, n, o, q, e, f, r, h, s, j, a, k, d i
	l = m.G0
	c = l - 64
	m.G0 = c
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if g != 0 {
		goto c
	}
	e = 1
	f = 0
d:
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 1))))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(b, v(u(l0))+8))
	if r == 0 {
		goto e
	}
	a = e ^ 1
b:
	switch s {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
		k = 0
	}
k:
	d = k
a:
	m.G0 = c + 64
	return d
c:
	n = Fn61772(m, c, 47, c+60, l1+32, g)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		q = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 60, 4)))
		e = base.B2i32(n == 0)
		f = q
		goto d
	}
	return 0
e:
	j = -1
	if e != 0 {
		a = j
		goto b
	}
	if f < h {
		a = j
		goto b
	}
	a = base.B2i32(h < f)
	goto b
i:
	k = base.B2i32(0 < a)
	goto k
j:
	d = i(u(a) >> 31)
	goto a
h:
	d = base.B2i32(a < 1)
	goto a
g:
	d = base.B2i32(-1 < a)
	goto a
f:
	d = base.B2i32(a == 0)
	goto a
}
func Fn63700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, g, h, k, l, f, n i
	var o j
	_ = h
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+216)) = c
	if c == d {
		goto a
	}
	base.MemoryCopy(m, l0+24, e, c)
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if g == 0 {
		goto b
	}
	h = Fn28758(m, l0+220, l1+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	l = 1
	*B(p.Add(a, v(u(l0))+256)) = b(l)
	f = *I(p.Add(a, v(u(l1))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(l0))+240)) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(l0))+248)) = o
	return
c:
	return
}
func Fn64407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, d, h, b, j, k, l i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))))
	if e != 1 {
		goto c
	}
	b = l0 + 484
a:
	j = *I(p.Add(a, v(u(l0))+36))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = k
	return
b:
	Fn52199(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 1))))
	if f != 0 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if 2 <= u(g+-1) {
		goto b
	}
	b = c + 12
	goto a
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if 2 <= u(h+-1) {
		goto b
	}
	b = d + 20
	goto a
d:
	return
}
func Fn64641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, f, a, g, h, e, j, k, l, d i
	_ = j
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	if l3 == c {
		d = c
		goto a
	}
	if l4 == 0 {
		d = c
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l6
	g = Fn9444(m, l3, l4, l5, l6)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l1 == 2 {
		goto c
	}
	e = l1
d:
	j = Fn24115(m, l0, l2, 0, e, l3, 0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	d = g
a:
	m.G0 = a + 16
	return d
b:
	return 0
e:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 1
	goto d
}
func Fn64675(m *base.Module, l0 int32, l1 int32) int64 {
	d := m.M
	var E, V, l, e, W, n, F, G, o, X, q, H, J, r, Y, s i
	var K, L, N, t, Z, O, f, a, c, aa, w, z, ab, P, Q, R i
	var A, C, x, g, h, y, S, ac, T, D, k, ad, ae i
	var af, U j
	E = 0
	V = m.G0
	l = V - 48
	m.G0 = l
	e = l1 - l0
	if l0&3 == E {
		goto d
	}
	if e == 0 {
		goto d
	}
	W = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if W != 32 {
		goto f
	}
	g = l0
	h = e
b:
	y = g
	S = h
g:
	ac = i(*B(p.Add(d, base.MemoryEA(m, v(u(y)), 0, 1))))
	if ac != 32 {
		goto h
	}
	D = y
i:
	if D != 0 {
		goto j
	}
	k = -1
k:
	if 31 < u(k+-1) {
		U = 0
		goto l
	}
	if k == 0 {
		goto m
	}
	base.MemoryCopy(m, l, l0, k)
m:
	ad = 0
	*B(p.Add(d, base.MemoryEA(m, v(u(l+k)), 0, 1))) = b(ad)
	af = Fn64578(m, l, k)
	d = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto n
	}
	U = af
l:
	m.G0 = l + 48
	return U
c:
	D = 0
	goto i
a:
	if f == 0 {
		goto c
	}
	aa = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if aa == 32 {
		C = a
		x = c
		goto e
	}
	if u(c) < 4 {
		C = a
		x = c
		goto e
	}
	w = a
	z = c
o:
	ab = *I(p.Add(d, base.MemoryEA(m, v(u(w)), 0, 4)))
	P = ab ^ 538976288
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		g = w
		h = z
		goto b
	}
	R = w + 4
	A = z + -4
	if 3 < u(A) {
		w = R
		z = A
		goto o
	}
	C = R
	x = A
e:
	if x == 0 {
		goto c
	}
	g = C
	h = x
	goto b
d:
	f = base.B2i32(e != E)
	a = l0
	c = e
	goto a
f:
	n = e + -1
	F = 0
	G = base.B2i32(n != F)
	o = l0 + 1
	if o&3 == F {
		f = G
		a = o
		c = n
		goto a
	}
	if n == 0 {
		f = G
		a = o
		c = n
		goto a
	}
	X = i(*B(p.Add(d, base.MemoryEA(m, v(u(o)), 0, 1))))
	if X == 32 {
		g = o
		h = n
		goto b
	}
	q = e + -2
	H = 0
	J = base.B2i32(q != H)
	r = l0 + 2
	if r&3 == H {
		f = J
		a = r
		c = q
		goto a
	}
	if q == 0 {
		f = J
		a = r
		c = q
		goto a
	}
	Y = i(*B(p.Add(d, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Y == 32 {
		g = r
		h = q
		goto b
	}
	s = e + -3
	K = 0
	L = base.B2i32(s != K)
	N = 3
	t = l0 + N
	if t&N == K {
		f = L
		a = t
		c = s
		goto a
	}
	if s == 0 {
		f = L
		a = t
		c = s
		goto a
	}
	Z = i(*B(p.Add(d, base.MemoryEA(m, v(u(t)), 0, 1))))
	if Z == 32 {
		g = t
		h = s
		goto b
	}
	O = e + -4
	f = base.B2i32(O != 0)
	a = l0 + 4
	c = O
	goto a
h:
	T = S + -1
	if T != 0 {
		y = y + 1
		S = T
		goto g
	}
	goto c
j:
	k = D - l0
	goto k
n:
	return 0
}
func Fn64681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn64702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn64859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, b, j, f, c, k, l, n, o, d i
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(g) <= u(l1) {
		d = e
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h+l1*1200)), 100, 4)))
	if b == 0 {
		d = e
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = j + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = f
	*I(p.Add(a, v(u(b))+340)) = f
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if k&1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 152, 4)))
	m.T0[n].(func(*base.Module, i))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	d = b
a:
	return d
c:
	return 0
}
func Fn65065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, o, q, r, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l2, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = q
	Fn52178(m, 1232, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn65767(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, o, c, h, d, j, q, e, r, k, f, l, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	if g != b {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		c = o
		h = 0
		d = b + 4
		j = (g - b) >> 3
		for {
			q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
			e = h + q
			if c != 0 {
				f = e
			} else {
				r = *I(p.Add(a, v(u(l0))+36))
				if r == 1 {
					k = e + 65536
				} else {
					k = e
				}
				f = k
			}
			l = -1
			n = j + l
			if n != 0 {
				c = c + l
				h = f
				d = d + 8
				j = n
				continue
			}
			break
			break
		}
		return f
	}
	return 0
}
func Fn65988(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	if l0 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 27320, 4)))
	b = *I(p.Add(a, v(u(l0))+v(k[241])))
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
	m.T0[b].(func(*base.Module, i, i))(m, d, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
f:
	m.T0[b].(func(*base.Module, i, i))(m, d, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 0
c:
	Fn9058(m, l0)
	a = m.M
	goto a
e:
	Fn9058(m, c)
	a = m.M
	goto c
d:
	if b == 0 {
		goto c
	}
	goto f
b:
	return 0
}
func Fn66102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, e, g, b, c i
	if l1 != 0 {
		goto a
	}
	d = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	b = d
c:
	c = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = 0
	*I(p.Add(a, u(b))) = 14733780
	return b
a:
	e = Fn66126(m, l1, 32)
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
func Fn66105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, d, k, b, e, f i
	var g j
	if l1 != 0 {
		goto a
	}
	c = Fn9012(m, 28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	b = c
c:
	e = b + 16
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	*I(p.Add(a, u(b))) = 14733900
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	f = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f
	*I(p.Add(a, u(e))) = f
	return b
a:
	d = Fn66126(m, l1, 32)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l1
		b = d
		goto c
	}
b:
	return 0
}
func Fn66232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.M
	var q, j, c, k, d, a, e, f, r, l, s, n, o, b, g i
	q = *I(p.Add(h, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = q - l3 + 16
	if l2 <= j {
		o = l1
		b = l2
		g = l3
		goto a
	}
	c = l1
	k = l2
	d = l3
	a = j
b:
	if a == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, a)
c:
	e = k - a
	f = Fn66231(m, l0, d+a)
	h = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	l = c + a
	s = *I(p.Add(h, u(l0)))
	n = s - f + 16
	if n < e {
		c = l
		k = e
		d = f
		a = n
		goto b
	}
	o = l
	b = e
	g = f
a:
	if b == 0 {
		goto e
	}
	base.MemoryCopy(m, g, o, b)
e:
	return g + b
d:
	return 0
}
func Fn66244(m *base.Module, l0 int32) int32 {
	d := m.M
	var f, g, a, o, h, j, c, e, q, k, r, l, n, s i
	_, _ = o, r
	f = 4087
	if u(l0) < u(f) {
		g = l0
	} else {
		g = f
	}
	if u(l0) < 24 {
		a = 32
	} else {
		a = g + 9
	}
	o = base.B2i32(u(a) < 513)
	if u(a) < 513 {
		h = 8
	} else {
		h = 64
	}
	if u(a) < 513 {
		j = -8
	} else {
		j = -64
	}
	c = (a + h + -1) & j
	e = Fn9012(m, c)
	d = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	*J(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	k = e + 8
	*I(p.Add(d, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	*I(p.Add(d, v(u(e))+4)) = 4
	r = base.B2i32(u(c) < 513)
	if u(c) < 513 {
		l = 3
	} else {
		l = 6
	}
	if u(c) < 513 {
		n = 2
	} else {
		n = 58
	}
	s = i(u(c)>>(uint(l)%32)) + n
	*B(p.Add(d, u(k))) = b(s)
	return e
}
func Fn66372(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, k, l, b, g, c, n, o, q i
	var h j
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d&1 == 0 {
		b = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = e + -1
	if f == 0 {
		b = e
		goto b
	}
	Fn66379(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = i(*B(p.Add(a, u(l0))))
	b = l
b:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	g = l0 + 8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = h
	if b&1 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	n = 4
	o = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(n)))
	if o&-7 != 0 {
		goto a
	}
	Fn66381(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
a:
	return
c:
	return
}
func Fn66397(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n i
	var o j
	c = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(23988376))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 23988376)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn9012(m, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 23988372, 4))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	Fn8949(m, 23988376)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 23988372, 4)))
	return n
a:
	return 0
c:
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 23988376)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn66442(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		m.G0 = a + 16
		return l0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 350319
	*I(p.Add(b, u(a))) = 1086159
	Fn66502(m, 3, 340032, 127, 195844, a)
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
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn66456(m *base.Module, l0 int32) {
	b := m.M
	var e, a, f, c, g, d, h i
	e = m.G0
	a = e - 16
	m.G0 = a
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, l0, i(0), 4)))))
	if f&9 != 0 {
		goto b
	}
	c = Fn66457(m, l0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l0
	if c != 0 {
		goto c
	}
	d = 9359917
d:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = d
	Fn66502(m, 3, 503593, 2480, 179696, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = a + 16
	return
a:
	return
c:
	d = c + 21
	goto d
}
func Fn66473(m *base.Module, l0 int32) int64 {
	d := m.M
	var a, e, b, o, c, f, g, h, k, l, n j
	var q, r i
	a = *J(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if a == -1 {
		return 9223372036854775807
	}
	e = 1
	b = j(v(a) >> (uint(e) % 64))
	if a&e == 0 {
		goto b
	}
	o = Fn7923(m)
	d = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b - o
	f = 0
	if f < c {
		goto c
	}
	g = f
d:
	h = Fn66486(m)
	d = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h^9223372036854775807 < c {
		goto e
	}
	k = g + h
f:
	return k
b:
	l = 1
	if v(l) < v(b) {
		goto g
	}
	n = l
h:
	return n
a:
	return 0
c:
	g = c
	goto d
e:
	k = 9223372036854775807
	goto f
g:
	n = b
	goto h
}
func Fn66478(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		m.G0 = a + 16
		return l0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 286446
	*I(p.Add(b, u(a))) = 545081
	Fn66502(m, 3, 517768, 294, 195844, a)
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
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn66503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, f, g, h, b, j, d, k i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f < 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, u(l1)))
	b = Fn9444(m, g, h, 1547184, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b < 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	if d < b {
		goto a
	}
	*I(p.Add(a, u(l1))) = d - b
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = k + b
a:
	m.G0 = c + 16
	return
b:
	return
}
