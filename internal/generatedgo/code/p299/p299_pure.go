package p299

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p298"
	"sync/atomic"
	p "unsafe"
)

func Fn90(m *base.Module) {
	var a, c, d, e, f, b, g, h i
	a = 0
	c = i(base.AtomicRmwCmpxchgU32(U(p.Add(m.M, base.AtomicEA(m, a, i(17636672), 4))), base.Ui32(a), base.Ui32(i(1))))
	if c != 0 {
		goto b
	}
	Fn9249(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn78(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn9350(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn9109(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9258(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		return
	}
	Fn9164(m, b)
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn140(m *base.Module) {
	var a, b, c i
	Fn9451(m, 14747200, 7, 64, 48)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn9451(m, 14747648, 160, 64, 48)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn9451(m, 14757888, 2, 64, 48)
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn307(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, j, k, l, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		c = b
		goto a
	}
	f = Fn308(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2276, 4))) = d
	h = *I(p.Add(a, v(u(l0))+12))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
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
func Fn309(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		c = b
		goto a
	}
	e = Fn308(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		c = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2276, 4))) = 1
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
a:
	return c
b:
	return 0
}
func Fn388(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	Fn389(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, c, 528562, 1114)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn4796(m, e, 49)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3734(m, l0, 528562, 1116)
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
func Fn469(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, j, f, k, l, g, d, n, o, q, e, r, s, t, w i
	var c i
	_ = t
	b = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if h == b {
		c = b
		goto a
	}
	j = i(*B(p.Add(a, v(u(l0))+72)))
	if j&1 != 0 {
		c = b
		goto a
	}
	f = 0
	if l0 == f {
		g = f
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	if k != 0 {
		g = f
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+124))
	g = l
c:
	if g != 0 {
		c = b
		goto a
	}
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	if n != 0 {
		e = d
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+116))
	if o != 0 {
		e = d
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+96))
	e = base.B2i32(q == 0)
b:
	if e != 0 {
		c = b
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	s = *I(p.Add(a, v(u(l0))+1880))
	t = Fn467(m, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 1
a:
	return c
d:
	return 0
}
func Fn490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	*I(p.Add(b, v(u(a))+8)) = l1
	d = Fn3903(m, l0, 834080, 121, a+8)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	*I(p.Add(b, v(u(a))+8)) = l1
	d = Fn3903(m, l0, 902413, 123, a+8)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return 1
}
func Fn504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, e, j, c, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 2))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 2))))
	if b == c {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		return base.B2i32(u(g) < u(f)) - base.B2i32(u(f) < u(g))
	}
	return base.B2i32(u(b) < u(c)) - base.B2i32(u(c) < u(b))
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, c, g, h, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2116, 4)))
	if b == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 9370456
		c = 3
		g = *I(p.Add(a, v(u(l0))+1768))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 18, 1))))
		if h&c != 0 {
			d = 2
		} else {
			d = c
		}
		e = d
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
		f = *I(p.Add(a, v(u(l0))+2112))
		e = f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	return
}
func Fn526(m *base.Module, l0 int32) int32 {
	var b, d, a, e, f, g, h, c i
	b = 0
	d = m.G0
	a = d - 64
	m.G0 = a
	e = Fn3264(m, l0, a, 50, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e < 1 {
		c = b
		goto b
	}
	g = Fn4151(m, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
b:
	m.G0 = a + 64
	return c
a:
	return 0
}
func Fn554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if c == 0 {
		goto c
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2254, 1))))
	if d == 2 {
		goto a
	}
b:
	return 0
a:
	f = *I(p.Add(a, v(u(l0))+1768))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	b = g + l1*20
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if h == 0 {
		goto b
	}
	j = *I(p.Add(a, u(b)))
	return base.B2i32(j == 0)
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2252, 1))))
	if e != 2 {
		goto b
	}
	goto a
	goto a
}
func Fn558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, g, e, d, h, j, k, c, l, n i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = 0
b:
	if l0 != 0 {
		goto c
	}
	e = -1
d:
	if a < e {
		goto e
	}
	return 0
f:
	return 1
e:
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	if a < 0 {
		c = d
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h <= a {
		c = 0
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j+a<<2)), 0, 4)))
	c = k
a:
	l = Fn5335(m, f, c)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	if l != 0 {
		a = a + 1
		goto b
	}
	goto f
c:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = g
	goto d
g:
	return 0
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, c, o, e, f, g, h, q, r, s, t, w, x, y, j i
	var z, A, d, k, B, C, l, D, E, F, G i
	if l2 != -1 {
		b = l2
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	b = n
c:
	c = 0
	if b < c {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if o <= b {
		d = c
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+60))
	if e != 0 {
		goto d
	}
	f = 3760
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4)))
	if g == 0 {
		goto b
	}
	if e != 0 {
		goto f
	}
	h = 3764
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4)))
	r = Fn9462(m, g, 2, q)
	a = m.M
	if r == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+b*20)), 4, 4)))
	k = base.B2i32(w != 0)
h:
	if k == 0 {
		return 0
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	l = C + b*20
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	F = Fn560(m, l0, l1, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	return F
a:
	k = d
	goto h
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	j = y + b*20
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if z == 0 {
		d = c
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	d = base.B2i32(A != 0)
	goto a
d:
	f = 3768
	goto e
f:
	h = 3772
	goto g
i:
	return 0
}
func Fn637(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, l, c, n, h, j, d, k, o, e, f, q, r i
	g = 13
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2476, 4)))
	if b == 0 {
		f = g
	} else {
		if b != 0 {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = l
		} else {
			c = 0
		}
		if c != 0 {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
			h = n & 983047
		} else {
			h = 0
		}
		if h != 2 {
			f = g
		} else {
			j = *I(p.Add(a, v(u(l0))+2476))
			d = 0
			if j == d {
				e = d
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
				if k == 0 {
					e = d
				} else {
					o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
					e = o
				}
			}
			f = e + 13
		}
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2484, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2612, 4)))
	return f + q + r
}
func Fn729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 892, 4)))
	Fn3734(m, b, 523407, 1115)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 892, 8))) = 0
	d = *I(p.Add(a, v(u(l0))+60))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 900, 4)))
	Fn3734(m, e, 523407, 1119)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 900, 8))) = 0
b:
	return 1
a:
	return 0
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, d, e, a, f, b i
	c = 1
	if l1 != 2048 {
		b = c
		goto b
	}
	if l2 != 0 {
		b = c
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 523407, 1304, 129881)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn863(m, l0, 109, 420, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = a
b:
	return b
a:
	return 0
}
func Fn862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+96))
	if c == 1 {
		goto a
	}
c:
	Fn860(m, l0, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 1
	if l1 == -1 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2328, 4)))
	if e == 0 {
		goto a
	}
	f = Fn178(m, l0, 2, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn873(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, c i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if e == b {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	if f == 0 {
		c = b
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+320))
	if g == 0 {
		c = b
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, v(u(l0))+60))
	if h == 0 {
		goto b
	}
	return base.B2i32(d == 0) | base.B2i32(d == 22)
a:
	return c
b:
	c = base.B2i32(d == 13)
	goto a
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(l2) {
		b = 0
	} else {
		if l2 == 0 {
		} else {
			d = *I(p.Add(a, u(l0)))
			base.MemoryCopy(m, l1, d, l2)
		}
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = e + l2
		f = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = f - l2
		b = 1
	}
	return b
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(l2) {
		b = 0
	} else {
		if l2 == 0 {
		} else {
			d = *I(p.Add(a, u(l0)))
			base.MemoryCopy(m, l1, d, l2)
		}
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = e + l2
		f = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = f - l2
		b = 1
	}
	return b
}
func Fn1103(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, d, e, g, b i
	a = 0
	if l1 < a {
		b = a
	} else {
		if l0 == 0 {
			b = a
		} else {
			f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
			d = i(u(l1) >> 3)
			if f <= d {
				b = a
			} else {
				e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
				if e == 0 {
					b = a
				} else {
					g = i(*B(p.Add(c, base.MemoryEA(m, v(u(e+d)), 0, 1))))
					b = i(u(g)>>(uint((l1^-1)&7)%32)) & 1
				}
			}
		}
	}
	return b
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, d i
	c = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	f = Fn1136(m, a+12, l0, c, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(b, v(u(a))+12))
	m.G0 = a + 16
	if f != 0 {
		d = h
	} else {
		d = 0
	}
	return d
}
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h i
	c = Fn4136(m, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	a = Fn1198(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	f = Fn1200(m, a, c, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	return a
b:
	return 0
a:
	return 0
c:
	Fn1199(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
d:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
	goto c
}
func Fn1202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	if l0 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
b:
	if l1 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if b != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = -1
	return
a:
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	if l2 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	goto a
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a, c, d, e, g, h, f i
	b = 0
	if b < l1 {
		goto a
	}
	a = b
b:
	if a < l2 {
		goto c
	}
	c = l2
d:
	d = c + 1
e:
	e = d + -1
	if e == 0 {
		f = 1
		goto f
	}
	g = Fn1278(m, l0, 1555618)
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	if g == 1 {
		d = e
		goto e
	}
	f = 0
f:
	return f
a:
	a = l1
	goto b
c:
	c = a
	goto d
g:
	return 0
}
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, k, l, b, d, n, f, o, c, q, g, r, s, t, h i
	var w i
	j = m.G4
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	d = Fn9133(m, k, b+8, 1, b+4)
	a = m.M
	if d == e {
		o = *I(p.Add(a, v(u(b))+4))
		c = o
	} else {
		n = m.G1
		if d == 76 {
			f = 8
		} else {
			f = d
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = f
		c = -1
	}
	m.G0 = b + 16
	q = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = q & -16
	if 0 < c {
	} else {
		g = 1
		if u(g) < u(c+g) {
			h = 0
		} else {
			r = m.G4
			s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			t = Fn1344(m, s)
			a = m.M
			h = t
		}
		if h == 0 {
		} else {
			w = *I(p.Add(a, v(u(l0))+28))
			*I(p.Add(a, v(u(l0))+28)) = w | 10
		}
	}
	return c
}
func Fn1392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, h, n, j, o, b, q, c, e, r, f, k, g i
	d = 0
	if l1 < d {
		g = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = i(u(l1) >> 5)
	if l <= h {
		g = d
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	j = n + h<<2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(j))) = o & base.I32_rotl(i(-2), l1)
	b = *I(p.Add(a, v(u(l0))+4))
	if b < 1 {
		k = b
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	c = b
	e = b<<2 + q + -4
c:
	if 1 <= c {
		goto d
	}
	f = 0
e:
	*I(p.Add(a, v(u(l0))+4)) = f
	k = f
b:
	if k != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
f:
	g = 1
a:
	return g
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if r != 0 {
		f = c
		goto e
	}
	c = c + -1
	e = e + -4
	goto c
}
func Fn1416(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn3731(m, 52, 521005, 126)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a == 0 {
	} else {
		c = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = c
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 4))) = l0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = c
	}
	return a
}
func Fn1512(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d, e, f, g i
	a = Fn3730(m, 28, 528731, 115)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	return a
b:
	return 0
a:
	return 0
c:
	Fn3734(m, a, 528731, 118)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		c = b
		goto c
	}
	d = Fn1636(m, l0, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	c = f
c:
	g = Fn1374(m, l1, l2, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	return 1
b:
	return 0
a:
	return 0
d:
	Fn1637(m, l0, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, y, z, A, n, o, f, c, C, q, r, s, d, b, g, h i
	var t, D, j, E, F, G, w, x, H, J, K, k, l i
	_ = D
	e = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y == e {
		l = e
		goto a
	}
	z = Fn1369(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == 0 {
		l = e
		goto a
	}
	n = l0 + 20
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = o
	f = *I(p.Add(a, v(u(l1))+4))
	c = f + -1
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if C&4 == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l1))+8))
	r = 0
	if r < q {
		goto e
	}
	s = r
f:
	d = 0
	b = d
	g = d
	h = d
	t = d
g:
	if s == b {
		goto h
	}
	D = base.B2i32(c == b)
	if c == b {
		goto i
	}
	j = t
j:
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+g)), 0, 4)))
	G = Fn1357(m, F)
	a = m.M
	if c == b {
		goto k
	}
	w = 0
l:
	b = b + 1
	g = g + 4
	h = (j^-1)&32 + h + w
	t = j
	goto g
a:
	return l
c:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	*I(p.Add(a, v(u(l0))+40)) = k
	l = 1
	goto a
d:
	if f != 0 {
		goto m
	}
	k = 0
	goto b
e:
	s = q
	goto f
h:
	if f != 0 {
		goto n
	}
	x = 0
o:
	k = x
	goto b
i:
	j = -1
	goto j
k:
	w = G
	goto l
n:
	x = h
	goto o
m:
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+c<<2)), 0, 4)))
	K = Fn1357(m, J)
	a = m.M
	k = K + c<<5
	goto b
}
func Fn1856(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 527305, 459, 320828)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 124, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = Fn1920(m, b, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn1984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, c, a, e, f, g, h i
	if l3 != 0 {
		goto c
	}
	c = 0
d:
	a = Fn2030(m, c, 0, 9418756)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	f = Fn2056(m, a, l0, l1, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	return a
b:
	return 0
c:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 48, 4)))
	c = d
	goto d
a:
	return 0
e:
	Fn2032(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522309, 200, 304441)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 111, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn1455(m, l1, l2, l3, b, l4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522309, 211, 207984)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 111, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn1455(m, l1, l2, l2, b, l3)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522309, 271, 432974)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 111, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn1408(m, l1, l2, b, l3)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522309, 282, 433368)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 111, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn1458(m, l1, l2, b, l3)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522309, 293, 393865)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 111, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn1369(m, l1, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return base.B2i32(g != 0)
	}
a:
	return 0
}
func Fn2440(m *base.Module) {
	a := m.M
	var c, b, d, e, f, g, h i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17636764, 4)))
	if b == c {
		goto a
	}
	Fn4796(m, b, 756)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, k[1])) = e
a:
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	Fn4029(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = 0
		*I(p.Add(a, k[0])) = h
		return
	}
b:
	return
}
func Fn2537(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = 0
	d = Fn4030(m, 17636848, 777)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17636852, 4)))
	if g == f {
		b = c
		goto b
	}
	Fn2539(m, 14758416)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2539(m, 14758768)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 1
b:
	return b
a:
	return 0
}
func Fn2690(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if b == 0 {
		return 0
	}
	Fn3737(m, b+256, 432)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 688, 4)))
	if c == l0+32 {
		goto b
	}
	Fn3734(m, c, 523884, 2654)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn2781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, d, b i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l2 == 0 {
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	}
	if l3 == 0 {
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if l4 < a {
			b = l4
		} else {
			b = a
		}
		if b == 0 {
		} else {
			base.MemoryCopy(m, l3, d, b)
		}
	}
	return a
}
func Fn2854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 531123, 190, 388837)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 59, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	return 1
a:
	return 0
}
func Fn2855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 531123, 202, 384611)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 59, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
	return 1
a:
	return 0
}
func Fn2885(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn4796(m, b, 837)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, d, 527483, 650)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3884(m, l0+28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3734(m, l0, 527483, 652)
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
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, d i
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if e != 0 {
		goto b
	}
	return -1
a:
	return d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if c != 0 {
		goto c
	}
	Fn2908(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return 0
c:
	g = m.T0[c].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = g
		goto a
	}
d:
	return 0
}
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, d i
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if e != 0 {
		goto b
	}
	return -1
a:
	return d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if c != 0 {
		goto c
	}
	Fn2911(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return 0
c:
	g = m.T0[c].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = g
		goto a
	}
d:
	return 0
}
func Fn3129(m *base.Module, l0 int32) int32 {
	var b, c, d, e, a, f, g, h i
	b = Fn3247(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 408 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520929, 79, 77531)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 6, 142, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn3240(m, l0)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn3154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, b i
	c = Fn3145(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c < 1 {
		b = c
	} else {
		d = 0
		switch l0 + -2 {
		case 0, 3:
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
			if f != 1 {
				b = d
			} else {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
				h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = h
				b = 1
			}
		default:
			b = d
		}
	}
	return b
}
func Fn3231(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j i
	_ = c
	c = Fn2963(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn3274(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn2988(m, b, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+56))
	Fn2977(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+56)) = 0
b:
	*I(p.Add(a, u(l0))) = 0
	return
a:
	return
}
func Fn3340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, c, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	e = *I(p.Add(a, v(u(l0))+72))
	f = Fn3130(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b != 0 {
		goto b
	}
	c = 64
c:
	j = Fn2110(m, c, l3, l4, l1, l2, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = h
	goto c
}
func Fn3399(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, o, c, d, q, e, r, h, j, s, l, n i
	f = 0
	b = f
a:
	g = b + 28
	if g == 420 {
		n = f
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	c = o
	d = l0
c:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = Fn3556(m, q)
	a = m.M
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = Fn3556(m, r)
	a = m.M
	if e != h {
		l = h
		goto d
	}
	j = 1
	s = i(*B(p.Add(a, u(c))))
	if s != 0 {
		c = c + j
		d = d + j
		goto c
	}
	l = e
d:
	if e-l != 0 {
		b = g
		goto a
	}
	n = b + 9499808
b:
	return n
}
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, Q, A, n, e, R, C, D, E, j, c, o, q, F, S i
	var r, T, U, V, G, H, W, X, Y, s, f, t, g, Z, J, K i
	var L, k, d, w, x, N, aa, y, ab, ac, ad, O, P, ae, af, ag i
	var z, ah, ai, l i
	_, _ = S, aa
	h = 0
	if l1 == h {
		l = h
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		l = h
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if Q == 0 {
		l = h
		goto a
	}
	A = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = n + -1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if R&4 == A {
		goto d
	}
	C = *I(p.Add(a, v(u(b))+8))
	D = 0
	if D < C {
		goto e
	}
	E = D
f:
	j = 0
	c = j
	o = j
	q = j
	F = j
g:
	if E == c {
		goto h
	}
	S = base.B2i32(e == c)
	if e == c {
		goto i
	}
	r = F
j:
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+o)), 0, 4)))
	V = Fn1357(m, U)
	a = m.M
	if e == c {
		goto k
	}
	G = 0
l:
	c = c + 1
	o = o + 4
	q = (r^-1)&32 + q + G
	F = r
	goto g
a:
	return l
b:
	f = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = t + -1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if Z&4 == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(f))+8))
	K = 0
	if K < J {
		goto n
	}
	L = K
o:
	k = 0
	d = k
	w = k
	x = k
	N = k
p:
	if L == d {
		goto q
	}
	aa = base.B2i32(g == d)
	if g == d {
		goto r
	}
	y = N
s:
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+w)), 0, 4)))
	ad = Fn1357(m, ac)
	a = m.M
	if g == d {
		goto t
	}
	O = 0
u:
	d = d + 1
	w = w + 4
	x = (y^-1)&32 + x + O
	N = y
	goto p
d:
	if n != 0 {
		goto v
	}
	s = 0
	goto b
e:
	E = C
	goto f
h:
	if n != 0 {
		goto w
	}
	H = 0
x:
	s = H
	goto b
i:
	r = -1
	goto j
k:
	G = V
	goto l
w:
	H = q
	goto x
v:
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+e<<2)), 0, 4)))
	Y = Fn1357(m, X)
	a = m.M
	s = Y + e<<5
	goto b
c:
	ah = Fn3429(m, l0, l1, A, l2, s, z, l3, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto y
	}
	l = ah
	goto a
m:
	if t != 0 {
		goto z
	}
	z = 0
	goto c
n:
	L = J
	goto o
q:
	if t != 0 {
		goto A
	}
	P = 0
B:
	z = P
	goto c
r:
	y = -1
	goto s
t:
	O = ad
	goto u
A:
	P = x
	goto B
z:
	ae = *I(p.Add(a, u(f)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+g<<2)), 0, 4)))
	ag = Fn1357(m, af)
	a = m.M
	z = ag + g<<5
	goto c
y:
	return 0
}
func Fn3764(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, c, d, b, e, f, h, k, j i
	a = l0
	c = l1
a:
	d = i(*S(p.Add(g, base.MemoryEA(m, v(u(a)), 0, 1))))
	if u(d+-65) < 26 {
		goto b
	}
	b = d
c:
	e = i(*S(p.Add(g, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u(e+-65) < 26 {
		goto d
	}
	f = e
e:
	if b != f {
		j = f
		goto f
	}
	h = 1
	k = i(*B(p.Add(g, u(a))))
	if k != 0 {
		a = a + h
		c = c + h
		goto a
	}
	j = b
f:
	return b - j
b:
	b = d ^ 32
	goto c
d:
	f = e ^ 32
	goto e
}
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, f, g, h, d, e, a i
	c = 0
	if l3 == c {
		goto b
	}
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if f&1 != 0 {
		a = c
		goto a
	}
b:
	g = Fn3771(m, l0, l3+l1, l2)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		a = c
		goto a
	}
	d = 1
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e == 0 {
		a = d
		goto a
	}
	*I(p.Add(b, u(l2))) = e + l3
	a = d
a:
	return a
c:
	return 0
}
func Fn3798(m *base.Module) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 12, 530304, 93)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn4780(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = c
	if c == 0 {
		goto c
	}
	return a
b:
	return 0
a:
	return 0
c:
	Fn3734(m, a, 530304, 98)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3800(m *base.Module, l0 int32) {
	a := m.M
	var g, l, b, h, j, c, d, e, k, n, f, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != 0 {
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
	c = j
f:
	if c == 0 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+8))
	e = 0
	if d == e {
		f = e
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k == 0 {
		f = e
		goto a
	}
	n = Fn4787(m, d, k+-1)
	a = m.M
	f = n
a:
	Fn3734(m, f, 530304, 110)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	c = c + -1
	goto f
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = l
	goto c
d:
	j = b
	goto e
g:
	return
h:
	return
}
func Fn3914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, f, d, g, h, j, k i
	if l0 != 0 {
		goto b
	}
	c = 0
c:
	b = Fn3499(m, c, 18)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d != g {
		goto d
	}
	return 1
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = e
	goto c
a:
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn3977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, c, d, e, f i
	if -1 < l1 {
		goto b
	}
	a = 2
c:
	if a == 0 {
		goto d
	}
	if l1 < 0 {
		goto e
	}
	c = 8388607
f:
	Fn2575(m, a, c&l1, l2, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return
d:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn2575(m, e, l1, l2, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
b:
	a = i(u(l1) >> 23)
	goto c
e:
	c = 2147483647
	goto f
a:
	return
}
func Fn4094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.M
	var a, c, d, f i
	a = 15
	c = 0
	for {
		if a < 0 {
			break
		}
		d = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0+a)), 0, 1))))
		f = i(j(d<<(uint(l1)%32)) | j(c))
		*B(p.Add(e, base.MemoryEA(m, v(u(l2+a)), 0, 1))) = b(f)
		a = a + -1
		c = i(u(d) >> (uint(8-l1) % 32))
		continue
		break
	}
	return
}
func Fn4318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, c, d, e, f, g, h, b i
	a = Fn1145(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		b = 0
		goto b
	}
	d = Fn1068(m, a, l1, l2)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	f = Fn4330(m, l0, 51, 4, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = 1
		goto b
	}
c:
	Fn1146(m, a)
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
func Fn4382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, f, c, d, e, g, h, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = Fn9471(m, j, k)
	a = m.M
	if f != 0 {
		b = f
	} else {
		c = 0
		d = *I(p.Add(a, u(l0)))
		if d == c {
			b = c
		} else {
			e = *I(p.Add(a, u(l1)))
			if e == 0 {
				b = c
			} else {
				if u(e) < u(d) {
					g = -1
				} else {
					g = 0
				}
				if u(d) < u(e) {
					h = 1
				} else {
					h = g
				}
				b = h
			}
		}
	}
	return b
}
func Fn4570(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn1098(m, 9587172, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
		goto b
	}
	d = Fn1207(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	if d != 0 {
		goto b
	}
	Fn4554(m, b)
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
func Fn4730(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, O, P, y, s, e, Q, f, z, A, g, B, C, R, D i
	var S, E, h, t, c, d, F, w, j, T, l, G, H, n, J, K i
	var U, L, V, N, o, x, q i
	_ = P
	r = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == r {
		q = r
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+20))
	if O == 0 {
		q = r
		goto c
	}
	P = 9391864
	if b == 0 {
		goto h
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if s != 0 {
		goto i
	}
	e = 1
j:
	Q = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if s != Q {
		h = e
		goto a
	}
	f = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, k[3]))
	if z < f {
		h = e
		goto a
	}
	if s != 0 {
		goto k
	}
	A = -1
l:
	if f < z {
		goto e
	}
	g = f<<2 + -4
	B = f + 1
m:
	C = B + -1
	if 1 <= C {
		goto n
	}
	t = 0
f:
	if t < 0 {
		q = 0
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+28))
	d = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
		goto o
	}
	if d != 0 {
		goto p
	}
o:
	if c != 0 {
		goto q
	}
	F = base.B2i32(d != 0)
r:
	x = F
g:
	q = i(u(x) >> 31)
c:
	return q
h:
	if b != 0 {
		goto s
	}
	y = 1
t:
	t = y
	goto f
s:
	y = -1
	goto t
i:
	e = -1
	goto j
a:
	t = h
	goto f
k:
	A = 1
	goto l
e:
	h = A
	goto a
n:
	R = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(R+g)), 0, 4)))
	S = *I(p.Add(a, k[4]))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(S+g)), 0, 4)))
	if u(E) < u(D) {
		h = e
		goto a
	}
	if u(E) <= u(D) {
		g = g + -4
		B = C
		goto m
	}
	goto e
p:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if w != 0 {
		goto u
	}
	j = 1
v:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if w != T {
		o = j
		goto b
	}
	l = *I(p.Add(a, v(u(c))+4))
	G = *I(p.Add(a, v(u(d))+4))
	if G < l {
		o = j
		goto b
	}
	if w != 0 {
		goto w
	}
	H = -1
x:
	if l < G {
		goto d
	}
	n = l<<2 + -4
	J = l + 1
y:
	K = J + -1
	if 1 <= K {
		goto z
	}
	x = 0
	goto g
q:
	F = -1
	goto r
u:
	j = -1
	goto v
b:
	x = o
	goto g
w:
	H = 1
	goto x
d:
	o = H
	goto b
z:
	U = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(U+n)), 0, 4)))
	V = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(V+n)), 0, 4)))
	if u(N) < u(L) {
		o = j
		goto b
	}
	if u(N) <= u(L) {
		n = n + -4
		J = K
		goto y
	}
	goto d
	goto d
}
func Fn5217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = c & 2
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 133, 1))))
	if d&4 == 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))))
	if e&128 == 0 {
		return 39
	}
a:
	return 0
b:
	if b == 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))))
	if f&4 != 0 {
		goto a
	}
	return 32
}
func Fn5350(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, d, e, b, f, g, h i
	a = Fn5349(m, l0)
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
	Fn2573(m, 524585, 397, 27690)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 11, 108, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn5351(m, a, l1)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn5401(m *base.Module, l0 int32, l1 int32) int32 {
	var c, d, e, f, a, g, b i
	c = Fn5402(m, l0, l1, 0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		b = 1
		goto b
	}
	Fn2571(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 521849, 432, 68615)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 11, 524299, a, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn5404(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, e, f, g, a, h, c i
	b = 1
	d = Fn5402(m, l0, l1, b)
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
	Fn2573(m, 521849, 441, 305164)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 11, 524299, a, a)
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
func Fn5451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, d, g, e, h, j, k, c i
	f = m.G0
	a = f - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = l1
	*I(p.Add(b, v(u(a))+4)) = a + 16
	d = Fn4789(m, l0, a+4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	e = 0
	if l0 == e {
		c = e
	} else {
		if d < 0 {
			c = e
		} else {
			h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
			if h <= d {
				c = 0
			} else {
				j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
				k = *I(p.Add(b, base.MemoryEA(m, v(u(j+d<<2)), 0, 4)))
				c = k
			}
		}
	}
	m.G0 = a + 32
	return c
}
func Fn5469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, d, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		d = c
		goto b
	}
	b = Fn5449(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	if b != 0 {
		d = b
		goto b
	}
	return 0
b:
	f = Fn4789(m, d, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= -1 {
		goto c
	}
	return 1
a:
	return 0
c:
	h = *I(p.Add(a, u(l0)))
	j = Fn4792(m, h, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return base.B2i32(j != 0)
}
func Fn5536(m *base.Module, l0 int32, l1 int32) int32 {
	var d, a, b, e, f, g, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	b = Fn5315(m, a, l1)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	c = 0
c:
	m.G0 = a + 16
	return c
b:
	f = Fn5528(m, l0, a, b)
	g = m.ExcPending
	if g == 0 {
		c = f
		goto c
	}
a:
	return 0
}
func Fn5732(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn4602(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn2603(m, d)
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
	Fn3734(m, h, 530774, 326)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn3734(m, l0, 530774, 328)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn5806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, t, f, g, h, w, x, Q, y, R, z, S, al, T, U i
	var k, r, V, aG, aH, am, aI, aJ, aK, W, aL, an, aM, ao, ap, A i
	var C, D, E, F, aq, G, ar, as, at, au, n, X, l, Y, aN, aO i
	var aP, aQ, aR, Z, aa, ab, ac, aS, av, aw, H, K, L, N, O, ax i
	var P, ay, az, aA, aB, o, ad, d, ae, aT, aU, aV, aW, aX, af, ag i
	var ah, q, ai, aY, aZ, a0, a1, a2, aC, a3, aD, a4, aE, aF, aj, s i
	var a5, a6, a7, a8, a9 i
	var ak j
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
d:
	aj = 56
	s = l0 + aj
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a6 = *I(p.Add(a, v(u(l0))+4))
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4))) = c
	*I(p.Add(a, v(u(s))+40)) = 793
	*J(p.Add(a, v(u(s))+32)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = ak
	a7 = (a6+-1)&7 | (a5<<2+aj)&aj
	*B(p.Add(a, u(s))) = b(a7)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 0
	a8 = i(*B(p.Add(a, u(l0))))
	a9 = a8 | 2
	*B(p.Add(a, u(l0))) = b(a9)
	return 1
a:
	goto d
b:
	if e != 128 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 10
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 24
	g = 65280
	h = 8
	w = t<<(uint(f)%32) | t&g<<(uint(h)%32) | (i(u(t)>>(uint(h)%32))&g | i(u(t)>>(uint(f)%32)))
	*I(p.Add(a, u(c))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = x<<(uint(f)%32) | x&g<<(uint(h)%32) | (i(u(x)>>(uint(h)%32))&g | i(u(x)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+4)) = Q
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	R = y<<(uint(f)%32) | y&g<<(uint(h)%32) | (i(u(y)>>(uint(h)%32))&g | i(u(y)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+8)) = R
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	S = z<<(uint(f)%32) | z&g<<(uint(h)%32) | (i(u(z)>>(uint(h)%32))&g | i(u(z)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+12)) = S
	if e != 128 {
		goto f
	}
	al = w
	T = 9479440
	U = -160
g:
	k = c + U
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k+172)), 0, 4)))
	V = 1020
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>14)&V)), 9475347, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>6)&V)), 9476370, 1))))
	am = 16
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(r&255<<2)), 9477393, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>22)&V)), 9478416, 1))))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	W = aG<<24 ^ al ^ aH<<(uint(am)%32) ^ aI<<8 ^ aJ ^ aK
	*I(p.Add(a, base.MemoryEA(m, v(u(k+176)), 0, 4))) = W
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(k+164)), 0, 4)))
	an = aL ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(k+180)), 0, 4))) = an
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(k+168)), 0, 4)))
	ao = aM ^ an
	*I(p.Add(a, base.MemoryEA(m, v(u(k+184)), 0, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(k+188)), 0, 4))) = ao ^ r
	ap = U + am
	if ap != 0 {
		al = W
		T = T + 4
		U = ap
		goto g
	}
h:
	goto a
e:
	if e == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 12
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 14
	goto c
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	C = 24
	D = 65280
	E = 8
	*I(p.Add(a, v(u(c))+16)) = A<<(uint(C)%32) | A&D<<(uint(E)%32) | (i(u(A)>>(uint(E)%32))&D | i(u(A)>>(uint(C)%32)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aq = F<<(uint(C)%32) | F&D<<(uint(E)%32) | (i(u(F)>>(uint(E)%32))&D | i(u(F)>>(uint(C)%32)))
	*I(p.Add(a, v(u(c))+20)) = aq
	if e != 192 {
		goto i
	}
	G = -168
	ar = w
	as = S
	at = Q
	au = R
	n = aq
	X = 9479440
j:
	l = c + G
	Y = 1020
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&Y)), 9475347, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&Y)), 9476370, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9477393, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&Y)), 9478416, 1))))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = aN<<24 ^ ar ^ aO<<16 ^ aP<<8 ^ aQ ^ aR
	*I(p.Add(a, base.MemoryEA(m, v(u(l+192)), 0, 4))) = Z
	aa = at ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l+196)), 0, 4))) = aa
	ab = au ^ aa
	*I(p.Add(a, base.MemoryEA(m, v(u(l+200)), 0, 4))) = ab
	ac = as ^ ab
	*I(p.Add(a, base.MemoryEA(m, v(u(l+204)), 0, 4))) = ac
	if G == 0 {
		goto h
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l+184)), 0, 4)))
	av = aS ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(l+208)), 0, 4))) = av
	aw = av ^ n
	*I(p.Add(a, base.MemoryEA(m, v(u(l+212)), 0, 4))) = aw
	G = G + 24
	ar = Z
	as = ac
	at = aa
	au = ab
	n = aw
	X = X + 4
	goto j
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, v(u(c))+24)) = H<<(uint(K)%32) | H&L<<(uint(N)%32) | (i(u(H)>>(uint(N)%32))&L | i(u(H)>>(uint(K)%32)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ax = O<<(uint(K)%32) | O&L<<(uint(N)%32) | (i(u(O)>>(uint(N)%32))&L | i(u(O)>>(uint(K)%32)))
	*I(p.Add(a, v(u(c))+28)) = ax
	if e != 256 {
		goto a
	}
	P = -192
	ay = w
	az = S
	aA = Q
	aB = R
	o = ax
	ad = 9479440
k:
	d = c + P
	ae = 1020
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&ae)), 9475347, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&ae)), 9476370, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9477393, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&ae)), 9478416, 1))))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	af = aT<<24 ^ ay ^ aU<<16 ^ aV<<8 ^ aW ^ aX
	*I(p.Add(a, base.MemoryEA(m, v(u(d+224)), 0, 4))) = af
	ag = aA ^ af
	*I(p.Add(a, base.MemoryEA(m, v(u(d+228)), 0, 4))) = ag
	ah = aB ^ ag
	*I(p.Add(a, base.MemoryEA(m, v(u(d+232)), 0, 4))) = ah
	q = az ^ ah
	*I(p.Add(a, base.MemoryEA(m, v(u(d+236)), 0, 4))) = q
	if P == 0 {
		goto a
	}
	ai = 1020
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>22)&ai)), 9475347, 1))))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 4)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>14)&ai)), 9476370, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>6)&ai)), 9477393, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&255<<2)), 9478416, 1))))
	aC = aY<<24 ^ aZ ^ a0<<16 ^ a1<<8 ^ a2
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = aC
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d+212)), 0, 4)))
	aD = a3 ^ aC
	*I(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 4))) = aD
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d+216)), 0, 4)))
	aE = a4 ^ aD
	*I(p.Add(a, base.MemoryEA(m, v(u(d+248)), 0, 4))) = aE
	aF = aE ^ o
	*I(p.Add(a, base.MemoryEA(m, v(u(d+252)), 0, 4))) = aF
	P = P + 32
	ay = af
	az = q
	aA = ag
	aB = ah
	o = aF
	ad = ad + 4
	goto k
}
func Fn5824(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3736(m, b, c, 521775, 51)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3736(m, l0, 416, 521775, 53)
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
func Fn5867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = l0 + 624
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if c&2 == 0 {
		goto c
	}
	d = Fn4101(m, b, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
d:
	return 0
b:
	return 1
c:
	f = Fn4102(m, b, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	goto b
a:
	return 0
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, h, d, c i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i, i) i)(m, l0, l1, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g == 0 {
		c = b
	} else {
		d = 1
		if l2 == 0 {
			c = d
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
			c = d
		}
	}
	return c
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = -1
	*I(p.Add(a, u(l1))) = 6
	*J(p.Add(a, v(u(l1))+8)) = -4294967284
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4))) = l3
	*I(p.Add(a, v(u(l1))+4)) = i(u(l2) >> 3)
	d = i(*B(p.Add(a, v(u(l1))+52)))
	e = d | 2
	*B(p.Add(a, v(u(l1))+52)) = b(e)
	if l0 != 0 {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = f
	} else {
		c = 0
	}
	*I(p.Add(a, v(u(l1))+200)) = c
	return
}
func Fn6218(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c, e i
	if l0 == 0 {
		return 1
	}
	a = -16
b:
	b = a + 4
	if b != 0 {
		goto c
	}
	return 0
a:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(l1)), 16, 4)))
	return base.B2i32(e&c != 0)
c:
	c = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[5]))), 0, 4)))
	if c&l0 == 0 {
		a = b
		goto b
	}
	goto a
	goto a
}
func Fn6360(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	if l0 == 0 {
		return 1
	}
	a = -16
b:
	b = a + 4
	if b != 0 {
		goto c
	}
	return 0
a:
	return base.B2i32(c&l1 != 0)
c:
	c = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[6]))), 0, 4)))
	if c&l0 == 0 {
		a = b
		goto b
	}
	goto a
	goto a
}
func Fn6828(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d i
	a = Fn3731(m, 40, 527936, 89)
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
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = 0
		*I(p.Add(b, u(a))) = c
		d = a
	}
	return d
}
func Fn6924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, f, d, b, g, j, c, k, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	if e != 0 {
		goto b
	}
	f = 64
c:
	d = 0
	if l1 == d {
		c = d
		goto a
	}
	b = l1
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
		c = d
		goto a
	}
	j = Fn9471(m, 366773, g)
	a = m.M
	if j != 0 {
		goto e
	}
	c = b
a:
	if c != 0 {
		goto f
	}
	return -2
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = h
	goto c
f:
	k = Fn3848(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	return k
e:
	b = b + 20
	goto d
g:
	return 0
}
func Fn6930(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	Fn5714(m, l0+32)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3734(m, c, 532211, 99)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, v(u(l0))+8))
	Fn3736(m, e, f, 532211, 101)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		base.MemoryFill(m, l0, i(0), i(48))
		return
	}
a:
	return
}
func Fn6941(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	Fn5714(m, l0+4)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, c, 529078, 154)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+16))
	f = *I(p.Add(a, v(u(l0))+20))
	Fn3736(m, e, f, 529078, 155)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		base.MemoryFill(m, l0, i(0), i(48))
		return
	}
a:
	return
}
func Fn6994(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, f, g, h, j, k, l, n, a i
	b = 0
	c = Fn6987(m, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn3790(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		a = b
		goto b
	}
	g = Fn3775(m, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		a = b
		goto b
	}
	j = Fn3788(m, l0, 5, 1)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		a = b
		goto b
	}
	l = Fn6988(m, l0, l1)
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
func Fn7005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, j, k, b i
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if e == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, v(u(l2))+8))
	if f == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, g, 529037, 421)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 0
	*I(p.Add(a, u(l0))) = d
	j = Fn3858(m, l2, l0, d, l1)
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
func Fn7040(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	if l0 == 0 {
		goto b
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if c&1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 525616, 152, 27008)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 220, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
c:
	return l0 + 9
a:
	return 0
}
func Fn7053(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d i
	a = Fn3731(m, 12, 525695, 91)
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
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 0
		*I(p.Add(b, u(a))) = c
		d = a
	}
	return d
}
func Fn7096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h, j i
	d = Fn7097(m, l0, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		return 0
	}
	b = l0 + 8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if l1 != 1 {
		goto b
	}
	f = Fn3438(m, c, b, 0, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
b:
	h = Fn3439(m, c, b, 0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn7174(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3736(m, b, c, 522553, 875)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, e, 522553, 876)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3734(m, l0, 522553, 877)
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
func Fn7225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, f, d i
	if l0 != 0 {
		e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = e
	} else {
		c = 0
	}
	a = Fn3731(m, 28, 522500, 381)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
		*I(p.Add(b, u(a))) = c
		d = a
	}
	return d
}
func Fn7258(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, d i
	if l0 != 0 {
		e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = e
	} else {
		c = 0
	}
	a = Fn4604(m, c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4)))
		*I(p.Add(b, v(u(a))+92)) = g & -61441
		h = *I(p.Add(b, v(u(a))+92))
		*I(p.Add(b, v(u(a))+92)) = h | 4096
		d = a
	}
	return d
}
func Fn7298(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3448(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn5714(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3736(m, e, f, 521343, 101)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l0, 521343, 102)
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
func Fn7328(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, d, j, b, k, l i
	_, _ = f, k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if c != 2 {
		d = c
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+12))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+136))
	d = h
b:
	if d != 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+64))
	b = 0
	k = Fn7334(m, l0, j, b, b, b)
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
func Fn7332(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 8, 528414, 273)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn4025(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = c
	if c == 0 {
		goto c
	}
	return a
b:
	return 0
a:
	return 0
c:
	Fn3734(m, a, 528414, 280)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	d = Fn9564(m, b)
	a = m.M
	if d != 0 {
		return 0
	}
a:
	e = Fn7330(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = *I(p.Add(a, u(l0)))
		if c != 0 {
			g = Fn9562(m, c)
			a = m.M
		}
		return e
	}
	return 0
}
func Fn7401(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn3067(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn5714(m, b+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3742(m, b, 148, 530932, 352)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	Fn7345(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn7747(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h, j, k, l, n, o i
	_ = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch d {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	return 1
a:
	Fn7756(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto g
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = Fn1260(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	goto a
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	b = l0 + 12
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = Fn9066(m, f)
	a = m.M
	h = *I(p.Add(a, u(b)))
	Fn9058(m, h)
	a = m.M
	switch g + 1 {
	case 0:
		goto d
	case 1:
		goto d
	default:
	}
c:
	j = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 28
d:
	goto a
b:
	return 0
}
func Fn7821(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	Fn5714(m, l0+4)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, c, 532374, 114)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+16))
	f = *I(p.Add(a, v(u(l0))+20))
	Fn3736(m, e, f, 532374, 115)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		base.MemoryFill(m, l0, i(0), i(40))
		return
	}
a:
	return
}
func Fn8027(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9012(m, 88)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 9686184
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 0
	base.MemoryFill(m, a+8, i(0), i(80))
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	return l0
}
func Fn8415(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a == 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4))) = a
	if a != l0+12 {
		goto b
	}
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(d)
	return l0
a:
	return l0
b:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, a, e-a)
	c = m.M
	goto a
}
func Fn8425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 155, 1))))
	if c < 0 {
		e = *I(p.Add(a, v(u(b))+144))
		f = *I(p.Add(a, v(u(b))+148))
		Fn7948(m, l0, e, f)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		return
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = d
	return
}
func Fn8531(m *base.Module, l0 int32) {
	b := m.M
	var a, d, e, f, c i
	a = 168
	for {
		d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+i(k[7]))), 0, 1))))
		if -1 < d {
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[8]))), 0, 4)))
			f = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[9]))), 0, 4)))
			Fn9018(m, e, f<<2)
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
func Fn8537(m *base.Module, l0 int32) {
	b := m.M
	var a, d, e, f, c i
	a = 288
	for {
		d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+i(k[10]))), 0, 1))))
		if -1 < d {
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[11]))), 0, 4)))
			f = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[12]))), 0, 4)))
			Fn9018(m, e, f<<2)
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
func Fn8544(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f i
	_ = d
	a = base.AtomicLoad32_8u(m, i(0), i(17640536))
	if a&1 != 0 {
		goto b
	}
	b = Fn8947(m, 17640536)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = Fn9255(m, 3651, 0, 1024)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn8949(m, 17640536)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	return 14761792
a:
	return 0
}
func Fn8548(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f i
	_ = d
	a = base.AtomicLoad32_8u(m, i(0), i(17640556))
	if a&1 != 0 {
		goto b
	}
	b = Fn8947(m, 17640556)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = Fn9255(m, 3653, 0, 1024)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn8949(m, 17640556)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	return 14761804
a:
	return 0
}
func Fn8584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, b, f i
	c = l1 + -1
	if 16 < u(c) {
		d = 390790
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 9695948, 4)))
		d = e
	}
	b = Fn7940(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, u(b))) = 9694872
	return b
}
func Fn9305(m *base.Module, l0 int32, l1 int32) int32 {
	var c, a, d, e, b i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn9306(m, l0, l1, 17643900, 17643916, 8, a+12)
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	if d != 0 {
		b = 0
	} else {
		b = 17643900
	}
	return b
}
func Fn9463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var a, b, c, e, f, g, h, j, d i
	a = 0
	if l2 == a {
		d = a
		goto a
	}
	b = l0
	c = l1
	e = l2
b:
	f = i(*B(p.Add(k, base.MemoryEA(m, v(u(b)), 0, 1))))
	g = i(*B(p.Add(k, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f != g {
		goto c
	}
	h = 1
	j = e + -1
	if j != 0 {
		b = b + h
		c = c + h
		e = j
		goto b
	}
	d = a
a:
	return d
c:
	d = f - g
	goto a
}
func Fn9528(m *base.Module, l0 int32) {
	var e u
	a := m.M
	var q, r, c, s, h, j, t, w, x, y, z, A, l, f, C, D i
	var E, F, g, G, H, J, K, L, d, n, N, o i
	_, _, _, _ = r, x, A, E
	q = 0
	r = base.AtomicFence(m)
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17643168, 4)))
	if c == q {
		goto a
	}
	s = 17643168
	h = 17691452
	j = -100
f:
	t = *I(p.Add(a, base.MemoryEA(m, 17691452, 0, 4)))
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, 17643168, 0, 4)))
	if w != c {
		goto d
	}
	x = base.AtomicFence(m)
	y = *I(p.Add(a, k[13]))
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, k[14]))
	if z != c {
		goto d
	}
	A = base.AtomicFence(m)
	l = j + 2
	if l != 0 {
		j = l
		goto f
	}
b:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, k[13]))
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != C {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, 17643168, 0, 4)))
	if D != c {
		goto e
	}
g:
	E = Fn9367(m, s, 0, c, -1)
	a = m.M
	F = *I(p.Add(a, k[14]))
	if F == c {
		goto g
	}
e:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, k[13]))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(g), base.Ui32(g+-1)))
	if g != G {
		goto e
	}
d:
	H = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17691452, 4)))
	if J == H {
		goto a
	}
	K = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(K)
	n = 1
h:
	N = Fn9158(m, 17643168, d+15)
	a = m.M
	if N != 0 {
		goto c
	}
	o = n + -1
	if o == 0 {
		goto c
	}
	n = o
	goto h
a:
	return
c:
	m.G0 = d + 16
	goto a
	goto c
}
func Fn9543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, g, d, h, j, k, l, n, o, q, r, s, t, w i
	f = m.G0
	e = f - 16
	m.G0 = e
	c = e + 8
	g = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+376)), 0, 4)))
	if c == 0 {
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(h)
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 109, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(j)
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 110, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(k)
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(l)
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(n)
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 113, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(o)
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 114, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(q)
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 115, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(r)
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 8))) = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = Fn9156(m, s, l1&255)
	a = m.M
	Fn9333(m, e+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	m.G0 = e + 16
	return t
}
func Fn9560(m *base.Module, l0 int32) int32 {
	var c u
	d := m.M
	var a, e, b i
b:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch a&2147483647 + -2147483646 {
	case 0:
		b = 6
		goto a
	case 1:
		goto c
	default:
	}
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(d, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(a), base.Ui32(a+1)))
	if e != a {
		goto b
	}
	return 0
a:
	return b
c:
	b = 10
	goto a
}
func Fn9613(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a i
	var e, f j
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn9612(m, a, l1, l2, l3, l4, 0)
	b = m.M
	e = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	f = *J(p.Add(b, u(a)))
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	m.G0 = a + c
	return
}
func Fn9685(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, h, j, c, k i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17823752, 4)))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(17704340), 4)))))
	if f != 0 {
		goto b
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn29035(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	Fn16275(m, e, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	c = 0
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(17704340), 4)))))
	if k == c {
		goto c
	}
b:
	return
a:
	return
}
func Fn9779(m *base.Module, l0 int32) {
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
	return
}
func Fn9871(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = -1
	*I(p.Add(a, v(u(l0))+112)) = b
	*I(p.Add(a, v(u(l0))+84)) = b
	c = *I(p.Add(a, v(u(l0))+164))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 668, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, c, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9875(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, g, h, f, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	c = 1
	d = l0 + b>>(uint(c)%32) + 168
	e = *I(p.Add(a, v(u(l0))+176))
	if b&c == 0 {
		f = e
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4)))
		f = h
	}
	j = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return base.I64_extend_i32_u(base.B2i32(j == 0))
}
func Fn9887(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, g, h, f, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	c = 1
	d = l0 + b>>(uint(c)%32) + 168
	e = *I(p.Add(a, v(u(l0))+176))
	if b&c == 0 {
		f = e
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4)))
		f = h
	}
	j = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return base.I64_extend_i32_u(base.B2i32(-1 < j))
}
func Fn9888(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, g, h, f, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	c = 1
	d = l0 + b>>(uint(c)%32) + 168
	e = *I(p.Add(a, v(u(l0))+176))
	if b&c == 0 {
		f = e
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4)))
		f = h
	}
	j = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return base.I64_extend_i32_u(base.B2i32(0 < j))
}
func Fn10124(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, k, q, r, c, s, d, l, g, n i
	var e j
	f = Fn9798(m, 296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if f == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		c = Fn10571(m, f, q, r)
		a = m.M
		s = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(s)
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
		*I(p.Add(a, u(c))) = 9738428
		*I(p.Add(a, v(u(c))+136)) = 0
	}
	return f
}
func Fn10125(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, k, q, r, c, s, d, l, g, n i
	var e j
	f = Fn9798(m, 296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if f == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		c = Fn10571(m, f, q, r)
		a = m.M
		s = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(s)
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
		*I(p.Add(a, u(c))) = 9741544
		*I(p.Add(a, v(u(c))+136)) = 0
	}
	return f
}
func Fn10126(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, k, q, r, c, s, d, l, g, n i
	var e j
	f = Fn9798(m, 296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if f == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		c = Fn10571(m, f, q, r)
		a = m.M
		s = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(s)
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
		*I(p.Add(a, u(c))) = 9739988
		*I(p.Add(a, v(u(c))+136)) = 0
	}
	return f
}
func Fn10127(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, k, q, r, c, s, d, l, g, n i
	var e j
	f = Fn9798(m, 296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if f == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		c = Fn10571(m, f, q, r)
		a = m.M
		s = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(s)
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
		*I(p.Add(a, u(c))) = 9739208
		*I(p.Add(a, v(u(c))+136)) = 0
	}
	return f
}
func Fn10708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if b != 1 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if c != 0 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if d&1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	e = Fn28764(m, l1, 1453901, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return
a:
	Fn10709(m, l0, 75805, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
b:
	return
}
func Fn10717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, j, d, e, f, g, h i
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if j != 1 {
		g = base.I32_extend16_s(c)
		h = base.I32_extend16_s(b)
		return base.B2i32(h < g) - base.B2i32(g < h)
	}
	d = 65535
	e = c & d
	f = b & d
	return base.B2i32(u(f) < u(e)) - base.B2i32(u(e) < u(f))
}
func Fn10783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, b i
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
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 208, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = base.B2i32(h == l)
b:
	return b
a:
	return 0
}
func Fn10817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 412, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d != 0 {
		if l2&32 == 0 {
			base.MemoryFill(m, l1, i(0), i(40))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
			return 0
		}
		return 1
	}
	return 0
}
func Fn10828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 412, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d != 0 {
		if l2&32 == 0 {
			base.MemoryFill(m, l1, i(0), i(40))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
			return 0
		}
		return 1
	}
	return 0
}
func Fn10835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 408, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn27274(m, l3, l1, l2, l4, f, l5)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn10885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = 100
	f = *I(p.Add(a, u(l1)))
	c = 10000
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	j = *I(p.Add(a, v(u(l1))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = base.I64_extend_i32_u(e*b+f*c+g)*1000000 + base.I64_extend_i32_u(h*b+j*c+k)
	return 0
}
func Fn10893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, f, k, a, c, g, l, h, j i
	if l2 == 0 {
	} else {
		e = 8
		if u(l2) < u(e) {
			f = l2
		} else {
			f = e
		}
		k = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = l1
		c = k + 7
		g = f
		for {
			l = i(*B(p.Add(d, base.MemoryEA(m, v(u(c)), 0, 1))))
			*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))) = b(l)
			h = -1
			j = g + h
			if j != 0 {
				a = a + 1
				c = c + h
				g = j
				continue
			}
			break
			break
		}
	}
	return 8
}
func Fn11083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, a, e, b i
	c = i(u(l1)>>5)&134217720 + l1&255
	d = l3 & 1
	if d != 0 {
		a = c
	} else {
		a = i(u(c+7) >> 3)
	}
	e = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if d != 0 {
		b = e
	} else {
		b = i(u(e+7) >> 3)
	}
	*I(p.Add(f, base.MemoryEA(m, v(u(l4)), 0, 4))) = base.B2i32(u(b) < u(a)) - base.B2i32(u(a) < u(b))
	return 1
}
func Fn11295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b i
	var c j
	d = m.G0
	b = d - 16
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	if u(l3) < 8 {
		if l3 == 0 {
		} else {
			base.MemoryCopy(m, l1, b+8, l3)
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
	}
	return l1 + 8
}
func Fn11398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b i
	var c j
	d = m.G0
	b = d - 16
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	if u(l3) < 8 {
		if l3 == 0 {
		} else {
			base.MemoryCopy(m, l1, b+8, l3)
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
	}
	return l1 + 8
}
func Fn11576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, d, j, k, l, n, o, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	f = *I(p.Add(a, v(u(l0))+116))
	g = Fn12049(m, e, f, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 1
		goto b
	}
	d = 1
	j = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = Fn9863(m, k, l1, 13, 0, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	o = 1
	*B(p.Add(a, v(u(l0))+105)) = b(o)
	c = 0
b:
	return c
a:
	return 0
}
func Fn11577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1426204, 9)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn11581(m *base.Module, l0 int32) int64 {
	b := m.M
	var d, a, e, f, g, h i
	var k, c j
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 732, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	k = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8)))
	m.G0 = a + 16
	if g != 0 {
		c = 0
	} else {
		c = k
	}
	return c
}
func Fn12033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 2 {
		b = 0
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 672, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = base.B2i32(k == c)
b:
	return b
a:
	return 0
}
func Fn12140(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, k, l, n, o, q, d, e i
	var r, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	r = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = i(*B(p.Add(a, v(u(l0))+105)))
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	if d != 0 {
		e = n
	} else {
		e = 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if d != 0 {
		f = 0
	} else {
		f = r ^ -1
	}
	return f
}
func Fn12223(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, d i
	Fn12206(m, l0+160)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+36)) = c
		*B(p.Add(a, v(u(l0))+40)) = b(c)
		g = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = d
	*I(p.Add(a, v(u(l0))+84)) = d
	return
}
func Fn12331(m *base.Module, l0 int32) {
	a := m.M
	var c, e, d, f i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+84)) = c
	e = i(*B(p.Add(a, v(u(l0))+200)))
	if e != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+196)) = d
		*B(p.Add(a, v(u(l0))+200)) = b(d)
		f = *I(p.Add(a, v(u(l0))+184))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+184)) = 0
	}
	return
}
func Fn12382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	b = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if e != b {
		goto a
	}
	f = Fn13023(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		d = b
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, v(u(c))+52)) = j | 32
a:
	d = 0
c:
	return d
b:
	return 0
}
func Fn12383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	b = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if e != b {
		goto a
	}
	f = Fn13023(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		d = b
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, v(u(c))+52)) = j | 32
a:
	d = 0
c:
	return d
b:
	return 0
}
func Fn12580(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if b == 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 98, 1))))
	if 12 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&5248 != 0 {
		d = 2
		goto b
	}
a:
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	d = g
b:
	return d
c:
	return 0
}
func Fn12644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, f, e i
	c = 1
	g = Fn12006(m, l0, l1, 0, c, c, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = c
		goto b
	}
	d = 1
	j = Fn12006(m, l0, l1, d, 2, d, 15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		e = d
		goto b
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = f
	e = 0
b:
	return e
a:
	return 0
}
func Fn12686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, f, e i
	c = 1
	g = Fn12006(m, l0, l1, 0, c, c, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = c
		goto b
	}
	d = 1
	j = Fn12006(m, l0, l1, d, 2, d, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		e = d
		goto b
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = f
	e = 0
b:
	return e
a:
	return 0
}
func Fn12970(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 20)
	a = m.M
	return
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
	return
}
func Fn12977(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 20)
	a = m.M
	return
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
	return
}
func Fn12981(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 20)
	a = m.M
	return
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
	return
}
func Fn12987(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17820976, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[15])) = c
		*B(p.Add(a, k[16])) = b(c)
		e = *I(p.Add(a, k[17]))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, k[17])) = 0
	}
	return
}
func Fn12989(m *base.Module) {
	a := m.M
	var g, h, c, e, f, l, n i
	var d, o, q, r, s, t j
	_ = l
	g = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17820940, 4))) = g
	h = m.G0
	c = h - 32
	e = c + 16
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d
	f = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = d
	o = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, 17820916, 0, 8))) = o
	q = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, 17820924, 0, 8))) = q
	r = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, 17820932, 0, 8))) = r
	l = 0
	n = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17820944, 1))) = b(n)
	s = j(*U(p.Add(a, k[18])))
	t = *J(p.Add(a, k[19]))
	*J(p.Add(a, base.MemoryEA(m, 0, 17820952, 8))) = s<<56 + t<<24
	return
}
func Fn13032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	b = 1
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if d != b {
		goto a
	}
	e = Fn13023(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		c = b
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 448, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = k
a:
	c = 0
c:
	return c
b:
	return 0
}
func Fn13362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = *I(p.Add(a, u(l1)))
	k = Fn25174(m, d, f, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn13382(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, c, j, k i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))))
	if d != 1 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	e = *I(p.Add(a, v(u(l0))+216))
	f = *I(p.Add(a, v(u(l0))+228))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	c = m.T0[h].(func(*base.Module, i, i, i) i)(m, b, e, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+156)) = c
	Fn13124(m, l0, c)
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
func Fn13384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, j, k, l i
	_, _, _ = e, g, k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if d == 1 {
		goto b
	}
	b = 963669
c:
	e = Fn28764(m, l2, b, 3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9813(m, l2, 46)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+140))
	j = Fn9478(m, c)
	a = m.M
	k = Fn28764(m, l2, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	b = 764914
	goto c
a:
	return
}
func Fn13386(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, a i
	if l0 != l1 {
		b = 3
		if l0 == b {
			a = b
		} else {
			if l1 == 3 {
				a = b
			} else {
				switch l0 + -2 {
				case 0, 2:
					if (l1+-2)&-3 != 0 {
						c = 1
					} else {
						c = 4
					}
					a = c
				default:
					a = 1
				}
			}
		}
		return a
	}
	return l0
}
func Fn13445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e i
	d = m.G0
	a = d - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if l1 == c {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l1
	Fn52178(m, 1241, 0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return base.B2i32(l1 != c)
b:
	return 0
}
func Fn13561(m *base.Module, l0 int32) int64 {
	b := m.M
	var a d
	a = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 128, 8)))
	if base.F64_le(a, d(-9.223372036854776e+18)) == 0 {
		if base.F64_gt(a, d(9.223372036854775e+18)) == 0 {
			return base.I64_trunc_sat_f64_s(base.F64_nearest(a))
		}
		return 9223372036854775807
	}
	return j(-9223372036854775807 - 1)
}
func Fn13610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, l, n, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 3 {
		c = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 540, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, b, l1)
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
func Fn13628(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, b, f, g, h i
	var k, c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if d != 0 {
		c = 4611686018427387904
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 188, 4)))
	k = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = k | j(-9223372036854775807-1)
a:
	return c
b:
	return 0
}
func Fn13669(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, c, g, h, k i
	var l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	m.T0[e].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+120))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	l = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = l
b:
	return
a:
	return
}
func Fn13826(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.M
	var c, a, d, e, f i
	var g j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn65689(m, d, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn27277(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 16
		return g
	}
a:
	return 0
}
func Fn14069(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19249(m, l0+60)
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
func Fn14081(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19253(m, l0+60)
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
func Fn14093(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19270(m, l0+60)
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
func Fn14177(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22477(m, l0+60)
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
func Fn14189(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22590(m, l0+60)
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
func Fn14201(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22593(m, l0+60)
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
func Fn14213(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22535(m, l0+60)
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
func Fn14225(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22466(m, l0+60)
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
func Fn14237(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19265(m, l0+60)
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
func Fn14302(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16474(m, l0+60)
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
func Fn14442(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16487(m, l0+60)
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
func Fn14466(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19350(m, l0+60)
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
func Fn14478(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19347(m, l0+60)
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
func Fn14526(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19281(m, l0+60)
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
func Fn14627(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn52066(m, c)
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
		f = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, f)
		a = m.M
		g = *I(p.Add(a, v(u(l0))+24))
		if g == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+24)) = 0
		}
		return l0
	}
}
func Fn14634(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn52066(m, c)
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
		f = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, f)
		a = m.M
		g = *I(p.Add(a, v(u(l0))+24))
		if g == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+24)) = 0
		}
		return l0
	}
}
func Fn14756(m *base.Module, l0 int32) {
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
	return
}
func Fn14759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	j = m.T0[c].(func(*base.Module, i, i, i, i, i, i) i)(m, b, l0, e, f, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		return 1
	}
a:
	return 0
b:
	return 0
}
func Fn14773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	m.T0[c].(func(*base.Module, i, i, i, i, i, i, i))(m, b, l0, e, f, g, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn14969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn15023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var a, b, c, e i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0+l1<<3+84)), 0, 4)))
	if a == 0 {
		goto a
	}
	if a == l2 {
		goto a
	}
	b = a
b:
	c = *I(p.Add(d, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn15025(m, l0, l1, b)
	d = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	if c != l2 {
		b = c
		goto b
	}
a:
	return
c:
	return
}
func Fn15047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, e, f, g, h, l, n, o, q, r, b, j, t, w i
	var s i
	k = 26
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 2))))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 2))))
	if u(c) < u(d) {
		goto b
	}
	e = d
c:
	f = 0
	if e == f {
		b = f
		goto a
	}
	g = l0 + k
	h = l1 + k
	l = e
d:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if n != o {
		goto e
	}
	q = 1
	r = l + -1
	if r != 0 {
		g = g + q
		h = h + q
		l = r
		goto d
	}
	b = f
a:
	if b != 0 {
		goto f
	}
	j = d - c
g:
	if j != 0 {
		s = j
		goto h
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, u(l0)))
	s = t - w
h:
	return i(u(s) >> 31)
b:
	e = c
	goto c
e:
	b = n - o
	goto a
f:
	j = b
	goto g
}
func Fn15120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn15162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, g, h, j, e, f i
	if l1 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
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
		e = *I(p.Add(a, u(l1)))
		f = 0
		*I(p.Add(a, u(l1))) = f
		if e == f {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		Fn9018(m, l1, 28)
		a = m.M
	}
	return
}
func Fn15304(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g, j i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9959752
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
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
	Fn9018(m, l0, 20)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn15353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn15481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn15483(m *base.Module, l0 int32) {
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
	return
}
func Fn15500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, j, k, l, n, o, q, c, r, s, t i
	var w, x, y, z, A, B i
	if l1 == 0 {
	} else {
		d = l1
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			b = d + 44
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+24))
				h = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			j = i(*S(p.Add(a, v(u(b))+23)))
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
			c = d + 8
			r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
			if -1 < r {
			} else {
				s = *I(p.Add(a, v(u(c))+24))
				t = *I(p.Add(a, v(u(c))+32))
				Fn9018(m, s, t&2147483647)
				a = m.M
			}
			w = i(*S(p.Add(a, v(u(c))+23)))
			if -1 < w {
			} else {
				x = *I(p.Add(a, v(u(c))+12))
				y = *I(p.Add(a, v(u(c))+20))
				Fn9018(m, x, y&2147483647)
				a = m.M
			}
			z = i(*S(p.Add(a, v(u(c))+11)))
			if -1 < z {
			} else {
				A = *I(p.Add(a, u(c)))
				B = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, A, B&2147483647)
				a = m.M
			}
			Fn9018(m, d, 80)
			a = m.M
			if e != 0 {
				d = e
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c i
	if l1 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn15912(m, l1, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = *I(p.Add(a, u(l1)))
	c = 0
	*I(p.Add(a, u(l1))) = c
	if b == c {
		goto c
	}
	Fn9058(m, b)
	a = m.M
c:
	Fn9018(m, l1, 28)
	a = m.M
a:
	return
b:
	return
}
func Fn15741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c i
	if l1 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn15914(m, l1, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = *I(p.Add(a, u(l1)))
	c = 0
	*I(p.Add(a, u(l1))) = c
	if b == c {
		goto c
	}
	Fn9058(m, b)
	a = m.M
c:
	Fn9018(m, l1, 28)
	a = m.M
a:
	return
b:
	return
}
func Fn15954(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	Fn3229(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto c
	}
	Fn3229(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != 0 {
		Fn9016(m, d)
		a = m.M
	}
	return
a:
	return
}
func Fn16037(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
		*I(p.Add(a, v(u(l0))+32)) = 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	return l0
}
func Fn16079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_, _ = b, d
	if l1 == 134 {
		goto a
	}
	if l1 != 84 {
		goto b
	}
	b = Fn9646(m, l0, 827945)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto c
	}
	return
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	return
a:
	d = Fn9646(m, l0, 827919)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
}
func Fn16105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9012(m, 48)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l1
	e = Fn16125(m, a+8, l3)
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
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, a, 48)
	b = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn16124(m *base.Module, l0 int32) {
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
	return
}
func Fn16156(m *base.Module, l0 int32) {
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
	return
}
func Fn16224(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, c, j, t, f, g, h, l, n, w, x, y, z, e i
	var o, A, q, C, D i
	_ = x
	r = 0
	s = m.G0
	d = s - 528
	m.G0 = d
	c = d + 16
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(r)
	j = l0 + -120
	if 89 < u(j) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 11141184, 4)))
	f = c
	g = t
	h = 511
d:
	if h == 0 {
		goto e
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(l)
	n = 1
	if l != 0 {
		f = f + n
		g = g + n
		h = h + -1
		goto d
	}
a:
	y = i(*B(p.Add(a, u(c))))
	if y == 0 {
		goto f
	}
	z = Fn9471(m, c, 276951)
	a = m.M
	if z != 0 {
		goto b
	}
f:
	e = 0
g:
	o = c + e
	if 511 == e {
		goto h
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[20]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(A)
	q = e + 1
	if q != 14 {
		e = q
		goto g
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	*I(p.Add(a, u(d))) = l0
	Fn52178(m, 3501, 0, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	m.G0 = d + 528
	return
c:
	x = Fn9475(m, l0, c, 512)
	a = m.M
	goto a
e:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(w)
	goto a
h:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(C)
	goto b
i:
	return
}
func Fn16276(m *base.Module) {
	var g u
	a := m.M
	var c, h, d, j, l, n, o, e, q, r, s, t, f, b, v, w i
	var x i
	_, _, _, _, _ = l, n, s, w, x
	c = 17823660
	h = i(*B(p.Add(a, base.MemoryEA(m, 17823660, 0, 1))))
	if h&15 != 0 {
		goto b
	}
	d = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if j == d {
		goto c
	}
b:
	l = Fn9547(m, c, 0)
	a = m.M
c:
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17823744, 4)))
	e = o + -1
	*I(p.Add(a, k[21])) = e
	if e != 0 {
		goto a
	}
	q = 17823688
	r = *I(p.Add(a, base.MemoryEA(m, 17823688, 0, 4)))
	if r != 0 {
		goto d
	}
	s = Fn9521(m, q, 1)
	a = m.M
a:
	x = Fn9550(m, 17823660)
	a = m.M
	return
d:
	t = *I(p.Add(a, base.MemoryEA(m, 17823688, 12, 4)))
	if t == 0 {
		goto e
	}
	f = 17823696
f:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17823696, 0, 4)))
	v = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(b), base.Ui32(b+1)))
	if b != v {
		goto f
	}
	w = Fn9368(m, f, 1)
	a = m.M
e:
	goto a
}
func Fn16280(m *base.Module, l0 int32) {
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
				Fn9018(m, b, 84)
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
func Fn16568(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	_ = h
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	if g != 1 {
		goto a
	}
	h = Fn14703(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn16584(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, g, h i
	var j f
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 1))))
	b = 64 - d
	c = i(1) << (uint(b) % 32)
	*I(p.Add(a, v(u(l0))+20)) = c
	if u(b) < 29 {
		goto a
	}
	Fn9770(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = Fn9012(m, i(8)<<(uint(b)%32))
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, v(u(l0))+16)) = g
		j = *F(p.Add(a, v(u(l0))+28))
		*I(p.Add(a, v(u(l0))+24)) = base.I32_trunc_sat_f32_u(base.F32_mul(j, base.F32_convert_i32_u(c)))
		return
	}
b:
	return
}
func Fn16620(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	_ = h
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	if g != 1 {
		goto a
	}
	h = Fn14703(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn16719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f != 4 {
		goto c
	}
	g = Fn12996(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	j = Fn12995(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn16740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f != 4 {
		goto c
	}
	g = Fn12996(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	j = Fn12995(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn16789(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, k, l, n i
	var c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 105, 1))))
	if e != 1 {
		goto a
	}
	f = *I(p.Add(a, u(b)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 244, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h != 0 {
		c = 0
		goto c
	}
a:
	c = 1
c:
	l = *I(p.Add(a, v(u(l0))+112))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = c
	return
b:
	return
}
func Fn16842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	b = 1
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if d != b {
		goto a
	}
	e = Fn16659(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		c = b
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 448, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = k
a:
	c = 0
c:
	return c
b:
	return 0
}
func Fn16858(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, d, e, f, g, h i
	var k, c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 1))))
	if d != 1 {
		goto a
	}
	e = i(*B(p.Add(a, v(u(b))+57)))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 776, 4)))
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	c = k + 1
	*J(p.Add(a, v(u(l0))+216)) = c
	return c
b:
	return 0
}
func Fn17642(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a i
	b = 0
	if u((l1+-48)&255) < 10 {
		a = b
	} else {
		if u((l1&-33+-65)&255) < 26 {
			a = b
		} else {
			if u(l1+-45) < 2 {
				a = b
			} else {
				if l1 == 95 {
					a = b
				} else {
					if l1 == 126 {
						a = b
					} else {
						a = 1
					}
				}
			}
		}
	}
	return a
}
func Fn17797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = (d - c) >> 3
	if u(l1) <= u(b) {
		if u(b) <= u(l1) {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c + l1<<3
		}
		return
	}
	Fn17810(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn17938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b j
	var c, d, e i
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
	*I(p.Add(a, v(u(l0))+28)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	d = Fn9478(m, l1)
	a = m.M
	Fn17649(m, l0, l1, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn18218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	b = 1
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if d != b {
		goto a
	}
	e = Fn18217(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		c = b
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 448, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = k
a:
	c = 0
c:
	return c
b:
	return 0
}
func Fn18317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if c != 0 {
		goto a
	}
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	Fn15255(m, e, l0+164)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 1
	*B(p.Add(a, v(u(l0))+160)) = b(g)
a:
	return l0 + 164
b:
	return 0
}
func Fn18656(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, g, h i
	var j f
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 1))))
	b = 64 - d
	c = i(1) << (uint(b) % 32)
	*I(p.Add(a, v(u(l0))+20)) = c
	if u(b) < 29 {
		goto a
	}
	Fn9770(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = Fn9012(m, i(8)<<(uint(b)%32))
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, v(u(l0))+16)) = g
		j = *F(p.Add(a, v(u(l0))+28))
		*I(p.Add(a, v(u(l0))+24)) = base.I32_trunc_sat_f32_u(base.F32_mul(j, base.F32_convert_i32_u(c)))
		return
	}
b:
	return
}
func Fn18745(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	_, _ = f, k
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = Fn28317(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = Fn28314(m, j)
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
func Fn18764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, k i
	var l j
	_ = f
	b = m.G0
	c = Fn9646(m, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = k
a:
	return
c:
	e = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	if e == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = b
	f = Fn9042(m, i(l))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn19144(m *base.Module, l0 int32) float64 {
	c := m.M
	var e, a, f, g i
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 309592
	Fn52178(m, 1815, 0, a)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(g)
	m.G0 = a + 16
	return d(0)
}
func Fn19208(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, g, h, j, e, k, l i
	_ = h
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 560, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, l0, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	e = 4
	if (base.B2i32(u(e) < u(d))|i(u(e)>>(uint(d)%32)))&1 == 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+184))
		if k != 0 {
		} else {
			l = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))) = b(l)
		}
	}
	return
}
func Fn20160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	b = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if e != b {
		goto a
	}
	f = Fn13023(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		d = b
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, v(u(c))+52)) = j | 32
a:
	d = 0
c:
	return d
b:
	return 0
}
func Fn20383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, j, k, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e != 16 {
		b = c
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if f != 15060140 {
			b = c
		} else {
			d = *I(p.Add(a, u(l1)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if g != 0 {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
				if h != 0 {
					b = c
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					if j != 0 {
						b = c
					} else {
						k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
						b = base.B2i32(1 < u(k))
					}
				}
			}
		}
	}
	return b
}
func Fn20414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e i
	d = m.G0
	a = d - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if l1 == c {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l1
	Fn52178(m, 1241, 0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return base.B2i32(l1 != c)
b:
	return 0
}
func Fn20448(m *base.Module, l0 int32) {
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
	return
}
func Fn20478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn20532(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10213084
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6944, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+v(k[22]))) = e
	Fn27256(m, b)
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
		return l0
	}
}
func Fn20598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	_, _ = c, f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<3)), 14775920, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.I32_wrap_i64(j(v(h)>>(uint(base.I64_extend_i32_u(l2))%64)))&1 != 0 {
		goto a
	}
	c = Fn28764(m, l1, 545297, 3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = Fn9478(m, b)
	a = m.M
	f = Fn28764(m, l1, b, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
b:
	return
}
func Fn20612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn26873(m, l0, l1, b, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == 0 {
		goto b
	}
	f = Fn28764(m, l1, 1015363, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l2)))
	j = *I(p.Add(a, v(u(l2))+4))
	Fn26873(m, l0, l1, h, j)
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
func Fn20657(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 20)
	a = m.M
	return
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
	return
}
func Fn20666(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var A, c, C, f, D, e, o, g, q, E, k, r, l, F, G, J i
	var K, s, L i
	var d, t, w, x, n, y, z j
	A = m.G0
	c = A - 32
	m.G0 = c
	C = m.G0
	f = C - 16
	m.G0 = f
	if -1 < l2 {
		d = l2
		e = c
	} else {
		D = 45
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(D)
		d = 0 - l2
		e = c + 1
	}
	o = Fn65655(m, f+15, d)
	a = m.M
	g = e + o
	if o&1 != 0 {
		q = g + -1
		t = 10
		w = base.I64_div_u_s(d, t)
		E = base.I32_wrap_i64(d-w*t) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(E)
		k = q
		x = w
	} else {
		k = g
		x = d
	}
	if u(k) <= u(e) {
	} else {
		r = k
		n = x
		for {
			l = r + -2
			y = 100
			z = base.I64_div_u_s(n, y)
			F = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n-z*y)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(F)
			if u(e) < u(l) {
				r = l
				n = z
				continue
			}
			break
			break
		}
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(G)
	m.G0 = f + 16
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = Fn9478(m, c)
	a = m.M
	s = 0
	Fn20661(m, J, l1, c, K, s, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		return 0
	}
	m.G0 = c + 32
	return l0
}
func Fn20667(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var y, c, z, d, l, e, n, A, f, o, g, C, D, E, F, q i
	var G i
	var r, s, t, k, w, x j
	y = m.G0
	c = y - 32
	m.G0 = c
	z = m.G0
	d = z - 16
	m.G0 = d
	if -1 < l2 {
	} else {
	}
	l = Fn65655(m, d+15, l2)
	a = m.M
	e = c + l
	if l&1 != 0 {
		n = e + -1
		r = 10
		s = base.I64_div_u_s(l2, r)
		A = base.I32_wrap_i64(l2-s*r) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(A)
		f = n
		t = s
	} else {
		f = e
		t = l2
	}
	if u(f) <= u(c) {
	} else {
		o = f
		k = t
		for {
			g = o + -2
			w = 100
			x = base.I64_div_u_s(k, w)
			C = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(k-x*w)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(C)
			if u(c) < u(g) {
				o = g
				k = x
				continue
			}
			break
			break
		}
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(D)
	m.G0 = d + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = Fn9478(m, c)
	a = m.M
	q = 0
	Fn20661(m, E, l1, c, F, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		return 0
	}
	m.G0 = c + 32
	return l0
}
func Fn20893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, d i
	e = Fn20891(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		d = 1
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4)))
	j = *I(p.Add(a, v(u(b))+336))
	c = Fn26140(m, g, b, h, j, 2, 1427773)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	d = base.B2i32(c == 0)
b:
	return d
a:
	return 0
}
func Fn21203(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 240)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21208(m *base.Module, l0 int32) {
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
func Fn21209(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 240)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21211(m *base.Module, l0 int32) {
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
func Fn21213(m *base.Module, l0 int32) {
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
func Fn21748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, d, k, l, e i
	_ = f
	if l1 == 0 {
		goto a
	}
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(c)
	f = Fn21551(m, l0+4, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-16)), 0, 4)))
	d = l0 + 136 + j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if k != 0 {
		e = 0
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = l
c:
	return e
b:
	return 0
}
func Fn22037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, j i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if d != 1 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+12))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+12))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 4)))
	if c == 0 {
		goto a
	}
	Fn27324(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22182(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, c, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+12))
	if e != 0 {
		goto a
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	g = *I(p.Add(a, v(u(l1))+248))
	if g != 0 {
		goto c
	}
	c = 1
d:
	h = *I(p.Add(a, v(u(l1))+260))
	*I(p.Add(a, v(u(l0))+20)) = c * h
a:
	*I(p.Add(a, v(u(l0))+12)) = l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 4)))
	*B(p.Add(a, v(u(l0))+17)) = b(base.B2i32(j != 0))
	return
c:
	c = f
	goto d
}
func Fn22293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, h, j, d, e, k, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if c == 0 {
		return 0
	}
	b = c
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if j < 0 {
		goto b
	}
	d = b + 8
c:
	e = Fn9471(m, d, l1)
	a = m.M
	k = base.B2i32(e == 0)
	if e == 0 {
		goto d
	}
	f = *I(p.Add(a, u(b)))
	if f != 0 {
		b = f
		goto a
	}
d:
	return k
b:
	d = h
	goto c
}
func Fn22296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, h, j, d, e, k, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if c == 0 {
		return 0
	}
	b = c
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if j < 0 {
		goto b
	}
	d = b + 8
c:
	e = Fn9471(m, d, l1)
	a = m.M
	k = base.B2i32(e == 0)
	if e == 0 {
		goto d
	}
	f = *I(p.Add(a, u(b)))
	if f != 0 {
		b = f
		goto a
	}
d:
	return k
b:
	d = h
	goto c
}
func Fn22327(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 20)
	a = m.M
	return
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
	return
}
func Fn22331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn22337(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g, j i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9959752
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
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
	Fn9018(m, l0, 20)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn22401(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if d != 1 {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
		c = e + 1
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
		if c == 0 {
		} else {
			f = *I(p.Add(a, u(b)))
			base.MemoryFill(m, f, i(0), c)
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
	return
}
func Fn22427(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17901788, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[23])) = c
		*B(p.Add(a, k[24])) = b(c)
		e = *I(p.Add(a, k[25]))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, k[25])) = 0
	}
	return
}
func Fn22428(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17901808, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[26])) = c
		*B(p.Add(a, k[27])) = b(c)
		e = *I(p.Add(a, k[28]))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, k[28])) = 0
	}
	return
}
func Fn22429(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17901828, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[29])) = c
		*B(p.Add(a, k[30])) = b(c)
		e = *I(p.Add(a, k[31]))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, k[31])) = 0
	}
	return
}
func Fn22430(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17901848, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[32])) = c
		*B(p.Add(a, k[33])) = b(c)
		e = *I(p.Add(a, k[34]))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, k[34])) = 0
	}
	return
}
func Fn22431(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17901868, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[35])) = c
		*B(p.Add(a, k[36])) = b(c)
		e = *I(p.Add(a, k[37]))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, k[37])) = 0
	}
	return
}
func Fn22464(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	_ = f
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10270160
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	if e == 0 {
		goto a
	}
	f = Fn13846(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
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
func Fn22533(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	_ = f
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10270516
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	if e == 0 {
		goto a
	}
	f = Fn13846(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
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
func Fn22768(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, o, c, h, j, k, l, q, d, n i
	b = l0 + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
	} else {
		f = 0
		*I(p.Add(a, u(b))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
		g = 18399584
		*I(p.Add(a, v(u(b))+8)) = g
		*I(p.Add(a, v(u(b))+4)) = g
		o = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = o
		c = e
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if h != 0 {
				c = h
				continue
			}
			break
			break
		}
	}
	j = *I(p.Add(a, u(b)))
	if j == 0 {
	} else {
		k = 0
		*I(p.Add(a, u(b))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
		l = 18399584
		*I(p.Add(a, v(u(b))+8)) = l
		*I(p.Add(a, v(u(b))+4)) = l
		q = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = q
		d = j
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if n != 0 {
				d = n
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn22840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9012(m, 20)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l1
	e = Fn22848(m, a+8, l3)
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
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, a, 20)
	b = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn22866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f i
	if l1 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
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
		e = *I(p.Add(a, u(l1)))
		f = 0
		*I(p.Add(a, u(l1))) = f
		if e == f {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		Fn9018(m, l1, 44)
		a = m.M
	}
	return
}
func Fn22906(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10272000
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if d == 0 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		e = *I(p.Add(a, u(b)))
		*J(p.Add(a, u(b))) = 0
		if e == 0 {
		} else {
			Fn22866(m, b, e)
			a = m.M
		}
		Fn9018(m, b, 16)
		a = m.M
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		if f == 0 {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		g = *I(p.Add(a, u(c)))
		*J(p.Add(a, u(c))) = 0
		if g == 0 {
		} else {
			Fn22866(m, c, g)
			a = m.M
		}
		Fn9018(m, c, 16)
		a = m.M
	}
	return l0
}
func Fn22918(m *base.Module, l0 int32) {
	b := m.M
	var d, a, e, f, g i
	var c j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 24, 4)))
	*J(p.Add(b, u(a))) = c
	m.T0[f].(func(*base.Module, i, i, i))(m, l0, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn22973(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+16))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 32)
	a = m.M
	return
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
	return
}
func Fn22991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	Fn52178(m, 6008, 0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 1
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23044(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var c, d, f, a, g i
	c = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if c != l1 {
		d = Fn9478(m, l1)
		e = m.M
		f = 511
		if u(d) < u(f) {
			a = d
		} else {
			a = f
		}
		if a == 0 {
		} else {
			base.MemoryCopy(m, c, l1, a)
		}
		g = 0
		*B(p.Add(e, base.MemoryEA(m, v(u(c+a)), 0, 1))) = b(g)
		return base.B2i32(511 < u(d))
	}
	return 0
}
func Fn23045(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var c, d, e, a, g i
	c = l0 + 656
	if c != l1 {
		d = Fn9478(m, l1)
		f = m.M
		e = 32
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
		return base.B2i32(32 < u(d))
	}
	return 0
}
func Fn23069(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+16))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 32)
	a = m.M
	return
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
	return
}
func Fn23079(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 20)
	a = m.M
	return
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
	return
}
func Fn23282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	b = Fn23119(m, l1, 1, l0+124)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if g != 0 {
		goto c
	}
	c = k
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
b:
	return base.B2i32(b == 0)
a:
	return 0
c:
	c = j + 1
	goto d
}
func Fn23286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	b = Fn23119(m, l1, 1, l0+144)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if g != 0 {
		goto c
	}
	c = k
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
b:
	return base.B2i32(b == 0)
a:
	return 0
c:
	c = j + 1
	goto d
}
func Fn23482(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17902232, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[38])) = c
		*B(p.Add(a, k[39])) = b(c)
		e = *I(p.Add(a, k[40]))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, k[40])) = 0
	}
	return
}
func Fn23554(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, e, a, d, f i
	b = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = 43
	d = Fn23550(m, l0, b, b, a+8, b, l1)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = 10278476
	m.G0 = a + 16
	return d
}
func Fn23745(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, b, k, l, e, n, o, c, q, r, s i
	var f j
	g = m.G0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	k = *I(p.Add(a, v(u(d))+1024))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1096, 4)))
	if l != 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 4))) = e
	n = *I(p.Add(a, v(u(b))+632))
	o = *I(p.Add(a, v(u(b))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 652, 4))) = e + n + o
b:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = c
	*I(p.Add(a, v(u(b))+44)) = c
	*I(p.Add(a, v(u(b))+52)) = c
	*I(p.Add(a, v(u(b))+56)) = 14814388
	*I(p.Add(a, v(u(b))+48)) = b + 52
	*I(p.Add(a, v(u(b))+60)) = b + 56
	Fn52153(m, b+4)
	a = m.M
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+636)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4))) = 1
	q = *I(p.Add(a, v(u(l0))+4))
	Fn24192(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
a:
	return l0
c:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn23880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, g, a, e, h, j, k, l, f i
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	c = 1
	d = 9359917
	g = m.G0
	a = g - 432
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 416, 8))) = 0
	base.MemoryFill(m, a, i(0), i(413))
	Fn12245(m, a+20, c, d, d)
	b = m.M
	*I(p.Add(b, v(u(a))+420)) = 4414
	*I(p.Add(b, v(u(a))+416)) = 512374
	e = 0
	*I(p.Add(b, v(u(a))+16)) = e
	*I(p.Add(b, v(u(a))+4)) = 1
	*I(p.Add(b, u(a))) = c
	Fn15005(m, a+424, l1+860, a)
	b = m.M
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 428, 4)))
	m.G0 = a + 432
	if h != e {
		f = 0
		goto a
	}
	j = *I(p.Add(b, v(u(l0))+4))
	k = Fn23881(m, l0, j, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = k
a:
	*I(p.Add(b, u(l0))) = f
	return l0
b:
	return 0
}
func Fn23997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, c, f, g i
	b = l1
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	if d == 3 {
		goto a
	}
	f = Fn10632(m, c, 1048)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f == 0 {
		b = b + 4
		goto b
	}
	return 1
a:
	return base.B2i32(c != 0) | base.B2i32(d == 3)
c:
	return 0
}
func Fn24020(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
	} else {
		Fn9018(m, c, 12)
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
func Fn24108(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
			d = 0
			*I(p.Add(b, v(u(a))+12)) = d
			e = *I(p.Add(b, u(a)))
			if c == d {
			} else {
				Fn9058(m, c)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if e != 0 {
				a = e
				continue
			}
			break
			break
		}
	}
	return
}
func Fn24158(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var d, c, f, e, g, h, j i
	_ = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5144, 4)))
	if d != 0 {
		e = d
		goto a
	}
	c = Fn52206(m, 513, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+v(k[41]))) = c
	if c == 0 {
		goto c
	}
	e = c
a:
	g = Fn9465(m, e, l1)
	a = m.M
	h = *I(p.Add(a, v(u(l0))+v(k[41])))
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 512, 1))) = b(j)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 5152, 8))) = l2
c:
	return
b:
	return
}
func Fn24163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, q, d, c, f, e, r, g, s, h, j, t, w i
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	d = 0
	c = -40
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[42]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[43]))), 0, 4)))
	if l2 < e {
		goto a
	}
	if f+e <= l2 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+(l2-e)<<(uint(g)%32)+d<<(uint(g)%32))), 0, 4)))
	j = s
c:
	t = *I(p.Add(a, v(u(b))+12))
	Fn24160(m, l0, n, j, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
func Fn24228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+8))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l1, 24)
	a = m.M
	return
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
	return
}
func Fn24249(m *base.Module, l0 int32) {
	a := m.M
	var j, K, d, y, z, k, b, l, n, o, L, N, A, C, D, e i
	var f, O, P, Q, E, q, F, r, c, s, t, w, R, S, G, H i
	var J, g, h, T, U, V, x, W, X i
	_ = W
	j = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17696812, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	y = 1031983
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if z == j {
		e = y
		f = j
		goto a
	}
	k = d + 1
	b = y
	l = z
c:
	n = l & 255
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if o != 0 {
		goto d
	}
	e = b
	f = n
a:
	O = Fn9245(m, f)
	a = m.M
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	Q = Fn9245(m, P)
	a = m.M
	if O-Q == 0 {
		goto e
	}
	E = 1057771
	q = 0
	F = i(*B(p.Add(a, u(d))))
	if F == q {
		g = E
		h = q
		goto b
	}
	r = d + 1
	c = E
	s = F
f:
	t = s & 255
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if w != 0 {
		goto g
	}
	g = c
	h = t
b:
	T = Fn9245(m, h)
	a = m.M
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	V = Fn9245(m, U)
	a = m.M
	if T-V != 0 {
		goto h
	}
e:
	x = 0
	W = Fn24115(m, l0, 3720, x, 1, x, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto i
	}
h:
	return
j:
	e = C
	f = j
	goto a
d:
	if l&255 == o {
		goto k
	}
	L = Fn9245(m, n)
	a = m.M
	N = Fn9245(m, o)
	a = m.M
	if L != N {
		e = b
		f = n
		goto a
	}
k:
	A = 1
	C = b + A
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if D != 0 {
		k = k + A
		b = C
		l = D
		goto c
	}
	goto j
l:
	g = H
	h = q
	goto b
g:
	if s&255 == w {
		goto m
	}
	R = Fn9245(m, t)
	a = m.M
	S = Fn9245(m, w)
	a = m.M
	if R != S {
		g = c
		h = t
		goto b
	}
m:
	G = 1
	H = c + G
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if J != 0 {
		r = r + G
		c = H
		s = J
		goto f
	}
	goto l
i:
	return
}
func Fn24254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, c, f, g, h, j, k, l, n i
	_ = d
	d = Fn28764(m, l0+24, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, v(u(l0))+24))
	f = *I(p.Add(a, v(u(l0))+28))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, b, c, c+f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = j * n
		return
	}
a:
	return
}
func Fn24428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, e, 20000, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4))) = h
	}
	m.G0 = b + 16
	return c
}
func Fn24432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, j i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, e, 20000, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 2))) = h(j)
	}
	m.G0 = b + 16
	return c
}
func Fn24434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g i
	var h j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, e, 20000, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = h
	}
	m.G0 = b + 16
	return c
}
func Fn24436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g i
	var h j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, e, 20000, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = h
	}
	m.G0 = b + 16
	return c
}
func Fn24438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, e, 20000, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4))) = h
	}
	m.G0 = b + 16
	return c
}
func Fn24440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, e, 20000, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4))) = h
	}
	m.G0 = b + 16
	return c
}
func Fn24442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, e, 20000, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4))) = h
	}
	m.G0 = b + 16
	return c
}
func Fn24661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = 1
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
b:
	return b
a:
	return 0
}
func Fn24666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	var f j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 13
	*I(p.Add(b, v(u(a))+8)) = 72354
	f = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = f
	d = Fn20805(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn24668(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	var f j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 11
	*I(p.Add(b, v(u(a))+8)) = 72208
	f = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = f
	d = Fn20805(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn25019(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, o, c, h, j, k, l, q, d, n i
	b = l0 + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
	} else {
		f = 0
		*I(p.Add(a, u(b))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
		g = 18399584
		*I(p.Add(a, v(u(b))+8)) = g
		*I(p.Add(a, v(u(b))+4)) = g
		o = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = o
		c = e
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if h != 0 {
				c = h
				continue
			}
			break
			break
		}
	}
	j = *I(p.Add(a, u(b)))
	if j == 0 {
	} else {
		k = 0
		*I(p.Add(a, u(b))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
		l = 18399584
		*I(p.Add(a, v(u(b))+8)) = l
		*I(p.Add(a, v(u(b))+4)) = l
		q = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = q
		d = j
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if n != 0 {
				d = n
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	var d, e, f, c, g, h i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = base.I32_wrap_i64(b)
	g = Fn14619(m, l0, f, c, c+base.I32_wrap_i64(j(v(b)>>32))<<2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn25160(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, a, e, k, f, l, g, n, h i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if d == 0 {
	} else {
		a = d * l1
		e = d
		for {
			k = *I(p.Add(c, v(u(l0))+132))
			f = k + i(u(a)>>3)
			l = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
			g = 1
			n = i(j(l) | j(g<<(uint(a&7)%32)))
			*B(p.Add(c, u(f))) = b(n)
			h = e + -1
			if h != 0 {
				a = a + g
				e = h
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25321(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn14606(m, l0+60)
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
func Fn25333(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn14612(m, l0+60)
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
func Fn25542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4)))
	if b != 0 {
		goto a
	}
	c = 0
	Fn52178(m, 1046, c, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
c:
	return base.B2i32(b == 0)
a:
	e = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1076, 4)))
	g = Fn52155(m, e, b, f)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
		j = *I(p.Add(a, v(u(l0))+1076))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
		goto c
	}
b:
	return 0
}
func Fn25599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ap, y, c, O, P, aq, Q, ar, k, e, as, D, R, at, E i
	var S, au, z, av, T, aw, A, ax, U, f, V, W, X, ay, az, aA i
	var Y, l, r, aB, aC, Z, aD, aE, aF, aa, n, ab, ac, s, ad, F i
	var ae, af, aG, aH, t, ag, G, ah, ai, aI, aJ, C, w, K, o, aj i
	var aK, aL, aM, x, aN, aO, ak, aP, al, aQ, am, L, aR, aS, an, aT i
	var ao, aU, aV, aW, aX, q, g, aY, aZ, a0, a1, N i
	var a2 j
	d = l1
	ap = m.G0
	y = ap - 16
	m.G0 = y
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if c == 0 {
		goto o
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 8))) = a2
	O = y + 4
	P = 0
	if d == 411 {
		N = P
		goto k
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if aq&1 != 0 {
		N = P
		goto k
	}
	if 528 < d {
		goto p
	}
	if 442 < d {
		goto q
	}
	if 291 < d {
		goto r
	}
	if d == 0 {
		goto s
	}
	Q = 41
	if d != Q {
		goto b
	}
	ar = *I(p.Add(a, u(c)))
	k = ar + 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(k) <= u(e) {
		goto t
	}
g:
	q = Q
	g = e
e:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(aY) < u(g+2) {
		goto u
	}
	aZ = *I(p.Add(a, v(u(c))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(aZ+g)), 0, 2))) = h(q)
	a0 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = a0 + 2
a:
	N = c
k:
	*I(p.Add(a, v(u(l0))+36)) = N
o:
	m.G0 = y + 16
	return
b:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(aU) < u(ao+2) {
		goto v
	}
	aV = *I(p.Add(a, v(u(c))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(aV+ao)), 0, 2))) = h(d)
	aW = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = aW + 2
	goto a
s:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(L) < 2 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(aR) < u(L) {
		goto a
	}
	aS = *I(p.Add(a, v(u(c))+48))
	an = L + -2
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(aS+an)), 0, 2))))
	if aT != 59 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = an
	goto a
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	aj = o + 4
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(aK) < u(K+aj) {
		goto w
	}
	aL = *I(p.Add(a, u(O)))
	aM = *I(p.Add(a, v(u(c))+48))
	x = aM + K
	aN = i(u(o) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 3, 1))) = b(aN)
	*B(p.Add(a, v(u(x))+2)) = b(o)
	aO = 4
	*B(p.Add(a, v(u(x))+1)) = b(aO)
	if d == 1107 {
		goto x
	}
	ak = 82
y:
	*B(p.Add(a, u(x))) = b(ak)
	if o == 0 {
		goto m
	}
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, x+4, aL, o)
m:
	aP = *I(p.Add(a, v(u(c))+8))
	al = aP + aj
	*I(p.Add(a, v(u(c))+8)) = al
	am = al
z:
	*I(p.Add(a, u(c))) = am
	goto a
t:
	aa = e + -2
	if u(aa) < u(k) {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+e+-4)), 0, 2))))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+aa)), 0, 2))))
	if ac != 1100 {
		goto n
	}
	if ab != 40 {
		goto n
	}
	s = e + -4
	*I(p.Add(a, v(u(c))+8)) = s
	ad = 1102
	if u(s) < u(k) {
		q = ad
		g = s
		goto e
	}
	F = e + -6
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+F)), 0, 2))))
	if u(F) < u(k) {
		goto h
	}
	af = n + s
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-3)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-4)), 0, 1))))
	if aG<<8|aH&254 != 1102 {
		goto h
	}
	if ae != 44 {
		goto h
	}
	C = 1103
	w = e + -8
i:
	*I(p.Add(a, v(u(c))+8)) = w
	q = C
	g = w
	goto e
c:
	A = 76
	ax = *I(p.Add(a, u(c)))
	U = ax + 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(f) < u(U) {
		l = f
		r = A
		goto f
	}
	V = f + -2
	if u(V) < u(U) {
		l = f
		r = A
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	X = W + f
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+-3)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+-4)), 0, 1))))
	if ay<<8|az&254 != 1100 {
		l = f
		r = A
		goto f
	}
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(W+V)), 0, 2))))
	if aA != 44 {
		l = f
		r = A
		goto f
	}
	Y = f + -4
	*I(p.Add(a, v(u(c))+8)) = Y
	l = Y
	r = 77
f:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(aB) < u(l+2) {
		goto A
	}
	aC = *I(p.Add(a, v(u(c))+48))
	Z = aC + l
	aD = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1, 1))) = b(aD)
	*B(p.Add(a, u(Z))) = b(r)
	aE = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = aE + 2
	goto a
d:
	as = *I(p.Add(a, u(c)))
	D = as + 2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(R) < u(D) {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	E = R
B:
	S = at + -4 + E
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(S+2)), 0, 2))))
	z = E + -2
	if u(z) < u(D) {
		T = 1111
		goto C
	}
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	T = av
C:
	switch au&65535 + -43 {
	case 0, 2:
		goto D
	default:
		goto c
	}
p:
	if 651 < d {
		goto E
	}
	if 610 < d {
		goto F
	}
	if d == 529 {
		goto c
	}
	if d != 545 {
		goto b
	}
	goto d
q:
	switch d + -482 {
	case 0, 2:
		goto l
	case 1:
		goto b
	default:
	}
	if d == 443 {
		goto d
	}
	if d != 474 {
		goto b
	}
	goto d
r:
	if d == 292 {
		goto d
	}
	if d != 377 {
		goto b
	}
	goto d
E:
	if 848 < d {
		goto G
	}
	if d == 652 {
		goto c
	}
	if d == 827 {
		goto c
	}
	goto b
F:
	if d == 611 {
		goto c
	}
	if d != 628 {
		goto b
	}
	goto d
G:
	if d == 1107 {
		goto l
	}
	if d != 849 {
		goto b
	}
	goto d
D:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(T*12)), 10740233, 1))))
	if aw != 1 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = z
	if u(D) <= u(z) {
		E = z
		goto B
	}
	goto c
A:
	aF = 1
	*B(p.Add(a, v(u(c))+4)) = b(aF)
	goto a
n:
	if ac != 1101 {
		goto g
	}
	if ab != 40 {
		goto g
	}
	t = e + -4
	*I(p.Add(a, v(u(c))+8)) = t
	ag = 1104
	if u(t) < u(k) {
		q = ag
		g = t
		goto e
	}
	G = e + -6
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+G)), 0, 2))))
	if u(G) < u(k) {
		goto j
	}
	ai = n + t
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+-3)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+-4)), 0, 1))))
	if aI<<8|aJ&254 != 1104 {
		goto j
	}
	if ah != 44 {
		goto j
	}
	C = 1105
	w = e + -8
	goto i
h:
	if ae != 504 {
		q = ad
		g = s
		goto e
	}
	C = 1110
	w = F
	goto i
j:
	if ah != 504 {
		q = ag
		g = t
		goto e
	}
	C = 1110
	w = G
	goto i
w:
	aQ = 1
	*B(p.Add(a, v(u(c))+4)) = b(aQ)
	am = K
	goto z
x:
	ak = 83
	goto y
v:
	aX = 1
	*B(p.Add(a, v(u(c))+4)) = b(aX)
	goto a
u:
	a1 = 1
	*B(p.Add(a, v(u(c))+4)) = b(a1)
	goto a
}
func Fn26058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c, d, g, h i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l0 <= b {
		d = b
		goto b
	}
c:
	e = Fn26054(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l1))+12))
	if c < l0 {
		goto c
	}
	d = c
b:
	if d <= l0 {
		goto d
	}
e:
	Fn26057(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+12))
	if l0 < h {
		goto e
	}
d:
	return
a:
	return
}
func Fn26116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, c, f, g, d, h, j, k, l, n, o i
	_, _, _ = g, l, o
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
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1080, 4)))
	if d == 0 {
		goto d
	}
	if d != l2 {
		goto e
	}
d:
	h = Fn22698(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+1080))
	l = Fn22699(m, h, l3, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	o = Fn9550(m, b)
	a = m.M
	return
a:
	return
}
func Fn26220(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var z, c, A, f, C, e, o, g, q, D, k, r, l, E, F, G i
	var I, J i
	var d, s, t, w, n, x, y j
	z = m.G0
	c = z - 32
	m.G0 = c
	A = m.G0
	f = A - 16
	m.G0 = f
	if -1 < l1 {
		d = l1
		e = c
	} else {
		C = 45
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(C)
		d = 0 - l1
		e = c + 1
	}
	o = Fn65655(m, f+15, d)
	a = m.M
	g = e + o
	if o&1 != 0 {
		q = g + -1
		s = 10
		t = base.I64_div_u_s(d, s)
		D = base.I32_wrap_i64(d-t*s) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(D)
		k = q
		w = t
	} else {
		k = g
		w = d
	}
	if u(k) <= u(e) {
	} else {
		r = k
		n = w
		for {
			l = r + -2
			x = 100
			y = base.I64_div_u_s(n, x)
			E = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n-y*x)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(E)
			if u(e) < u(l) {
				r = l
				n = y
				continue
			}
			break
			break
		}
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(F)
	m.G0 = f + 16
	G = Fn9478(m, c)
	a = m.M
	I = Fn52246(m, l0, c, G, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		return 0
	}
	m.G0 = c + 32
	return base.B2i32(I != 0)
}
func Fn26224(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.M
	var x, a, y, d, l, e, n, z, f, o, g, A, C, D, E, F i
	var q, r, s, k, t, w j
	x = m.G0
	a = x - 32
	m.G0 = a
	y = m.G0
	d = y - 16
	m.G0 = d
	if -1 < l1 {
	} else {
	}
	l = Fn65655(m, d+15, l1)
	c = m.M
	e = a + l
	if l&1 != 0 {
		n = e + -1
		q = 10
		r = base.I64_div_u_s(l1, q)
		z = base.I32_wrap_i64(l1-r*q) | 48
		*B(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 1))) = b(z)
		f = n
		s = r
	} else {
		f = e
		s = l1
	}
	if u(f) <= u(a) {
	} else {
		o = f
		k = s
		for {
			g = o + -2
			t = 100
			w = base.I64_div_u_s(k, t)
			A = i(*H(p.Add(c, base.MemoryEA(m, v(u(base.I32_wrap_i64(k-w*t)<<1)), 11140344, 2))))
			*H(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 2))) = h(A)
			if u(a) < u(g) {
				o = g
				k = w
				continue
			}
			break
			break
		}
	}
	C = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(C)
	m.G0 = d + 16
	D = Fn9478(m, a)
	c = m.M
	E = Fn52246(m, l0, a, D, 2)
	c = m.M
	F = m.ExcPending
	if F != 0 {
		return 0
	}
	m.G0 = a + 32
	return base.B2i32(E != 0)
}
func Fn26267(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h i
	b = 0
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if c == b {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	if f == 0 {
		goto a
	}
	Fn15036(m, c, 9)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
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
func Fn26524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, j, q, g, k, l, h, n, o i
	if l1 == 0 {
		o = l0
	} else {
		d = l0
		b = l1
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
			if e == 0 {
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
				h = b + 212
			} else {
				if e == 0 {
					l = d
				} else {
					f = d
					c = e
					for {
						j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
						if j == 0 {
							*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
							g = c + 212
						} else {
							q = Fn26524(m, f, j)
							a = m.M
							g = q
						}
						k = *I(p.Add(a, u(c)))
						if k != 0 {
							f = g
							c = k
							continue
						}
						break
						break
					}
					l = g
				}
				h = l
			}
			n = *I(p.Add(a, u(b)))
			if n != 0 {
				d = h
				b = n
				continue
			}
			break
			break
		}
		o = h
	}
	return o
}
func Fn26577(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, c, j, e, k, f, l, n, r, o, q, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if g == 0 {
	} else {
		d = g
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
			if h == 0 {
			} else {
				c = h
				for {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4)))
					if j == 0 {
					} else {
						e = j
						for {
							k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
							if k == 0 {
							} else {
								f = k
								for {
									Fn26577(m, f)
									a = m.M
									l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
									if l != 0 {
										f = l
										continue
									}
									break
									break
								}
							}
							n = *I(p.Add(a, u(e)))
							if n != 0 {
								e = n
								continue
							}
							break
							break
						}
					}
					r = 1
					*B(p.Add(a, v(u(c))+500)) = b(r)
					o = *I(p.Add(a, v(u(c))+520))
					if o != 0 {
						c = o
						continue
					}
					break
					break
				}
			}
			q = *I(p.Add(a, u(d)))
			if q != 0 {
				d = q
				continue
			}
			break
			break
		}
	}
	s = 1
	*B(p.Add(a, v(u(l0))+500)) = b(s)
	return
}
func Fn26640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = d, g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	d = Fn28764(m, l1, 1530118, 11)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1023, 1))))
	if f != 1 {
		goto b
	}
	g = Fn28764(m, l1, 1529865, 10)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn26624(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 1
	}
a:
	return 0
}
func Fn26679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, d, f, g i
	b = Fn26678(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 416, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9080, 1))))
	if f != 1 {
		goto a
	}
	m.T0[c].(func(*base.Module, i, i))(m, l0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	return
b:
	return
}
func Fn26840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, e, k, l, n, b i
	c = 0
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = Fn15133(m, l1, d, g, c, -1, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = d
		goto b
	}
	e = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704444, 1))))
	if k&4 == e {
		b = e
		goto b
	}
	l = Fn15245(m, l1, 16384)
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
func Fn27181(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e i
	var d, f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	if d&68719476736 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		e = *I(p.Add(a, v(u(b))+8))
		if c == e {
		} else {
			*I(p.Add(a, v(u(b))+8)) = c
		}
		f = *J(p.Add(a, v(u(l0))+8))
		*J(p.Add(a, v(u(b))+136)) = f | d
	}
	return l0
}
func Fn27186(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e i
	var d, f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	if d&412316860416 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		e = *I(p.Add(a, v(u(b))+88))
		if c == e {
		} else {
			*I(p.Add(a, v(u(b))+88)) = c
		}
		f = *J(p.Add(a, v(u(l0))+8))
		*J(p.Add(a, v(u(b))+136)) = f | d
	}
	return l0
}
func Fn27256(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 4)))
	if b == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 3752, 8))) = 0
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4))), u(d))
a:
	Fn24123(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
b:
	return
}
func Fn27262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i, i))(m, b, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn27292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, s, t, w, j, l, x, y, f, g, n, z, c, e, A, o i
	var C, q, b, d, D, E, r i
	h = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s|t != 0 {
		j = h
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = base.B2i32(w != 0)
c:
	if j == 0 {
		goto d
	}
	l = 32
	x = *I(p.Add(a, v(u(l0))+4))
	if x == 0 {
		b = l
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y == 0 {
		b = l
		goto a
	}
	f = 0
	g = *I(p.Add(a, v(u(l0))+4))
	if g == 0 {
		d = f
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+8))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[44]))), 0, 1))))
	if u(n) <= u(z) {
		d = f
		goto b
	}
	c = 2
	if g != c {
		b = c
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	if e&3 != 0 {
		b = c
		goto a
	}
	A = base.I32_rem_u_s(e, i(100))
	if A != 0 {
		q = 1
		goto e
	}
	o = 0
	C = base.I32_rem_u_s(e, i(400))
	q = base.B2i32(e != o) & base.B2i32(C == o)
e:
	if n != 29 {
		b = c
		goto a
	}
	if q == 0 {
		b = c
		goto a
	}
	d = f
b:
	if d != 0 {
		r = h
		goto f
	}
	D = Fn27291(m, l0, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	r = D
f:
	return r
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	d = 1
	goto b
d:
	d = 0
	goto b
g:
	return 0
}
func Fn27294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 36 < u(c) {
		goto b
	}
	d = Fn28750(m, l1, 36)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		b = 1
		goto c
	}
b:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	f = *I(p.Add(a, u(l1)))
	g = Fn65686(m, l0, f, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = g
	b = 0
c:
	return b
a:
	return 0
}
func Fn27403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, f, g, h, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto b
	}
	b = c
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	if d == 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 603, 1))))
	if f != 1 {
		goto a
	}
	g = Fn13897(m, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if g == 0 {
		goto a
	}
	return 1
b:
	return 0
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if e != 0 {
		b = e
		goto c
	}
	goto b
d:
	return 0
}
func Fn27476(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn27454(m, l0+64)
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
func Fn27525(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	_ = d
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	d = Fn27526(m, b, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9018(m, b, 136)
	a = m.M
a:
	*I(p.Add(a, u(l0))) = 0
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
func Fn27630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	c = Fn27629(m, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 859042
	Fn52178(m, 1227, 0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn27659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c d
	var e i
	_ = e
	if l2 != 1 {
		e = 0
		c = *D(p.Add(a, base.MemoryEA(m, 0, 17710168, 8)))
		*J(p.Add(a, k[45])) = base.I64_trunc_sat_f64_u(base.F64_mul(c, d(1e+06)))
	} else {
		b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 1776, 8)))
		*J(p.Add(a, v(u(l1))+1376)) = base.I64_trunc_sat_f64_u(base.F64_mul(b, d(1e+06)))
	}
	return 0
}
func Fn27660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e i
	_ = f
	if l2 != 1 {
		f = 0
		g = i(*B(p.Add(a, base.MemoryEA(m, 0, 17710109, 1))))
		if g != 0 {
			e = 10
		} else {
			e = 11
		}
		*I(p.Add(a, k[46])) = e
	} else {
		b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1717, 1))))
		if b != 0 {
			c = 10
		} else {
			c = 8
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4580, 4))) = c
		if b != 0 {
			d = 10
		} else {
			d = 11
		}
		*I(p.Add(a, v(u(l1))+v(k[47]))) = d
	}
	return 0
}
func Fn27713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, k, b i
	var l j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(d+-2) < 3 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if e&8 == 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if l == 0 {
		goto a
	}
	c = 1
	f = Fn28316(m, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		b = c
		goto c
	}
	h = Fn28312(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h != 0 {
		b = c
		goto c
	}
a:
	b = 0
c:
	return b
b:
	return 0
}
func Fn28170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	Fn28164(m, l0, l1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if c == 0 {
		goto b
	}
	Fn28162(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if e == 0 {
		goto c
	}
	Fn28165(m, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1684, 4)))
	if g == 0 {
		goto d
	}
	Fn28167(m, l0, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	return
a:
	return
}
func Fn28237(m *base.Module, l0 int32) {
	a := m.M
	var h, j, b, c, l, d, n, o, e, q, f, r, g, s, t i
	_, _ = o, t
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if j == h {
		goto a
	}
	b = l0
	c = 0
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l&15 != 0 {
		goto c
	}
	d = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if n == d {
		goto d
	}
c:
	o = Fn9547(m, b, 0)
	a = m.M
d:
	e = c + 1
	q = *I(p.Add(a, k[48]))
	if u(e) < u(q) {
		b = b + 56
		c = e
		goto b
	}
a:
	f = 17903192
	r = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if r&15 != 0 {
		goto e
	}
	g = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if s == g {
		goto f
	}
e:
	t = Fn9547(m, f, 0)
	a = m.M
f:
	return
}
func Fn28238(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, h, d, j i
	_, _ = f, h
	e = 0
	f = Fn9550(m, 17903192)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if g == e {
	} else {
		b = l0
		c = 0
		for {
			h = Fn9550(m, b)
			a = m.M
			d = c + 1
			j = *I(p.Add(a, k[48]))
			if u(d) < u(j) {
				b = b + 56
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn28347(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 18365636, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[49])) = c
		*B(p.Add(a, k[50])) = b(c)
		e = *I(p.Add(a, k[51]))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, k[51])) = 0
	}
	return
}
func Fn28443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 268, 4)))
	if c == 0 {
		goto a
	}
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	g = *I(p.Add(a, v(u(l0))+v(k[52])))
	if g < d {
		goto b
	}
	e = l0 + 4604
c:
	h = *I(p.Add(a, v(u(b))+8))
	m.T0[c].(func(*base.Module, i, i, i))(m, l0, d, e+h*36+4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
a:
	return 0
b:
	e = f
	goto c
d:
	return 0
}
func Fn28970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn29015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9012(m, 32)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l1
	e = Fn29048(m, a+8, l3)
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
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, a, 32)
	b = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn29185(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b i
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 772, 4)))
	if d != 5 {
		b = c
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6204, 4)))
		g = m.G1
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g+376)), 0, 4)))
		if base.B2i32(f == h) == 0 {
			b = c
		} else {
			j = *I(p.Add(a, v(u(l0))+780))
			*I(p.Add(a, base.MemoryEA(m, v(u(j)), 6204, 4))) = 0
			k = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4))) = 0
			l = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4))) = 0
			*I(p.Add(a, v(u(l0))+772)) = 6
			b = 0
		}
	}
	return b
}
func Fn29454(m *base.Module, l0 int32) int32 {
	a := m.M
	var d j
	var e, f, k, g, c i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = 0
	d = -1
	*J(p.Add(a, v(u(l0))+56)) = d
	e = -1
	*I(p.Add(a, v(u(l0))+16)) = e
	*J(p.Add(a, v(u(l0))+8)) = d
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(f)
	*I(p.Add(a, v(u(l0))+76)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 1))) = b(f)
	k = m.G0
	g = 32
	c = k - g
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + g
	*J(p.Add(a, u(l0))) = 0
	return l0
}
func Fn29461(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, e, k i
	var l, n d
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = n
	j = m.G0
	e = j - c
	m.G0 = e
	k = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return k
}
func Fn29464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 48806447 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(88))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 24403223 {
			e = d
		} else {
			e = 48806446
		}
		return e
	}
	Fn29468(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn29496(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn29497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn29501(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29584(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var g, q, h, j, a, k i
	var r, s, b, c, l, n, f, o d
	g = 0
	q = m.G0
	h = q - 16
	m.G0 = h
	r = *D(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 8)))
	s = *D(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_lt(r, s) == g {
		k = g
	} else {
		b = *D(p.Add(e, u(l1)))
		c = *D(p.Add(e, u(l0)))
		if base.F64_eq(b, c) != 0 {
			a = 1
		} else {
			j = 0
			if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
				a = j
			} else {
				if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
					a = j
				} else {
					l = base.F64_abs(c)
					n = base.F64_abs(b)
					if base.F64_lt(n, l) != 0 {
						f = l
					} else {
						f = n
					}
					if base.F64_lt(f, d(1)) != 0 {
						o = d(1)
					} else {
						o = f
					}
					a = base.F64_le(base.F64_abs(base.F64_sub(b, c)), base.F64_mul(o, d(2.220446049250313e-16)))
				}
			}
		}
		k = a ^ 1
	}
	m.G0 = h + 16
	return k
}
func Fn29638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 26843546 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(160))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 13421772 {
			e = d
		} else {
			e = 26843545
		}
		return e
	}
	Fn29642(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	c = b + 8
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -8
a:
	e = Fn29703(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn29704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 536870912 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 2
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483640 {
			e = d
		} else {
			e = 536870911
		}
		return e
	}
	Fn29708(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn29747(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29815(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -24
a:
	if a+24 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -24
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn29854(m *base.Module, l0 int32) int32 {
	a := m.M
	var d j
	var e, f, k, g, c i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = 0
	d = -1
	*J(p.Add(a, v(u(l0))+56)) = d
	e = -1
	*I(p.Add(a, v(u(l0))+16)) = e
	*J(p.Add(a, v(u(l0))+8)) = d
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(f)
	*I(p.Add(a, v(u(l0))+76)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 1))) = b(f)
	k = m.G0
	g = 32
	c = k - g
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + g
	*J(p.Add(a, u(l0))) = 0
	return l0
}
func Fn29862(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, e, k i
	var l, n d
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = n
	j = m.G0
	e = j - c
	m.G0 = e
	k = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return k
}
func Fn29867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 48806447 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(88))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 24403223 {
			e = d
		} else {
			e = 48806446
		}
		return e
	}
	Fn29871(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn29918(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, h, d, c i
	b = Fn29934(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	Fn29937(m, f, g, c+15)
	a = m.M
	m.G0 = c + d
	return b
}
func Fn29950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	c = b + 8
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -8
a:
	e = Fn29953(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn29954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 536870912 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 2
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483640 {
			e = d
		} else {
			e = 536870911
		}
		return e
	}
	Fn29942(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn29979(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn29980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn29984(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn30102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 26843546 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(160))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 13421772 {
			e = d
		} else {
			e = 26843545
		}
		return e
	}
	Fn30106(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn30138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	c = b + 8
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -8
a:
	e = Fn30141(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn30142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 536870912 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 2
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483640 {
			e = d
		} else {
			e = 536870911
		}
		return e
	}
	Fn30146(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn30195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn30185(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn30273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 29826162 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(144))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 14913080 {
			e = d
		} else {
			e = 29826161
		}
		return e
	}
	Fn30277(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn30394(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -24
a:
	if a+24 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -24
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn30444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 97612894 {
		goto a
	}
	Fn30447(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn30448(m, l0+12, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*44
		return
	}
b:
	return
}
func Fn30463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 178956971 {
		goto a
	}
	Fn30466(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn30467(m, l0+12, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*24
		return
	}
b:
	return
}
func Fn30475(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -24
a:
	if a+24 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -24
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn30476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 178956971 {
		goto a
	}
	Fn30479(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn30480(m, l0+12, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*24
		return
	}
b:
	return
}
func Fn30489(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -24
a:
	if a+24 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -24
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn30493(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -44
a:
	if a+44 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -44
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn30497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 97612894 {
		goto a
	}
	Fn30500(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn30501(m, l0+12, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*44
		return
	}
b:
	return
}
func Fn30516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 178956971 {
		goto a
	}
	Fn30519(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn30520(m, l0+12, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*24
		return
	}
b:
	return
}
func Fn30528(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -24
a:
	if a+24 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -24
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn30529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 178956971 {
		goto a
	}
	Fn30532(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn30533(m, l0+12, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*24
		return
	}
b:
	return
}
func Fn30542(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -24
a:
	if a+24 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -24
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn30546(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -44
a:
	if a+44 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -44
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn30585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	_ = e
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn34360(m, l0, l1, l2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	_ = e
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn34388(m, l0, l1, l2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	_ = e
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn34081(m, l0, l1, l2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	_ = e
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn34172(m, l0, l1, l2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	_ = e
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn34227(m, l0, l1, l2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	_ = e
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn34176(m, l0, l1, l2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	_ = e
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn32816(m, l0, l1, l2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	_ = e
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn33076(m, l0, l1, l2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, d, e, f, g, a i
	c = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 2 {
		a = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 2 < u(e+-2) {
		a = c
		goto a
	}
	if l2 == 0 {
		goto b
	}
	return l2
a:
	return a
b:
	if l3 == 0 {
		a = l2
		goto a
	}
	f = Fn30983(m, l0, l1, l4, l5, l6)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto a
	}
	return 0
}
func Fn30797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var d, e, c, f, g, h, a i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 1 {
		a = 0
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = l2 | base.B2i32(e == 2)
	if c != 0 {
		a = c
		goto a
	}
	if l3 == 0 {
		a = c
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if f == 1 {
		a = 0
		goto a
	}
	g = Fn30983(m, l0, l1, l4, l5, l6)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	a = g
a:
	return a
b:
	return 0
}
func Fn30815(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, e, k i
	var l, n d
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, u(b))) = n
	j = m.G0
	e = j - c
	m.G0 = e
	k = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return k
}
func Fn30819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 41297763 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(104))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 20648881 {
			e = d
		} else {
			e = 41297762
		}
		return e
	}
	Fn30823(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn30840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn30854(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn30855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn30859(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn30985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(168))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-168))
		return i(u(d-e)>>2)*24 + g + j
	}
	return 0
}
func Fn31051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, d, e, f, g, a i
	c = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 2 {
		a = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 2 < u(e+-2) {
		a = c
		goto a
	}
	if l2 == 0 {
		goto b
	}
	return l2
a:
	return a
b:
	if l3 == 0 {
		a = l2
		goto a
	}
	f = Fn31064(m, l0, l1, l4, l5, l6)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto a
	}
	return 0
}
func Fn31052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var d, e, c, f, g, h, a i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 1 {
		a = 0
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = l2 | base.B2i32(e == 2)
	if c != 0 {
		a = c
		goto a
	}
	if l3 == 0 {
		a = c
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if f == 1 {
		a = 0
		goto a
	}
	g = Fn31064(m, l0, l1, l4, l5, l6)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	a = g
a:
	return a
b:
	return 0
}
func Fn31300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn31329(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn31330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn31334(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn31365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 134217728 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 4
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483616 {
			e = d
		} else {
			e = 134217727
		}
		return e
	}
	Fn31369(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn31394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 107374183 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(40))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 53687091 {
			e = d
		} else {
			e = 107374182
		}
		return e
	}
	Fn31400(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn31519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 53687092 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(80))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 26843545 {
			e = d
		} else {
			e = 53687091
		}
		return e
	}
	Fn31523(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn31553(m *base.Module, l0 int32) {
	a := m.M
	var c, f, b, d, e, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = f
	for {
		if -1 < b {
			break
		}
		d = b + c
		*I(p.Add(a, v(u(l0))+12)) = d
		b = d
		continue
		break
	}
	e = base.I32_rem_s(b, c)
	*I(p.Add(a, v(u(l0))+12)) = e
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = g + e*20
	return
}
func Fn31667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn31671(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn31743(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, g, l, n, o, q, h i
	var r, s j
	k = m.G0
	b = k - 16
	m.G0 = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	s = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	c = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	if d != e {
		f = *I(p.Add(a, u(c)))
		g = *I(p.Add(a, u(b)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = base.I32_div_s(d-l, i(152))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		q = base.I32_div_s(e-o, i(-152))
		h = (f-g)>>2*26 + n + q
	} else {
		h = 0
	}
	m.G0 = b + 16
	return h
}
func Fn31772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(152))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-152))
		return (d-e)>>2*26 + g + j
	}
	return 0
}
func Fn31786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(24))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-24))
		return (d-e)>>2*170 + g + j
	}
	return 0
}
func Fn31798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = e
	Fn31808(m, b)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = c
	d = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(l0))+24)) = d
	*I(p.Add(a, v(u(l0))+20)) = d
	return
}
func Fn31850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn31860(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn31861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn31865(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32113(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, d, e, q, c, r, s, f, t, w, g, h, x, y, k i
	var z, A, B, l, C, D, E, n i
	var F, G, H j
	_ = B
	o = m.G0
	b = o - 64
	m.G0 = b
	d = 32
	e = b + d
	q = m.G0
	c = q - d
	m.G0 = c
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = Fn31807(m, c+4, r, s)
	a = m.M
	t = *I(p.Add(a, v(u(l0))+28))
	w = *I(p.Add(a, v(u(l0))+32))
	g = Fn31807(m, c+16, t, w)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = G
	h = 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = x
	H = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = H
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4))) = y
	m.G0 = c + d
	k = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+28))
	A = *I(p.Add(a, v(u(l0))+32))
	B = Fn31807(m, b+8, z, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(b))) = k
	l = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(b))+24)) = l
	*I(p.Add(a, v(u(b))+20)) = l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	D = *I(p.Add(a, u(b)))
	if C != D {
		n = 0
	} else {
		E = Fn31809(m, b+52, b+20)
		a = m.M
		n = E
	}
	m.G0 = b + 64
	return n
}
func Fn32146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn32162(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn32148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	c = b + 8
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -8
a:
	e = Fn32174(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn32163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn32167(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 536870912 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 2
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483640 {
			e = d
		} else {
			e = 536870911
		}
		return e
	}
	Fn32179(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32197(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, a, e, f, g i
	d = m.G0
	a = d - 16
	m.G0 = a
	Fn32198(m, a+8, l1)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(a+12)), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(l0+4)), 0, 1))) = b(f)
	g = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	m.G0 = a + 16
	return
}
func Fn32246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn32250(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 107374183 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(40))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 53687091 {
			e = d
		} else {
			e = 107374182
		}
		return e
	}
	Fn32277(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn32310(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn32311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn32315(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 214748365 {
		goto a
	}
	Fn32334(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn32335(m, l0+12, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*20
		return
	}
b:
	return
}
func Fn32344(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -20
a:
	if a+20 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -20
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn32832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, d, e, f, g, a i
	c = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 2 {
		a = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 2 < u(e+-2) {
		a = c
		goto a
	}
	if l2 == 0 {
		goto b
	}
	return l2
a:
	return a
b:
	if l3 == 0 {
		a = l2
		goto a
	}
	f = Fn33015(m, l0, l1, l4, l5, l6)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto a
	}
	return 0
}
func Fn32834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var d, e, c, f, g, h, a i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 1 {
		a = 0
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = l2 | base.B2i32(e == 2)
	if c != 0 {
		a = c
		goto a
	}
	if l3 == 0 {
		a = c
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if f == 1 {
		a = 0
		goto a
	}
	g = Fn33015(m, l0, l1, l4, l5, l6)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	a = g
a:
	return a
b:
	return 0
}
func Fn32852(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, e, k i
	var l, n d
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, u(b))) = n
	j = m.G0
	e = j - c
	m.G0 = e
	k = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return k
}
func Fn32858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 41297763 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(104))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 20648881 {
			e = d
		} else {
			e = 41297762
		}
		return e
	}
	Fn32862(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn32905(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn32906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn32910(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn33017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(168))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-168))
		return i(u(d-e)>>2)*24 + g + j
	}
	return 0
}
func Fn33084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, d, e, f, g, a i
	c = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 2 {
		a = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 2 < u(e+-2) {
		a = c
		goto a
	}
	if l2 == 0 {
		goto b
	}
	return l2
a:
	return a
b:
	if l3 == 0 {
		a = l2
		goto a
	}
	f = Fn33097(m, l0, l1, l4, l5, l6)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto a
	}
	return 0
}
func Fn33085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var d, e, c, f, g, h, a i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 1 {
		a = 0
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = l2 | base.B2i32(e == 2)
	if c != 0 {
		a = c
		goto a
	}
	if l3 == 0 {
		a = c
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if f == 1 {
		a = 0
		goto a
	}
	g = Fn33097(m, l0, l1, l4, l5, l6)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	a = g
a:
	return a
b:
	return 0
}
func Fn33350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 134217728 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 4
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483616 {
			e = d
		} else {
			e = 134217727
		}
		return e
	}
	Fn33354(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn33379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 107374183 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(40))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 53687091 {
			e = d
		} else {
			e = 107374182
		}
		return e
	}
	Fn33383(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn33459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 53687092 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(80))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 26843545 {
			e = d
		} else {
			e = 53687091
		}
		return e
	}
	Fn33463(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn33491(m *base.Module, l0 int32) {
	a := m.M
	var c, f, b, d, e, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = f
	for {
		if -1 < b {
			break
		}
		d = b + c
		*I(p.Add(a, v(u(l0))+12)) = d
		b = d
		continue
		break
	}
	e = base.I32_rem_s(b, c)
	*I(p.Add(a, v(u(l0))+12)) = e
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = g + e*20
	return
}
func Fn33602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn33606(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn33669(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, g, l, n, o, q, h i
	var r, s j
	k = m.G0
	b = k - 16
	m.G0 = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	s = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	c = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	if d != e {
		f = *I(p.Add(a, u(c)))
		g = *I(p.Add(a, u(b)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = base.I32_div_s(d-l, i(152))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		q = base.I32_div_s(e-o, i(-152))
		h = (f-g)>>2*26 + n + q
	} else {
		h = 0
	}
	m.G0 = b + 16
	return h
}
func Fn33697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(152))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-152))
		return (d-e)>>2*26 + g + j
	}
	return 0
}
func Fn33701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(24))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-24))
		return (d-e)>>2*170 + g + j
	}
	return 0
}
func Fn33712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = e
	Fn33719(m, b)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = c
	d = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(l0))+24)) = d
	*I(p.Add(a, v(u(l0))+20)) = d
	return
}
func Fn33806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d, c, e, f, g i
	d = Fn33809(m, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	if d == 0 {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
		Fn33810(m, l0, l1, l2, l3, e, f, g)
		a = m.M
		return
	}
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(c)
	*I(p.Add(a, u(l0))) = c
	return
}
func Fn33821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn33829(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn33830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn33834(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34063(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, d, e, q, c, r, s, f, t, w, g, h, x, y, k i
	var z, A, B, l, C, D, E, n i
	var F, G, H j
	_ = B
	o = m.G0
	b = o - 64
	m.G0 = b
	d = 32
	e = b + d
	q = m.G0
	c = q - d
	m.G0 = c
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = Fn33718(m, c+4, r, s)
	a = m.M
	t = *I(p.Add(a, v(u(l0))+28))
	w = *I(p.Add(a, v(u(l0))+32))
	g = Fn33718(m, c+16, t, w)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = G
	h = 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = x
	H = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = H
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4))) = y
	m.G0 = c + d
	k = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+28))
	A = *I(p.Add(a, v(u(l0))+32))
	B = Fn33718(m, b+8, z, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(b))) = k
	l = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(b))+24)) = l
	*I(p.Add(a, v(u(b))+20)) = l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	D = *I(p.Add(a, u(b)))
	if C != D {
		n = 0
	} else {
		E = Fn33720(m, b+52, b+20)
		a = m.M
		n = E
	}
	m.G0 = b + 64
	return n
}
func Fn34097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn34115(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn34099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	c = b + 8
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -8
a:
	e = Fn34127(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn34116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn34120(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 536870912 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 2
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483640 {
			e = d
		} else {
			e = 536870911
		}
		return e
	}
	Fn34132(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn34143(m, a, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn34156(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, a, e, f, g i
	d = m.G0
	a = d - 16
	m.G0 = a
	Fn34157(m, a+8, l1)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(a+12)), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(l0+4)), 0, 1))) = b(f)
	g = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	m.G0 = a + 16
	return
}
func Fn34205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn34209(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 107374183 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(40))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 53687091 {
			e = d
		} else {
			e = 107374182
		}
		return e
	}
	Fn34237(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 134217728 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 4
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483616 {
			e = d
		} else {
			e = 134217727
		}
		return e
	}
	Fn34269(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn34298(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn34299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn34303(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 214748365 {
		goto a
	}
	Fn34322(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn34323(m, l0+12, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*20
		return
	}
b:
	return
}
func Fn34332(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -20
a:
	if a+20 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -20
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn34766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -4
a:
	f = Fn35098(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn34830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 97612894 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(44))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 48806446 {
			e = d
		} else {
			e = 97612893
		}
		return e
	}
	Fn30447(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 97612894 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(44))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 48806446 {
			e = d
		} else {
			e = 97612893
		}
		return e
	}
	Fn30500(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn35099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 1073741824 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483644 {
			e = d
		} else {
			e = 1073741823
		}
		return e
	}
	Fn35103(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn35220(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var e, a, c, f i
	var g, h j
	var k d
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	k = Fn35226(m, a, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	m.G0 = a + 16
	return k
}
func Fn35222(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var e, a, c, f i
	var g, h j
	var k d
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	k = Fn35226(m, a, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	m.G0 = a + 16
	return k
}
func Fn35277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32737(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35724(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35781(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35838(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35864(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35876(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32741(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35781(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35892(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35946(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35962(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35838(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35991(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32745(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35864(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35946(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35991(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn36016(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn36028(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32748(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35876(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn35962(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn36028(m, l1, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn36044(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32737(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32741(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32745(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32748(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn35352(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, g, l, n, o, q, h i
	var r, s j
	k = m.G0
	b = k - 16
	m.G0 = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	s = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	c = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	if d != e {
		f = *I(p.Add(a, u(c)))
		g = *I(p.Add(a, u(b)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = base.I32_div_s(d-l, i(160))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		q = base.I32_div_s(e-o, i(-160))
		h = (f-g)>>2*25 + n + q
	} else {
		h = 0
	}
	m.G0 = b + 16
	return h
}
func Fn35379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(160))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-160))
		return (d-e)>>2*25 + g + j
	}
	return 0
}
func Fn35522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a
	d = Fn35525(m, a+12, l1+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d ^ 1
}
func Fn35555(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, g, l, n, o, q, h i
	var r, s j
	k = m.G0
	b = k - 16
	m.G0 = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	s = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	c = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	if d != e {
		f = *I(p.Add(a, u(c)))
		g = *I(p.Add(a, u(b)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = base.I32_div_s(d-l, i(144))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		q = base.I32_div_s(e-o, i(-144))
		h = i(u(f-g)>>2)*28 + n + q
	} else {
		h = 0
	}
	m.G0 = b + 16
	return h
}
func Fn35602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(144))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-144))
		return i(u(d-e)>>2)*28 + g + j
	}
	return 0
}
func Fn35625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a
	d = Fn35628(m, l1, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d ^ 1
}
func Fn35626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a
	d = Fn35629(m, a+12, l1+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d ^ 1
}
func Fn35644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if u(h) <= u(d) {
		goto b
	}
	k = Fn35645(m, l1, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	n = Fn35645(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
}
func Fn35706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a
	d = Fn35708(m, l1, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d ^ 1
}
func Fn35751(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, g, l, n, o, q, h i
	var r, s j
	k = m.G0
	b = k - 16
	m.G0 = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	s = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	c = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	if d != e {
		f = *I(p.Add(a, u(c)))
		g = *I(p.Add(a, u(b)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = base.I32_div_s(d-l, i(160))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		q = base.I32_div_s(e-o, i(-160))
		h = (f-g)>>2*25 + n + q
	} else {
		h = 0
	}
	m.G0 = b + 16
	return h
}
func Fn35778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(160))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-160))
		return (d-e)>>2*25 + g + j
	}
	return 0
}
func Fn35894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a
	d = Fn35897(m, a+12, l1+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d ^ 1
}
func Fn35916(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, g, l, n, o, q, h i
	var r, s j
	k = m.G0
	b = k - 16
	m.G0 = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	s = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	c = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	if d != e {
		f = *I(p.Add(a, u(c)))
		g = *I(p.Add(a, u(b)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = base.I32_div_s(d-l, i(144))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		q = base.I32_div_s(e-o, i(-144))
		h = i(u(f-g)>>2)*28 + n + q
	} else {
		h = 0
	}
	m.G0 = b + 16
	return h
}
func Fn35941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != c {
		d = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = base.I32_div_s(b-f, i(144))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = base.I32_div_s(c-h, i(-144))
		return i(u(d-e)>>2)*28 + g + j
	}
	return 0
}
func Fn35964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a
	d = Fn35967(m, l1, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d ^ 1
}
func Fn35965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a
	d = Fn35968(m, a+12, l1+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d ^ 1
}
func Fn35983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if u(h) <= u(d) {
		goto b
	}
	k = Fn35984(m, l1, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	n = Fn35984(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
}
func Fn36046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a
	d = Fn36048(m, l1, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d ^ 1
}
func Fn36267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn36271(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn36316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	Fn36317(m, l0, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(b, v(u(a))+12))
	f = Fn32216(m, l1, l0, l2, e, l4)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 16
		return f
	}
a:
	return 0
}
func Fn36441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 268435456 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = g - h
		c = b >> 3
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 2147483632 {
			e = d
		} else {
			e = 268435455
		}
		return e
	}
	Fn36445(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn36490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	Fn36491(m, l0, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(b, v(u(a))+12))
	f = Fn34175(m, l1, l0, l2, e, l4)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 16
		return f
	}
a:
	return 0
}
func Fn36661(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, e, a, d, f i
	b = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = 107
	d = Fn23621(m, l0, b, b, a+8, b, l1)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = 10279056
	m.G0 = a + 16
	return d
}
func Fn36663(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, e, a, d, f i
	b = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = 91
	d = Fn23650(m, l0, b, b, a+8, b, l1)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = 10278852
	m.G0 = a + 16
	return d
}
func Fn36665(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, e, a, d, f i
	b = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = 75
	d = Fn23550(m, l0, b, b, a+8, b, l1)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = 10278700
	m.G0 = a + 16
	return d
}
func Fn36687(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b i
	c = 1
	d = Fn36688(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d != 0 {
		b = c
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if f == 255 {
		b = c
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 19 {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+44))
	b = base.B2i32(l == 15060140)
a:
	return b
b:
	return 0
}
func Fn36950(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, f, g, h, j, k, l, a i
	d = 1
	e = Fn36686(m, l0, l1, 0, -1, 255)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = d
		goto b
	}
	g = Fn36686(m, l0, l1, 0, -1, 255)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		a = d
		goto b
	}
	j = Fn9910(m, l0, l1)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		a = d
		goto b
	}
	l = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(l)
	a = 0
b:
	return a
a:
	return 0
}
func Fn36994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	j := m.M
	var c, a, b, d, f, e, k, g, h i
	_ = k
	c = *I(p.Add(j, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l0
	b = l2
	for {
		if b == 0 {
			break
		}
		d = i(u(b) >> 1)
		f = a + d<<2
		e = *I(p.Add(j, base.MemoryEA(m, v(u(f)), 0, 4)))
		k = base.B2i32(u(e) < u(c))
		if u(e) < u(c) {
			g = b + (d ^ -1)
		} else {
			g = d
		}
		if u(e) < u(c) {
			h = f + 4
		} else {
			h = a
		}
		a = h
		b = g
		continue
		break
	}
	return a
}
func Fn37050(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -32
a:
	if a+32 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -32
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn37091(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 0
	*I(p.Add(b, u(a))) = l1
	c = 8
	Fn37430(m, a+c, l0+c, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return f
}
func Fn37121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 0
	*I(p.Add(b, u(a))) = l1
	c = 8
	Fn37274(m, a+c, l0+c, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return f
}
func Fn37218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 29826162 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(144))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 14913080 {
			e = d
		} else {
			e = 29826161
		}
		return e
	}
	Fn37222(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn37377(m *base.Module, l0 int32) int32 {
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
func Fn37756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn37761(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn37767(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn37787(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn37770(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37981(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	c = e + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 != 0 {
		f = 1
		*B(p.Add(a, v(u(l0))+9)) = b(f)
		return
	}
a:
	g = i(*B(p.Add(a, v(u(l0))+8)))
	if 247 < u((g+-58)&255) {
		goto b
	}
	h = 50
	*B(p.Add(a, v(u(l0))+8)) = b(h)
b:
	return
}
func Fn37992(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	c = e + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 != 0 {
		f = 1
		*B(p.Add(a, v(u(l0))+9)) = b(f)
		return
	}
a:
	g = i(*B(p.Add(a, v(u(l0))+6)))
	if 247 < u((g+-58)&255) {
		goto b
	}
	h = 50
	*B(p.Add(a, v(u(l0))+6)) = b(h)
b:
	return
}
func Fn38109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 25565282 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(168))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 12782640 {
			e = d
		} else {
			e = 25565281
		}
		return e
	}
	Fn38113(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn38230(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	c = e + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 != 0 {
		f = 1
		*B(p.Add(a, v(u(l0))+9)) = b(f)
		return
	}
a:
	g = i(*B(p.Add(a, v(u(l0))+2)))
	if 247 < u((g+-58)&255) {
		goto b
	}
	h = 50
	*B(p.Add(a, v(u(l0))+2)) = b(h)
b:
	return
}
func Fn38299(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	c = e + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 != 0 {
		f = 1
		*B(p.Add(a, v(u(l0))+9)) = b(f)
		return
	}
a:
	g = i(*B(p.Add(a, u(l0))))
	if 247 < u((g+-58)&255) {
		goto b
	}
	h = 50
	*B(p.Add(a, u(l0))) = b(h)
b:
	return
}
func Fn38416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 25565282 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(168))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 12782640 {
			e = d
		} else {
			e = 25565281
		}
		return e
	}
	Fn38420(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn38703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 25565282 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(168))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 12782640 {
			e = d
		} else {
			e = 25565281
		}
		return e
	}
	Fn38707(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn38946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 25565282 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(168))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 12782640 {
			e = d
		} else {
			e = 25565281
		}
		return e
	}
	Fn38950(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn39241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	d = *I(p.Add(a, v(u(l2))+4))
	b = d
a:
	if b == c {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, l0, l1, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h == 0 {
		b = b + 4
		goto a
	}
b:
	return base.B2i32(b != c)
c:
	return 0
}
func Fn39250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn39351(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn39252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	d = *I(p.Add(a, v(u(l2))+4))
	b = d
a:
	if b == c {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, l0, l1, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h == 0 {
		b = b + 4
		goto a
	}
b:
	return base.B2i32(b != c)
c:
	return 0
}
func Fn39275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32749(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn39284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn32742(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn39741(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var e, a, c, f i
	var g, h j
	var k d
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	k = Fn39750(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	m.G0 = a + 16
	return k
}
func Fn39742(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var e, a, c, f i
	var g, h j
	var k d
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	k = Fn39752(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	m.G0 = a + 16
	return k
}
func Fn39868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, l, n, o, q, r, e, f, g, h, s, t, j, w, x i
	var y, k, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != l {
		b = c
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if n != o {
			b = c
		} else {
			q = *I(p.Add(a, v(u(l0))+4))
			r = *I(p.Add(a, v(u(l1))+4))
			if q != r {
				b = c
			} else {
				if d != 0 {
					e = l3
				} else {
					e = l2
				}
				f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				h = f - g
				if g <= f {
					k = h
				} else {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					t = *I(p.Add(a, v(u(l0))+4))
					j = s + t*28
					w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
					x = *I(p.Add(a, v(u(j))+4))
					y = base.I32_div_s(w-x, i(24))
					k = h + y + -1
				}
				b = base.B2i32(k < 2)
			}
		}
	}
	return b
}
func Fn39891(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -28
a:
	if a+28 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -28
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn39892(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -24
a:
	if a+24 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -24
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn39929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, o, q, r, b, g, h, j i
	var k, l, s, n, t, w, x, y, c d
	if l0 != 0 {
		j = l0
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	switch l3 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b = o
a:
	k = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	n = *D(p.Add(a, v(u(b))+8))
	if base.F64_ne(s, n) != 0 {
		goto f
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(t, l) != 0 {
		c = k
		goto b
	}
f:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_ne(w, n) != 0 {
		goto g
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_eq(x, l) != 0 {
		c = k
		goto b
	}
g:
	y = Fn30740(m, e, f, b)
	a = m.M
	c = y
b:
	if base.F64_gt(c, d(0)) != 0 {
		goto h
	}
	g = -1
i:
	if base.F64_eq(c, d(0)) != 0 {
		goto j
	}
	h = g
k:
	j = h
c:
	return j
e:
	r = Fn39927(m, l2)
	a = m.M
	b = r
	goto a
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	b = q
	goto a
h:
	g = 1
	goto i
j:
	h = 0
	goto k
}
func Fn39992(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn40002(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, l, n, o, q, r, e, f, g, h, s, t, j, w, x i
	var y, k, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != l {
		b = c
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if n != o {
			b = c
		} else {
			q = *I(p.Add(a, v(u(l0))+4))
			r = *I(p.Add(a, v(u(l1))+4))
			if q != r {
				b = c
			} else {
				if d != 0 {
					e = l3
				} else {
					e = l2
				}
				f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				h = f - g
				if g <= f {
					k = h
				} else {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					t = *I(p.Add(a, v(u(l0))+4))
					j = s + t*28
					w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
					x = *I(p.Add(a, v(u(j))+4))
					y = base.I32_div_s(w-x, i(24))
					k = h + y + -1
				}
				b = base.B2i32(k < 2)
			}
		}
	}
	return b
}
func Fn40131(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -28
a:
	if a+28 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -28
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn40132(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = f
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = c + -24
a:
	if a+24 == l1 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	a = a + -24
	goto a
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
c:
	return
}
func Fn40139(m *base.Module, l0 float64) int32 {
	d := m.M
	var e, b, a, f, c, g i
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	*D(p.Add(d, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_abs(l0)
	*J(p.Add(d, u(a))) = 4614256656552045848
	f = m.G0
	c = f - b
	m.G0 = c
	g = Fn29441(m, a+8, a, c+15)
	d = m.M
	m.G0 = c + b
	m.G0 = a + 16
	return g
}
func Fn40219(m *base.Module, l0 int32) int32 {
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
func Fn40248(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn40258(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, d, b, f, c i
	var g, h, k, l j
	e = m.G0
	d = 32
	b = e - d
	m.G0 = b
	f = m.G0
	c = f - d
	m.G0 = c
	Fn40300(m, c, l1, c+31)
	a = m.M
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	*J(p.Add(a, u(b))) = g
	m.G0 = c + d
	k = *J(p.Add(a, u(b)))
	l = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = l
	*J(p.Add(a, u(l0))) = k
	m.G0 = b + 32
	return
}
func Fn40287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, d, b, f, c i
	var g, h, k, l j
	e = m.G0
	d = 32
	b = e - d
	m.G0 = b
	f = m.G0
	c = f - d
	m.G0 = c
	Fn40298(m, c, l1, c+31)
	a = m.M
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	*J(p.Add(a, u(b))) = g
	m.G0 = c + d
	k = *J(p.Add(a, u(b)))
	l = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = l
	*J(p.Add(a, u(l0))) = k
	m.G0 = b + 32
	return
}
func Fn40289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, e, f, s, t, w, x, l, n, y, z j
	var A, o, c, B, b, q, r, g, h i
	var C d
	k = 0
	A = m.G0
	o = 32
	c = A - o
	m.G0 = c
	B = m.G0
	b = B - o
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if q != r {
		e = k
		g = q
		f = 0
		for {
			h = g + 24
			if h == r {
				l = e
				n = f
				break
			}
			C = Fn37565(m, g, h)
			a = m.M
			Fn9596(m, b+16, C)
			a = m.M
			s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			Fn9591(m, b, e, f, s, t)
			a = m.M
			w = *J(p.Add(a, v(u(b))+8))
			x = *J(p.Add(a, u(b)))
			e = x
			g = h
			f = w
			continue
			break
		}
	} else {
		l = k
		n = 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = n
	m.G0 = b + 32
	y = *J(p.Add(a, u(c)))
	z = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = z
	*J(p.Add(a, u(l0))) = y
	m.G0 = c + 32
	return
}
func Fn40291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, e, f, k, l, n, o, q, r j
	var s, h, c, t, b, w, d, x i
	g = 0
	s = m.G0
	h = 32
	c = s - h
	m.G0 = c
	t = m.G0
	b = t - h
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = w
	e = g
	f = g
	for {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if d != x {
			Fn40298(m, b+16, d, c+31)
			a = m.M
			k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			Fn9591(m, b, e, f, k, l)
			a = m.M
			n = *J(p.Add(a, v(u(b))+8))
			o = *J(p.Add(a, u(b)))
			d = d + 20
			e = o
			f = n
			continue
		}
		break
		break
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	m.G0 = b + 32
	q = *J(p.Add(a, u(c)))
	r = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = r
	*J(p.Add(a, u(l0))) = q
	m.G0 = c + 32
	return
}
func Fn40342(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var e, a, c, f i
	var g, h j
	var k d
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	k = Fn40346(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	m.G0 = a + 16
	return k
}
func Fn40344(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var e, a, c, f i
	var g, h j
	var k d
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	k = Fn40348(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	m.G0 = a + 16
	return k
}
func Fn40382(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var e, b, c i
	var f, g j
	var h, k, l, n, o d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = 8
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	o = Fn40216(m, h, k, l, n, b)
	a = m.M
	m.G0 = b + 16
	return o
}
func Fn40540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	g := m.M
	var a, b, c, d, e, f i
	b = 8
	d = 0
	f = 1
	a = b
	c = d
	e = f
	for {
		if u(l1) <= u(a) {
			break
		}
		b = a << 3
		d = c + 1
		f = a
		a = b
		c = d
		e = f
		continue
		break
	}
	*I(p.Add(g, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	*I(p.Add(g, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	*I(p.Add(g, base.MemoryEA(m, v(u(l0)), 4, 4))) = i(u(e) >> 2)
	return
}
func Fn40665(m *base.Module, l0 int32) {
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
	d = b + 20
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
func Fn40705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, o, q, r, b, g, h, j i
	var k, l, s, n, t, w, x, y, c d
	if l0 != 0 {
		j = l0
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	switch l3 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	b = o
a:
	k = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	n = *D(p.Add(a, v(u(b))+8))
	if base.F64_ne(s, n) != 0 {
		goto f
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(t, l) != 0 {
		c = k
		goto b
	}
f:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_ne(w, n) != 0 {
		goto g
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_eq(x, l) != 0 {
		c = k
		goto b
	}
g:
	y = Fn30740(m, e, f, b)
	a = m.M
	c = y
b:
	if base.F64_gt(c, d(0)) != 0 {
		goto h
	}
	g = -1
i:
	if base.F64_eq(c, d(0)) != 0 {
		goto j
	}
	h = g
k:
	j = h
c:
	return j
e:
	r = Fn40605(m, l2)
	a = m.M
	b = r
	goto a
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	b = q
	goto a
h:
	g = 1
	goto i
j:
	h = 0
	goto k
}
func Fn40795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	g := m.M
	var a, b, c, d, e, f i
	b = 8
	d = 0
	f = 1
	a = b
	c = d
	e = f
	for {
		if u(l1) <= u(a) {
			break
		}
		b = a << 3
		d = c + 1
		f = a
		a = b
		c = d
		e = f
		continue
		break
	}
	*I(p.Add(g, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	*I(p.Add(g, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	*I(p.Add(g, base.MemoryEA(m, v(u(l0)), 4, 4))) = i(u(e) >> 2)
	return
}
func Fn40919(m *base.Module, l0 int32) {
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
	d = b + 20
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
func Fn41086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, f, a i
	if l2 != 0 {
		a = 0
		goto a
	}
	c = 1
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	switch d {
	case 0, 2:
		a = c
		goto a
	default:
	case 3, 4:
		goto b
	}
c:
	a = 0
a:
	return a & 1
d:
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 60, 1))))
	a = f ^ 1
	goto a
b:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch e + -1 {
	case 0:
		goto d
	default:
		goto c
	case 2:
		a = c
		goto a
	}
}
func Fn41171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, f, a i
	if l2 != 0 {
		a = 0
		goto a
	}
	c = 1
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	switch d {
	case 0, 2:
		a = c
		goto a
	default:
	case 3, 4:
		goto b
	}
c:
	a = 0
a:
	return a & 1
d:
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 60, 1))))
	a = f ^ 1
	goto a
b:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch e + -1 {
	case 0:
		goto d
	default:
		goto c
	case 2:
		a = c
		goto a
	}
}
func Fn41589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	var f, g j
	c = m.G0
	a = c - 16
	m.G0 = a
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	d = Fn32737(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn41590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	var f, g j
	c = m.G0
	a = c - 16
	m.G0 = a
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	d = Fn32741(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn41593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	var f, g j
	c = m.G0
	a = c - 16
	m.G0 = a
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	d = Fn32745(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn41594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	var f, g j
	c = m.G0
	a = c - 16
	m.G0 = a
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	d = Fn32748(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn41596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e i
	var f, g j
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+32)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 24, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	d = Fn34227(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e i
	var f, g j
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+32)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 24, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	d = Fn34176(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn41662(m, e, l0, l1)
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
func Fn41713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn41751(m, e, l0, l1)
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
func Fn42976(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l i
	_ = g
	if l0 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn42976(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn42976(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn41951(m, l0+28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = l0 + 16
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < j {
		goto c
	}
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, k, l&2147483647)
	a = m.M
c:
	Fn9018(m, l0, 36)
	a = m.M
b:
	return
a:
	return
}
func Fn43157(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, d, e, a i
	c = 0
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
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
	a = base.B2i32(e == 84) | base.B2i32(u((e+-48)&255) < 10)
a:
	return a
}
func Fn43231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var b, a, c, d, e, f, g i
	b = m.G0
	a = b - 16
	m.G0 = a
	c = Fn29286(m, a+8, l0, l3)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn29286(m, a, l1, l3)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn43232(m, l0, l1, c, e, l2, l3)
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn43597(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = 10996780
	*I(p.Add(a, u(l0))) = 10996760
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 203, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+192))
		d = *I(p.Add(a, v(u(l0))+200))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 224)
	a = m.M
	return
}
func Fn43663(m *base.Module, l0 int32, l1 int32) {
	var j u
	a := m.M
	var k, g, l, n, c, o, h, q, r, d, s, t, w, e, f, x i
	var y, z i
	_, _, _, _ = r, t, y, z
	k = 0
	g = 1
	l = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(3236), 4))), base.Ui32(g)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 261, 1))) = b(k)
	if l != g {
		goto a
	}
	c = l0 + 984
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if o&15 != 0 {
		goto b
	}
	h = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if q == h {
		goto c
	}
b:
	r = Fn9547(m, c, 0)
	a = m.M
c:
	d = l0 + 3184
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		goto d
	}
	t = Fn9521(m, d, 1)
	a = m.M
e:
	z = Fn9550(m, c)
	a = m.M
a:
	return
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if w == 0 {
		goto f
	}
	e = l0 + 3192
g:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != x {
		goto g
	}
	y = Fn9368(m, e, 1)
	a = m.M
f:
	goto e
}
func Fn43699(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, g, h i
	var j f
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))))
	b = 64 - d
	c = i(1) << (uint(b) % 32)
	*I(p.Add(a, v(u(l0))+16)) = c
	if u(b) < 29 {
		goto a
	}
	Fn9770(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = Fn9012(m, i(8)<<(uint(b)%32))
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, v(u(l0))+12)) = g
		j = *F(p.Add(a, v(u(l0))+24))
		*I(p.Add(a, v(u(l0))+20)) = base.I32_trunc_sat_f32_u(base.F32_mul(j, base.F32_convert_i32_u(c)))
		return
	}
b:
	return
}
func Fn43788(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10997528
	b = 4
	for {
		c = l0 + b
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn9058(m, e)
		a = m.M
		*I(p.Add(a, u(c))) = 0
		d = b + 4
		if d != 68 {
			b = d
			continue
		}
		break
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = 0
	return l0
}
func Fn43789(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10997528
	b = 4
	for {
		c = l0 + b
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn9058(m, e)
		a = m.M
		*I(p.Add(a, u(c))) = 0
		d = b + 4
		if d != 68 {
			b = d
			continue
		}
		break
		break
	}
	Fn9018(m, l0, 72)
	a = m.M
	return
}
func Fn43827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, d, g i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == b {
		d = b
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 364, 4)))
		d = f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 10997804
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(l0))+12)) = g
	return
}
func Fn43853(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn43853(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn43853(m, e)
			a = m.M
			Fn9018(m, b, 20)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn43853(m, f)
			a = m.M
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn43853(m, g)
			a = m.M
			Fn9018(m, c, 20)
			a = m.M
		}
		Fn9018(m, l0, 20)
		a = m.M
	}
	return
}
func Fn43881(m *base.Module, l0 int32, l1 int32) {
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
	Fn43882(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn43918(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 16)
	a = m.M
	return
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
	return
}
func Fn43986(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, b, h, j, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = m.T0[g].(func(*base.Module, i, i, i) i)(m, c, l0+4, 19)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b == 19 {
	} else {
		j = *I(p.Add(a, v(u(l0))+24))
		if b != 0 {
			d = 5
		} else {
			d = 1
		}
		if b == -1 {
			e = 3
		} else {
			e = d
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = e
	}
	return base.B2i32(b != 19)
}
func Fn43998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn44485(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	Fn9058(m, l0+-240)
	a = m.M
	return
}
func Fn44711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn44860(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
			d = 0
			*I(p.Add(b, v(u(a))+16)) = d
			e = *I(p.Add(b, u(a)))
			if c == d {
			} else {
				Fn9058(m, c)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if e != 0 {
				a = e
				continue
			}
			break
			break
		}
	}
	return
}
func Fn44901(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	Fn24123(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6204, 4))) = 0
	c = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4))) = 0
	d = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(d+380)), 0, 4))) = 0
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4))) = 0
		return
	}
a:
	return
}
func Fn44972(m *base.Module, l0 int32, l1 int32) {
	var k u
	a := m.M
	var l, e, n, f, g, h, b, o, q, r, c, d, s, t, w, x i
	var j, y, z i
	_, _, _ = q, t, z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	e = l0 + 40
	n = *I(p.Add(a, v(u(l0))+36))
	if n < 0 {
		f = l
	} else {
		f = e
	}
	g = l1 << 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 4)))
	b = h + 28
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if o != 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		if r == 0 {
		} else {
			c = h + 36
			for {
				k++
				if k&16383 == 0 {
					base.SpinRelax()
				}
				d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d), base.Ui32(d+1)))
				if d != s {
					continue
				}
				break
				break
			}
			t = Fn9368(m, c, 2147483647)
			a = m.M
		}
	} else {
		q = Fn9521(m, b, -1)
		a = m.M
	}
	w = *I(p.Add(a, v(u(l0))+40))
	x = *I(p.Add(a, v(u(l0))+36))
	if x < 0 {
		j = w
	} else {
		j = e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j+g)), 0, 4)))
	z = Fn9550(m, y)
	a = m.M
	return
}
func Fn45018(m *base.Module, l0 int32, l1 int32) {
	var b, c, d, e, f, a, g, h i
	_ = g
	b = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if b == 1 {
		goto b
	}
	c = Fn43742(m, 18376512, l1, 1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	e = Fn45853(m, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
c:
	a = 0
	g = Fn24115(m, l1, 3788, a, 1, a, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	return
a:
	return
}
func Fn45035(m *base.Module, l0 int32) int32 {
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
func Fn45186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn45218(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18381556, 4))) = 11014576
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18381564, 4)))
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	d = 0
	*J(p.Add(a, k[53])) = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18381568, 4))) = d
	return
}
func Fn45244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n i
	var o j
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn45258(m, l0, d, l1+4)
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
			Fn15219(m, l0, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn15219(m, l0, h)
			a = m.M
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(b))+16))
				n = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, l, n&2147483647)
				a = m.M
			}
			Fn9018(m, b, 28)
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
func Fn45290(m *base.Module, l0 int32) int32 {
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
func Fn45297(m *base.Module, l0 int32) {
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
	return
}
func Fn45348(m *base.Module, l0 int32) int32 {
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
func Fn45529(m *base.Module, l0 int32) int32 {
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
func Fn45593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn45885(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if e != 64 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+1184))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14180, 4)))
	if f == 0 {
		b = c
		goto a
	}
	g = Fn8999(m, d, 11017748, 11017924, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 14180, 4)))
	k = base.AtomicLoad32_8u(m, j, i(0))
	b = k
a:
	return b
b:
	return 0
}
func Fn45932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn46013(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g, j i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11020912
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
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
	Fn9018(m, l0, 24)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn46020(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g, j i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11020912
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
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
	Fn9018(m, l0, 24)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn46025(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g, j i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11020912
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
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
	Fn9018(m, l0, 24)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn46030(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g, j i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11020912
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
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
	Fn9018(m, l0, 24)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn46035(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g, j i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11020912
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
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
	Fn9018(m, l0, 24)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn46622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn46647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn46649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn46677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn47153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn47297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+40))
	Fn9058(m, d)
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
func Fn47309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027536
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+28))
	Fn9058(m, d)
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
func Fn47321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47329(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027416
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+24))
	Fn9058(m, d)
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
func Fn47332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027416
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+24))
	Fn9058(m, d)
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
func Fn47351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+40))
	Fn9058(m, d)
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
func Fn47370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+40))
	Fn9058(m, d)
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
func Fn47389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47405(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027416
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+24))
	Fn9058(m, d)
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
func Fn47408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027920
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 63, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+52))
	Fn9058(m, d)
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
func Fn47427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+40))
	Fn9058(m, d)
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
func Fn47446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+40))
	Fn9058(m, d)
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
func Fn47465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027416
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+24))
	Fn9058(m, d)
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
func Fn47484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47502(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn47502(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn47502(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+24))
				Fn9058(m, g)
				a = m.M
			}
			Fn9018(m, b, 40)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn47502(m, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn47502(m, j)
			a = m.M
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+24))
				Fn9058(m, l)
				a = m.M
			}
			Fn9018(m, c, 40)
			a = m.M
		}
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, l0, 40)
		a = m.M
	}
	return
}
func Fn47772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn47853(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, d, e i
	var c, g, h, k j
	base.MemoryFill(m, l0, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = 0
	f = m.G0
	b = f - 32
	d = b + 16
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c
	e = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	g = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = g
	h = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = h
	k = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = k
	return l0
}
func Fn47985(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var g, h, c, d, k, l, n, o, q, r, s, e, t, w, x, y i
	var f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+l1<<2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	Fn10633(m, c, 0)
	a = m.M
a:
	if l3 != 0 {
		f = 0
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s+l1<<2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, j, i) i)(m, e, l2, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	f = base.B2i32(x != 0)
c:
	return f
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d != 0 {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		n = k & (l ^ -1)
		*B(p.Add(a, u(d))) = b(n)
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if o != 1 {
		goto e
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(q)
e:
	goto a
d:
	return 0
}
func Fn47989(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var g, h, c, d, k, l, n, o, q, r, s, e, t, w, x, y i
	var f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+l1<<2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	Fn10633(m, c, 0)
	a = m.M
a:
	if l3 != 0 {
		f = 0
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s+l1<<2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, j, i) i)(m, e, l2, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	f = base.B2i32(x != 0)
c:
	return f
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d != 0 {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		n = k & (l ^ -1)
		*B(p.Add(a, u(d))) = b(n)
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if o != 1 {
		goto e
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(q)
e:
	goto a
d:
	return 0
}
func Fn48374(m *base.Module, l0 int32) {
	a := m.M
	var h, j, b, c, k, e, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, g, d, D, f, E, F, G, H, J, K, L, N i
	var O, P, Q, R, T, U i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-56)), 0, 4)))
	b = l0 + j
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11042840
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11042728
	c = b + 164
	k = m.G0
	e = k - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 300
	Fn23093(m, e+12)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, b+288, l)
	a = m.M
	n = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, b+276, n)
	a = m.M
	o = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, b+264, o)
	a = m.M
	q = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, b+252, q)
	a = m.M
	r = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, b+240, r)
	a = m.M
	s = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, b+228, s)
	a = m.M
	t = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, b+216, t)
	a = m.M
	w = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, b+204, w)
	a = m.M
	x = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, y)
		a = m.M
	}
	z = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < z {
	} else {
		A = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, A)
		a = m.M
	}
	B = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < B {
	} else {
		C = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, C)
		a = m.M
	}
	m.G0 = e + 16
	g = 12
	d = b + g
	D = m.G0
	f = D - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 148
	Fn23093(m, f+g)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	Fn46651(m, b+136, E)
	a = m.M
	F = *I(p.Add(a, v(u(d))+116))
	Fn46652(m, b+124, F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+104))
	Fn46651(m, b+112, G)
	a = m.M
	H = *I(p.Add(a, v(u(d))+92))
	Fn46652(m, b+100, H)
	a = m.M
	J = *I(p.Add(a, v(u(d))+80))
	Fn46651(m, b+88, J)
	a = m.M
	K = *I(p.Add(a, v(u(d))+68))
	Fn46652(m, b+76, K)
	a = m.M
	L = *I(p.Add(a, v(u(d))+56))
	Fn46651(m, b+64, L)
	a = m.M
	N = *I(p.Add(a, v(u(d))+44))
	Fn46652(m, b+52, N)
	a = m.M
	O = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < O {
	} else {
		P = *I(p.Add(a, v(u(d))+28))
		Fn9058(m, P)
		a = m.M
	}
	Q = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < Q {
	} else {
		R = *I(p.Add(a, v(u(d))+16))
		Fn9058(m, R)
		a = m.M
	}
	T = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < T {
	} else {
		U = *I(p.Add(a, v(u(d))+4))
		Fn9058(m, U)
		a = m.M
	}
	m.G0 = f + 16
	Fn9018(m, b, 316)
	a = m.M
	return
}
func Fn48402(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, j, k, l, e, f, d, g, b, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn48407(m, h)
		a = m.M
		j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn48407(m, j)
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
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if f == 0 {
			b = e
		} else {
			d = f
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				if g != 0 {
					d = g
					continue
				}
				break
				break
			}
			*I(p.Add(a, v(u(l0))+4)) = d
			b = d
		}
		if b == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn48407(m, n)
			a = m.M
			o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn48407(m, o)
			a = m.M
			q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < q {
			} else {
				r = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, r)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
	}
	return l0
}
func Fn48405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn48407(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn48407(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn48407(m, e)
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn48407(m, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn48407(m, j)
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
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l0))+16))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, l0, 32)
		a = m.M
	}
	return
}
func Fn48477(m *base.Module, l0 int32) {
	a := m.M
	var h, j, b, c, k, e, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, g, d, D, f, E, F, G, H, J, K, L, N i
	var O, P, Q, R, T, U i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-56)), 0, 4)))
	b = l0 + j
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11048944
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11048832
	c = b + 164
	k = m.G0
	e = k - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 300
	Fn23093(m, e+12)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, b+288, l)
	a = m.M
	n = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, b+276, n)
	a = m.M
	o = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, b+264, o)
	a = m.M
	q = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, b+252, q)
	a = m.M
	r = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, b+240, r)
	a = m.M
	s = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, b+228, s)
	a = m.M
	t = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, b+216, t)
	a = m.M
	w = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, b+204, w)
	a = m.M
	x = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, y)
		a = m.M
	}
	z = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < z {
	} else {
		A = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, A)
		a = m.M
	}
	B = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < B {
	} else {
		C = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, C)
		a = m.M
	}
	m.G0 = e + 16
	g = 12
	d = b + g
	D = m.G0
	f = D - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 148
	Fn23093(m, f+g)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	Fn46651(m, b+136, E)
	a = m.M
	F = *I(p.Add(a, v(u(d))+116))
	Fn46652(m, b+124, F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+104))
	Fn46651(m, b+112, G)
	a = m.M
	H = *I(p.Add(a, v(u(d))+92))
	Fn46652(m, b+100, H)
	a = m.M
	J = *I(p.Add(a, v(u(d))+80))
	Fn46651(m, b+88, J)
	a = m.M
	K = *I(p.Add(a, v(u(d))+68))
	Fn46652(m, b+76, K)
	a = m.M
	L = *I(p.Add(a, v(u(d))+56))
	Fn46651(m, b+64, L)
	a = m.M
	N = *I(p.Add(a, v(u(d))+44))
	Fn46652(m, b+52, N)
	a = m.M
	O = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < O {
	} else {
		P = *I(p.Add(a, v(u(d))+28))
		Fn9058(m, P)
		a = m.M
	}
	Q = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < Q {
	} else {
		R = *I(p.Add(a, v(u(d))+16))
		Fn9058(m, R)
		a = m.M
	}
	T = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < T {
	} else {
		U = *I(p.Add(a, v(u(d))+4))
		Fn9058(m, U)
		a = m.M
	}
	m.G0 = f + 16
	Fn9018(m, b, 320)
	a = m.M
	return
}
func Fn48538(m *base.Module, l0 int32) {
	a := m.M
	var h, j, b, c, k, e, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, g, d, D, f, E, F, G, H, J, K, L, N i
	var O, P, Q, R, T, U i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-56)), 0, 4)))
	b = l0 + j
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11054744
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11054632
	c = b + 164
	k = m.G0
	e = k - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 300
	Fn23093(m, e+12)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, b+288, l)
	a = m.M
	n = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, b+276, n)
	a = m.M
	o = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, b+264, o)
	a = m.M
	q = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, b+252, q)
	a = m.M
	r = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, b+240, r)
	a = m.M
	s = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, b+228, s)
	a = m.M
	t = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, b+216, t)
	a = m.M
	w = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, b+204, w)
	a = m.M
	x = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, y)
		a = m.M
	}
	z = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < z {
	} else {
		A = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, A)
		a = m.M
	}
	B = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < B {
	} else {
		C = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, C)
		a = m.M
	}
	m.G0 = e + 16
	g = 12
	d = b + g
	D = m.G0
	f = D - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 148
	Fn23093(m, f+g)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	Fn46651(m, b+136, E)
	a = m.M
	F = *I(p.Add(a, v(u(d))+116))
	Fn46652(m, b+124, F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+104))
	Fn46651(m, b+112, G)
	a = m.M
	H = *I(p.Add(a, v(u(d))+92))
	Fn46652(m, b+100, H)
	a = m.M
	J = *I(p.Add(a, v(u(d))+80))
	Fn46651(m, b+88, J)
	a = m.M
	K = *I(p.Add(a, v(u(d))+68))
	Fn46652(m, b+76, K)
	a = m.M
	L = *I(p.Add(a, v(u(d))+56))
	Fn46651(m, b+64, L)
	a = m.M
	N = *I(p.Add(a, v(u(d))+44))
	Fn46652(m, b+52, N)
	a = m.M
	O = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < O {
	} else {
		P = *I(p.Add(a, v(u(d))+28))
		Fn9058(m, P)
		a = m.M
	}
	Q = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < Q {
	} else {
		R = *I(p.Add(a, v(u(d))+16))
		Fn9058(m, R)
		a = m.M
	}
	T = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < T {
	} else {
		U = *I(p.Add(a, v(u(d))+4))
		Fn9058(m, U)
		a = m.M
	}
	m.G0 = f + 16
	Fn9018(m, b, 320)
	a = m.M
	return
}
func Fn48579(m *base.Module, l0 int32) {
	a := m.M
	var h, j, b, c, k, e, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, g, d, D, f, E, F, G, H, J, K, L, N i
	var O, P, Q, R, T, U i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-56)), 0, 4)))
	b = l0 + j
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11057984
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11057872
	c = b + 164
	k = m.G0
	e = k - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 300
	Fn23093(m, e+12)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, b+288, l)
	a = m.M
	n = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, b+276, n)
	a = m.M
	o = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, b+264, o)
	a = m.M
	q = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, b+252, q)
	a = m.M
	r = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, b+240, r)
	a = m.M
	s = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, b+228, s)
	a = m.M
	t = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, b+216, t)
	a = m.M
	w = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, b+204, w)
	a = m.M
	x = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, y)
		a = m.M
	}
	z = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < z {
	} else {
		A = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, A)
		a = m.M
	}
	B = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < B {
	} else {
		C = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, C)
		a = m.M
	}
	m.G0 = e + 16
	g = 12
	d = b + g
	D = m.G0
	f = D - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 148
	Fn23093(m, f+g)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	Fn46651(m, b+136, E)
	a = m.M
	F = *I(p.Add(a, v(u(d))+116))
	Fn46652(m, b+124, F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+104))
	Fn46651(m, b+112, G)
	a = m.M
	H = *I(p.Add(a, v(u(d))+92))
	Fn46652(m, b+100, H)
	a = m.M
	J = *I(p.Add(a, v(u(d))+80))
	Fn46651(m, b+88, J)
	a = m.M
	K = *I(p.Add(a, v(u(d))+68))
	Fn46652(m, b+76, K)
	a = m.M
	L = *I(p.Add(a, v(u(d))+56))
	Fn46651(m, b+64, L)
	a = m.M
	N = *I(p.Add(a, v(u(d))+44))
	Fn46652(m, b+52, N)
	a = m.M
	O = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < O {
	} else {
		P = *I(p.Add(a, v(u(d))+28))
		Fn9058(m, P)
		a = m.M
	}
	Q = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < Q {
	} else {
		R = *I(p.Add(a, v(u(d))+16))
		Fn9058(m, R)
		a = m.M
	}
	T = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < T {
	} else {
		U = *I(p.Add(a, v(u(d))+4))
		Fn9058(m, U)
		a = m.M
	}
	m.G0 = f + 16
	Fn9018(m, b, 316)
	a = m.M
	return
}
func Fn48588(m *base.Module, l0 int32) {
	a := m.M
	var h, j, b, c, k, e, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, g, d, D, f, E, F, G, H, J, K, L, N i
	var O, P, Q, R, T, U i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-56)), 0, 4)))
	b = l0 + j
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11058516
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11058404
	c = b + 164
	k = m.G0
	e = k - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 300
	Fn23093(m, e+12)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, b+288, l)
	a = m.M
	n = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, b+276, n)
	a = m.M
	o = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, b+264, o)
	a = m.M
	q = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, b+252, q)
	a = m.M
	r = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, b+240, r)
	a = m.M
	s = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, b+228, s)
	a = m.M
	t = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, b+216, t)
	a = m.M
	w = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, b+204, w)
	a = m.M
	x = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, y)
		a = m.M
	}
	z = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < z {
	} else {
		A = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, A)
		a = m.M
	}
	B = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < B {
	} else {
		C = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, C)
		a = m.M
	}
	m.G0 = e + 16
	g = 12
	d = b + g
	D = m.G0
	f = D - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 148
	Fn23093(m, f+g)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	Fn46651(m, b+136, E)
	a = m.M
	F = *I(p.Add(a, v(u(d))+116))
	Fn46652(m, b+124, F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+104))
	Fn46651(m, b+112, G)
	a = m.M
	H = *I(p.Add(a, v(u(d))+92))
	Fn46652(m, b+100, H)
	a = m.M
	J = *I(p.Add(a, v(u(d))+80))
	Fn46651(m, b+88, J)
	a = m.M
	K = *I(p.Add(a, v(u(d))+68))
	Fn46652(m, b+76, K)
	a = m.M
	L = *I(p.Add(a, v(u(d))+56))
	Fn46651(m, b+64, L)
	a = m.M
	N = *I(p.Add(a, v(u(d))+44))
	Fn46652(m, b+52, N)
	a = m.M
	O = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < O {
	} else {
		P = *I(p.Add(a, v(u(d))+28))
		Fn9058(m, P)
		a = m.M
	}
	Q = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < Q {
	} else {
		R = *I(p.Add(a, v(u(d))+16))
		Fn9058(m, R)
		a = m.M
	}
	T = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < T {
	} else {
		U = *I(p.Add(a, v(u(d))+4))
		Fn9058(m, U)
		a = m.M
	}
	m.G0 = f + 16
	Fn9018(m, b, 316)
	a = m.M
	return
}
func Fn48603(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, h, j, d, k, l, n, o, q i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 11 {
		goto b
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
b:
	c = Fn48455(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-60)), 0, 4)))
	d = c + j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn47144(m, l0, n)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn48681(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, h, j, d, k, l, n, o, q i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 11 {
		goto b
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
b:
	c = Fn48531(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-60)), 0, 4)))
	d = c + j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn47144(m, l0, n)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn48774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, w, l, b, x, n, y, z, A, C, D, c, E, o, F, q i
	var G, K, d, r, e, L, N, f i
	var s, t, g j
	k = 1
	w = m.G0
	l = 32
	b = w - l
	m.G0 = b
	x = Fn9478(m, l2)
	a = m.M
	n = b + 24
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = s
	*I(p.Add(a, u(n))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = s
	y = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 2))) = h(y)
	*J(p.Add(a, v(u(b))+8)) = base.I64_extend_i32_u(x)
	Fn17639(m, b+4, l1, b+8)
	a = m.M
	z = *I(p.Add(a, v(u(b))+4))
	m.G0 = b + l
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	C = *I(p.Add(a, u(l1)))
	if z == A+C*48 {
		f = k
	} else {
		D = m.G0
		c = D - 32
		m.G0 = c
		E = Fn9478(m, l2)
		a = m.M
		o = c + 16
		t = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = t
		*I(p.Add(a, u(o))) = l2
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = t
		F = 1029
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(F)
		*J(p.Add(a, u(c))) = base.I64_extend_i32_u(E)
		Fn17639(m, c+28, l1, c)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		G = *I(p.Add(a, v(u(l1))+16))
		K = *I(p.Add(a, u(l1)))
		if q == G+K*48 {
			d = m.G1
			r = d + 400
			g = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+416)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+408)), 0, 8))) = g
			e = r
		} else {
			e = q + 24
		}
		m.G0 = c + 32
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
		if L&64 == 0 {
			f = k
		} else {
			N = *I(p.Add(a, u(e)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = N
			f = 0
		}
	}
	return f
}
func Fn48791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn48845(m, l0, d, l1+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46564(m, l0, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46564(m, l0, h)
			a = m.M
			Fn46582(m, b+16)
			a = m.M
			Fn9018(m, b, 40)
			a = m.M
		}
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn48849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn48867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_ = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 1
	j = Fn12400(m, l1+8, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 16043876
		return 0
	}
a:
	return 0
}
func Fn48971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_ = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 1
	j = Fn12400(m, l1+8, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 16043876
		return 0
	}
a:
	return 0
}
func Fn48993(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11062676
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11062548
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, d)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn49034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, y, l, c, z, n, A, C, D, E, F, d, G, o, K, q i
	var L, N, e, r, s, t, f i
	var w, x, g j
	k = 1
	y = m.G0
	l = 32
	c = y - l
	m.G0 = c
	z = Fn9478(m, l2)
	a = m.M
	n = c + 24
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = w
	*I(p.Add(a, u(n))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = w
	A = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 2))) = h(A)
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_u(z)
	Fn17639(m, c+4, l1, c+8)
	a = m.M
	C = *I(p.Add(a, v(u(c))+4))
	m.G0 = c + l
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	E = *I(p.Add(a, u(l1)))
	if C == D+E*48 {
		f = k
	} else {
		F = m.G0
		d = F - 32
		m.G0 = d
		G = Fn9478(m, l2)
		a = m.M
		o = d + 16
		x = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = x
		*I(p.Add(a, u(o))) = l2
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = x
		K = 1029
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 2))) = h(K)
		*J(p.Add(a, u(d))) = base.I64_extend_i32_u(G)
		Fn17639(m, d+28, l1, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
		L = *I(p.Add(a, v(u(l1))+16))
		N = *I(p.Add(a, u(l1)))
		if q == L+N*48 {
			e = m.G1
			r = e + 400
			g = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(e+416)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(e+408)), 0, 8))) = g
			s = r
		} else {
			s = q + 24
		}
		m.G0 = d + 32
		t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 22, 2))))
		if t&8 == 0 {
			f = k
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(base.B2i32(t == 10))
			f = 0
		}
	}
	return f
}
func Fn49042(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, j, c, k, l, n, o, q, r i
	b = Fn48384(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47144(m, l0, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn48396(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47144(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn49488(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, j, c, k, l, n, o, q, r i
	b = Fn48434(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47144(m, l0, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn48430(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47144(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn49866(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, j, c, k, l, n, o, q, r i
	b = Fn48446(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47144(m, l0, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn48442(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47144(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn49998(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, j, c, k, l, n, o, q, r i
	b = Fn48481(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47144(m, l0, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn48485(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47144(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn50627(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o i
	var b, q, r d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	b = base.F64_neg(l1)
c:
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4)))
	q = m.T0[j].(func(*base.Module, i) d)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 164, 4)))
	r = m.T0[n].(func(*base.Module, i) d)(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return base.F64_mul(base.F64_add(b, q), r)
	}
a:
	return d(0)
b:
	b = l1
	goto c
}
func Fn50973(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r i
	_, _, _, _, _, _, _, _, _, _, _ = b, c, d, e, f, g, h, j, k, l, n
	b = Fn7946(m, l0+356)
	a = m.M
	c = Fn7946(m, l0+344)
	a = m.M
	d = Fn7946(m, l0+324)
	a = m.M
	e = Fn7946(m, l0+308)
	a = m.M
	f = Fn50969(m, l0+272)
	a = m.M
	g = Fn7946(m, l0+248)
	a = m.M
	h = Fn50969(m, l0+216)
	a = m.M
	j = Fn7946(m, l0+192)
	a = m.M
	k = Fn50969(m, l0+160)
	a = m.M
	l = Fn50976(m, l0+32)
	a = m.M
	n = Fn7946(m, l0+16)
	a = m.M
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < o {
	} else {
		q = *I(p.Add(a, u(l0)))
		r = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	return l0
}
func Fn51155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, c, e, h, f, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if b != g {
		c = 0
		e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		if e < c {
			d = c
		} else {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11090208, 1))))
			if h&64 == 0 {
				d = c
			} else {
				f = 1
				*I(p.Add(a, u(l1))) = b + f
				d = f
			}
		}
		return d
	}
	return 0
}
func Fn51217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, k, l, n, o i
	var q d
	var r j
	_ = g
	e = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	c = 24
	g = Fn51225(m, b+c, l1+c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return b
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn51243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, k, l, n, o i
	var q d
	var r j
	_ = g
	e = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	c = 24
	g = Fn51225(m, b+c, l1+c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return b
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn51318(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, d, g, h i
	var k j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-416)), 0, 4)))
	b = l0 + f
	c = b + 400
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		Fn9018(m, d, g-d)
		a = m.M
		*I(p.Add(a, v(u(c))+8)) = 0
		*J(p.Add(a, u(c))) = 0
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 388, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 4))) = h
	k = *J(p.Add(a, v(u(b))+392))
	*I(p.Add(a, v(u(b))+396)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 404, 8))) = k
	*J(p.Add(a, v(u(b))+388)) = 0
	return
}
func Fn51562(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, j, c, k, l, n, o, q, r i
	b = Fn48563(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47144(m, l0, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn48559(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47144(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn51581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_ = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 1
	j = Fn12400(m, l1+8, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 16044116
		return 0
	}
a:
	return 0
}
func Fn51915(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, l, g, c, n, d, y, z, o, A, j, q, B, r, h i
	var e, s, f, C, D, t, E, k, w, F i
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 12
	l = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		if c == n {
			j = c
			q = g
		} else {
			d = n + -12
			for {
				y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
				if -1 < y {
				} else {
					z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					Fn9058(m, z)
					a = m.M
				}
				if d != c {
					d = d + -12
					continue
				}
				break
				break
			}
			o = *I(p.Add(a, u(l)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
			j = A
			q = o
		}
		*I(p.Add(a, v(u(g))+4)) = c
		B = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
		Fn9018(m, j, B-j)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	r = b + 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		if e == s {
			k = e
			w = h
		} else {
			f = s + -12
			for {
				C = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
				if -1 < C {
				} else {
					D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, D)
					a = m.M
				}
				if f != e {
					f = f + -12
					continue
				}
				break
				break
			}
			t = *I(p.Add(a, u(r)))
			E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			k = E
			w = t
		}
		*I(p.Add(a, v(u(h))+4)) = e
		F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
		Fn9018(m, k, F-k)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn52097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4))) = c
		*I(p.Add(a, v(u(b))+52)) = l2
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4))) = l2
	}
	*I(p.Add(a, u(l0))) = l2
	for {
		d = Fn9520(m, l2, l1, 0)
		a = m.M
		e = *I(p.Add(a, v(u(l2))+52))
		if e != 0 {
			continue
		}
		break
		break
	}
	return
}
func Fn52169(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, c, g, h i
	_, _ = e, g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 3 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto c
	}
	e = Fn65750(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	g = Fn65975(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
a:
	return
b:
	return
}
func Fn52361(m *base.Module, l0 int32) {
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
	return
}
func Fn52383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b, c, d, e, f, g, h, j, k, l i
	_, _, _, _ = c, e, g, j
	a = Fn2607(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn2614(m, a, 9490808, 0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn2615(m, a, l1, l2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn2615(m, a, l3, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn2617(m, a, l0, 0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2608(m, a)
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn52384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, e, f, g, a, h i
	b = Fn2761(m, 0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = Fn3956(m, 0, 123789)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		a = 1
		goto c
	}
b:
	f = Fn2624(m, l1, l2, l0, 0, 9490676, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	a = base.B2i32(f == 0)
c:
	Fn2549(m)
	h = m.ExcPending
	if h == 0 {
		return a
	}
a:
	return 0
}
func Fn52443(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, e, b, h, j, k, l, f i
	_ = k
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == e {
		goto a
	}
	b = d
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = Fn52514(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = b + 4
	if f != e {
		b = f
		goto b
	}
a:
	return l0
c:
	return 0
}
func Fn52467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn52521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, j, k, h, c i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	e = 1
	if l0 == d {
		c = e
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if f == 18402920 {
			c = e
		} else {
			g = 0
			b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
			if k < g {
				h = j
			} else {
				h = b + 52
			}
			*I(p.Add(a, u(l1))) = h
			c = g
		}
	}
	return c
}
func Fn52542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn52741(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 16)
	a = m.M
	return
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
	return
}
func Fn52775(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 30184, 4))) = c
	*I(p.Add(a, v(u(b))+v(k[54]))) = c
	*I(p.Add(a, v(u(b))+v(k[55]))) = 1
	d = *I(p.Add(a, v(u(b))+v(k[56])))
	e = Fn65988(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+v(k[57]))) = 0
	*J(p.Add(a, v(u(b))+v(k[56]))) = 0
a:
	return
b:
	return
}
func Fn52820(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, d, g i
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
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	d = f
b:
	Fn52817(m, l0, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
	return
}
func Fn52878(m *base.Module) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9055(m, 12)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	return b
a:
	return 0
}
func Fn52881(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (c-b+3)&-4
	}
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	return l0
}
func Fn52924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, k, l i
	var n j
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 93, 1))) = b(e)
	f = Fn14801(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = d
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 93, 1))) = b(k)
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	l = 0
	*B(p.Add(a, v(u(c))+93)) = b(l)
	return f
}
func Fn52940(m *base.Module, l0 int32) int32 {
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
func Fn53150(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h, j, l i
	Fn57691(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+f<<2)), 0, 4)))
	b = l0 + 8
	Fn53190(m, g+16, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, k[58]))
	Fn58618(m, j, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn53260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, f, g, h, j, e i
	_, _ = f, h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == c {
		goto b
	}
	b = c
c:
	d = b + -12
	*I(p.Add(a, v(u(l0))+8)) = d
	f = Fn53173(m, b+-8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8033(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if l1 != e {
		b = e
		goto c
	}
b:
	return
a:
	return
}
func Fn53433(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, c, h, d, e, j i
	_ = g
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	g = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	if b < 0 {
		goto d
	}
	d = l0
e:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+c+-1)), 0, 1))))
	if e == 47 {
		goto a
	}
	if e == 92 {
		goto a
	}
	Fn7959(m, l0, 47)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
a:
	return
b:
	c = f
	goto c
d:
	d = h
	goto e
f:
	return
}
func Fn53504(m *base.Module, l0 int32) {
	var a, b, c, d i
	a = m.G0
	b = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4))), base.Ui32(i(1))))
	if b != -1 {
		return
	}
	Fn58989(m, 1465242, 339549, 316)
	c = m.ExcPending
	if c != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		d = m.ExcPending
		if d != 0 {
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
func Fn53557(m *base.Module) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9055(m, 12)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	return b
a:
	return 0
}
func Fn53589(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, d, e, f, b, l, n, o, g, h, j i
	k = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == e {
		j = k
		goto a
	}
	f = 0
	b = d
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn53590(m, l, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	g = n + f
	h = b + 4
	if h != e {
		f = g
		b = h
		goto b
	}
	j = g
a:
	return j
c:
	return 0
}
func Fn53613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, c, d, e, f, j, k i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h != 1 {
	} else {
		c = 12
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1 + c
		d = b + c
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if f == 0 {
		} else {
			Fn53615(m, e, f)
			a = m.M
			j = *I(p.Add(a, u(d)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			Fn9058(m, k)
			a = m.M
		}
	}
	Fn9018(m, l1, 24)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn53813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, d, g i
	_ = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	if c == 0 {
		goto a
	}
	b = 0
b:
	e = Fn58607(m, l1+b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	d = b + 192
	if u(d) < u(c) {
		b = d
		goto b
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	Fn9058(m, l1-g)
	a = m.M
	return
c:
	return
}
func Fn53828(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var c, d, e, f, g i
	var b, h j
	_ = c
	c = Fn53862(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427052, 1))))
	if f&2 == e {
	} else {
		g = 0
		b = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, g, i(18451768), 8))), base.Ui64(j(1))))
		h = *J(p.Add(a, base.MemoryEA(m, 0, 18451776, 8)))
		if b < h {
		} else {
			*J(p.Add(a, k[59])) = b + 1
		}
	}
	return
}
func Fn53884(m *base.Module) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = h
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(c))
	d = base.AtomicLoad32_8u(m, b, i(28))
	if d != 1 {
		goto a
	}
	e = 0
	base.AtomicStore32_8(m, b, i(28), e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn57688(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[60])) = j + 1
a:
	return
b:
	return
}
func Fn54004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, d, f j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if v(b) <= v(c) {
		if b != c {
		} else {
			d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
			f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
			if v(d) <= v(f) {
			} else {
				*J(p.Add(a, v(u(l1))+32)) = d
			}
		}
		return
	}
	*J(p.Add(a, v(u(l1))+8)) = b
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = e
	return
}
func Fn54019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = (d - c) >> 1
	if u(l1) <= u(b) {
		if u(b) <= u(l1) {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c + l1<<1
		}
		return
	}
	Fn54020(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn54024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, j, b, d, k, l, e, c, f, g i
	if l2 == 0 {
		g = l3
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		b = l2
		d = l3
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
			e = Fn9471(m, l, j)
			a = m.M
			if e < 0 {
				c = d
			} else {
				c = b
			}
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(e)>>29)&4)), 0, 4)))
			if f != 0 {
				b = f
				d = c
				continue
			}
			break
			break
		}
		g = c
	}
	return g
}
func Fn54053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 36598
	c = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = c | 536870912
	d = Fn56991(m, l1, l0, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = b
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
		return d
	}
}
func Fn54232(m *base.Module, l0 int32) {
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
	g = Fn26990(m, c, a, 512)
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
func Fn54273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn54274(m, l0, d, l1+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn53921(m, l0, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn53921(m, l0, h)
			a = m.M
			Fn9058(m, b)
			a = m.M
		}
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn54317(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, e i
	var k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(f)+8) <= v(k) {
		d = b
		e = f
		goto a
	}
	c = Fn59052(m, l0, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 8
	return d + e
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = h
	goto a
b:
	return 0
}
func Fn54354(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h i
	var c, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 33, 1))))
	if d&16 != 0 {
		goto a
	}
	e = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if e != 1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == 2 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 352, 4)))
	c = 1
	k = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, g, i(8), 8))), base.Ui64(c)))
	if v(k+c) < 17 {
		goto a
	}
	Fn53822(m, l0)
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
func Fn54738(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, e, g, h, b, j i
	if l0 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		f = *I(p.Add(a, u(l0)))
		if c == f {
		} else {
			d = c
			for {
				e = -4
				g = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
				Fn9058(m, g)
				a = m.M
				h = *I(p.Add(a, v(u(l0))+4))
				b = h + e
				*I(p.Add(a, v(u(l0))+4)) = b
				j = *I(p.Add(a, u(l0)))
				if b != j {
					d = b
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn55006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, k, l, r, s, t j
	var w, n, o, x, y, q, z i
	if l1 == 0 {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	o = 8
	x = n<<(uint(o)%32) | i(u(n)>>(uint(o)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 6, 2))) = h(x)
	if b == 9223372036854775807 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = b
	y = *I(p.Add(a, u(l1)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	k = 4278190080
	l = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = b<<(uint(c)%64) | b&d<<(uint(e)%64) | (b&f<<(uint(g)%64) | b&k<<(uint(l)%64)) | (j(v(b)>>(uint(l)%64))&k | j(v(b)>>(uint(g)%64))&f | (j(v(b)>>(uint(e)%64))&d | j(v(b)>>(uint(c)%64))))
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if q == 0 {
		goto b
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	s = base.I64_div_u_s(r, j(2043))
	t = *J(p.Add(a, v(u(l0))+72))
	Fn54985(m, q+88, base.I32_wrap_i64(s), t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	return
c:
	return
}
func Fn55033(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, h, j, g, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = 1
	e = b + c>>(uint(d)%32) + 8
	f = *I(p.Add(a, u(b)))
	if c&d == 0 {
		g = f
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h+f)), 0, 4)))
		g = j
	}
	k = m.T0[g].(func(*base.Module, i) i)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn55183(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (c-b+3)&-4
	}
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	return l0
}
func Fn55254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = (d - c) >> 2
	if u(l1) <= u(b) {
		if u(b) <= u(l1) {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c + l1<<2
		}
		return
	}
	Fn55257(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn55353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = (d - c) >> 2
	if u(l1) <= u(b) {
		if u(b) <= u(l1) {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c + l1<<2
		}
		return
	}
	Fn55354(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn55369(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = (d - c) >> 2
	if u(l1) <= u(b) {
		if u(b) <= u(l1) {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c + l1<<2
		}
		return
	}
	Fn55372(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn55388(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (c-b+3)&-4
	}
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	return l0
}
func Fn55564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, b, o, q, c, h, e, f, r, g, j, k, s, t, w i
	var l i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if n == d {
		l = d
	} else {
		b = *I(p.Add(a, v(u(l0))+44))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		*I(p.Add(a, u(l1))) = q
		c = l0 + 44
		h = *I(p.Add(a, v(u(b))+4))
		if h != 0 {
			g = h
			for {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				if j != 0 {
					g = j
					continue
				}
				break
				break
			}
			k = g
		} else {
			e = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				if e != r {
					e = f
					continue
				}
				break
				break
			}
			k = f
		}
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if s != b {
		} else {
			*I(p.Add(a, u(c))) = k
		}
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		*I(p.Add(a, v(u(c))+8)) = t + -1
		w = *I(p.Add(a, v(u(c))+4))
		Fn15374(m, w, b)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
		l = o
	}
	return l
}
func Fn55609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = (d - c) >> 2
	if u(l1) <= u(b) {
		if u(b) <= u(l1) {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c + l1<<2
		}
		return
	}
	Fn55611(m, l0, l1-b, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn55612(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch d + -1 {
	case 0:
		c = 2
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
b:
	return 5
a:
	return c
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b<<2)), 11164184, 4)))
	c = f
	goto a
d:
	return 4
c:
	e = *I(p.Add(a, v(u(l0))+4))
	b = e + -1
	if u(b) < 3 {
		goto e
	}
	goto b
	goto b
}
func Fn55808(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			e = *I(p.Add(a, u(b)))
			Fn58995(m, d, e)
			a = m.M
			f = *I(p.Add(a, u(b)))
			Fn9058(m, f)
			a = m.M
			Fn9058(m, b)
			a = m.M
			*I(p.Add(a, v(u(l0))+4)) = 0
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if c == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			h = *I(p.Add(a, u(c)))
			Fn58995(m, g, h)
			a = m.M
			j = *I(p.Add(a, u(c)))
			Fn9058(m, j)
			a = m.M
			Fn9058(m, c)
			a = m.M
		}
		Fn9058(m, l0)
		a = m.M
	}
	return
}
func Fn55925(m *base.Module, l0 int32) {
	a := m.M
	var b, d, f, c, e, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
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
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto d
	}
c:
	*I(p.Add(a, v(u(l0))+4)) = 0
b:
	return
a:
	return
}
func Fn55947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, k, b i
	var l j
	_ = l
	c = 2000
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	d = f + l1*20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if g&16777215 != 262 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(d))+12))
	if h&512 != 0 {
		b = c
		goto a
	}
	l = Fn55943(m, l0, l1, l2, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = 10
a:
	return b
b:
	return 0
}
func Fn55949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, k, b i
	var l j
	_ = l
	c = 2000
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	d = f + l1*20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if g&16777215 != 518 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(d))+12))
	if h&512 != 0 {
		b = c
		goto a
	}
	l = Fn55943(m, l0, l1, l2, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = 10
a:
	return b
b:
	return 0
}
func Fn55951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, k, b i
	var l j
	_ = l
	c = 2000
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	d = f + l1*20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if g&16777215 != 1030 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(d))+12))
	if h&512 != 0 {
		b = c
		goto a
	}
	l = Fn55943(m, l0, l1, l2, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = 10
a:
	return b
b:
	return 0
}
func Fn55953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, k, b i
	var l j
	_ = l
	c = 2000
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	d = f + l1*20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if g&16777215 != 2054 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(d))+12))
	if h&512 != 0 {
		b = c
		goto a
	}
	l = Fn55943(m, l0, l1, l2, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = 10
a:
	return b
b:
	return 0
}
func Fn55961(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, e, c, f, g i
	var d, h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e != 0 {
		h = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))))
		return h & 1023
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))))
	if f&128 != 0 {
		d = 65534
	} else {
		d = 65533
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	return (d + base.I64_extend_i32_u(i(u(g)>>10)&1023)) & 65535
}
func Fn55980(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, c, k i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	b = Fn53429(m, e, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		return 11
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 113, 1))))
	if g&64 != 0 {
		c = 10
		goto b
	}
	h = Fn54497(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = h
b:
	Fn53430(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return c
	}
a:
	return 0
}
func Fn56036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, A, C, D, l, n, E, g, F, G, o, q, r, s, e, h i
	var K, k, t, f, L, N, O, P, Q, w, d, c, R, S, T, U i
	var x, V, W, X, Y, Z, y, aa, ab, ac i
	var ad j
	Fn56006(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 160, 4)))
	l = D + C*112
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	E = m.G1
	g = 0
	if l4 == g {
		f = g
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1394, 1))))
	if G&1 != 0 {
		goto c
	}
	o = 12
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l+o)), 0, 4)))
	if q == 0 {
		f = g
		goto a
	}
	r = 24
	s = 0
	e = n + r
	h = l4
e:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-10)), 0, 2))))
	k = s + K
	if u(n+q*r) <= u(e) {
		f = k
		goto a
	}
	t = 1
	if u(t) < u(h) {
		s = k
		e = e + 24
		h = i(u(h) >> (uint(t) % 32))
		goto e
	}
	f = k
a:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 560, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i, i) i)(m, l0, l2, l3, f, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(Q) <= u(l1) {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = w + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = S
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ad
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = T
	U = i(*B(p.Add(a, v(u(l0))+624)))
	if U != 0 {
		goto g
	}
	x = 0
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+x<<5)), 8, 4))) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = W
	X = *I(p.Add(a, v(u(l0))+504))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 1))))
	if Y&1 != 0 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	y = Z + i(u(l1)>>3)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ab = aa & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(y))) = b(ab)
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(ac)
i:
	*I(p.Add(a, v(u(l0))+576)) = l1
f:
	return O
b:
	return 0
c:
	o = 16
	goto d
g:
	x = l1
	goto h
}
func Fn56370(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	Fn8039(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = base.AtomicLoad32_8u(m, l0, i(85))
	if d != 0 {
		goto b
	}
	Fn8040(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn8005(m, l0+36)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 10
	}
a:
	return 0
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Fn8040(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn56746(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, b, d, e, f, g, j, k i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = 24
	e = 65280
	f = 8
	g = b<<(uint(d)%32) | b&e<<(uint(f)%32) | (i(u(b)>>(uint(f)%32))&e | i(u(b)>>(uint(d)%32))) + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, c+40, g, 4, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return g
}
func Fn56844(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, b, d, e, f, g, j, k i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = 24
	e = 65280
	f = 8
	g = b<<(uint(d)%32) | b&e<<(uint(f)%32) | (i(u(b)>>(uint(f)%32))&e | i(u(b)>>(uint(d)%32))) + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, c+40, g, 4, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return g
}
func Fn56928(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
		Fn9058(m, c)
		a = m.M
	}
	b = *I(p.Add(a, u(l0)))
	d = 0
	*I(p.Add(a, u(l0))) = d
	if b == d {
	} else {
		if b == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
			f = 0
			*I(p.Add(a, v(u(b))+40)) = f
			if e == f {
			} else {
				Fn9058(m, e+-16)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
	}
	return l0
}
func Fn56952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, v(u(l0))+12))
	b = Fn56949(m, l1, c, d, l0+24, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if l2 == 0 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+9)))
	if g&32 == 0 {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 8))) = k
a:
	Fn56950(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return b
	}
b:
	return 0
}
func Fn56980(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56973(m, b+98376, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = 0
	e = *I(p.Add(a, k[61]))
	Fn56973(m, e+98392, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	h = *I(p.Add(a, k[61]))
	Fn56973(m, h+98408, l0, g)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn57248(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	if l1 == 0 {
		goto b
	}
	if !(u(l1^-1) < u(l0)) {
		return l1 + l0
	}
	Fn58989(m, 499363, 338546, 572)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 499355, 338546, 570)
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
func Fn57268(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	c = 0
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411744, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if b == c {
		goto a
	}
	f = *I(p.Add(a, k[62]))
	m.T0[b].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return
b:
	m.ExcPending = 0
	m.G0 = d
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
func Fn57269(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	c = 0
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411760, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if b == c {
		goto a
	}
	f = *I(p.Add(a, k[63]))
	m.T0[b].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return
b:
	m.ExcPending = 0
	m.G0 = d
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
func Fn57292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, a, b, f, g, h, c, d i
	e = m.G0
	a = e - 512
	m.G0 = a
	b = Fn57291(m, l0, l1, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 10 {
		d = b
		goto b
	}
	g = Fn57289(m, a, l2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	c = 39
d:
	d = c
b:
	m.G0 = a + 512
	return d
a:
	return 0
c:
	c = 10
	goto d
}
func Fn57340(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = g
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2820), 4))), u(b))
	c = base.AtomicLoad32_8u(m, l0, i(2848))
	if c != 1 {
		goto a
	}
	d = 0
	base.AtomicStore32_8(m, l0, i(2848), d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2824, 4)))
	Fn57688(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[60])) = h + 1
a:
	Fn57085(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
b:
	return
}
func Fn57436(m *base.Module, l0 int32) {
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
	return
}
func Fn57555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1100, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c<<2+l1)), 14862256, 1))))
	if e != 1 {
	} else {
		*I(p.Add(a, v(u(l0))+1100)) = l1
	}
	if l1 != 2 {
	} else {
		if c != 2 {
		} else {
			f = i(*B(p.Add(a, v(u(l0))+1090)))
			if f != 1 {
			} else {
				g = *I(p.Add(a, v(u(l0))+1092))
				Fn57557(m, 18416520, g)
				a = m.M
				d = 0
				*I(p.Add(a, v(u(l0))+1092)) = d
				*B(p.Add(a, v(u(l0))+1090)) = b(d)
				h = *I(p.Add(a, v(u(l0))+1100))
				if h != 2 {
				} else {
					*I(p.Add(a, v(u(l0))+1100)) = 0
				}
			}
			*I(p.Add(a, v(u(l0))+1100)) = 2
		}
	}
	return c
}
func Fn57693(m *base.Module) {
	a := m.M
	var c, d, e, f i
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 18424933, 1))))
	if c != 0 {
		e = 0
		*B(p.Add(a, k[64])) = b(e)
		f = 0
		*B(p.Add(a, k[65])) = b(f)
		return
	}
	Fn58989(m, 460200, 505084, 644)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, c, g, h, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if d == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	b = f
	c = 0
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = Fn9471(m, g, l1)
	a = m.M
	if h != 0 {
		goto c
	}
	return c
a:
	return -1
c:
	e = c + 1
	if d != e {
		b = b + 4
		c = e
		goto b
	}
	goto a
	goto a
}
func Fn58081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b i
	switch l2 + -1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	Fn58989(m, 1076431, 511683, 198)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	return l1 + l2
b:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	b = e
	goto a
c:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	b = c
	goto a
d:
	return 0
}
func Fn58224(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+40))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9058(m, l0)
	a = m.M
	return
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
	return
}
func Fn58284(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g i
	_ = f
	a = m.G0
	Fn58285(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn57691(m, l0+4)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn57691(m, l0+8)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn58181(m, l0+16)
	g = m.ExcPending
	if g != 0 {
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
func Fn58565(m *base.Module) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n i
	_, _ = f, j
	c = m.G0
	b = c - 160
	m.G0 = b
	d = Fn54442(m, b+8, 12981)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn59015(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	j = Fn9376(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn16059(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9074(m, 3)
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
func Fn58664(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, b, e, f, h i
	Fn53125(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == d {
		goto b
	}
	b = c
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	*J(p.Add(a, u(e))) = 0
	f = b + 4
	if f != d {
		b = f
		goto c
	}
b:
	Fn53127(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn58751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, b, c, h i
	if l2 == 0 {
		goto a
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 42, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 43, 1))))
	b = f<<8 | g
	c = e - b + -8
	if c == d {
		goto b
	}
	base.MemoryFill(m, l2+b, i(255), c)
b:
	Fn57536(m, l2, 21, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	return l0
c:
	return 0
}
func Fn58849(m *base.Module) {
	a := m.M
	var d, b, c, e i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if b == d {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
			Fn9058(m, c)
			a = m.M
		}
		Fn9058(m, b)
		a = m.M
		e = 0
		*I(p.Add(a, k[66])) = e
	}
	return
}
func Fn58988(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	c = 0
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18516936, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if b == c {
		goto a
	}
	f = *I(p.Add(a, k[67]))
	m.T0[b].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return
b:
	m.ExcPending = 0
	m.G0 = d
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
func Fn59131(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, d i
	c = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if c < f {
		d = c
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	g = Fn59132(m, l0, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = g
a:
	m.G0 = a + 16
	return d
b:
	return 0
}
func Fn59302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, c, h, j, k, l i
	d = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	f = Fn59300(m, l0, e+2, 0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+52))
		*I(p.Add(a, v(u(l0))+52)) = c + 1
		h = *I(p.Add(a, u(l0)))
		*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))) = b(d)
		j = *I(p.Add(a, u(l0)))
		k = *I(p.Add(a, v(u(l0))+52))
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(j+k)), 0, 1))) = b(l)
	}
	return l0
}
func Fn59466(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 11206224 {
		goto a
	}
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == d {
		goto b
	}
	e = *I(p.Add(a, k[68]))
	m.T0[c].(func(*base.Module, i, i))(m, e, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	return
a:
	return
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
	return
}
func Fn59474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, g, z, A, h, C, D, E, F, e, f, c, G, H, J i
	var d, j, K, L, l, N, O, P, n, o, Q, R, T, aa, b, q i
	var ab, U, V, r, ac, W, X, Y, s, ad, Z, t, w i
	x = 0
	y = 7
	g = 1
e:
	z = 0
	A = g << 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[69]))), 0, 4)))
	if l0 < h {
		e = z
		goto b
	}
	C = g + 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[70]))), 0, 4)))
	if l0 < D {
		goto f
	}
	E = 1
	F = y + -1
	if u(E) < u(F) {
		y = F
		g = (D-h)<<(uint(E)%32) + C
		goto e
	}
	e = z
b:
	if e == 0 {
		w = x
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2+i(k[70]))), 0, 4)))
	c = 0
	if f == c {
		b = c
		goto a
	}
	G = 2
	H = f + G
	J = f << (uint(G) % 32)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(J+i(k[70]))), 0, 4)))
	if 15 < d {
		goto g
	}
	if d < 1 {
		b = c
		goto a
	}
	j = H
	K = d + 1
h:
	L = j << 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[69]))), 0, 4)))
	if l1 < l {
		b = c
		goto a
	}
	N = j + 2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[70]))), 0, 4)))
	if O <= l1 {
		goto i
	}
	T = N + l1 - l
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(T<<2+i(k[69]))), 0, 4)))
	b = aa
a:
	if b == 0 {
		w = x
		goto c
	}
	q = 0
	if l2 < q {
		t = q
		goto d
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+i(k[71]))), 0, 1))))
	if ab <= l2 {
		t = q
		goto d
	}
	U = b + 11230289
	if l2 == 0 {
		s = U
		goto k
	}
	V = l2 + 1
	r = U
l:
	ac = Fn9478(m, r)
	a = m.M
	W = 1
	X = r + ac + W
	Y = V + -1
	if u(W) < u(Y) {
		V = Y
		r = X
		goto l
	}
	s = X
k:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ad != 0 {
		goto m
	}
	Z = 0
n:
	t = Z
d:
	w = t
c:
	return w
f:
	e = (l0-h)<<1 + C
	goto b
g:
	n = H
	o = J + 11208216
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if l1 < Q {
		b = c
		goto a
	}
	if l1 == Q {
		goto p
	}
	R = n + 1
	if R < f+d+-14 {
		n = R
		o = o + 4
		goto o
	}
	b = c
	goto a
i:
	P = K + -1
	if 1 < P {
		j = N - l + O
		K = P
		goto h
	}
	b = c
	goto a
p:
	T = d + n + -16
	goto j
m:
	Z = s
	goto n
}
func Fn59525(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, F, o, d, c, q, r, e, s, t, f, g, w, x, y, z i
	var A, j, G, h, k, C, D, l, H, n, J, K, L, N, O i
	_ = G
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < E {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l1 == F {
		goto b
	}
	o = 0
	d = l0 + 24
	c = *I(p.Add(a, v(u(l0))+8))
	q = d + c<<2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if l1 < r {
		n = o
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+12))
	s = d + e<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t < l1 {
		n = o
		goto c
	}
	if l1 != r {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	l = q
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = H
	n = 1
c:
	if n != 0 {
		goto b
	}
	J = Fn59527(m, l0, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if J == 0 {
		goto a
	}
b:
	L = *I(p.Add(a, v(u(l0))+4))
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 192, 1))) = b(N)
	Fn59505(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
a:
	return
f:
	if l1 == t {
		goto g
	}
	if c == e {
		C = c
		goto h
	}
	f = c
	g = e
i:
	if g < f {
		goto j
	}
	w = 0
k:
	x = 2
	y = base.I32_div_s(f+g+w, x)
	z = 127
	A = y & z
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+A<<(uint(x)%32))), 0, 4)))
	G = base.B2i32(l1 < j)
	if l1 < j {
		goto l
	}
	h = (y + 1) & z
m:
	if l1 < j {
		goto n
	}
	k = g
o:
	if h != k {
		f = h
		g = k
		goto i
	}
	C = h
h:
	D = (C + -1) & 127
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = D
	l = d + D<<2
	goto d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = e
	l = s
	goto d
j:
	w = 128
	goto k
l:
	h = f
	goto m
n:
	k = A
	goto o
e:
	return
}
func Fn59625(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, e, h, b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c < f {
		b = c
		goto a
	}
	Fn59620(m, 18525844, 24594, 499481, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525832, 4)))
	if e == d {
		b = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = h
a:
	return b
b:
	return 0
}
func Fn59626(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, e, h, b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c < f {
		b = c
		goto a
	}
	Fn59620(m, 18525852, 24594, 358616, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525836, 4)))
	if e == d {
		b = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = h
a:
	return b
b:
	return 0
}
func Fn59996(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f j
	b = Fn60392(m, 24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
		*I(p.Add(a, u(b))) = 11476912
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	}
	return b
}
func Fn60104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, h, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if h != 0 {
		e = Fn9478(m, b)
		a = m.M
		*I(p.Add(a, v(u(c))+4)) = b + e + 1
		f = b
		g = e
	} else {
		d = 0
		f = d
		g = d
	}
	if l1 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	}
	return f
}
func Fn60131(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, n, c, f, o, g, q, r, h, s, t, w, j, k i
	var l i
	a = l0
c:
	d = 45
	e = Fn9470(m, a, d)
	b = m.M
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 1))))
	if n == d {
		goto d
	}
	c = 0
e:
	if c == 0 {
		goto f
	}
	f = c - a
	if -1 < f {
		g = f
		goto g
	}
	o = Fn9478(m, a)
	b = m.M
	g = o
g:
	if g != 2 {
		goto a
	}
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	if u((q&223+-91)&255) < 230 {
		goto a
	}
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	if u((r+-48)&255) < 10 {
		h = 1
		goto h
	}
a:
	h = 0
h:
	if h == 0 {
		a = c + 1
		goto c
	}
	l = a
i:
	return l
f:
	s = Fn9478(m, a)
	b = m.M
	if s != 2 {
		goto b
	}
	t = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	if u((t&223+-91)&255) < 230 {
		goto b
	}
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	if u((w+-48)&255) < 10 {
		j = 1
		goto j
	}
b:
	j = 0
j:
	if j != 0 {
		goto k
	}
	k = 0
l:
	l = k
	goto i
d:
	c = e
	goto e
k:
	k = a
	goto l
}
func Fn60252(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, j, b, d, e, k, f, g, h i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if 1 <= a {
		j = *I(p.Add(c, v(u(l0))+8))
		b = j
		d = a
		e = a
		for {
			k = *I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4)))
			f = k + e*1000003
			g = d + -1
			if g != 0 {
				b = b + 4
				d = g
				e = f
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = a
	}
	return h
}
func Fn60293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, e, g, j i
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if c&1 != 0 {
		e = 2
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = base.I32_extend16_s(c)
	if b < 0 {
		goto b
	}
	d = b >> 5
c:
	if d == 0 {
		goto d
	}
	e = b & 30
a:
	*H(p.Add(a, v(u(l1))+4)) = h(e)
d:
	g = Fn60291(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return g
b:
	d = f
	goto c
e:
	return 0
}
func Fn60360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = i(*T(p.Add(a, v(u(l1))+4)))
	if b < 0 {
		c = f
	} else {
		c = b >> 5
	}
	if u(c) <= u(l0) {
		e = 65535
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		if b&2 != 0 {
			d = l1 + 6
		} else {
			d = g
		}
		h = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+l0<<1)), 0, 2))))
		e = h
	}
	return e & 65535
}
func Fn60365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = i(*T(p.Add(a, v(u(l0))+4)))
	if b < 0 {
		c = f
	} else {
		c = b >> 5
	}
	if u(c) <= u(l1) {
		e = 65535
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if b&2 != 0 {
			d = l0 + 6
		} else {
			d = g
		}
		h = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+l1<<1)), 0, 2))))
		e = h
	}
	return e & 65535
}
func Fn60665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 8))) = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 520, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, l1, a+4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return base.B2i32(f != 0)
}
func Fn60838(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, f, c, g, d i
	var h, e, k j
	b = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 304, 4)))
	if c == b {
		d = b
	} else {
		h = *J(p.Add(a, v(u(f))+152))
		e = -1
		if u(c) < 64 {
			k = e<<(uint(base.I64_extend_i32_u(c))%64) ^ e
		} else {
			k = e
		}
		if h == k {
			d = b
		} else {
			if h == 0 {
				g = 2
			} else {
				g = 1
			}
			d = g
		}
	}
	return d
}
func Fn60922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h d
	var j, k, b, c, e, l i
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	j = *I(p.Add(a, v(u(l0))+16))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	h = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(l0))+8)) = base.F64_add(base.F64_mul(f, g), h)
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14888000, 4)))
	b = k + -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(b) < u(c) {
		e = b
	} else {
		e = c
	}
	*I(p.Add(a, v(u(l2))+8)) = e
	Fn60934(m, l2, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return 0
}
func Fn60968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var b, f, c, g, h, j, k, e, l, d i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f == b {
		d = b
		goto a
	}
	c = l3
c:
	g = Fn60967(m, l0, l1, l2, c, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = Fn61190(m, l0, l1, l2, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto d
	}
	e = c + 16
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l == 0 {
		d = b
		goto a
	}
	c = e
	goto c
a:
	return d
d:
	d = 1
	goto a
b:
	return 0
}
func Fn61061(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, c, d, f i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn9478(m, l1)
	b = m.M
	if 64 < u(c) {
		d = l1 + c + -64
	} else {
		d = l1
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = d
	Fn52178(m, l0, 64, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn61275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, j, f, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d == g {
		goto a
	}
	b = d
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = Fn61028(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	f = b + 16
	k = *I(p.Add(a, v(u(l0))+472))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if f != l {
		b = f
		goto b
	}
a:
	return 0
d:
	return e
c:
	return 0
}
func Fn61288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, n, e, f j
	var g, h, k, b, o, q, l i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if h == k {
		f = c
	} else {
		b = h
		d = c
		for {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
			n = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
			e = n + d
			l = b + 16
			if l != k {
				b = l
				d = e
				continue
			}
			break
			break
		}
		f = e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = f
	return 0
}
func Fn61537(m *base.Module, l0 int32) {
	c := m.M
	var d, a, b i
	d = m.G1
	a = *I(p.Add(c, base.MemoryEA(m, v(u(d+544)), 0, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 24, 4))) = a
	if a == 0 {
	} else {
		b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 80, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 3824, 4))) = b
		if b == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryCopy(m, a+3776, l0+32, b)
			}
		}
	}
	return
}
func Fn61983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, c, h, d, e, w, j, f, x, y, z, A, k, l, g i
	var n, C, o, D, E, q, r, F i
	s = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
	h = l1 + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(w) {
		r = -1
	} else {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
		f = *I(p.Add(a, v(u(l0))+20))
		x = *I(p.Add(a, u(e)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
		if y == j {
			g = f
			n = d
		} else {
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if z == 0 {
			} else {
				A = 1
				*B(p.Add(a, u(h))) = b(A)
			}
			k = d + -1
			*I(p.Add(a, v(u(l0))+24)) = k
			l = f + 1
			*I(p.Add(a, v(u(l0))+20)) = l
			g = l
			n = k
		}
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		*I(p.Add(a, v(u(l0))+24)) = n + -1
		o = 1
		*I(p.Add(a, v(u(l0))+20)) = g + o
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = D + o
		*B(p.Add(a, base.MemoryEA(m, v(u(c+15)), 0, 1))) = b(C)
		E = *I(p.Add(a, v(u(l0))+24))
		if E != 0 {
			q = 0
		} else {
			q = l2
		}
		r = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = r
	F = i(*S(p.Add(a, v(u(c))+15)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = F
	m.G0 = c + 16
	return
}
func Fn61984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, c, h, d, e, w, j, f, x, y, z, A, k, l, g i
	var n, C, o, D, E, q, r, F i
	s = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
	h = l1 + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(w) {
		r = -1
	} else {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
		f = *I(p.Add(a, v(u(l0))+20))
		x = *I(p.Add(a, u(e)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
		if y == j {
			g = f
			n = d
		} else {
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if z == 0 {
			} else {
				A = 1
				*B(p.Add(a, u(h))) = b(A)
			}
			k = d + -1
			*I(p.Add(a, v(u(l0))+24)) = k
			l = f + 1
			*I(p.Add(a, v(u(l0))+20)) = l
			g = l
			n = k
		}
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		*I(p.Add(a, v(u(l0))+24)) = n + -1
		o = 1
		*I(p.Add(a, v(u(l0))+20)) = g + o
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = D + o
		*B(p.Add(a, base.MemoryEA(m, v(u(c+15)), 0, 1))) = b(C)
		E = *I(p.Add(a, v(u(l0))+24))
		if E != 0 {
			q = 0
		} else {
			q = l2
		}
		r = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = r
	F = i(*B(p.Add(a, v(u(c))+15)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = F
	m.G0 = c + 16
	return
}
func Fn61991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, w, c, j, d, e, x, k, f, y, z, A, C, l, n, g i
	var o, D, q, E, r, s, F i
	t = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(t)
	j = l1 + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(x) {
		s = -1
	} else {
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(k)
		f = *I(p.Add(a, v(u(l0))+20))
		y = *I(p.Add(a, u(e)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
		if z == k {
			g = f
			o = d
		} else {
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if A == 0 {
			} else {
				C = 1
				*B(p.Add(a, u(j))) = b(C)
			}
			l = d + -1
			*I(p.Add(a, v(u(l0))+24)) = l
			n = f + 1
			*I(p.Add(a, v(u(l0))+20)) = n
			g = n
			o = l
		}
		D = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
		q = o + -2
		*I(p.Add(a, v(u(l0))+24)) = q
		*I(p.Add(a, v(u(l0))+20)) = g + 2
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))) = h(D)
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = E + 1
		if q != 0 {
			r = 0
		} else {
			r = l2
		}
		s = r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = s
	F = i(*T(p.Add(a, v(u(c))+14)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = F
	m.G0 = c + 16
	return
}
func Fn61992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, w, c, j, d, e, x, k, f, y, z, A, C, l, n, g i
	var o, D, q, E, r, s, F i
	t = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(t)
	j = l1 + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(x) {
		s = -1
	} else {
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(k)
		f = *I(p.Add(a, v(u(l0))+20))
		y = *I(p.Add(a, u(e)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
		if z == k {
			g = f
			o = d
		} else {
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if A == 0 {
			} else {
				C = 1
				*B(p.Add(a, u(j))) = b(C)
			}
			l = d + -1
			*I(p.Add(a, v(u(l0))+24)) = l
			n = f + 1
			*I(p.Add(a, v(u(l0))+20)) = n
			g = n
			o = l
		}
		D = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
		q = o + -2
		*I(p.Add(a, v(u(l0))+24)) = q
		*I(p.Add(a, v(u(l0))+20)) = g + 2
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))) = h(D)
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = E + 1
		if q != 0 {
			r = 0
		} else {
			r = l2
		}
		s = r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = s
	F = i(*H(p.Add(a, v(u(c))+14)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = F
	m.G0 = c + 16
	return
}
func Fn61999(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, c, h, e, f, y, j, g, z, A, C, D, k, l, d, n i
	var E, o, F, q, G, r, s, t, w, J i
	x = m.G0
	c = x - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	h = l1 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = *I(p.Add(a, v(u(l0))+16))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))))
	if u(e) < u(y) {
		w = -1
	} else {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
		g = *I(p.Add(a, v(u(l0))+20))
		z = *I(p.Add(a, u(f)))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
		if A == j {
			d = g
			n = e
		} else {
			C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
			if C == 0 {
			} else {
				D = 1
				*B(p.Add(a, u(h))) = b(D)
			}
			k = e + -1
			*I(p.Add(a, v(u(l0))+24)) = k
			l = g + 1
			*I(p.Add(a, v(u(l0))+20)) = l
			d = l
			n = k
		}
		E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		F = i(*B(p.Add(a, v(u(d))+1)))
		q = n + -3
		*I(p.Add(a, v(u(l0))+24)) = q
		*I(p.Add(a, v(u(l0))+20)) = d + 3
		*I(p.Add(a, v(u(l0))+16)) = f + 24
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = G + 1
		r = E | o&255<<16 | F<<8
		if o < 0 {
			s = r | -16777216
		} else {
			s = r
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = s
		if q != 0 {
			t = 0
		} else {
			t = l2
		}
		w = t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = w
	J = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = J
	m.G0 = c + 16
	return
}
func Fn62000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, h, e, f, t, j, g, w, x, y, z, k, l, d, n i
	var A, C, o, D, q, r, E i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	h = l1 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = *I(p.Add(a, v(u(l0))+16))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))))
	if u(e) < u(t) {
		r = -1
	} else {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
		g = *I(p.Add(a, v(u(l0))+20))
		w = *I(p.Add(a, u(f)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		if x == j {
			d = g
			n = e
		} else {
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
			if y == 0 {
			} else {
				z = 1
				*B(p.Add(a, u(h))) = b(z)
			}
			k = e + -1
			*I(p.Add(a, v(u(l0))+24)) = k
			l = g + 1
			*I(p.Add(a, v(u(l0))+20)) = l
			d = l
			n = k
		}
		A = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		o = n + -3
		*I(p.Add(a, v(u(l0))+24)) = o
		*I(p.Add(a, v(u(l0))+20)) = d + 3
		*I(p.Add(a, v(u(l0))+16)) = f + 24
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = D + 1
		*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = A | C<<16
		if o != 0 {
			q = 0
		} else {
			q = l2
		}
		r = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = r
	E = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = E
	m.G0 = c + 16
	return
}
func Fn62007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, h, d, e, t, j, f, w, x, y, z, k, l, g, n i
	var A, o, C, q, r, D i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	h = l1 + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(t) {
		r = -1
	} else {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
		f = *I(p.Add(a, v(u(l0))+20))
		w = *I(p.Add(a, u(e)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		if x == j {
			g = f
			n = d
		} else {
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if y == 0 {
			} else {
				z = 1
				*B(p.Add(a, u(h))) = b(z)
			}
			k = d + -1
			*I(p.Add(a, v(u(l0))+24)) = k
			l = f + 1
			*I(p.Add(a, v(u(l0))+20)) = l
			g = l
			n = k
		}
		A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		o = n + -4
		*I(p.Add(a, v(u(l0))+24)) = o
		*I(p.Add(a, v(u(l0))+20)) = g + 4
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = A
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = C + 1
		if o != 0 {
			q = 0
		} else {
			q = l2
		}
		r = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = r
	D = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = D
	m.G0 = c + 16
	return
}
func Fn62008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, h, d, e, t, j, f, w, x, y, z, k, l, g, n i
	var A, o, C, q, r, D i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	h = l1 + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(t) {
		r = -1
	} else {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
		f = *I(p.Add(a, v(u(l0))+20))
		w = *I(p.Add(a, u(e)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		if x == j {
			g = f
			n = d
		} else {
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if y == 0 {
			} else {
				z = 1
				*B(p.Add(a, u(h))) = b(z)
			}
			k = d + -1
			*I(p.Add(a, v(u(l0))+24)) = k
			l = f + 1
			*I(p.Add(a, v(u(l0))+20)) = l
			g = l
			n = k
		}
		A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		o = n + -4
		*I(p.Add(a, v(u(l0))+24)) = o
		*I(p.Add(a, v(u(l0))+20)) = g + 4
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = A
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = C + 1
		if o != 0 {
			q = 0
		} else {
			q = l2
		}
		r = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = r
	D = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = D
	m.G0 = c + 16
	return
}
func Fn62015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, h, k, d, e, x, l, f, y, z, A, C, n, o, g i
	var q, r, D, s, t i
	var E, F j
	w = m.G0
	c = w - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	h = 8
	k = l1 + h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(x) {
		t = -1
	} else {
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(l)
		f = *I(p.Add(a, v(u(l0))+20))
		y = *I(p.Add(a, u(e)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
		if z == l {
			g = f
			q = d
		} else {
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if A == 0 {
			} else {
				C = 1
				*B(p.Add(a, u(k))) = b(C)
			}
			n = d + -1
			*I(p.Add(a, v(u(l0))+24)) = n
			o = f + 1
			*I(p.Add(a, v(u(l0))+20)) = o
			g = o
			q = n
		}
		E = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		r = q + -8
		*I(p.Add(a, v(u(l0))+24)) = r
		*I(p.Add(a, v(u(l0))+20)) = g + 8
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = E
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = D + 1
		if r != 0 {
			s = 0
		} else {
			s = l2
		}
		t = s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = t
	F = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = F
	m.G0 = c + 16
	return
}
func Fn62016(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, h, k, d, e, x, l, f, y, z, A, C, n, o, g i
	var q, r, D, s, t i
	var E, F j
	w = m.G0
	c = w - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	h = 8
	k = l1 + h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(x) {
		t = -1
	} else {
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(l)
		f = *I(p.Add(a, v(u(l0))+20))
		y = *I(p.Add(a, u(e)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
		if z == l {
			g = f
			q = d
		} else {
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if A == 0 {
			} else {
				C = 1
				*B(p.Add(a, u(k))) = b(C)
			}
			n = d + -1
			*I(p.Add(a, v(u(l0))+24)) = n
			o = f + 1
			*I(p.Add(a, v(u(l0))+20)) = o
			g = o
			q = n
		}
		E = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		r = q + -8
		*I(p.Add(a, v(u(l0))+24)) = r
		*I(p.Add(a, v(u(l0))+20)) = g + 8
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = E
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = D + 1
		if r != 0 {
			s = 0
		} else {
			s = l2
		}
		t = s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = t
	F = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = F
	m.G0 = c + 16
	return
}
func Fn62288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g j
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 704, 8)))
	*J(p.Add(a, v(u(l0))+16)) = d + e
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 720, 8)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = *J(p.Add(a, v(u(l1))+712))
	if v(c) <= v(f) {
	} else {
		*J(p.Add(a, v(u(l0))+24)) = c
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(b) <= v(g) {
	} else {
		*J(p.Add(a, v(u(l0))+32)) = b
	}
	return
}
func Fn62289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g j
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 8)))
	*J(p.Add(a, v(u(l0))+16)) = d + e
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 560, 8)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = *J(p.Add(a, v(u(l1))+552))
	if v(c) <= v(f) {
	} else {
		*J(p.Add(a, v(u(l0))+24)) = c
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(b) <= v(g) {
	} else {
		*J(p.Add(a, v(u(l0))+32)) = b
	}
	return
}
func Fn62290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g j
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 816, 8)))
	*J(p.Add(a, v(u(l0))+16)) = d + e
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 832, 8)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = *J(p.Add(a, v(u(l1))+824))
	if v(c) <= v(f) {
	} else {
		*J(p.Add(a, v(u(l0))+24)) = c
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(b) <= v(g) {
	} else {
		*J(p.Add(a, v(u(l0))+32)) = b
	}
	return
}
func Fn62302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, d i
	var g, h j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if e != 1 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		b = 0
		for {
			c = f + b
			g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+40+b)), 0, 8)))
			*J(p.Add(a, u(c))) = g + h
			d = b + 8
			if d != 392 {
				b = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, d i
	var g, h j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if e != 1 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		b = 0
		for {
			c = f + b
			g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+40+b)), 0, 8)))
			*J(p.Add(a, u(c))) = g + h
			d = b + 8
			if d != 392 {
				b = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, d i
	var g, h j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if e != 1 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		b = 0
		for {
			c = f + b
			g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+40+b)), 0, 8)))
			*J(p.Add(a, u(c))) = g + h
			d = b + 8
			if d != 392 {
				b = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62372(m *base.Module, l0 int32, l1 int32) {
	var j u
	a := m.M
	var b, d, k, c, l, f, n, o, q, g, e, r, s, h, t, w i
	var x i
	_ = l
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6932), 4)))))
	d = 0
c:
	j++
	if j&8191 == 0 {
		base.SpinRelax()
	}
	k = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+d, i(0), 4)))))
	if c == k {
		goto a
	}
	l = 68
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if u(b) < u(f) {
		goto a
	}
	if u(n+o*3904) <= u(b) {
		goto a
	}
	q = base.I32_rem_u_s(b-f, i(3904))
	if q == 0 {
		e = b
		goto d
	}
a:
	g = d + 4
	if g != 1024 {
		d = g
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 3768, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r != s {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, h, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
b:
	return
e:
	return
}
func Fn62462(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g i
	_ = f
	Fn8039(m, 18733512)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18733504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18733508, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	if b == d {
		goto b
	}
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(1))))
b:
	Fn8040(m, 18733512)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn62522(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	c := m.M
	var k, l, f, w, x, n, a, y, o, d, g, z, A, q, b, C i
	var r, e, h i
	var s, t j
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == 0 {
		goto e
	}
	l = 0
	f = l0 + 40
	w = base.B2i32(l1 == 0)
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 12, 1))))
	if x != 1 {
		goto g
	}
	a = w ^ 1
c:
	y = *I(p.Add(c, v(u(f))+8))
	switch y {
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
		o = 0
	}
m:
	d = o
a:
	if d == 0 {
		h = l
		goto f
	}
	if k == 1 {
		goto e
	}
	g = l0 + 64
	z = base.B2i32(l2 == 0)
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 12, 1))))
	if A != 1 {
		goto n
	}
	b = z ^ 1
d:
	C = *I(p.Add(c, v(u(g))+8))
	switch C {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
		r = 0
	}
t:
	e = r
b:
	if e == 0 {
		h = l
		goto f
	}
e:
	h = 1
f:
	return h
g:
	n = -1
	if l1 == 0 {
		a = n
		goto c
	}
	s = *J(p.Add(c, base.MemoryEA(m, v(u(f)), 16, 8)))
	if v(l1) < v(s) {
		a = n
		goto c
	}
	a = base.B2i32(v(s) < v(l1))
	goto c
k:
	o = base.B2i32(0 < a)
	goto m
l:
	d = i(u(a) >> 31)
	goto a
j:
	d = base.B2i32(a < 1)
	goto a
i:
	d = base.B2i32(-1 < a)
	goto a
h:
	d = base.B2i32(a == 0)
	goto a
n:
	q = -1
	if l2 == 0 {
		b = q
		goto d
	}
	t = *J(p.Add(c, base.MemoryEA(m, v(u(g)), 16, 8)))
	if v(l2) < v(t) {
		b = q
		goto d
	}
	b = base.B2i32(v(t) < v(l2))
	goto d
r:
	r = base.B2i32(0 < b)
	goto t
s:
	e = i(u(b) >> 31)
	goto b
q:
	e = base.B2i32(b < 1)
	goto b
p:
	e = base.B2i32(-1 < b)
	goto b
o:
	e = base.B2i32(b == 0)
	goto b
}
func Fn62527(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	c := m.M
	var k, l, f, w, x, n, a, y, o, d, g, z, A, q, b, C i
	var r, e, h i
	var s, t j
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == 0 {
		goto e
	}
	l = 0
	f = l0 + 40
	w = base.B2i32(l1 == 0)
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 12, 1))))
	if x != 1 {
		goto g
	}
	a = w ^ 1
c:
	y = *I(p.Add(c, v(u(f))+8))
	switch y {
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
		o = 0
	}
m:
	d = o
a:
	if d == 0 {
		h = l
		goto f
	}
	if k == 1 {
		goto e
	}
	g = l0 + 64
	z = base.B2i32(l2 == 0)
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 12, 1))))
	if A != 1 {
		goto n
	}
	b = z ^ 1
d:
	C = *I(p.Add(c, v(u(g))+8))
	switch C {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
		r = 0
	}
t:
	e = r
b:
	if e == 0 {
		h = l
		goto f
	}
e:
	h = 1
f:
	return h
g:
	n = -1
	if l1 == 0 {
		a = n
		goto c
	}
	s = *J(p.Add(c, base.MemoryEA(m, v(u(f)), 16, 8)))
	if v(l1) < v(s) {
		a = n
		goto c
	}
	a = base.B2i32(v(s) < v(l1))
	goto c
k:
	o = base.B2i32(0 < a)
	goto m
l:
	d = i(u(a) >> 31)
	goto a
j:
	d = base.B2i32(a < 1)
	goto a
i:
	d = base.B2i32(-1 < a)
	goto a
h:
	d = base.B2i32(a == 0)
	goto a
n:
	q = -1
	if l2 == 0 {
		b = q
		goto d
	}
	t = *J(p.Add(c, base.MemoryEA(m, v(u(g)), 16, 8)))
	if v(l2) < v(t) {
		b = q
		goto d
	}
	b = base.B2i32(v(t) < v(l2))
	goto d
r:
	r = base.B2i32(0 < b)
	goto t
s:
	e = i(u(b) >> 31)
	goto b
q:
	e = base.B2i32(b < 1)
	goto b
p:
	e = base.B2i32(-1 < b)
	goto b
o:
	e = base.B2i32(b == 0)
	goto b
}
func Fn62588(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	c := m.M
	var k, l, f, w, x, n, a, y, o, d, g, z, A, q, b, C i
	var r, e, h i
	var s, t j
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == 0 {
		goto e
	}
	l = 0
	f = l0 + 40
	w = base.B2i32(l1 == 0)
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 12, 1))))
	if x != 1 {
		goto g
	}
	a = w ^ 1
c:
	y = *I(p.Add(c, v(u(f))+8))
	switch y {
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
		o = 0
	}
m:
	d = o
a:
	if d == 0 {
		h = l
		goto f
	}
	if k == 1 {
		goto e
	}
	g = l0 + 64
	z = base.B2i32(l2 == 0)
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 12, 1))))
	if A != 1 {
		goto n
	}
	b = z ^ 1
d:
	C = *I(p.Add(c, v(u(g))+8))
	switch C {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
		r = 0
	}
t:
	e = r
b:
	if e == 0 {
		h = l
		goto f
	}
e:
	h = 1
f:
	return h
g:
	n = -1
	if l1 == 0 {
		a = n
		goto c
	}
	s = *J(p.Add(c, base.MemoryEA(m, v(u(f)), 16, 8)))
	if v(l1) < v(s) {
		a = n
		goto c
	}
	a = base.B2i32(v(s) < v(l1))
	goto c
k:
	o = base.B2i32(0 < a)
	goto m
l:
	d = i(u(a) >> 31)
	goto a
j:
	d = base.B2i32(a < 1)
	goto a
i:
	d = base.B2i32(-1 < a)
	goto a
h:
	d = base.B2i32(a == 0)
	goto a
n:
	q = -1
	if l2 == 0 {
		b = q
		goto d
	}
	t = *J(p.Add(c, base.MemoryEA(m, v(u(g)), 16, 8)))
	if v(l2) < v(t) {
		b = q
		goto d
	}
	b = base.B2i32(v(t) < v(l2))
	goto d
r:
	r = base.B2i32(0 < b)
	goto t
s:
	e = i(u(b) >> 31)
	goto b
q:
	e = base.B2i32(b < 1)
	goto b
p:
	e = base.B2i32(-1 < b)
	goto b
o:
	e = base.B2i32(b == 0)
	goto b
}
func Fn62617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62662(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 80)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15042484
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 4))) = 0
	*J(p.Add(b, v(u(a))+64)) = c
	*I(p.Add(b, u(a))) = 11551208
	*I(p.Add(b, v(u(a))+8)) = a + 64
	return a
}
func Fn62670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, f, l1, b)
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18667136, 4)))
	if u(g) <= u(c) {
		d = 134
		goto b
	}
	Fn62669(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	d = 0
b:
	return d
c:
	return 0
}
func Fn62682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = base.B2i32(e == d)
	k = l1 + 20
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	j = base.B2i32(e == d)
	k = l1 + 36
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62798(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11553188
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+304)) = c
		*B(p.Add(a, v(u(l0))+308)) = b(c)
		e = *I(p.Add(a, v(u(l0))+292))
		Fn9058(m, e)
		a = m.M
	}
	Fn9018(m, l0, 7584)
	a = m.M
	return
}
func Fn62853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn62974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn63108(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18574916), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 8
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if e == 256 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
			b = d + f + -256
		}
	}
	return base.I64_extend_i32_u(b * 6)
}
func Fn63163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, h, d, e, w, k, f, x, y, z, A, l, n, g, o i
	var q, C, r, s i
	var D, E j
	t = m.G0
	c = t - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	h = l0 + 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, v(u(l1))+16))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(w) {
		s = -1
	} else {
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(k)
		f = *I(p.Add(a, v(u(l1))+20))
		x = *I(p.Add(a, u(e)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
		if y == k {
			g = f
			o = d
		} else {
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if z == 0 {
			} else {
				A = 1
				*B(p.Add(a, u(h))) = b(A)
			}
			l = d + -1
			*I(p.Add(a, v(u(l1))+24)) = l
			n = f + 1
			*I(p.Add(a, v(u(l1))+20)) = n
			g = n
			o = l
		}
		D = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		q = o + -8
		*I(p.Add(a, v(u(l1))+24)) = q
		*I(p.Add(a, v(u(l1))+20)) = g + 8
		*I(p.Add(a, v(u(l1))+16)) = e + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = D
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, v(u(l1))+28)) = C + 1
		if q != 0 {
			r = 0
		} else {
			r = l2
		}
		s = r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = s
	E = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = E
	m.G0 = c + 16
	return
}
func Fn63189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn63221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn63419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 324, 4)))
	j = base.B2i32(e == d)
	k = l1 + 68
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn63434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn63448(m *base.Module, l0 int32) int32 {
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
func Fn63449(m *base.Module, l0 int32) {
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
	return
}
func Fn63457(m *base.Module, l0 int32) {
	a := m.M
	var n, c, g, d, b, h, j, e, k, o, f, l, q i
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11562572
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 20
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
				e = j + -24
				Fn63449(m, e)
				a = m.M
				if e != b {
					j = e
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(g)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			f = o
			l = k
		}
		*I(p.Add(a, v(u(d))+4)) = b
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		Fn9018(m, f, q-f)
		a = m.M
	}
	Fn9018(m, l0, 44)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn63469(m *base.Module, l0 int32) {
	a := m.M
	var n, c, g, d, b, h, j, e, k, o, f, l, q i
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11562696
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 20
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
				Fn63461(m, e)
				a = m.M
				if e != b {
					j = e
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(g)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			f = o
			l = k
		}
		*I(p.Add(a, v(u(d))+4)) = b
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		Fn9018(m, f, q-f)
		a = m.M
	}
	Fn9018(m, l0, 44)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn63520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn63548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn63595(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(b, v(u(l0))+24)) = a
	if u(a) <= 4 {
		*I(p.Add(b, v(u(l0))+28)) = a + 1
		c = 0
		d = l0 + a*40 + 32
	} else {
		c = 137
		d = 0
	}
	*I(p.Add(b, v(u(l0))+20)) = d
	return c
}
func Fn63618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d != 0 {
		e = *I(p.Add(a, v(u(l0))+4))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
		if b == 0 {
		} else {
			f = *I(p.Add(a, v(u(l0))+8))
			base.MemoryCopy(m, f, l1, b)
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		h = *I(p.Add(a, v(u(l0))+24))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
		k = m.T0[j].(func(*base.Module, i) i)(m, g)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		return k
	}
	return 131
}
func Fn63688(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11566272
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+428)) = c
		*B(p.Add(a, v(u(l0))+432)) = b(c)
		e = *I(p.Add(a, v(u(l0))+416))
		Fn9058(m, e)
		a = m.M
	}
	Fn9018(m, l0, 472)
	a = m.M
	return
}
func Fn63697(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11566396
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+232)) = c
		*B(p.Add(a, v(u(l0))+236)) = b(c)
		e = *I(p.Add(a, v(u(l0))+220))
		Fn9058(m, e)
		a = m.M
	}
	Fn9018(m, l0, 272)
	a = m.M
	return
}
func Fn63905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = base.B2i32(e == d)
	k = *I(p.Add(a, u(l1)))
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn63928(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9012(m, 1132)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(b, v(u(a))+4)) = 15052608
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 1124, 8))) = 4294967297
	*I(p.Add(b, u(a))) = 11569892
	*I(p.Add(b, v(u(a))+8)) = a + 1124
	return a
}
func Fn64055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(n) < 3 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = l0 + 1841
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2164, 4)))
	e = i(*B(p.Add(a, v(u(l0))+1840)))
	k = *I(p.Add(a, v(u(l0))+1836))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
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
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn64071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn64072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(n) < 2 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = l0 + 1341
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1664, 4)))
	e = i(*B(p.Add(a, v(u(l0))+1340)))
	k = *I(p.Add(a, v(u(l0))+1336))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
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
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn64086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(n) < 2 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = l0 + 77
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	e = i(*B(p.Add(a, v(u(l0))+76)))
	k = *I(p.Add(a, v(u(l0))+72))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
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
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn64106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn64107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(n) < 2 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = l0 + 549
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4)))
	e = i(*B(p.Add(a, v(u(l0))+548)))
	k = *I(p.Add(a, v(u(l0))+544))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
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
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn64120(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 72)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15054296
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 64, 4))) = 0
	*J(p.Add(b, v(u(a))+56)) = c
	*I(p.Add(b, u(a))) = 11572776
	*I(p.Add(b, v(u(a))+8)) = a + 56
	return a
}
func Fn64132(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 80)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15054400
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 4))) = 0
	*J(p.Add(b, v(u(a))+64)) = c
	*I(p.Add(b, u(a))) = 11572852
	*I(p.Add(b, v(u(a))+8)) = a + 64
	return a
}
func Fn64144(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 56)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15054192
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 4))) = 0
	*J(p.Add(b, v(u(a))+40)) = c
	*I(p.Add(b, u(a))) = 11572928
	*I(p.Add(b, v(u(a))+8)) = a + 40
	return a
}
func Fn64199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1768, 4)))
	j = base.B2i32(e == d)
	k = l1 + 1512
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1324, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn64201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2160, 4)))
	j = base.B2i32(e == d)
	k = l1 + 1968
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn64269(m *base.Module, l0 int32) {
	a := m.M
	var n, c, g, d, b, h, j, e, k, o, f, l, q i
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11575360
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 20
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
				Fn64260(m, e)
				a = m.M
				if e != b {
					j = e
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(g)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			f = o
			l = k
		}
		*I(p.Add(a, v(u(d))+4)) = b
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		Fn9018(m, f, q-f)
		a = m.M
	}
	Fn9018(m, l0, 44)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn64300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = base.B2i32(e == d)
	k = l1 + 440
	l = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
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
func Fn64314(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18574916), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 8
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if e == 256 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
			b = d + f + -256
		}
	}
	return base.I64_extend_i32_u(b * 10)
}
func Fn64316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, e, j, k, g, h, l, n, r, s, b, f, c, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(q) < 2 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	j = base.B2i32(e == d)
	k = l0 + 77
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	h = i(*B(p.Add(a, v(u(l0))+76)))
	l = *I(p.Add(a, v(u(l0))+72))
	if l != 0 {
		goto e
	}
	n = j & h
	if e == d {
		f = n
		goto b
	}
	if h != 0 {
		f = n
		goto b
	}
	if g == e {
		goto f
	}
	c = 0
a:
	if c == 0 {
		o = d
		goto g
	}
d:
	o = 1
g:
	return o
b:
	c = f
	goto a
e:
	if h == 0 {
		goto h
	}
	b = j ^ 1
c:
	switch l + -1 {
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
	r = Fn9479(m, l1, k, g)
	a = m.M
	c = base.B2i32(r == 0)
	goto a
h:
	if e == d {
		b = -1
		goto c
	}
	s = Fn9479(m, l1, k, g)
	a = m.M
	b = s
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
func Fn64360(m *base.Module, l0 int32) {
	a := m.M
	var n, c, g, d, b, h, j, e, k, o, f, l, q i
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11576752
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 948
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
				e = j + -56
				Fn45325(m, e)
				a = m.M
				if e != b {
					j = e
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(g)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			f = o
			l = k
		}
		*I(p.Add(a, v(u(d))+4)) = b
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		Fn9018(m, f, q-f)
		a = m.M
	}
	Fn9018(m, l0, 960)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn64375(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	*I(p.Add(a, v(u(l0))+776)) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 4)))
	e = *I(p.Add(a, v(u(l0))+784))
	f = base.I32_div_s(d-e, i(72))
	if u(f) <= u(b) {
		c = 137
		goto a
	}
	*I(p.Add(a, v(u(l0))+780)) = b + 1
	g = Fn64376(m, l0, b)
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
func Fn64391(m *base.Module, l0 int32, l1 int32) int32 {
	var d, a, e, b, f, g, h, c i
	d = m.G0
	a = l0 + 20
	Fn8046(m, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn64392(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn8047(m, a)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	c = 0
d:
	return c
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = b + 20
	goto d
}
func Fn64535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = Fn64523(m, l0+400, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if b != 0 {
		d = 256
		*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(d)
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = b
		if l3 == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = e
			f = 256
			*H(p.Add(a, u(l3))) = h(f)
		}
		return 0
	}
	return 2
}
func Fn64569(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, j, k, g, l, n, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c < 1 {
	} else {
		d = c
		for {
			e = d + -1
			*I(p.Add(a, v(u(l0))+48)) = e
			b = l0 + 56 + e<<5
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
			if f&1 == 0 {
				g = f
			} else {
				j = *I(p.Add(a, v(u(b))+8))
				Fn9058(m, j)
				a = m.M
				k = *I(p.Add(a, v(u(b))+24))
				g = k
			}
			if g&2 == 0 {
			} else {
				l = *I(p.Add(a, v(u(b))+4))
				if l&-2 != 4 {
				} else {
					n = *I(p.Add(a, v(u(b))+16))
					Fn9058(m, n)
					a = m.M
				}
			}
			*I(p.Add(a, v(u(b))+24)) = 0
			h = *I(p.Add(a, v(u(l0))+48))
			if 0 < h {
				d = h
				continue
			}
			break
			break
		}
	}
	*J(p.Add(a, u(l0))) = 0
	return
}
func Fn64577(m *base.Module) int64 {
	b := m.M
	var d, a, e, c, f, g, h i
	var k, l, n j
	_ = f
	d = m.G0
	a = d - 16
	m.G0 = a
	e = m.G0
	c = e - 16
	m.G0 = c
	if a == 0 {
	} else {
		f = Fn9092(m, 0, c)
		b = m.M
		k = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = k
		g = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 4)))
		h = base.I32_div_s(g, i(1000))
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.I64_extend_i32_s(h)
	}
	m.G0 = c + 16
	l = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8)))
	n = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	m.G0 = a + 16
	return n + l*1000000
}
func Fn64683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn64691(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 23988032 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn64694(m, e, b+4)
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
func Fn64743(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14844844, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	m.T0[d].(func(*base.Module))(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4))), u(f))
	Fn27260(m, l0, 1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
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
func Fn65029(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, d, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	m.G0 = b + 16
	return j
}
func Fn65109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, k, c, f, l, e, n, g, o, q, r i
	j = m.G0
	d = Fn9798(m, 120)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = Fn12990(m, d)
	a = m.M
	f = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(f)
	*I(p.Add(a, u(c))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*I(p.Add(a, v(u(c))+48)) = f
	*I(p.Add(a, v(u(c))+44)) = 15060140
	l = 257
	*H(p.Add(a, v(u(c))+105)) = h(l)
	*I(p.Add(a, v(u(c))+80)) = 0
	e = 1
	*B(p.Add(a, v(u(c))+103)) = b(e)
	*B(p.Add(a, v(u(c))+64)) = b(e)
	*J(p.Add(a, v(u(c))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	n = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if n&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(c))+52)) = g
b:
	o = Fn65102(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
a:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = e
	goto d
e:
	return 0
}
func Fn65118(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = base.I64_extend_i32_u(l1)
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
	o = Fn65119(m, l0, d)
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
func Fn65127(m *base.Module, l0 int32, l1 int64) int32 {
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
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l1
	*I(p.Add(a, u(c))) = 9948728
	h = 8
	*B(p.Add(a, v(u(c))+98)) = b(h)
	*I(p.Add(a, v(u(c))+80)) = 21
	if l1 < e {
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
	n = Fn65119(m, l0, d)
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
func Fn65130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, y, h, j, l, z, n, o, e, A, q, B, r, s, b i
	var t, w, C, c, x, D, f i
	g = 1
	if l1 == 0 {
		f = g
		goto b
	}
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	y = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6348, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	if l == 0 {
		n = l0
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	n = z
d:
	if j == 0 {
		goto c
	}
	o = j + 12
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if e == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if A != n {
		o = e
		goto e
	}
	x = 1
f:
	if x == 0 {
		f = g
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = D
	f = 0
b:
	return f
a:
	x = c
	goto f
c:
	q = *I(p.Add(a, v(u(h))+v(k[72])))
	if l == 0 {
		r = l0
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	r = B
g:
	if q == 0 {
		c = d
		goto a
	}
	s = q + 12
h:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = 0
	w = base.B2i32(b != t)
	if b == t {
		c = w
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if C != r {
		s = b
		goto h
	}
	c = w
	goto a
}
func Fn65146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, c, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		f = 1
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if g != 0 {
		goto b
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(h)
	return 1
a:
	return f
b:
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(base.B2i32(e != c))
	if e == c {
		f = c
		goto a
	}
	*I(p.Add(a, v(u(d))+84)) = e
	f = c
	goto a
}
func Fn65184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, q, f, g, h, j, r, b, s, d, t, k, l, w, n, o i
	var e i
	c = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q < c {
		goto c
	}
	if l2 != 0 {
		h = c
		goto a
	}
	e = c
b:
	return e
a:
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	s = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = j
	d = Fn9069(m, s, 3, b+16)
	a = m.M
	if j <= d {
		goto d
	}
	o = -1
e:
	m.G0 = b + 32
	e = o
	goto b
c:
	f = 0
	g = *I(p.Add(a, v(u(l0))+16))
	if l2 == base.B2i32(g < f) {
		e = f
		goto b
	}
	h = i(u(g) >> 31)
	goto a
d:
	t = *I(p.Add(a, u(l0)))
	if h != 0 {
		goto f
	}
	k = d | 4
g:
	*I(p.Add(a, u(b))) = k
	l = -1
	w = Fn9069(m, t, 4, b)
	a = m.M
	if w == l {
		goto h
	}
	n = 0
i:
	o = n
	goto e
f:
	k = d & 2147483643
	goto g
h:
	n = l
	goto i
}
func Fn65189(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, n, d, o, e, q, f, g, h, r i
	var s j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if k != 0 {
		h = 0
	} else {
		l = *I(p.Add(a, u(l0)))
		c = Fn9147(m, l, 3)
		a = m.M
		if c != 0 {
			n = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = c
			d = -1
		} else {
			d = 0
		}
		o = *I(p.Add(a, u(l0)))
		e = Fn9118(m, o)
		a = m.M
		if e != 0 {
			q = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = e
			f = -1
		} else {
			f = 0
		}
		if d|f != 0 {
			g = -1
		} else {
			g = 0
		}
		h = g
	}
	r = 1
	*B(p.Add(a, v(u(l0))+28)) = b(r)
	s = *J(p.Add(a, base.MemoryEA(m, 0, 11582184, 8)))
	*J(p.Add(a, u(l0))) = s
	return h
}
func Fn65367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, j, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	b = l1
	c = l2
a:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	if f != g {
		goto b
	}
	h = 1
	if e != 0 {
		b = b + h
		c = c + h
		goto a
	}
	return 0
b:
	return f - g
}
func Fn65397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, e, d, b i
	*I(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		b = l1
		goto a
	}
	a = l1
c:
	e = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if -1 < e {
		goto d
	}
	*I(p.Add(c, u(l4))) = 1
	b = a
a:
	return b - l1
b:
	b = l2
	goto a
d:
	d = a + 1
	if d != l2 {
		a = d
		goto c
	}
	goto b
	goto b
}
func Fn65429(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, b, d, e, f, g, h, r, j, k, l, n, o, s i
	q = m.G0
	c = 16
	b = q - c
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + c
	d = b + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
	} else {
		Fn65470(m, e, f)
		a = m.M
		g = *I(p.Add(a, u(d)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
		Fn9018(m, h, r-h)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 4
	j = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
	} else {
		Fn65470(m, k, l)
		a = m.M
		n = *I(p.Add(a, u(j)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
		Fn9018(m, o, s-o)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn65485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, g, h, c, j, d, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 32, 4)))
	c = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l0, a+12, l1, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	m.G0 = a + 16
	d = 0
	if d < c {
		e = c
	} else {
		e = d
	}
	return e
}
func Fn65725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h i
	var k, l, n j
	_ = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = m.T0[e].(func(*base.Module, i) j)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, v(u(l0))+4)) = l
	b = 12
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = n
	c = 20
	g = Fn9696(m, l0+c, l1+c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return l0
	}
a:
	return 0
}
func Fn65809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, Q, z, aE, R, aF, S, T, U, A, C, aG, D, E, V, W i
	var F, X, Y, Z, aH, f, aa, G, g, h, j, aI, d, H, k, ab i
	var l, n, o, ac, aJ, b, q, c, ad, aK, r, ae, aL, s, af, aM i
	var t, ag, aN, ah, aO, ai, aP, aj, aQ, w, ak, aR, al, aS, am, aT i
	var an, aU, ao, aV, ap, aW, aq, aX, ar, aY, as, aZ, at, au, x, av i
	var J, a0, aw, a1, ax, ay, az, K, L, e, a2, a3, a4, a5, N, O i
	var aA, P, aB, aC, a6, aD i
	if 1499 < u(l3) {
		if l4&3 == 0 {
			if 4096 <= u(l5) {
				aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
				f = aH<<2 + 4
				if l3 != 0 {
					base.MemoryFill(m, l4, i(0), i(4096))
					G = l2 + l3
					if 20 <= l3 {
						g = l4 + 3072
						h = l4 + 2048
						j = l4 + 1024
						aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
						d = aI
						H = 0
						for {
							k = l2 + H
							ab = 4
							l = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
							n = 255
							o = 2
							ac = l4 + d&n<<(uint(o)%32)
							aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
							b = 1
							*I(p.Add(a, u(ac))) = aJ + b
							q = 6
							c = 1020
							ad = j + i(u(d)>>(uint(q)%32))&c
							aK = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
							*I(p.Add(a, u(ad))) = aK + b
							r = 14
							ae = h + i(u(d)>>(uint(r)%32))&c
							aL = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
							*I(p.Add(a, u(ae))) = aL + b
							s = 22
							af = g + i(u(d)>>(uint(s)%32))&c
							aM = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
							*I(p.Add(a, u(af))) = aM + b
							t = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
							ag = l4 + l&n<<(uint(o)%32)
							aN = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
							*I(p.Add(a, u(ag))) = aN + b
							ah = j + i(u(l)>>(uint(q)%32))&c
							aO = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
							*I(p.Add(a, u(ah))) = aO + b
							ai = h + i(u(l)>>(uint(r)%32))&c
							aP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
							*I(p.Add(a, u(ai))) = aP + b
							aj = g + i(u(l)>>(uint(s)%32))&c
							aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
							*I(p.Add(a, u(aj))) = aQ + b
							w = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
							ak = l4 + t&n<<(uint(o)%32)
							aR = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
							*I(p.Add(a, u(ak))) = aR + b
							al = j + i(u(t)>>(uint(q)%32))&c
							aS = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
							*I(p.Add(a, u(al))) = aS + b
							am = h + i(u(t)>>(uint(r)%32))&c
							aT = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
							*I(p.Add(a, u(am))) = aT + b
							an = g + i(u(t)>>(uint(s)%32))&c
							aU = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
							*I(p.Add(a, u(an))) = aU + b
							ao = 16
							aV = *I(p.Add(a, base.MemoryEA(m, v(u(k+ao)), 0, 4)))
							ap = l4 + w&n<<(uint(o)%32)
							aW = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
							*I(p.Add(a, u(ap))) = aW + b
							aq = j + i(u(w)>>(uint(q)%32))&c
							aX = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
							*I(p.Add(a, u(aq))) = aX + b
							ar = h + i(u(w)>>(uint(r)%32))&c
							aY = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
							*I(p.Add(a, u(ar))) = aY + b
							as = g + i(u(w)>>(uint(s)%32))&c
							aZ = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
							*I(p.Add(a, u(as))) = aZ + b
							at = H + ao
							au = l2 + at
							if u(au+ab) < u(G+-15) {
								d = aV
								H = at
								continue
							}
							break
							break
						}
						x = au
					} else {
						x = l2
					}
					if u(G) <= u(x) {
					} else {
						av = G - x
						J = x
						for {
							a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
							aw = l4 + a0<<2
							a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
							ax = 1
							*I(p.Add(a, u(aw))) = a1 + ax
							ay = av + -1
							if ay != 0 {
								av = ay
								J = J + ax
								continue
							}
							break
							break
						}
					}
					az = 0
					K = az
					L = az
					for {
						e = l4 + L
						a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e+2048)), 0, 4)))
						a3 = *I(p.Add(a, base.MemoryEA(m, v(u(e+1024)), 0, 4)))
						a4 = *I(p.Add(a, base.MemoryEA(m, v(u(e+3072)), 0, 4)))
						a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						N = a2 + a3 + a4 + a5
						*I(p.Add(a, u(e))) = N
						if u(K) < u(N) {
							O = N
						} else {
							O = K
						}
						aA = L + 4
						if aA != 1024 {
							K = O
							L = aA
							continue
						}
						break
						break
					}
					P = l4 + 1020
					aB = 256
					for {
						aC = aB + -1
						a6 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
						if a6 == 0 {
							P = P + -4
							aB = aC
							continue
						}
						break
						break
					}
					*I(p.Add(a, u(l1))) = aC
					if f == 0 {
					} else {
						base.MemoryCopy(m, l0, l4, f)
					}
					aD = O
				} else {
					aa = 0
					if f == aa {
					} else {
						base.MemoryFill(m, l0, i(0), f)
					}
					*I(p.Add(a, u(l1))) = 0
					aD = aa
				}
				return aD
			}
			return -66
		}
		return -1
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = y<<2 + 4
	if Q == 0 {
	} else {
		base.MemoryFill(m, l0, i(0), Q)
	}
	if l3 == 0 {
		Y = 0
		*I(p.Add(a, u(l1))) = Y
		Z = Y
	} else {
		z = l2
		for {
			aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
			R = l0 + aE<<2
			aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
			S = 1
			*I(p.Add(a, u(R))) = aF + S
			T = z + S
			if u(T) < u(l2+l3) {
				z = T
				continue
			}
			break
			break
		}
		U = y + 1
		A = l0 + y<<2
		for {
			C = U + -1
			aG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			if aG == 0 {
				U = C
				A = A + -4
				continue
			}
			break
			break
		}
		*I(p.Add(a, u(l1))) = C
		D = l0
		E = 0
		V = -1
		for {
			W = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
			if u(E) < u(W) {
				F = W
			} else {
				F = E
			}
			X = V + 1
			if C != X {
				D = D + 4
				E = F
				V = X
				continue
			}
			break
			break
		}
		Z = F
	}
	return Z
}
func Fn66005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, c, d, z, ab, ac, k, ad, ae, af, G, aZ, ag, a0, J, ah i
	var l, t, A, ai, aj, ak, al, am, an, f, n, g, ao, K, L, ap i
	var aq, C, ar, as, w, N, at, a1, a2, au, av, a3, a4, aw, O, ax i
	var P, ay, Q, a5, az, aA, aB, o, h, x, q, aC, e, r, j, aD i
	var R, a6, S, y, aE, aF, D, E, a7, aG, aH, a8, a9, aI, T, aJ i
	var aK, aL, U, V, W, aM, aN, aO, aP, aQ, X, Y, aR, aS, ba, bb i
	var aT, aU, Z, aa, aV, aW, aX, F, aY i
	_ = a7
	s = Fn66000(m, l0, l3, l4, l5, l6, l7)
	a = m.M
	if !(u(s) <= 4294967176) {
		return s
	}
	if u(l4) <= u(s) {
		aY = -72
		goto k
	}
	c = l3 + s
	d = l4 - s
	if d != 0 {
		goto l
	}
	F = -72
b:
	aY = F
k:
	return aY
l:
	z = l0 + 4
	ab = 0
	if ab < l2 {
		goto m
	}
	ac = ab
n:
	k = l1 + ac
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	if u(d) < 4 {
		goto o
	}
	ae = -1
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+d+ae)), 0, 1))))
	if af == 0 {
		aX = ae
		goto c
	}
	if u(d) <= 4294967176 {
		goto p
	}
	F = d
	goto b
m:
	ac = l2
	goto n
c:
	F = aX
	goto b
a:
	aC = (0 - ad) & 31
	if 32 < u(h) {
		aJ = o
		aK = h
		aL = q
		goto d
	}
	e = o
	r = h
	j = x
	aD = q
q:
	if u(j) < u(c+4) {
		goto r
	}
	y = r & 7
	aE = i(u(r) >> 3)
	aF = 1
s:
	D = j - aE
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	a7 = base.B2i32(u(k) <= u(e))
	if u(k) <= u(e) {
		goto t
	}
	if aF != 0 {
		goto u
	}
t:
	if u(k) <= u(e) {
		Z = y
		aa = D
		goto e
	}
	aN = e
	aO = y
	aP = D
	aQ = E
v:
	X = aN
	Y = aO
w:
	aR = 1
	aS = z + i(u(aQ<<(uint(Y)%32))>>(uint(aC)%32))<<(uint(aR)%32)
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(bb)
	aT = Y + ba&255
	aU = X + aR
	if u(aU) < u(k) {
		X = aU
		Y = aT
		goto w
	}
	Z = aT
	aa = aP
e:
	if Z == 32 {
		goto x
	}
	aV = -20
y:
	if aa == c {
		goto z
	}
	aW = -20
A:
	aX = aW
	goto c
f:
	o = az
	h = aA
	x = c
	q = aB
	goto a
g:
	o = f
	h = C
	x = as
	q = w
	goto a
B:
	if d < 8 {
		goto C
	}
	ay = l & 7
	Q = A - i(u(l)>>3)
D:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	o = l1
	h = ay
	x = Q
	q = a5
	goto a
h:
	an = (0 - ad) & 31
	f = l1
	n = ak
	g = al
	ao = am
E:
	if g < 4 {
		goto F
	}
	ap = 1
	aq = i(u(n) >> 3)
	C = n & 7
G:
	ar = g - aq
	as = c + ar
	w = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if u(k+-3) <= u(f) {
		goto g
	}
	if ap == 0 {
		goto g
	}
	N = 1
	at = z + i(u(w<<(uint(C)%32))>>(uint(an)%32))<<(uint(N)%32)
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(a2)
	au = C + a1
	av = z + i(u(w<<(uint(au)%32))>>(uint(an)%32))<<(uint(N)%32)
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 1))) = b(a4)
	aw = f + 2
	O = au + a3
	if u(O) <= 32 {
		f = aw
		n = O
		g = ar
		ao = w
		goto E
	}
	o = aw
	h = O
	x = 14733648
	q = w
	goto a
H:
	aj = base.I32_clz(ah) - d<<3 + 9
	if l2 < 4 {
		az = l1
		aA = aj
		aB = J
		goto f
	}
	ak = aj
	al = 0
	am = J
	goto h
p:
	l = 8 - (base.I32_clz(af) ^ 31)
	t = d + -4
	A = c + t
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l2 <= 3 {
		goto B
	}
	ak = l
	al = t
	am = ai
	goto h
o:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch d + -2 {
	case 0:
		ag = G
		goto i
	case 1:
		goto I
	default:
		J = G
	}
J:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+d+-1)), 0, 1))))
	if ah != 0 {
		goto H
	}
	F = -20
	goto b
i:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	J = a0<<8 + ag
	goto J
I:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	ag = aZ<<16 | G
	goto i
F:
	if g == 0 {
		az = f
		aA = n
		aB = ao
		goto f
	}
	K = i(u(n) >> 3)
	if g < K {
		goto K
	}
	L = K
L:
	ap = base.B2i32(K <= g)
	aq = L
	C = n - L<<3
	goto G
K:
	L = g
	goto L
C:
	if t == 0 {
		o = l1
		h = l
		x = A
		q = ai
		goto a
	}
	ax = i(u(l) >> 3)
	if t < ax {
		goto M
	}
	P = ax
N:
	ay = l - P<<3
	Q = A - P
	goto D
M:
	P = t
	goto N
j:
	if u(k) <= u(U) {
		Z = V
		aa = W
		goto e
	}
	aN = U
	aO = V
	aP = W
	aQ = aM
	goto v
d:
	U = aJ
	V = aK
	W = 14733648
	aM = aL
	goto j
O:
	aJ = aI
	aK = T
	aL = E
	goto d
r:
	if j == c {
		U = e
		V = r
		W = c
		aM = aD
		goto j
	}
	R = i(u(r) >> 3)
	a6 = base.B2i32(u(c) <= u(j-R))
	if u(c) <= u(j-R) {
		goto P
	}
	S = j - c
Q:
	y = r - S<<3
	aE = S
	aF = a6
	goto s
P:
	S = R
	goto Q
u:
	aG = 1
	aH = z + i(u(E<<(uint(y)%32))>>(uint(aC)%32))<<(uint(aG)%32)
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(a9)
	aI = e + aG
	T = y + a8&255
	if u(T) <= 32 {
		e = aI
		r = T
		j = D
		aD = E
		goto q
	}
	goto O
x:
	aV = l2
	goto y
z:
	aW = aV
	goto A
}
func Fn66130(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 2 {
	} else {
		b = c ^ 2
		if b&3 != 0 {
		} else {
			d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(a, u(b)))
				f = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, e, f&2147483647)
				a = m.M
			}
			Fn9018(m, b, 12)
			a = m.M
		}
	}
	return
}
func Fn66161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, l, d, x, y, c, z, A, n, C, e, o, q, f, g, r i
	var D, E i
	var F, G, s, h, k, t, H, K j
	w = m.G0
	l = 16
	d = w - l
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l1
	x = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = x
	F = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = F
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = G
	A = *I(p.Add(a, v(u(d))+4))
	n = c + l
	Fn66351(m, c+8, 7, base.I64_extend_i32_u(A+20), n)
	a = m.M
	s = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	C = Fn66350(m, 6, c, n)
	a = m.M
	if C == 0 {
		E = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(E)), 15248, 4))) = 0
	} else {
		h = *J(p.Add(a, v(u(c))+8))
		e = base.I32_wrap_i64(h)
		if e == 0 {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			if u(o) < u(e) {
			} else {
				if v(h) < 4294967296 {
				} else {
					q = base.I32_wrap_i64(j(v(h) >> 32))
					f = e
					k = base.I64_extend_i32_s(o - (e + q))
					g = q
					for {
						if g == 1 {
							t = 0
						} else {
							t = 128
						}
						H = t | k&127
						*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(H)
						r = g + -1
						if r != 0 {
							f = f + 1
							k = j(v(k) >> 7)
							g = r
							continue
						}
						break
						break
					}
				}
			}
		}
		D = *I(p.Add(a, v(u(l0))+4))
		K = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(D)), 15244, 8))) = K
	}
	m.G0 = c + 32
	m.G0 = d + 16
	return l0
}
func Fn66172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if !(d <= c) {
		*I(p.Add(a, v(u(l0))+4)) = c + 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2+4)), 0, 4)))
		return e
	}
a:
	f = *I(p.Add(a, u(l0)))
	g = Fn66216(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = Fn66310(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
b:
	return 0
}
func Fn66230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, k, b, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if e != 0 {
		d = l1
		goto b
	}
	f = Fn66229(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+40))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	m.T0[j].(func(*base.Module, i, i))(m, c, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = l0 + 8
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = b
	d = b
b:
	return d
a:
	return 0
}
func Fn66247(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, l, d, x, c, y, z, n, A, e, o, q, f, g, r, C i
	var D i
	var E, F, s, h, k, t, G, H j
	w = m.G0
	l = 16
	d = w - l
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 122
	*I(p.Add(a, v(u(d))+8)) = 1242709
	E = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = E
	x = m.G0
	c = x - 32
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = F
	z = *I(p.Add(a, v(u(d))+4))
	n = c + l
	Fn66351(m, c+8, 7, base.I64_extend_i32_u(z+20), n)
	a = m.M
	s = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	A = Fn66350(m, 6, c, n)
	a = m.M
	if A == 0 {
		D = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(D)), 15248, 4))) = 0
	} else {
		h = *J(p.Add(a, v(u(c))+8))
		e = base.I32_wrap_i64(h)
		if e == 0 {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			if u(o) < u(e) {
			} else {
				if v(h) < 4294967296 {
				} else {
					q = base.I32_wrap_i64(j(v(h) >> 32))
					f = e
					k = base.I64_extend_i32_s(o - (e + q))
					g = q
					for {
						if g == 1 {
							t = 0
						} else {
							t = 128
						}
						G = t | k&127
						*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(G)
						r = g + -1
						if r != 0 {
							f = f + 1
							k = j(v(k) >> 7)
							g = r
							continue
						}
						break
						break
					}
				}
			}
		}
		C = *I(p.Add(a, v(u(l0))+4))
		H = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(C)), 15244, 8))) = H
	}
	m.G0 = c + 32
	m.G0 = d + 16
	return l0
}
func Fn66305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, l, d, x, y, c, z, A, n, C, e, o, q, f, g, r i
	var D, E i
	var F, G, s, h, k, t, H, K j
	w = m.G0
	l = 16
	d = w - l
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l1
	x = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = x
	F = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = F
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = G
	A = *I(p.Add(a, v(u(d))+4))
	n = c + l
	Fn66351(m, c+8, 7, base.I64_extend_i32_u(A+20), n)
	a = m.M
	s = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	C = Fn66350(m, 6, c, n)
	a = m.M
	if C == 0 {
		E = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(E)), 15248, 4))) = 0
	} else {
		h = *J(p.Add(a, v(u(c))+8))
		e = base.I32_wrap_i64(h)
		if e == 0 {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			if u(o) < u(e) {
			} else {
				if v(h) < 4294967296 {
				} else {
					q = base.I32_wrap_i64(j(v(h) >> 32))
					f = e
					k = base.I64_extend_i32_s(o - (e + q))
					g = q
					for {
						if g == 1 {
							t = 0
						} else {
							t = 128
						}
						H = t | k&127
						*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(H)
						r = g + -1
						if r != 0 {
							f = f + 1
							k = j(v(k) >> 7)
							g = r
							continue
						}
						break
						break
					}
				}
			}
		}
		D = *I(p.Add(a, v(u(l0))+4))
		K = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(D)), 15244, 8))) = K
	}
	m.G0 = c + 32
	m.G0 = d + 16
	return l0
}
