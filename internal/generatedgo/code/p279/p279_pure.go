package p279

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p278"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, b, o, c, q, r, h, s, e, j, f, t, w, k, x i
	var l, g i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = 9361760
	b = 0
b:
	if 24 != b {
		goto c
	}
	c = -1
d:
	if c != -1 {
		goto e
	}
	l = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
g:
	g = 1
a:
	return g
e:
	if c != 5 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	h = Fn2718(m, q, 878768, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	if h != 0 {
		goto g
	}
	return 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o == n {
		c = b
		goto d
	}
	d = d + 8
	b = b + 1
	goto b
h:
	e = 0
	j = l0 + c<<2 + 620
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if f == e {
		g = e
		goto a
	}
	t = Fn2815(m, f)
	a = m.M
	if t != 0 {
		goto j
	}
	k = 1
k:
	if k == 0 {
		g = e
		goto a
	}
	x = *I(p.Add(a, u(j)))
	l = x
	goto f
i:
	return 0
j:
	w = Fn2746(m, f)
	a = m.M
	k = w
	goto k
}
func Fn319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, h, n, o, e, q, j, r, s, t, w, k, d, f, x i
	var y, z, A, B, g, C, b i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	e = Fn239(m, h, n, l0+984, l0+988, l1, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	j = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 4)))
	t = m.T0[s].(func(*base.Module) i)(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t < 1 {
		b = j
		goto a
	}
	k = 0
	d = k
	f = k
d:
	x = Fn4797(m, e)
	a = m.M
	if x <= d {
		goto c
	}
	y = Fn4798(m, e, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	d = d + 1
	f = f + base.B2i32(z < 772)
	goto d
a:
	return b
b:
	return 0
c:
	if f != 0 {
		b = j
		goto a
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn2573(m, 531362, 3410, 62934)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 20, 185, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = g
	goto a
	goto c
}
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var b, d, c, e, f, g, h, k i
	var l, n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		goto a
	}
	d = l1 & 1
	c = l1 & 3840
	if c == 0 {
		goto b
	}
	if c != 256 {
		goto c
	}
	e = 32
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = base.I32_wrap_i64(l2)
	if l3 == d {
		goto e
	}
	k = g | h
f:
	*I(p.Add(a, u(f))) = k
	return
a:
	return
b:
	if l3 == d {
		goto g
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(b))) = l | l2
	return
c:
	if c != 512 {
		goto a
	}
	e = 36
	goto d
e:
	k = g & (h ^ -1)
	goto f
g:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(b))) = n & (l2 ^ -1)
	goto a
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, l, y, n, c, o, z, A, q, b, r, d, s, t, f i
	var g, e, w, x i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		goto e
	}
	l = h + 4
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	c = -72
g:
	o = c + 8
	if o == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4)))
	A = Fn9471(m, z, l1)
	a = m.M
	if A != 0 {
		c = o
		goto g
	}
	q = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	if b < q {
		x = q
		goto h
	}
	if b != 0 {
		goto i
	}
	g = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	e = 1
a:
	w = e
j:
	x = w
h:
	return x
c:
	return 0
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j == 0 {
		goto c
	}
	l = j + 8
	goto f
i:
	r = b + -768
	d = 1
	if b == 256 {
		f = d
		goto b
	}
	s = b + -65277
	t = base.B2i32(u(s) < 3)
	if u(r) < 5 {
		f = t
		goto b
	}
	if u(s) <= 2 {
		f = t
		goto b
	}
	w = 0
	goto j
b:
	if n == 131071 {
		goto k
	}
	if n != 65536 {
		e = d
		goto a
	}
	if u(r) < 5 {
		g = b
		goto d
	}
	e = d
	goto a
k:
	if f == 0 {
		e = d
		goto a
	}
	g = b
	goto d
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, c, d, g, h, j, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 18, 2))))
	switch f & 3 {
	default:
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
		if c != 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
			j = *I(p.Add(a, v(u(l0))+2128))
			b = j
		} else {
			d = *I(p.Add(a, v(u(l0))+4))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
			h = *I(p.Add(a, v(u(d))+388))
			b = h
		}
	case 1:
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 9370444
		b = 1
	case 2:
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 9370446
		b = 1
	case 3:
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 9370444
		b = 2
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return
}
func Fn511(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, n, g, o, h, j, k, d, q, r, l, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = *I(p.Add(a, v(u(l0))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2)), 0, 4)))
	if n == 0 {
		goto b
	}
	g = c + 1
	o = *I(p.Add(a, v(u(l0))+16))
	if g != o {
		l = b
		e = g
		goto c
	}
	h = 0
	j = c + 33
	k = j << 2
	if 1073741823 < u(k) {
		f = h
		goto a
	}
	d = Fn3733(m, b, k, 531720, 1580)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if d == 0 {
		f = h
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = d
	*I(p.Add(a, v(u(l0))+16)) = j
	r = *I(p.Add(a, v(u(l0))+20))
	l = d
	e = r + 1
c:
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l+e<<2)), 0, 4))) = 0
b:
	f = 1
a:
	return f
d:
	return 0
}
func Fn615(m *base.Module, l0 int32) int32 {
	c := m.M
	var h, j, d, k, l, n, e, a, o, q, f, r, s, t, g, b i
	var w, x i
	h = Fn612(m, l0)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4)))
	l = *I(p.Add(c, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = *I(p.Add(c, base.MemoryEA(m, v(u(l)), 40, 4)))
	if n&8 != 0 {
		goto b
	}
	e = 65536
c:
	a = 0
	o = Fn616(m, d, e, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a, a)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *I(p.Add(c, u(l0)))
	r = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 12, 4)))
	s = *I(p.Add(c, base.MemoryEA(m, v(u(r)), 116, 4)))
	t = *I(p.Add(c, base.MemoryEA(m, v(u(s)), 40, 4)))
	if t&8 != 0 {
		goto d
	}
	g = 65536
e:
	b = 0
	w = Fn616(m, f, g, 1, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b)
	c = m.M
	x = m.ExcPending
	if x == 0 {
		return h & o & w
	}
a:
	return 0
b:
	e = 131071
	goto c
d:
	g = 131071
	goto e
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, c, d, k, f, l, n, e, o, a i
	var g, q j
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if h != 0 {
		goto c
	}
	c = 1
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	if g&4 != 0 {
		a = c
		goto a
	}
	if l2 != 0 {
		a = c
		goto a
	}
	if g&262144 != 0 {
		a = c
		goto a
	}
	f = 897
d:
	Fn2571(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn2573(m, 523407, f, 376214)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	Fn863(m, l0, 40, 338, e, e)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	a = e
a:
	return a
c:
	d = 1
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 2276, 4)))
	if k == 0 {
		a = d
		goto a
	}
	if l2 != 0 {
		a = d
		goto a
	}
	q = *J(p.Add(b, v(u(l0))+1984))
	if q&262144 != 0 {
		a = d
		goto a
	}
	f = 909
	goto d
b:
	return 0
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, o, q, r, s, t, w, c, x i
	var d i
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2253, 1))) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3760, 4)))
	if f == 0 {
		return 2
	}
	g = Fn3788(m, l1, 19, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	j = Fn3774(m, l1, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+3760))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3764, 4)))
	o = Fn3793(m, l1, l, n, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = Fn3775(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 522350, 2189, 388912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
c:
	d = 1
	*B(p.Add(a, v(u(l0))+2253)) = b(d)
	return d
a:
	return 0
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, o, q, r, s, t, w, c, x i
	var d i
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2255, 1))) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3768, 4)))
	if f == 0 {
		return 2
	}
	g = Fn3788(m, l1, 20, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	j = Fn3774(m, l1, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+3768))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3772, 4)))
	o = Fn3793(m, l1, l, n, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = Fn3775(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 522350, 2241, 389048)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
c:
	d = 1
	*B(p.Add(a, v(u(l0))+2255)) = b(d)
	return d
a:
	return 0
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, d, n, o, q, r, s, t, w, b, x i
	var c i
	var y j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 760, 1))))
	if 3 < u((f+-1)&255) {
		c = 2
		goto c
	}
	g = Fn3788(m, l1, 1, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	k = Fn3774(m, l1, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	d = 1
	n = *I(p.Add(a, v(u(l0))+1880))
	y = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 760, 1))))
	o = Fn3788(m, l1, y, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = Fn3775(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 523925, 1657, 294094)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = b
c:
	return c
a:
	return 0
}
func Fn880(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, j, k, l, n, d, o, e, q, r, f, g, s, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	c = *I(p.Add(a, v(u(l0))+696))
	if c != 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+604))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 1))))
	if k&8 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 522379, 3656, 315485)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 524550, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = b
c:
	g = 0
	Fn3736(m, g, f, 522379, 3703)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+696)) = 0
	h = g
d:
	return h
b:
	e = 1
	q = Fn169(m, l0, c, b, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		h = e
		goto d
	}
	f = 0
	goto c
a:
	return 0
}
func Fn974(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, h, j, d, k, l, n, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 4)))
	if b&1 == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 1))))
	if j&8 != 0 {
		goto b
	}
	if b&8 == 0 {
		goto b
	}
	d = *I(p.Add(a, u(c)))
	if d < 772 {
		goto b
	}
	if d == 65536 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if k != 3 {
		goto a
	}
b:
	if b&4 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2300, 4)))
	if 0 < l {
		goto a
	}
c:
	n = *I(p.Add(a, v(u(l0))+604))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if e&80 != 0 {
		goto a
	}
	f = 1
	if i(u(b&2)>>(uint(f)%32))|base.B2i32(e&4 == 0) != 0 {
		g = f
		goto d
	}
a:
	g = 0
d:
	return g
}
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, f, g, c, h, d, e, a, j i
	if 0 <= l1 {
		if l2 < 31 {
			c = 1
		} else {
			b = l2
			f = 1
			for {
				g = f + 1
				if 127 < u(b) {
					b = i(u(b) >> 7)
					f = g
					continue
				}
				break
				break
			}
			c = g
		}
		if l0 != 2 {
			h = c + 1
			if u(l1) < 128 {
				a = h
			} else {
				d = l1
				e = h
				for {
					if d < 1 {
						a = e
						break
					}
					d = i(u(d) >> 8)
					e = e + 1
					continue
					break
				}
			}
		} else {
			a = c + 3
		}
		if a < l1^2147483647 {
			j = a + l1
		} else {
			j = -1
		}
		return j
	}
	return -1
}
func Fn1109(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, j, b, k, l, n, d, o i
	if l0 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c&4 == 0 {
		b = c
		goto c
	}
	e = *I(p.Add(a, u(l0)))
	Fn3734(m, e, 523129, 354)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, g, 523129, 355)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*J(p.Add(a, u(l0))) = 0
	j = *I(p.Add(a, v(u(l0))+20))
	b = j
c:
	if b&8 == 0 {
		d = b
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+16))
	Fn3734(m, k, 523129, 360)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+12)) = 0
	n = *I(p.Add(a, v(u(l0))+20))
	d = n
d:
	if d&1 == 0 {
		goto b
	}
	Fn3734(m, l0, 523129, 365)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn1391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, g, o, q, h, d, e, r, k, s, l, t, f i
	c = 0
	if l1 < c {
		f = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = i(u(l1) >> 5)
	if b < n {
		goto b
	}
	g = b + 1
	o = Fn1370(m, l0, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o == 0 {
		f = c
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	d = h
	e = h << 2
d:
	if b < d {
		goto e
	}
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+e)), 0, 4))) = 0
	d = d + 1
	e = e + 4
	goto d
a:
	return f
b:
	k = 1
	s = *I(p.Add(a, u(l0)))
	l = s + b<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = i(j(t) | j(k<<(uint(l1&31)%32)))
	f = k
	goto a
c:
	return 0
e:
	*I(p.Add(a, v(u(l0))+4)) = g
	goto b
}
func Fn1553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, g, h, d, j, e, k, l, f, n i
	if 128 <= u(l0) {
		goto e
	}
	b = 1
b:
	if 0 < b {
		goto f
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 524026, 305, 1031716)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 13, 134, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return b
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e < b^2147483647 {
		goto g
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 524026, 310, 1031716)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 151, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return -1
e:
	if 2047 < u(l0) {
		goto h
	}
	c = 2
c:
	b = c
	goto b
d:
	b = -2
	goto b
h:
	if 65535 < u(l0) {
		goto i
	}
	if l0&63488 == 55296 {
		goto d
	}
	c = 3
	goto c
i:
	if 1114111 < u(l0) {
		goto d
	}
	c = 4
	goto c
a:
	return 0
g:
	*I(p.Add(a, u(l1))) = e + b
	return 1
}
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, j, d, k, e, l, n, o, f, q, r, b i
	if l0 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531256, 251, 423232)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 37, 786690, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
d:
	d = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if k&1 != 0 {
		b = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 0 {
		goto e
	}
	l = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
b:
	return b
e:
	o = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if f == 0 {
		b = d
		goto b
	}
	q = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	goto b
}
func Fn2032(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	if l0 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if b == 0 {
		goto c
	}
	m.T0[b].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
c:
	Fn2031(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn1463(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	Fn2033(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+8))
	Fn1363(m, k)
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
	q = *I(p.Add(a, v(u(l0))+32))
	Fn3734(m, q, 531602, 136)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn3734(m, s, 531602, 137)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn3734(m, l0, 531602, 138)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, b, h, j, c, k, d, e, l, n, o, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	if l3 != 0 {
		goto b
	}
	if l5 == 0 {
		goto c
	}
	if l6 != 0 {
		goto b
	}
c:
	h = Fn1897(m, l7)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = h
d:
	f = 1
e:
	m.G0 = b + 16
	return f
b:
	c = Fn2106(m, l1, l2, l5, l6, l7)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
	f = d
	goto e
a:
	return 0
f:
	if l3 != 0 {
		goto g
	}
	e = 0
h:
	l = Fn1896(m, c, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l
	Fn1894(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
g:
	e = b + 12
	goto h
}
func Fn2228(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var w, b, c, e, g, h, f, l, n, d, o i
	var x, q, y, z, A, r, C, D, E, s, F, G, t, H, I, K j
	var L, N, O j
	w = m.G0
	b = w - 80
	m.G0 = b
	c = 0
	for {
		if c == 64 {
			break
		}
		x = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[2]))), 0, 8)))
		if c == 32 {
			q = 144115188075855868
		} else {
			q = 144115188075855870
		}
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = x + q - y
		c = c + 8
		continue
		break
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	r = j(v(A) >> 56)
	*J(p.Add(a, v(u(b))+32)) = z + r
	e = 0
	for {
		if e == -56 {
			break
		}
		g = b + e
		h = g + 56
		C = j(*B(p.Add(a, base.MemoryEA(m, v(u(g+55)), 0, 1))))
		D = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, u(h))) = C + D&72057594037927935
		e = e + -8
		continue
		break
	}
	E = *J(p.Add(a, u(b)))
	s = E&72057594037927935 + r
	*J(p.Add(a, u(b))) = s
	F = *J(p.Add(a, v(u(b))+32))
	G = *J(p.Add(a, v(u(b))+56))
	t = j(v(G) >> 56)
	*J(p.Add(a, v(u(b))+32)) = F + t
	f = 0
	for {
		if f == -56 {
			break
		}
		l = b + f
		n = l + 56
		H = j(*B(p.Add(a, base.MemoryEA(m, v(u(l+55)), 0, 1))))
		I = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
		*J(p.Add(a, u(n))) = H + I&72057594037927935
		f = f + -8
		continue
		break
	}
	*J(p.Add(a, u(b))) = s&72057594037927935 + t
	d = 0
	for {
		if d == 64 {
			break
		}
		o = l0 + d
		K = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		L = *J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = l1
		N = *J(p.Add(a, v(u(b))+72))
		*J(p.Add(a, v(u(b))+72)) = l1 ^ -1
		O = *J(p.Add(a, v(u(b))+72))
		*J(p.Add(a, u(o))) = K&O | N&L
		d = d + 8
		continue
		break
	}
	m.G0 = b + 80
	return
}
func Fn2397(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, N, b, s, g, t, O, P, Q, ai, w, R, x, h, y i
	var S, c, z, k, A, T, U, V, aj, C, W, l, D, X, d, E i
	var n, F, Y, Z, aa, ak, G, ab, o, H, ac, e, J, q, K, ad i
	var ae, af, al, L, ag, ah, am i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f != 0 {
		r = 0
		if f == r {
			w = r
		} else {
			N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if N == 0 {
				w = r
			} else {
				b = 0
				s = f + 1
				g = N
				t = 256
				for {
					if g&255 == 0 {
						break
					}
					O = g & 223
					P = (i(u(O)>>2) ^ g) & 15
					Q = t | base.I32_extend8_s(O)
					ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
					b = i(j(b<<(uint(P)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(b))>>(uint(base.I64_extend_i32_u(32-P))%64))))) ^ Q*Q
					s = s + 1
					g = ai
					t = t + 256
					continue
					break
				}
				w = i(u(b)>>16) ^ b
			}
		}
		R = w*23 + 8993
	} else {
		R = 8993
	}
	x = 0
	h = *I(p.Add(a, v(u(l0))+4))
	if h == x {
		W = x
	} else {
		y = 0
		if h == y {
			C = y
		} else {
			S = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
			if S == 0 {
				C = y
			} else {
				c = 0
				z = h + 1
				k = S
				A = 256
				for {
					if k&255 == 0 {
						break
					}
					T = k & 223
					U = (i(u(T)>>2) ^ k) & 15
					V = A | base.I32_extend8_s(T)
					aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
					c = i(j(c<<(uint(U)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(c))>>(uint(base.I64_extend_i32_u(32-U))%64))))) ^ V*V
					z = z + 1
					k = aj
					A = A + 256
					continue
					break
				}
				C = i(u(c)>>16) ^ c
			}
		}
		W = C
	}
	l = *I(p.Add(a, u(l0)))
	if l == 0 {
		ab = x
	} else {
		D = 0
		if l == D {
			G = D
		} else {
			X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			if X == 0 {
				G = D
			} else {
				d = 0
				E = l + 1
				n = X
				F = 256
				for {
					if n&255 == 0 {
						break
					}
					Y = n & 223
					Z = (i(u(Y)>>2) ^ n) & 15
					aa = F | base.I32_extend8_s(Y)
					ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
					d = i(j(d<<(uint(Z)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(d))>>(uint(base.I64_extend_i32_u(32-Z))%64))))) ^ aa*aa
					E = E + 1
					n = ak
					F = F + 256
					continue
					break
				}
				G = i(u(d)>>16) ^ d
			}
		}
		ab = G
	}
	o = *I(p.Add(a, v(u(l0))+8))
	if o != 0 {
		H = 0
		if o == H {
			L = H
		} else {
			ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
			if ac == 0 {
				L = H
			} else {
				e = 0
				J = o + 1
				q = ac
				K = 256
				for {
					if q&255 == 0 {
						break
					}
					ad = q & 223
					ae = (i(u(ad)>>2) ^ q) & 15
					af = K | base.I32_extend8_s(ad)
					al = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
					e = i(j(e<<(uint(ae)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(e))>>(uint(base.I64_extend_i32_u(32-ae))%64))))) ^ af*af
					J = J + 1
					q = al
					K = K + 256
					continue
					break
				}
				L = i(u(e)>>16) ^ e
			}
		}
		ag = L
	} else {
		ag = 0
	}
	ah = 23
	am = *I(p.Add(a, v(u(l0))+12))
	return ag + (ab+(W+R)*ah)*ah ^ am
}
func Fn2597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, c, k, l, n, e i
	var f, o, q j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	d = Fn2595(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 1 {
		e = d
		goto b
	}
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 28
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 111941
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = k
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = o
	q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = q
	l = Fn3365(m, l0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 80
	return e
a:
	return 0
}
func Fn2598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, c, k, l, n, e i
	var f, o, q j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	d = Fn2595(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 1 {
		e = d
		goto b
	}
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 28
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 111935
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = k
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = o
	q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = q
	l = Fn3365(m, l0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 80
	return e
a:
	return 0
}
func Fn2599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, c, k, l, n, e i
	var f, o, q j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = l1
	d = Fn2595(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 1 {
		e = d
		goto b
	}
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 76
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 208884
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = k
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = o
	q = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = q
	l = Fn3365(m, l0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 80
	return e
a:
	return 0
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, h, j, d, k, l, n, o, q, r, e, s, t i
	b = Fn2607(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn3352(m, l2, l0, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 522186, 112, 37427)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 13, 524294, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = d
d:
	Fn3351(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2608(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
c:
	if l1 == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, u(l1)))
	o = Fn3379(m, c, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o < 1 {
		e = c
		goto d
	}
e:
	Fn2836(m, b, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return b
	}
a:
	return 0
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, E, F, G, b, f, c, n, o, H, q, r, s, t, g, w i
	var x, y, z, J, A, h, B, d, C, K, L, e, N, O, D, P i
	var Q, R, T, j i
	l = Fn3147(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l < 1 {
		j = l
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if F != 2 {
		j = 0
		goto b
	}
	if l0 != 4 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	b = G
d:
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = b + 1
	n = f & 255
	if n == 32 {
		b = c
		goto d
	}
	if 4294967290 < u(f+-14) {
		b = c
		goto d
	}
	switch n + -43 {
	case 0:
		o = 1
		goto e
	default:
	case 2:
		goto f
	}
	q = f
	r = b + 0
	s = 1
g:
	t = q + -48
	if 9 < u(t) {
		h = 0
		goto h
	}
	g = r + 1
	w = t
	x = 0
i:
	y = 10
	z = x*y - w
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	A = J + -48
	if u(A) < u(y) {
		g = g + 1
		w = A
		x = z
		goto i
	}
	h = z
h:
	if s != 0 {
		goto j
	}
	B = h
k:
	d = -60
l:
	C = d + 12
	if C != 0 {
		goto m
	}
	e = 0
n:
	*I(p.Add(a, v(u(l2))+24)) = e
	if e != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 529188, 1080, 389421)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 6, 222, D, D)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
b:
	return j
a:
	return 0
c:
	R = Fn3145(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = R
	goto b
e:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = H
	r = c
	s = o
	goto g
f:
	o = 0
	goto e
j:
	B = 0 - h
	goto k
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	e = L
	goto n
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	if K != B {
		d = C
		goto l
	}
	goto p
o:
	Q = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, v(u(l2))+20)) = Q
	goto c
}
func Fn3314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, c, k, l, n, e i
	var f, o, q j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	d = Fn3313(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 1 {
		e = d
		goto b
	}
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 28
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 111941
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = k
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = o
	q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = q
	l = Fn3361(m, l0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 80
	return e
a:
	return 0
}
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, c, k, l, n, e i
	var f, o, q j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	d = Fn3313(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 1 {
		e = d
		goto b
	}
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 28
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 111935
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = k
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = o
	q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = q
	l = Fn3361(m, l0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 80
	return e
a:
	return 0
}
func Fn3401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, y, c, F, z, f, ad, g, G, H, h, J, K, ae, L i
	var af, N, j, A, d, O, B, l, ag, n, P, Q, o, R, S, ah i
	var T, ai, U, q, C, e, V, D, r, aj, s, W, X, t, Y, Z i
	var ak, aa, al, ab, w, E, ac i
	x = 0
	b = x
	y = x
l:
	if b == 392 {
		ac = x
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[5]))), 0, 4)))
	if l0 == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
m:
	if l0 != 0 {
		goto o
	}
	F = base.B2i32(c != 0)
p:
	A = F
g:
	if A != 0 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[6]))), 0, 4)))
	if l2 == 0 {
		goto q
	}
	if d != 0 {
		goto r
	}
q:
	if l2 != 0 {
		goto s
	}
	O = base.B2i32(d != 0)
t:
	C = O
h:
	if C != 0 {
		goto d
	}
	if l1 != 0 {
		goto u
	}
	return y*28 + 9499808
f:
	return ac
v:
	ac = b + 9499808
	goto f
d:
	b = b + 28
	y = y + 1
	goto l
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z != 0 {
		goto w
	}
	f = 1
x:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if z != ad {
		j = f
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(c))+4))
	if G < g {
		j = f
		goto a
	}
	if z != 0 {
		goto y
	}
	H = -1
z:
	if g < G {
		goto i
	}
	h = g<<2 + -4
	J = g + 1
A:
	K = J + -1
	if 1 <= K {
		goto B
	}
	A = 0
	goto g
o:
	F = -1
	goto p
w:
	f = -1
	goto x
a:
	A = j
	goto g
y:
	H = 1
	goto z
i:
	j = H
	goto a
B:
	ae = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ae+h)), 0, 4)))
	af = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(af+h)), 0, 4)))
	if u(N) < u(L) {
		j = f
		goto a
	}
	if u(N) <= u(L) {
		h = h + -4
		J = K
		goto A
	}
	goto i
r:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if B != 0 {
		goto C
	}
	l = 1
D:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if B != ag {
		q = l
		goto b
	}
	n = *I(p.Add(a, v(u(l2))+4))
	P = *I(p.Add(a, v(u(d))+4))
	if P < n {
		q = l
		goto b
	}
	if B != 0 {
		goto E
	}
	Q = -1
F:
	if n < P {
		goto j
	}
	o = n<<2 + -4
	R = n + 1
G:
	S = R + -1
	if 1 <= S {
		goto H
	}
	C = 0
	goto h
s:
	O = -1
	goto t
C:
	l = -1
	goto D
b:
	C = q
	goto h
E:
	Q = 1
	goto F
j:
	q = Q
	goto b
H:
	ah = *I(p.Add(a, u(l2)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ah+o)), 0, 4)))
	ai = *I(p.Add(a, u(d)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(ai+o)), 0, 4)))
	if u(U) < u(T) {
		q = l
		goto b
	}
	if u(U) <= u(T) {
		o = o + -4
		R = S
		goto G
	}
	goto j
u:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[7]))), 0, 4)))
	if l1 == 0 {
		goto I
	}
	if e != 0 {
		goto J
	}
I:
	if l1 != 0 {
		goto K
	}
	V = base.B2i32(e != 0)
L:
	E = V
k:
	if E == 0 {
		goto v
	}
	goto d
J:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if D != 0 {
		goto M
	}
	r = 1
N:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if D != aj {
		w = r
		goto c
	}
	s = *I(p.Add(a, v(u(l1))+4))
	W = *I(p.Add(a, v(u(e))+4))
	if W < s {
		w = r
		goto c
	}
	if D != 0 {
		goto O
	}
	X = -1
P:
	if s < W {
		goto e
	}
	t = s<<2 + -4
	Y = s + 1
Q:
	Z = Y + -1
	if 1 <= Z {
		goto R
	}
	E = 0
	goto k
K:
	V = -1
	goto L
M:
	r = -1
	goto N
c:
	E = w
	goto k
O:
	X = 1
	goto P
e:
	w = X
	goto c
R:
	ak = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(ak+t)), 0, 4)))
	al = *I(p.Add(a, u(e)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(al+t)), 0, 4)))
	if u(ab) < u(aa) {
		w = r
		goto c
	}
	if u(ab) <= u(aa) {
		t = t + -4
		Y = Z
		goto Q
	}
	goto e
	goto e
}
func Fn3558(m *base.Module, l0 int32) int32 {
	var c, d, a, b i
	switch l0 {
	case 0:
		b = 1046166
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
	case 6, 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	default:
	}
	b = 419134
a:
	return b
j:
	return 474536
i:
	c = Fn3583(m, 1008)
	d = m.ExcPending
	if d != 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	a = 1015167
m:
	return a
h:
	return 1499236
f:
	return 1500345
e:
	return 1500004
d:
	return 502844
b:
	return 9500496
c:
	return 1002698
g:
	return 1080551
k:
	return 0
l:
	a = 17637408
	goto m
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, c, k, l, n i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 523578, 1665, 313160)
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
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == l3 {
		goto d
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 523578, 1669, 313160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 129, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n
	return 1
}
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, h, j, g, e, k, l, b, n, o, q, r, s, t, w i
	var x, y, f i
	c = l1
	d = 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch h {
	case 0:
		goto d
	default:
		g = d
	case 4:
		goto e
	}
f:
	c = c + 8
	d = g
	goto c
d:
	e = 0
	if d == e {
		f = e
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn3499(m, k, 18)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
	t = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x
	f = 1
b:
	return f
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	g = j
	goto f
a:
	return 0
}
func Fn4362(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.M
	var a, o, l, e, f, n, g, d, q, b i
	var r, h, k j
	a = 0
	if l0 == a {
		b = a
	} else {
		o = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if o == 0 {
			b = a
		} else {
			r = *J(p.Add(c, v(u(l0))+8))
			if v(r) < v(l1) {
				b = a
			} else {
				l = *I(p.Add(c, u(l0)))
				f = l
				g = l0 + 20
				k = base.I64_extend_i32_u(l)<<2 + 4294967292
				e = f
				n = g
				h = k
				for {
					d = *I(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 4)))
					if d == 0 {
						break
					}
					if e < 2 {
						break
					}
					f = e + -1
					g = d + base.I32_wrap_i64(j(v(l1)>>(uint(h&4294967292)%64)))&15<<2
					k = h + -4
					e = f
					n = g
					h = k
					continue
					break
				}
				if d == 0 {
					b = a
				} else {
					q = *I(p.Add(c, base.MemoryEA(m, v(u(d+base.I32_wrap_i64(l1)&15<<2)), 0, 4)))
					b = q
				}
			}
		}
	}
	return b
}
func Fn4459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, d, j, k, l, n, b, e, o, q, r, s, f, g, h, t i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if d == 0 {
		b = c
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = m.T0[d].(func(*base.Module, i) i)(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if e != 0 {
		goto d
	}
	f = b
	g = 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	if h == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	return g
c:
	n = *I(p.Add(a, u(l0)))
	b = n
	goto b
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = m.T0[e].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, o, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	f = s
	g = q
	goto e
}
func Fn4465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, h, j, k, e, l, n, o, f, q, r, s, g, t, d i
	var w i
	c = 0
	b = Fn4504(m, c, c, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 530485, 84, 435862)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 36, 524324, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
c:
	n = Fn7452(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = c
		goto b
	}
	if l4 == 0 {
		goto d
	}
	f = 0
	q = Fn4512(m, b, l4, l5, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = f
		goto b
	}
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g
	t = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = t
	d = s
b:
	Fn4505(m, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return d
	}
a:
	return 0
}
func Fn4960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, f, b, g, a, h, j, k, c, l, n, o, q, r, d i
	if l2 != 0 {
		goto b
	}
	Fn2571(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 532006, 46, 899466)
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
	a = Fn1163(m)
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
	Fn2573(m, 532006, 50, 899466)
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
		d = a
		goto d
	}
	Fn1164(m, a)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
d:
	return d
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, j, f, g, e, k, l, n, d, o, q, r, s, t i
	var w, x, y, z i
	_, _, _ = q, t, x
	h = m.G0
	b = h - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = l2
	c = 0
c:
	if l1 != 0 {
		goto d
	}
	f = -1
e:
	if f <= c {
		goto f
	}
	g = 80
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	if c < 0 {
		d = e
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k <= c {
		d = 0
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4)))
	d = n
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = Fn1105(m, b+g, g, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = Fn1105(m, b, 80, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn5291(m, b+80, b, b+172)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = c + 1
	goto c
f:
	z = *I(p.Add(a, v(u(b))+172))
	m.G0 = b + 176
	return z
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = j
	goto e
b:
	return 0
}
func Fn5210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, j, k, l, n, o, q, r, s, t, w, x, d i
	var e, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	c = 24
b:
	m.G0 = b + 16
	return c
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	h = Fn4149(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn4168(m, h, 0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = 76
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = Fn4140(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn3258(m, l0, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = 0
		goto b
	}
	t = Fn3258(m, l0, 1010958)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(b))+12))
	if x == 912 {
		goto d
	}
	d = 77
e:
	if t != 0 {
		goto f
	}
	e = 77
g:
	c = e
	goto b
a:
	return 0
d:
	d = 0
	goto e
f:
	e = d
	goto g
}
func Fn5323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, b, h, f, j, k, l, n, e, o, q, r, d, s, t i
	_, _, _ = j, l, s
	g = m.G0
	c = g - 16
	m.G0 = c
	b = 0
c:
	if l1 != 0 {
		goto d
	}
	f = -1
e:
	if f <= b {
		goto f
	}
	if b == 0 {
		goto g
	}
	j = Fn1278(m, l0, 9359890)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9359917
	*I(p.Add(a, u(c))) = l2 + 2
	l = Fn1302(m, l0, 172469, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	if l1 == e {
		d = e
		goto b
	}
	if b < 0 {
		d = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o <= b {
		d = 0
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+b<<2)), 0, 4)))
	d = r
b:
	s = Fn5241(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = b + 1
	goto c
f:
	m.G0 = c + 16
	return 1
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = h
	goto e
a:
	return 0
}
func Fn5723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, n, d, o, q, e, f, g, h, k i
	var r, s, t, w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l != 0 {
		goto a
	}
	b = l0
	c = 0
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if d == 0 {
		goto d
	}
	o = m.T0[d].(func(*base.Module) i)(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	if o == 0 {
		g = c
		goto f
	}
d:
	e = l1 + c<<4
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = r
	f = 8
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 8))) = s
	g = c + 1
f:
	b = b + 20
	c = g
	goto b
a:
	return
c:
	h = l1 + c<<4
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = t
	k = 8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 8))) = w
	goto a
e:
	return
}
func Fn5904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o j
	var e, f, c, q, g, h, r, s, t, w, x, y, k, z, d, l i
	var A, b i
	_ = A
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
	e = 8
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn2713(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = c
	if c != 0 {
		g = c
		goto c
	}
	return 0
c:
	h = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	s = Fn2745(m, g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = h
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn3067(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	k = Fn3068(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = k
	if k == 0 {
		b = h
		goto b
	}
	d = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l0))+36)) = d
	l = 1
	if d == 0 {
		b = l
		goto b
	}
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(i(1))))
	b = l
b:
	return b
a:
	return 0
}
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, b, c, j, f, k, d, l, n, o, q, r, g i
	_ = q
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	c = Fn5701(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	f = Fn4263(m, c, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f < 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(b))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	n = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	Fn3734(m, d, 525202, 99)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	q = Fn1260(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = i(u(f^-1) >> 31)
b:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn6868(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, k, l, d, n, o, q, e, r, f, s, t, g, w i
	var x j
	_ = r
	b = Fn3731(m, 12, 527981, 149)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = x
	c = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = k
	l = *I(p.Add(a, v(u(l0))+4))
	d = Fn2928(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = d
	if d != 0 {
		goto c
	}
	g = 157
d:
	Fn3734(m, b, 527981, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = Fn5691(m)
	a = m.M
	if q != 0 {
		goto e
	}
	f = 0
f:
	if f != 0 {
		return b
	}
	s = *I(p.Add(a, v(u(b))+4))
	Fn2927(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 162
	goto d
e:
	e = 1
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(e)))
	f = e
	goto f
}
func Fn6919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, j, f, k, c, l, n, g, o, q, h, r, s, b i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto c
	}
	f = 0
d:
	if l1 == 0 {
		b = d
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == 0 {
		b = d
		goto a
	}
	c = 0
	l = Fn5710(m, l0+4, l1, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = c
		goto a
	}
	g = Fn3819(m, l1, 30181)
	a = m.M
	if g == 0 {
		goto e
	}
	o = Fn6922(m, l0+16, l0+20, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
e:
	h = Fn3819(m, l1, 83643)
	a = m.M
	if h == 0 {
		goto f
	}
	r = Fn6922(m, l0+24, l0+28, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		b = c
		goto a
	}
f:
	b = 1
a:
	return b
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = j
	goto d
b:
	return 0
}
func Fn7038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, j, k, l, n, o, q, r, b i
	if l1 != 8192 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	if e == 0 {
		goto a
	}
d:
	c = Fn7045(m, l0, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c < 1 {
		b = c
		goto c
	}
	if l3 == 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 76, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if g != h {
		goto a
	}
	j = *I(p.Add(a, v(u(l3))+72))
	k = *I(p.Add(a, v(u(d))+72))
	if j != k {
		goto a
	}
	if l1 != 4096 {
		goto f
	}
	l = *I(p.Add(a, v(u(l3))+68))
	if l == 0 {
		goto a
	}
f:
	n = Fn7046(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = 0
		goto c
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	q = Fn7047(m, l0, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
c:
	return b
a:
	return 0
b:
	return 0
}
func Fn7146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, e, k, f, l, g, d, n, h, o, q, c, r, j, s, t i
	var a i
	b = 0
	if l1&4 == b {
		a = b
		goto a
	}
	if l0 == 0 {
		a = b
		goto a
	}
	e = Fn1910(m, l0, l2)
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = Fn2005(m, l0)
	if f != 0 {
		goto d
	}
	g = 0
e:
	if g == 0 {
		a = b
		goto a
	}
	d = 0
	n = base.B2i32(l1&3 == d)
	h = n & base.B2i32(e != d)
	if l1&3 == d {
		c = h
		goto c
	}
	if e == 0 {
		c = h
		goto c
	}
	o = Fn1909(m, l0, l2, l1&1)
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = base.B2i32(o != 0)
c:
	r = base.B2i32(l1&128 == 0)
	j = r & c
	if l1&128 == 0 {
		a = j
		goto a
	}
	if c == 0 {
		a = j
		goto a
	}
	s = Fn1911(m, l0, l2)
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	a = base.B2i32(s != 0)
a:
	return a
b:
	return 0
d:
	l = Fn2047(m, f)
	g = base.B2i32(l != 1172)
	goto e
}
func Fn7302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, k, l, n, o, q i
	var r, s j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d != 0 {
		goto b
	}
	if l2 == 13 {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*J(p.Add(a, v(u(l0))+32)) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+5)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+37)), 0, 8))) = s
		c = 1
		*I(p.Add(a, v(u(l0))+48)) = c
		return c
	}
c:
	return 0
a:
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn3444(m, n, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	return o
b:
	if u(b) < u(l2) {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	f = *I(p.Add(a, v(u(l0))+28))
	g = *I(p.Add(a, v(u(l0))+20))
	h = *I(p.Add(a, v(u(l0))+24))
	k = Fn7765(m, e, l0+52, l0+116, l0+32, l1, l2, f, g, h, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
d:
	return 0
}
func Fn7303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, c, j, d, k, l, n, o, e i
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if h == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if c == 0 {
		e = f
		goto a
	}
	if l2 == 0 {
		d = c
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	j = *I(p.Add(a, v(u(l0))+116))
	d = j
d:
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, l0+52, d)
b:
	e = 1
a:
	m.G0 = b + 16
	return e
c:
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn3445(m, k, l1, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if l == 0 {
		e = f
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	goto b
e:
	return 0
}
func Fn7458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, j, k, l, n, o, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	if l1 != 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528368, 290, 85414)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 114, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l4
	n = m.T0[l2].(func(*base.Module, i, i) i)(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = base.B2i32(n != 0)
	goto b
d:
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(80), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < j) == 0 {
		c = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1783(m, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l0))+8)) = l1
		goto c
	}
a:
	return 0
}
func Fn7529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, j, k, l, n, o, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	if l1 != 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528320, 282, 85412)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 114, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l4
	n = m.T0[l2].(func(*base.Module, i, i) i)(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = base.B2i32(n != 0)
	goto b
d:
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < j) == 0 {
		c = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1987(m, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l0))+8)) = l1
		goto c
	}
a:
	return 0
}
func Fn7667(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn2608(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+20))
	Fn2603(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Fn2603(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	Fn3734(m, h, 528226, 1344)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, k, 528226, 1345)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7668(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	Fn3734(m, o, 528226, 628)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+164)) = 0
	r = *I(p.Add(a, v(u(l0))+8))
	Fn4602(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn3736(m, l0, 168, 528226, 1349)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, j, f, k, c, l, n, g, o, q, h, r, s, b i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto c
	}
	f = 0
d:
	if l1 == 0 {
		b = d
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == 0 {
		b = d
		goto a
	}
	c = 0
	l = Fn5717(m, l0+20, l1, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = c
		goto a
	}
	g = Fn3819(m, l1, 116464)
	a = m.M
	if g == 0 {
		goto e
	}
	o = Fn7838(m, l0+4, l0+8, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
e:
	h = Fn3819(m, l1, 84770)
	a = m.M
	if h == 0 {
		goto f
	}
	r = Fn7838(m, l0+12, l0+16, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		b = c
		goto a
	}
f:
	b = 1
a:
	return b
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = j
	goto d
b:
	return 0
}
func Fn7920(m *base.Module) int64 {
	a := m.M
	var n, b, d, o, c, e, q, f, g, r, s, t, w, x, y i
	var h, k, l, z, A j
	n = m.G0
	b = n - 16
	m.G0 = b
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	e = Fn9115(m, d, 1, c+8)
	a = m.M
	if e == d {
		f = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
		h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		k = 1000000000
		l = base.I64_div_u_s(h, k)
		*J(p.Add(a, u(b))) = l
		z = h - l*k
		*U(p.Add(a, v(u(b))+8)) = u(z)
		g = f
	} else {
		q = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = e
		g = -1
	}
	m.G0 = c + 16
	if g == 0 {
		A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		m.G0 = b + 16
		y = base.I32_div_s(x, i(1000))
		return A*1000000 + base.I64_extend_i32_s(y)
	}
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 4)))
	Fn8001(m, s, 478836)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		m.ExcPending = 0
		m.G0 = b
		Fn8954(m)
		a = m.M
		w = m.ExcPending
		if w != 0 {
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
func Fn7923(m *base.Module) int64 {
	a := m.M
	var l, b, n, c, d, o, e, f, q, r, s, t i
	var g, h, k, w, x, y j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = m.G0
	c = n - 16
	m.G0 = c
	d = Fn9115(m, 1, 1, c+8)
	a = m.M
	if d == 0 {
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
		g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		h = 1000000000
		k = base.I64_div_u_s(g, h)
		*J(p.Add(a, u(b))) = k
		w = g - k*h
		*U(p.Add(a, v(u(b))+8)) = u(w)
		f = e
	} else {
		o = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = d
		f = -1
	}
	m.G0 = c + 16
	if f == 0 {
		x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		y = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
		m.G0 = b + 16
		return y + x*1000000000
	}
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4)))
	Fn8001(m, r, 478873)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		m.ExcPending = 0
		m.G0 = b
		Fn8954(m)
		a = m.M
		t = m.ExcPending
		if t != 0 {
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
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, g i
	var h, k, l, n j
	if l2 == 1 {
		goto a
	}
	Fn7993(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	c = Fn9012(m, 40)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = -9223371865056083933
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))) = b(f)
		h = *J(p.Add(a, base.MemoryEA(m, 0, 211032, 8)))
		*J(p.Add(a, u(c))) = h
		k = *J(p.Add(a, base.MemoryEA(m, 0, 211040, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = k
		l = *J(p.Add(a, base.MemoryEA(m, 0, 211048, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = l
		n = *J(p.Add(a, base.MemoryEA(m, 0, 211056, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = n
		g = *I(p.Add(a, base.MemoryEA(m, 0, 211063, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+31)), 0, 4))) = g
		return
	}
b:
	return
}
func Fn8147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, e, f, l, d, n, j, o, k, g i
	c = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = *I(p.Add(a, v(u(l0))+24))
	if u(e) <= u(h) {
		f = h
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = e
	f = e
b:
	l = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, v(u(l0))+12))
	if u(d) <= u(l) {
		g = -1
		goto a
	}
	if c != -1 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+12)) = d + -1
	return 0
a:
	return g
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if n&16 != 0 {
		goto d
	}
	j = -1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	if o != c&255 {
		g = j
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+16)) = f
	k = d + -1
	*I(p.Add(a, v(u(l0))+12)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(c)
	g = c
	goto a
}
func Fn8172(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = 9687192
	*I(p.Add(a, u(l0))) = 9687152
	*I(p.Add(a, v(u(l0))+12)) = 9686584
	*I(p.Add(a, v(u(l0))+8)) = 9687172
	b = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < b {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+44))
	d = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, c, d&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+12)) = 9686480
	e = Fn8423(m, l0+16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn8067(m, l0+64)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		Fn9018(m, l0, 148)
		a = m.M
		return
	}
b:
	return
}
func Fn8194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, f, g, h, e, j i
	d = l3 - l2
	c = d >> 2
	if 1073741816 <= u(c) {
		goto b
	}
	if 1 < u(c) {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	e = l0
d:
	if l3 == l2 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, e, l2, d)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 4))) = 0
	return
b:
	Fn7970(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = c | 1
	g = Fn9012(m, f<<2+4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
		*I(p.Add(a, u(l0))) = g
		*I(p.Add(a, v(u(l0))+4)) = c
		e = g
		goto d
	}
e:
	return
}
func Fn8421(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, b, n, o, c, q i
	_, _ = n, q
	d = m.G0
	e = base.AtomicLoad32_8u(m, i(0), i(17640400))
	if e&1 != 0 {
		goto b
	}
	f = Fn8947(m, 17640400)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = Fn8417(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, 17640396, 0, 4))) = b
	if b == 17640232 {
		goto d
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(1))))
d:
	Fn8949(m, 17640400)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17640396, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	if c == 17640232 {
		goto e
	}
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
e:
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8950(m, 17640400)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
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
func Fn8426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, j, k, d, l, e, n, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if h == -1 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, l1, b+8, 3642)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = k + -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = *I(p.Add(a, v(u(c))+8))
	if u((l-e)>>2) <= u(d) {
		f = 0
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e+d<<2)), 0, 4)))
	f = base.B2i32(n != 0)
c:
	m.G0 = b + 16
	return f
b:
	return 0
}
func Fn8776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, k, d, e, q, r, l, n, o, s, t, w, x i
	var y j
	_ = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+9) <= u(g) {
		l = f
		n = c
		goto b
	}
	h = g << 1
	k = c + 1001
	if u(k) < u(h) {
		goto c
	}
	d = k
d:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l1))+4))
	l = e
	n = r
b:
	o = l + n
	s = 0
	y = *J(p.Add(a, base.MemoryEA(m, 0, 1522132, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = y
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 1522140, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 1))) = b(t)
	w = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = w + 9
	return
e:
	Fn9185(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = h
	goto d
a:
	return
}
func Fn8900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, q, r, g, c, h, j, k, d, e, s, t, l, n, w i
	var x, y i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+1) <= u(h) {
		l = g
		n = c
		goto b
	}
	j = h << 1
	k = c + 993
	if u(k) < u(j) {
		goto c
	}
	d = k
d:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, g, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l1))+4))
	l = e
	n = t
b:
	w = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))) = b(w)
	x = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = x + 1
	return
a:
	return
e:
	Fn9185(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = j
	goto d
}
func Fn9339(m *base.Module) {
	b := m.M
	var l, d, a, e, f, g, h, c, n, k, o i
	l = m.G1
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l+376)), 0, 4)))
b:
	a = 1
c:
	if u(a+-32) < 3 {
		goto a
	}
	e = a + -1
	f = i(u(e)>>5) << 2
	g = d + 116 + f
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	c = i(1) << (uint(e) % 32)
	if h&c == 0 {
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(d+108+f)), 0, 4)))
	if n&c == 0 {
		goto d
	}
a:
	k = a + 1
	if k != 65 {
		a = k
		goto c
	}
	return
d:
	*I(p.Add(b, u(g))) = h & i(j(c)^j(i(-1)))
	Fn9340(m, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
	return
}
func Fn9454(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, b, c, g, h, k, e, l, n, o, q i
	var r, s j
	var t d
	f = m.G0
	b = f - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l0
	*I(p.Add(a, v(u(b))+28)) = l0
	*I(p.Add(a, v(u(b))+32)) = -1
	c = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	g = *I(p.Add(a, v(u(c))+40))
	h = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = base.I64_extend_i32_s(g - h)
	k = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+100)) = k
	e = 1
	Fn9439(m, b, b+24, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return d(0)
	}
	r = *J(p.Add(a, v(u(b))+8))
	s = *J(p.Add(a, u(b)))
	if l1 == 0 {
	} else {
		n = *I(p.Add(a, v(u(b))+28))
		o = *I(p.Add(a, v(u(b))+64))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0 + (n - o) + q
	}
	t = Fn9604(m, s, r)
	a = m.M
	m.G0 = b + 160
	return t
}
func Fn9455(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var P, b, d, Q, R, S, T, U, V, W, X, c, h, r, B, e i
	var Y, C, D, Z, w, x, E, s, F, g, aa, G, k, l i
	var t, n, o, q, y, H, z, K, ab, ac, ad, L, N, A, O j
	_, _ = Y, Z
	P = m.G0
	b = P - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l0
	*I(p.Add(a, v(u(b))+28)) = l0
	*I(p.Add(a, v(u(b))+32)) = -1
	d = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8))) = 0
	Q = *I(p.Add(a, v(u(d))+40))
	R = *I(p.Add(a, v(u(d))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = base.I64_extend_i32_s(Q - R)
	S = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+100)) = S
	Fn9439(m, b, b+24, 0, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	t = *J(p.Add(a, v(u(b))+8))
	n = *J(p.Add(a, u(b)))
	if l1 == 0 {
		goto f
	}
	U = *I(p.Add(a, v(u(b))+28))
	V = *I(p.Add(a, v(u(b))+64))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0 + (U - V) + W
f:
	X = m.G0
	c = X - 32
	m.G0 = c
	o = t & 281474976710655
	q = j(v(t)>>48) & 32767
	h = base.I32_wrap_i64(q)
	if 253 < u(h+-16257) {
		goto g
	}
	r = base.I32_wrap_i64(j(v(o) >> 25))
	y = t & 33554431
	H = 16777216
	if y == H {
		goto h
	}
	B = base.B2i32(v(y) < v(H))
i:
	if B != 0 {
		goto j
	}
	e = r + 1
b:
	Y = base.B2i32(8388607 < u(e))
	if 8388607 < u(e) {
		goto k
	}
	C = e
l:
	if 8388607 < u(e) {
		goto m
	}
	D = -16256
n:
	k = D + h
	l = C
a:
	m.G0 = c + 32
	m.G0 = b + 160
	return base.F32_reinterpret_i32(k<<23 | base.I32_wrap_i64(j(v(t)>>32))&-2147483648 | l)
e:
	return f(0)
g:
	if n|o == 0 {
		goto c
	}
	if q != 32767 {
		goto c
	}
	k = 255
	l = base.I32_wrap_i64(j(v(o)>>25)) | 4194304
	goto a
j:
	if n|(y^16777216) != 0 {
		e = r
		goto b
	}
	e = r&1 + r
	goto b
h:
	B = base.B2i32(n == 0)
	goto i
k:
	C = 0
	goto l
m:
	D = -16255
	goto n
c:
	if !(u(h) <= 16510) {
		k = 255
		l = 0
		goto a
	}
	Z = base.B2i32(q == 0)
	if q == 0 {
		goto o
	}
	w = 16257
p:
	x = w - h
	if !(x <= 112) {
		E = 0
		k = E
		l = E
		goto a
	}
	if q == 0 {
		goto q
	}
	z = o | 281474976710656
r:
	Fn9606(m, c+16, n, z, 128-x)
	a = m.M
	Fn9609(m, c, n, z, x)
	a = m.M
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	s = base.I32_wrap_i64(j(v(K) >> 25))
	ab = *J(p.Add(a, u(c)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	L = 0
	N = ab | base.I64_extend_i32_u(base.B2i32(w != h)&base.B2i32(ac|ad != L))
	A = K & 33554431
	O = 16777216
	if A == O {
		goto s
	}
	F = base.B2i32(v(A) < v(O))
t:
	if F != 0 {
		goto u
	}
	g = s + 1
d:
	aa = base.B2i32(8388607 < u(g))
	if 8388607 < u(g) {
		goto v
	}
	G = g
w:
	k = aa
	l = G
	goto a
o:
	w = 16256
	goto p
q:
	z = o
	goto r
u:
	if N|(A^16777216) != 0 {
		g = s
		goto d
	}
	g = s&1 + s
	goto d
s:
	F = base.B2i32(N == L)
	goto t
v:
	G = g ^ 8388608
	goto w
}
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var f, b, c, g, h, k, e, l, n, o, q i
	var r, s j
	var t d
	f = m.G0
	b = f - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l0
	*I(p.Add(a, v(u(b))+28)) = l0
	*I(p.Add(a, v(u(b))+32)) = -1
	c = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	g = *I(p.Add(a, v(u(c))+40))
	h = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = base.I64_extend_i32_s(g - h)
	k = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+100)) = k
	e = 1
	Fn9439(m, b, b+24, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return d(0)
	}
	r = *J(p.Add(a, v(u(b))+8))
	s = *J(p.Add(a, u(b)))
	if l1 == 0 {
	} else {
		n = *I(p.Add(a, v(u(b))+28))
		o = *I(p.Add(a, v(u(b))+64))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0 + (n - o) + q
	}
	t = Fn9604(m, s, r)
	a = m.M
	m.G0 = b + 160
	return t
}
func Fn9653(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, g, b, j, l, n, h, e, o, c i
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	d = l0
b:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g == 126 {
		goto c
	}
	if g != 47 {
		c = l0
		goto a
	}
	b = 0
d:
	if b == 10 {
		goto e
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[8]))), 0, 1))))
	if j == l {
		b = b + 1
		goto d
	}
	c = l0
a:
	return c
e:
	h = l0 + 9
f:
	e = h + 1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o == 47 {
		h = e
		goto f
	}
	c = e
	goto a
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if n != 47 {
		c = l0
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	c = l0
	goto a
}
func Fn9854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l3
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, v(u(l0))+16)) = l1
	b = 4318
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = b
	*I(p.Add(a, v(u(l0))+108)) = b
	*I(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+8)) = 4319
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if 19 < u(d) {
	} else {
		if i(1)<<(uint(d)%32)&949376 == 0 {
		} else {
			*I(p.Add(a, v(u(c))+88)) = 2
		}
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	if 19 < u(f) {
	} else {
		if i(1)<<(uint(f)%32)&949376 == 0 {
		} else {
			*I(p.Add(a, v(u(e))+88)) = 2
		}
	}
	return
}
func Fn9867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, d, k, e, l, n, o, f, q, r, s, g i
	var c j
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*J(p.Add(a, v(u(b))+8)) = c
	e = 1
	l = Fn13113(m, k, l1, b+8, l3, d, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		g = e
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = c
	o = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 164, 4)))
	*J(p.Add(a, u(b))) = c
	r = Fn13113(m, q, l1, b, l3, f+164, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
b:
	m.G0 = b + 32
	return g
a:
	return 0
}
func Fn9941(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, e, f, g, n, o, h, q, r, s, j, t, w, x, y, z i
	var A, k i
	var C, l d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	e = 1
	f = l0 + c>>(uint(e)%32) + 168
	g = *I(p.Add(a, v(u(l0))+176))
	if c&e == 0 {
		h = g
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+g)), 0, 4)))
	h = o
a:
	q = m.T0[h].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	k = 1
	l = d(0)
d:
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	return l
c:
	s = *I(p.Add(a, v(u(l0))+116))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 128, 4)))
	C = m.T0[w].(func(*base.Module, i) d)(m, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *I(p.Add(a, v(u(l0))+116))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
		k = A
		l = C
		goto d
	}
b:
	return d(0)
}
func Fn10493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, d, s, t, w i
	var x i
	_ = t
	c = l0 + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if e == f {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	j = Fn9471(m, g, h)
	a = m.M
	if j != 0 {
		goto d
	}
c:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
e:
	if d == 0 {
		goto b
	}
	if d != c {
		goto f
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if s != 0 {
		goto b
	}
f:
	t = Fn28758(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+8)) = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	*B(p.Add(a, v(u(l0))+4)) = b(x)
	return
d:
	q = Fn11996(m, e, l1, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto e
	}
a:
	return
}
func Fn10652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, j, k, l, n, o, q, r, s, t, e i
	var w, x, y, z i
	f = m.G0
	b = f - 48
	m.G0 = b
	c = 6
	if u(l2) < u(c) {
		goto b
	}
	d = c
c:
	g = Fn65686(m, l1, b, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 308, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 13, 1))))
	if o&32 != 0 {
		e = 15078284
		goto d
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 308, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
d:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, b, g, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = b + 48
	return y
b:
	d = l2
	goto c
a:
	return 0
}
func Fn10667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, h, j, k, l, d, n, o, q i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	*I(p.Add(a, u(b))) = k - (l ^ 1) - base.B2i32(d != 0)
	n = m.T0[j].(func(*base.Module, i, i, i, i, i) i)(m, c, g, f, 1441871, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = n
	Fn10668(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn10736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, r, s, t, c, w, x, y i
	var d, z, A, C, D i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if f&g != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if w != 0 {
		goto e
	}
	e = base.I64_extend_i32_s(c)
f:
	x = *I(p.Add(a, v(u(l0))+96))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if y != 0 {
		goto g
	}
	d = 0
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	C = m.T0[A].(func(*base.Module, i, j, i) i)(m, l1, e, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	return C
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return r
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 1 {
		goto i
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto b
	}
	goto a
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 1 {
		goto b
	}
	goto a
c:
	return 0
e:
	e = base.I64_extend_i32_u(c)
	goto f
g:
	d = x
	goto h
}
func Fn10786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, c, n, o, q, r, s, d i
	var e j
	f = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1042, 1))))
	if h != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 1432, 8)))
	if e&4194304 != 0 {
		goto b
	}
	if e&2097152 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 5844, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if l == 0 {
		goto b
	}
a:
	c = 0
	n = Fn10626(m, l0, l1, l2, l5, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		d = c
		goto d
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	r = Fn27278(m, b, l1, l3, l4, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	d = r
d:
	return d
c:
	return 0
}
func Fn10790(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, l, b, c, n, o, q, r, s, t, w, x, g i
	var h d
	var k, e j
	f = 0
	l = m.G0
	b = l - 544
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4))) = f
	c = b + 520
	if base.F64_gt(l1, d(1e+18)) == f {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*J(p.Add(a, u(c))) = 1000000000000000000
a:
	n = Fn10788(m, l0, b+520, b+540)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+540))
	if q == 0 {
		goto d
	}
	r = Fn65639(m, l1, 1, 511, b+4, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+516)) = r
	t = *I(p.Add(a, v(u(b))+540))
	w = Fn10785(m, l0, b+4, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		g = 7
		goto e
	}
d:
	g = n
e:
	m.G0 = b + 544
	return g
c:
	if base.F64_lt(l1, d(-1e+18)) != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
		*J(p.Add(a, u(c))) = -1000000000000000000
		goto a
	}
	if base.F64_gt(l1, d(0)) != 0 {
		goto f
	}
	h = base.F64_ceil(l1)
g:
	k = base.I64_trunc_sat_f64_s(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = k
	e = base.I64_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(base.F64_sub(l1, base.F64_convert_i64_s(k)), d(1e+09))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	if e < 1000000000 {
		goto h
	}
	*J(p.Add(a, v(u(c))+8)) = 999999999
	goto a
f:
	h = base.F64_floor(l1)
	goto g
h:
	if -1000000000 < e {
		goto i
	}
	*J(p.Add(a, v(u(c))+8)) = -999999999
i:
	goto a
b:
	return 0
}
func Fn10972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, j, k, l, n, d, e, o, q, r, s, t i
	var w i
	_ = t
	f = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4)))
	if c != 0 {
		goto c
	}
	d = f
	e = 9767320
a:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 308, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn28815(m, 30, e, d, r, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return l1
c:
	switch g + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
	default:
		d = f
		e = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = n
	e = c
	goto a
f:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	d = k | l<<16
	e = c
	goto a
e:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	d = j
	e = c
	goto a
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = h
	e = c
	goto a
b:
	return 0
}
func Fn10982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, e, n, o, c, q, r, s, t, w, x, g, b, y, z, A i
	var d, C, D, h, E, j, k, l, F, G, J, K i
	f = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	c = o + f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch q + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		g = f
	}
g:
	b = g
a:
	if b != 0 {
		goto h
	}
	d = 9767320
i:
	C = *I(p.Add(a, v(u(e))+108))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	h = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, e, d, d+b, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+144))
	if u(h) < u(b) {
		goto j
	}
	k = b
k:
	if n == 1 {
		goto l
	}
	l = 128
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	J = m.T0[G].(func(*base.Module, i, i, i, i, i, i, i) i)(m, j, l1, l2, l2, d, k, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return J
h:
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+156))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 4)))
	d = A
	goto i
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = x
	goto g
e:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	b = t | w<<16
	goto a
d:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	b = s
	goto a
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	b = r
	goto a
b:
	return 0
j:
	k = h
	goto k
l:
	l = 0
	goto m
}
func Fn11054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 172, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != k {
		b = c
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 308, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 308, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if q != w {
		b = c
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = base.B2i32(A == E)
b:
	return b
a:
	return 0
}
func Fn11138(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, g, h, d, e, j, k i
	a = Fn9478(m, l1)
	c = m.M
	if 2147483640 <= u(a) {
		goto c
	}
	if u(a) < 11 {
		goto d
	}
	f = a | 7
	g = Fn11139(m, l0, f+1, 0)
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
	Fn11140(m)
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
func Fn11189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, b, d, k i
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(f-c) < 152 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 152
	b = c
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9766920
	d = 4
	base.MemoryCopy(m, b+d, l0+d, i(140))
	*I(p.Add(a, u(b))) = 9770604
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4))) = k
c:
	return b
a:
	g = Fn52150(m, l1, 152)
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
func Fn11350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, c, e, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(g-d) < 152 {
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
	*I(p.Add(a, u(c))) = 9768132
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(l)
c:
	return c
a:
	h = Fn52150(m, l1, 152)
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
func Fn11360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, c, e, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(g-d) < 152 {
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
	*I(p.Add(a, u(c))) = 9768564
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(l)
c:
	return c
a:
	h = Fn52150(m, l1, 152)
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
func Fn11371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, c, e, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(g-d) < 152 {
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
	*I(p.Add(a, u(c))) = 9776840
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(l)
c:
	return c
a:
	h = Fn52150(m, l1, 152)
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
func Fn11377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, c, e, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(g-d) < 152 {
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
	*I(p.Add(a, u(c))) = 9772564
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(l)
c:
	return c
a:
	h = Fn52150(m, l1, 152)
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
func Fn11389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, c, e, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(g-d) < 152 {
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
	*I(p.Add(a, u(c))) = 9777268
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(l)
c:
	return c
a:
	h = Fn52150(m, l1, 152)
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
func Fn11397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, c, e, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(g-d) < 152 {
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
	*I(p.Add(a, u(c))) = 9773040
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(l)
c:
	return c
a:
	h = Fn52150(m, l1, 152)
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
func Fn11407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, c, e, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(g-d) < 152 {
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
	*I(p.Add(a, u(c))) = 9777688
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(l)
c:
	return c
a:
	h = Fn52150(m, l1, 152)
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
func Fn11435(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		g = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		j = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+216)) = e
		*B(p.Add(a, v(u(l0))+220)) = b(e)
		l = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+204)) = 0
	}
	return
}
func Fn11514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, c, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z i
	var b j
	_, _, _, _, _ = h, l, s, w, y
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 664, 4)))
	c = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9478(m, c)
	a = m.M
	h = Fn28764(m, l2, c, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9813(m, l2, 40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o == 0 {
		goto c
	}
	Fn12017(m, l0, l1, l2, 0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	y = Fn9813(m, l2, 41)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
c:
	b = j(*B(p.Add(a, v(u(l0))+104)))
	if b == 0 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(l0))+107)))
	if r != 1 {
		goto d
	}
	s = Fn28765(m, l2, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	w = Fn28766(m, l2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11522(m *base.Module, l0 int32) int64 {
	b := m.M
	var f, a, g, h, k, l, n, o, q, r, s, t, w i
	var x, c, d, e j
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 232, 4)))
	k = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, a+8, 1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if k != 0 {
		e = 0
	} else {
		n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
		o = *I(p.Add(b, v(u(a))+20))
		q = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
		r = *I(p.Add(b, v(u(a))+8))
		s = *I(p.Add(b, v(u(a))+12))
		t = *I(p.Add(b, v(u(a))+16))
		x = j(*U(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))))
		c = base.I64_extend_i32_u(n<<6|o<<12|q)<<24 | base.I64_extend_i32_u((r*13+s)<<5|t)<<41 + x
		w = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 1))))
		if w != 0 {
			d = 0 - c
		} else {
			d = c
		}
		e = d
	}
	m.G0 = a + 48
	return e
}
func Fn11584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, c, h, j, k, l, n, o, f, q, r, s, t, w, x i
	var d i
	e = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 732, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(n) < 37 {
		goto d
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(o)
c:
	r = *I(p.Add(a, u(l1)))
	s = i(*B(p.Add(a, v(u(l0))+104)))
	t = Fn65687(m, c, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = t
	x = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l1))+8)) = x
	d = l1
b:
	m.G0 = c + 16
	return d
a:
	return 0
d:
	f = Fn28750(m, l1, 36)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	if f != 0 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn11652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, n, o, d, q, f, r, s, g, t, c, h, w, x, k i
	var y, z, A i
	var C j
	_, _ = w, x
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 236, 4)))
	d = m.T0[o].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
	} else {
		f = i(*B(p.Add(a, v(u(l0))+104)))
		r = m.G1
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
		C = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 1432, 8)))
		g = 0
		t = m.G0
		c = t - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		h = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 14721184, 4)))
		if base.I32_wrap_i64(j(v(C&4294967296)>>32)) == g {
			x = Fn65693(m, l1, h, c+12)
			a = m.M
		} else {
			w = Fn65695(m, l1, h, c+12)
			a = m.M
		}
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u((6-f)<<3)), 14720976, 4)))
		z = base.I32_rem_s(k, y)
		*I(p.Add(a, v(u(l1))+24)) = k - z
		m.G0 = c + 16
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
		if A == 2 {
		} else {
			*I(p.Add(a, v(u(l1))+32)) = 2
			*I(p.Add(a, v(u(l1))+8)) = 0
			*J(p.Add(a, u(l1))) = 0
		}
	}
	return d
}
func Fn12007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, b, g, c, l, d, h, n, o, j, q, e i
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(l2) < u(g) {
		goto b
	}
	c = g
c:
	if u(c) <= u(l1) {
		e = f
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+116))
	d = l + l1<<2
	h = c - l1
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 98, 1))))
	if o == 243 {
		goto e
	}
	j = h + -1
	if j == 0 {
		e = f
		goto a
	}
	d = d + 4
	h = j
	goto d
a:
	m.G0 = b + 16
	return e
b:
	c = l2
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 1016608
	Fn52178(m, 3994, 0, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = 1
		goto a
	}
	return 0
}
func Fn12014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, g, l, c, d, n, e, o, f i
	var h j
	k = m.G0
	b = k - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if g != 0 {
		goto b
	}
	f = 0
a:
	m.G0 = b + 16
	return f
b:
	l = *I(p.Add(a, v(u(l0))+116))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = l
	d = g<<2 + -4
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, u(b))) = h
	e = Fn13113(m, n, l1, b, l3, c, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if e != 0 {
		f = e
		goto a
	}
	if d != 0 {
		c = c + 4
		d = d + -4
		goto c
	}
	f = e
	goto a
d:
	return 0
}
func Fn12047(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, j, d, k, l, n, o, q, r, e, f, s, t, w i
	var x i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = d
	switch d {
	case 0, 1:
		goto b
	case 2:
		goto c
	default:
	case 4:
		goto d
	}
e:
	return
a:
	return
d:
	s = 246
	*B(p.Add(a, v(u(l0))+98)) = b(s)
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(x)
	goto e
b:
	*I(p.Add(a, v(u(l0))+160)) = 1
	r = 5
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	e = i(*B(p.Add(a, v(u(l0))+104)))
	if e == 31 {
		goto f
	}
	f = e + 17
g:
	*I(p.Add(a, v(u(l0))+80)) = f
	return
c:
	l = 8
	*B(p.Add(a, v(u(l0))+98)) = b(l)
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(q)
	return
f:
	f = 23
	goto g
}
func Fn13366(m *base.Module, l0 int32) {
	a := m.M
	var k, l, c, d, n, e, f, g, b, o, q, r, s, t, w, h i
	var j, x, y, z i
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))))
	if k != 1 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+152))
	if c != 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+156))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	g = n
	b = d
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 256, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, b, q-r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+156))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 128, 4)))
	*I(p.Add(a, v(u(l0))+216)) = y
	Fn28159(m, j, h, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	return
c:
	e = *I(p.Add(a, v(u(l0))+156))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = f
	g = f
	b = e
	goto d
b:
	return
}
func Fn13397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, k, l, n, o, q, r, s, t, b i
	var w j
	_ = s
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if d != 0 {
		goto d
	}
	c = 0
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 672, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		b = c
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+106)))
	if k&1 == 0 {
		goto c
	}
	b = c
a:
	return b
c:
	n = i(*B(p.Add(a, v(u(l0))+107)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1752, 4)))
	s = Fn28753(m, l1, w, n&1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = l1
	goto a
d:
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		b = 0
		goto a
	}
	goto c
b:
	return 0
}
func Fn13904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 2 {
		goto c
	}
	g = *I(p.Add(a, u(l2)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 672, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 54 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 1
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 2 {
		b = l2
		goto b
	}
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 672, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 54 {
		b = l2
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	b = y
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 2
	b = 0
	goto b
a:
	return
}
func Fn14978(m *base.Module, l0 int32) {
	a := m.M
	var f, t, w, x, d, y, z, A, C, D, E j
	var e, F, g, k, l, G, c, n, o, q, r, s, K i
	base.MemoryFill(m, l0+16, i(0), i(393))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = f
	e = 0
	*I(p.Add(a, v(u(l0))+540)) = e
	*H(p.Add(a, v(u(l0))+524)) = h(e)
	*I(p.Add(a, v(u(l0))+520)) = e
	*I(p.Add(a, v(u(l0))+516)) = l0 + 520
	*H(p.Add(a, v(u(l0))+512)) = h(e)
	*I(p.Add(a, v(u(l0))+508)) = e
	*I(p.Add(a, v(u(l0))+504)) = l0 + 508
	*I(p.Add(a, v(u(l0))+500)) = e
	F = m.G0
	g = F - 32
	k = g + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = f
	l = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = f
	t = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+412)), 0, 8))) = t
	w = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+420)), 0, 8))) = w
	x = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+428)), 0, 8))) = x
	G = m.G0
	c = G - 48
	n = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = d
	o = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = d
	q = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	r = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = d
	s = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	y = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+436)), 0, 8))) = y
	z = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+444)), 0, 8))) = z
	A = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+452)), 0, 8))) = A
	C = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+460)), 0, 8))) = C
	D = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+468)), 0, 8))) = D
	E = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+476)), 0, 8))) = E
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+492)), 0, 1))) = b(K)
	*J(p.Add(a, v(u(l0))+484)) = 0
	return
}
func Fn15037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, w, c, d, e, k, l, x, j, f, n, o, q, y, z, A i
	var C, r, s, g, D, E, F, G i
	t = l1
	w = m.G0
	c = w - 432
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
	d = c + 20
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(t)
	e = 0
a:
	k = d + e
	if e == 192 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(l)
	if l != 0 {
		e = e + 1
		goto a
	}
c:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	j = 0
	f = e + 8
d:
	n = d + f
	if j == 192 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		j = j + q
		f = f + q
		goto d
	}
f:
	z = f + -5
	*H(p.Add(a, u(d))) = h(z)
	A = i(*H(p.Add(a, v(u(d))+2)))
	C = f - A + -8
	*H(p.Add(a, v(u(d))+4)) = h(C)
	*I(p.Add(a, v(u(c))+420)) = 4414
	*I(p.Add(a, v(u(c))+416)) = 512374
	r = 0
	*I(p.Add(a, v(u(c))+16)) = r
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = l4
	s = c + 424
	g = l0 + 84
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if D == r {
		goto g
	}
	E = *I(p.Add(a, v(u(g))+32))
	F = *I(p.Add(a, v(u(g))+24))
	if u(F) <= u(E) {
		goto h
	}
g:
	Fn15006(m, s, g, c)
	a = m.M
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4)))
	m.G0 = c + 432
	return base.B2i32(G != 0)
b:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(x)
	goto c
e:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(y)
	goto f
h:
	Fn15007(m, s, g, c)
	a = m.M
	goto i
}
func Fn15090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, z, A, B, n, e, c, o, g, C, q, D, h, r i
	var E, f, d, s, k, F, t, G, l, w, H i
	var K, L, N j
	x = m.G0
	b = x - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	Fn15091(m, l3, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = K
	L = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(b))) = L
	z = Fn15081(m, l0, l1, l2, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = b + 16
	f = *I(p.Add(a, u(b)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == s {
		l = d
		w = f
		goto c
	}
	k = s + -40
d:
	F = Fn15513(m, k)
	a = m.M
	if d != F {
		k = k + -40
		goto d
	}
	t = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	l = G
	w = t
c:
	*I(p.Add(a, v(u(f))+4)) = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn9018(m, l, H-l)
	a = m.M
b:
	m.G0 = b + 32
	return z
a:
	B = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 16
	n = b + 28
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == o {
		h = c
		r = e
		goto f
	}
	g = o + -40
g:
	C = Fn15513(m, g)
	a = m.M
	if c != C {
		g = g + -40
		goto g
	}
	q = *I(p.Add(a, u(n)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	h = D
	r = q
f:
	*I(p.Add(a, v(u(e))+4)) = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn9018(m, h, E-h)
	a = m.M
e:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return 0
}
func Fn15132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, g, q, e, b, r, s, h, j, t, k, l, w, x, n i
	var f, c i
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if g == d {
		e = d
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = q
c:
	if l1 == 0 {
		c = d
		goto a
	}
	if l1 == e {
		c = d
		goto a
	}
	b = l1
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+156))
	if s != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(b))+100))
	if h == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if j == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 332, 4)))
	if t != 0 {
		goto e
	}
b:
	k = 1
	l = 0
	w = Fn15133(m, l0, 131073, b, l, k, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if w != 0 {
		c = k
		goto a
	}
e:
	n = 0
	f = *I(p.Add(a, v(u(b))+4))
	if f == e {
		c = n
		goto a
	}
	if f != 0 {
		b = f
		goto d
	}
	c = n
a:
	return c
f:
	return 0
}
func Fn15421(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_, _ = h, k
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 9686584
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+36))
	g = *I(p.Add(a, v(u(l0))+44))
	Fn9018(m, f, g&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	h = Fn8423(m, l0+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn8075(m, l0+56)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return l0
	}
b:
	return 0
}
func Fn15774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k i
	var b, l j
	c = 0
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
	*I(p.Add(a, u(l0))) = 9969512
	b = 0
	*J(p.Add(a, v(u(l0))+4)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = b
	*I(p.Add(a, v(u(l0))+36)) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = c
	Fn15773(m, l0, l1, l2, l3, l4, l6)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		l = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = d
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(l0))+44))
			k = *I(p.Add(a, v(u(l0))+52))
			Fn9018(m, h, k&2147483647)
			a = m.M
		}
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(l)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn15977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, e, b, c, l, n, f, o, q, r, s, t, w, d i
	var g j
	_, _, _ = l, o, s
	h = m.G0
	Fn7968(m, l0, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = 1
b:
	return d
c:
	e = i(m.ExcTag)
	g = j(m.ExcVals[0])
	m.ExcPending = 0
	if e == 0 {
		goto d
	}
	m.ExcPending = 1
a:
	return 0
d:
	b = i(g)
	m.G0 = h
	c = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9969932
	*I(p.Add(a, u(c))) = 0
	l = Fn9026(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if f != 2 {
		goto e
	}
	o = Fn9042(m, b)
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
	d = 0
	goto b
e:
	if f != 1 {
		goto f
	}
	s = Fn9042(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	goto b
f:
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(g)
		m.ExcPending = 1
	}
	goto a
}
func Fn16158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, n, f, g, h, o, j, q, k, l, r, s, t, w i
	var x, y, z, A, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto c
	}
	b = d
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if g != 0 {
		goto e
	}
	h = 9359917
f:
	o = Fn9471(m, n, h)
	a = m.M
	if o != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if k != 0 {
		goto g
	}
	l = 9359917
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, j, q, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 1
	y = Fn16162(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
i:
	if c != 0 {
		b = c
		goto d
	}
c:
	return
a:
	A = *I(p.Add(a, u(b)))
	c = A
	goto i
e:
	h = g
	goto f
g:
	l = k
	goto h
b:
	return
}
func Fn16307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, c i
	var q, r, s, t j
	_ = l
	if l2 != 32 {
		c = 1
		goto a
	}
	if l1 == 0 {
		c = 1
		goto a
	}
	d = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if e&d == 0 {
		c = d
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+36))
	g = Fn2617(m, f, l0+4, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+40)) = b(base.B2i32(g != 0))
	k = *I(p.Add(a, v(u(l0))+36))
	l = Fn2604(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = s
	t = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = t
	o = i(*B(p.Add(a, v(u(l0))+40)))
	c = o ^ 1
a:
	return c & 1
b:
	return 0
}
func Fn16397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, g, h, l, n, o, e i
	var q j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9975824
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	d = l0 + 8
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < c {
		goto a
	}
	q = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = q
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = -1
	o = 1
	*B(p.Add(a, v(u(l0))+24)) = b(o)
	*I(p.Add(a, v(u(l0))+20)) = l2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 6944, 4)))
	if e == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = e
c:
	*I(p.Add(a, v(u(l2))+v(k[9]))) = l0
	return l0
a:
	h = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, d, h, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn16401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n, o, q, r i
	d = m.G0
	c = d - 32
	m.G0 = c
	if l2 != 1213 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if e&1 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = *I(p.Add(a, v(u(l0))+16))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = k
	*I(p.Add(a, u(c))) = h
	Fn52178(m, 1684, 0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(r)
a:
	m.G0 = c + 32
	return 0
b:
	n = *I(p.Add(a, v(u(l0))+20))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = o
	Fn52178(m, 3641, 0, c+16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto d
	}
c:
	return 0
}
func Fn16483(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, l, n, o, q, r, s, t, w, x, y i
	var e, z, A, C, D, E, F, f i
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	d = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		f = d
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(6288), 4)))))
	if l == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 1
b:
	return f
e:
	e = 0
	*B(p.Add(a, v(u(l0))+28)) = b(e)
	z = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, v(u(l0))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 56, 4)))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, v(u(l0))+24))
	Fn16211(m, z, C, D, E)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = e
		goto b
	}
a:
	return 0
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if q != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	t = *I(p.Add(a, v(u(l0))+20))
	w = *I(p.Add(a, v(u(l0))+24))
	x = Fn16217(m, s, t, w, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
f:
	goto e
}
func Fn16612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, l, e, b, n, f, g, h, o, q, r, c, s, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == d {
		goto a
	}
	if u(l1) <= u(d) {
		goto c
	}
	k = Fn16615(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if l1 == e {
		goto a
	}
	b = e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != n {
		c = b
		goto e
	}
	f = b << 1
	g = 20
	if u(g) < u(f) {
		goto f
	}
	h = g
g:
	o = Fn16615(m, l0, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto h
	}
	r = *I(p.Add(a, v(u(l0))+8))
	c = r
e:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	s = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+c<<3)), 0, 8))) = 0
h:
	j = *I(p.Add(a, v(u(l0))+8))
	if l1 != j {
		b = j
		goto d
	}
a:
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
f:
	h = f
	goto g
}
func Fn16634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, k, l, f, n, o, g, d, q, r, s, h, t i
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if l1 != 0 {
		f = l
	} else {
		f = e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	o = *I(p.Add(a, v(u(l0))+100))
	if l1 != 0 {
		g = c + 15
	} else {
		g = 0
	}
	d = Fn18650(m, k, f, l0+136, n, o, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if d == 0 {
	} else {
		r = *I(p.Add(a, v(u(l0))+108))
		*I(p.Add(a, v(u(l0))+108)) = r + 1
		s = *I(p.Add(a, v(u(l0))+116))
		h = *I(p.Add(a, v(u(l0))+120))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(h)>>7)&33554428)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(t+h&511<<3)), 4, 4))) = d
	}
	m.G0 = c + 16
	return base.B2i32(d == 0)
}
func Fn16642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, f, n, o, q, c, g, r, s, h, t, d, e, w, j i
	var x, y, z i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 0
	n = Fn27328(m, k, l, l1, l2, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 468, 4)))
	h = m.T0[s].(func(*base.Module, i, i, i) i)(m, c, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = d
	*B(p.Add(a, v(u(c))+177)) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
	return d
b:
	return 1
a:
	return 0
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	w = *I(p.Add(a, v(u(l0))+8))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i, i, i))(m, j, h, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, f, n, o, q, c, g, r, s, h, t, d, e, w, j i
	var x, y, z i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 0
	n = Fn27328(m, k, l, l1, l2, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 468, 4)))
	h = m.T0[s].(func(*base.Module, i, i, i) i)(m, c, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = d
	*B(p.Add(a, v(u(c))+177)) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
	return d
b:
	return 1
a:
	return 0
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	w = *I(p.Add(a, v(u(l0))+8))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	m.T0[y].(func(*base.Module, i, i, i))(m, j, h, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, d, k, l j
	var s, n, e, t, w, f, x, o, g, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = d
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		o = f
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = l
	g = 1
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	c = 0
	*I(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+112)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))) = b(c)
	*H(p.Add(a, v(u(l0))+208)) = h(c)
	*B(p.Add(a, v(u(l0))+198)) = b(g)
	*I(p.Add(a, v(u(l0))+180)) = c
	*B(p.Add(a, v(u(l0))+170)) = b(c)
	*H(p.Add(a, v(u(l0))+168)) = h(c)
	*I(p.Add(a, v(u(l0))+164)) = l2
	*I(p.Add(a, v(u(l0))+160)) = c
	*I(p.Add(a, u(l0))) = 9978124
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = l
	return l0
}
func Fn16912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, k, l, e, n, f, g, o, d i
	var q j
	h = m.G0
	c = h - 16
	m.G0 = c
	k = Fn16663(m, l0, l0, l0, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = 1
		goto b
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = q
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(e)
	n = *I(p.Add(a, v(u(l0))+212))
	if n != 2 {
		goto c
	}
	g = 800570
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	Fn52178(m, 1235, 0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	f = 0
	if e&1 == f {
		d = f
		goto b
	}
	g = 770291
	goto d
}
func Fn17580(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, g, z, h, A, B, c, k, e, l, n, o, C, d i
	var q, f, r, s, t, D i
	var w, E j
	x = m.G0
	b = x - 32
	m.G0 = b
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 1065353216
	Fn17588(m, b+8, 100)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = Fn17589(m, l0, l0, 0, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = 0
	Fn52178(m, 3157, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	d = b + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if q == 0 {
		goto c
	}
	f = q
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, f, 12)
	a = m.M
	if r != 0 {
		f = r
		goto d
	}
c:
	s = *I(p.Add(a, u(d)))
	t = 0
	*I(p.Add(a, u(d))) = t
	if s == t {
		goto e
	}
	D = *I(p.Add(a, v(u(d))+4))
	Fn9018(m, s, D<<2)
	a = m.M
e:
	m.G0 = b + 32
	return g
a:
	B = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if k == 0 {
		goto f
	}
	e = k
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9018(m, e, 12)
	a = m.M
	if l != 0 {
		e = l
		goto g
	}
f:
	n = *I(p.Add(a, u(c)))
	o = 0
	*I(p.Add(a, u(c))) = o
	if n == o {
		goto h
	}
	C = *I(p.Add(a, v(u(c))+4))
	Fn9018(m, n, C<<2)
	a = m.M
h:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return 0
}
func Fn17667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, h, d, e, k, l i
	var n, o, f, q j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 22, 2))))
	if c&1024 == 0 {
		goto b
	}
	n = *J(p.Add(a, u(l2)))
	o = j(*S(p.Add(a, v(u(l2))+21)))
	h = *I(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	d = c & 4096
	if d != 0 {
		goto c
	}
	e = h
d:
	*I(p.Add(a, v(u(b))+8)) = e
	if d != 0 {
		goto e
	}
	f = n
f:
	*J(p.Add(a, v(u(b))+16)) = f
	Fn17725(m, l0, l1, b+8, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
g:
	m.G0 = b + 32
	return
b:
	q = *J(p.Add(a, u(l2)))
	Fn17681(m, l0, l1, q, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
c:
	e = l2
	goto d
e:
	f = 21 - o
	goto f
a:
	return
}
func Fn17800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, q, b, r, e, c, d, f, s, g, h, k, l i
	var t, w j
	n = m.G0
	if l3 == 0 {
		goto a
	}
	Fn17805(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == l2 {
		l = e
		goto c
	}
	c = l1
	d = e
d:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
	f = 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 4))) = s
	g = 12
	h = d + g
	k = c + g
	if k != l2 {
		c = k
		d = h
		goto d
	}
	l = h
c:
	*I(p.Add(a, v(u(l0))+4)) = l
a:
	return
b:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, r-b)
	a = m.M
e:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return
}
func Fn18134(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var b, e, r, s, h, k, t, w, x, f, y, z, A, l i
	var B, c, g, n, o d
	var q j
	b = l0 + 376
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if e&512 == 0 {
		goto c
	}
	B = *D(p.Add(a, u(b)))
	c = B
a:
	g = base.F64_abs(base.F64_div(l2, c))
	n = base.F64_floor(base.F64_add(g, d(0.5)))
	o = base.F64_abs(base.F64_sub(n, g))
	h = base.F64_le(o, base.F64_mul(base.F64_add(g, n), d(2.220446049250313e-16))) | base.F64_lt(o, d(2.2250738585072014e-308))
	if h != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	m.T0[w].(func(*base.Module, i, d, i))(m, k, l2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	f = Fn17695(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))))
	if A&4096 != 0 {
		goto e
	}
	l = z
f:
	*I(p.Add(a, v(u(l1))+20)) = l
d:
	return h
c:
	if e&32 != 0 {
		r = *I(p.Add(a, u(b)))
		c = base.F64_convert_i32_s(r)
		goto a
	}
	if e&64 != 0 {
		s = *I(p.Add(a, u(b)))
		c = base.F64_convert_i32_u(s)
		goto a
	}
	q = *J(p.Add(a, u(b)))
	if e&128 != 0 {
		c = base.F64_convert_i64_s(q)
		goto a
	}
	c = base.F64_convert_i64_u(q)
	goto a
b:
	return 0
e:
	l = f
	goto f
}
func Fn18577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, c, e, j, k, l, f, n, o, q, r, s, g, t, w, d i
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if j == e {
		d = e
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if k != 0 {
		d = 0
		goto a
	}
	l = 1
	*B(p.Add(a, v(u(l0))+16)) = b(l)
	f = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 196, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l5
	Fn52178(m, 3676, 0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
d:
	w = 0
	*B(p.Add(a, v(u(l0))+16)) = b(w)
	d = 1
a:
	m.G0 = c + 16
	return d
c:
	g = 0
	Fn52178(m, 3677, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
b:
	return 0
}
func Fn18630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, d, g, c, k, l, n, o, e, q, r, s, t, h i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		d = j
		g = f << 2
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if l1 == 0 {
				r = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(r)
				s = i(*B(p.Add(a, v(u(c))+1689)))
				t = s & 223
				*B(p.Add(a, v(u(c))+1689)) = b(t)
			} else {
				k = 1
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
				l = i(*B(p.Add(a, v(u(c))+1689)))
				n = l | 32
				*B(p.Add(a, v(u(c))+1689)) = b(n)
				o = *I(p.Add(a, u(c)))
				e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 356, 4)))
				if e == 0 {
				} else {
					if e == 0 {
					} else {
						q = *I(p.Add(a, v(u(c))+236))
						base.MemoryFill(m, q, i(255), e)
					}
				}
			}
			h = g + -4
			if h != 0 {
				d = d + 4
				g = h
				continue
			}
			break
			break
		}
	}
	return
}
func Fn18827(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, q, e d
	var n, r, f, g, h, b, o, s, t, w, x, y, z, j, A, B i
	var c, k, C i
	_ = B
	l = d(0)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if n == 0 {
		e = l
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+76))
	f = n
	g = r
b:
	h = i(u(f) >> 1)
	b = g + h<<5
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	j = m.T0[z].(func(*base.Module, i, i, i, i, i) i)(m, o, s, t, w, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = base.B2i32(j < 0)
	if j < 0 {
		goto d
	}
	c = g
e:
	if j < 0 {
		goto f
	}
	k = h
g:
	if k != 0 {
		f = k
		g = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+76))
	if c == C {
		e = l
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	e = q
a:
	return e
c:
	return d(0)
d:
	c = b + 32
	goto e
f:
	k = f + (h ^ -1)
	goto g
}
func Fn19115(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, f, g, h, k, l, c, n, o, q, r, s, t, w, x i
	var y i
	var z j
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if d != 0 {
		goto a
	}
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 684, 4)))
	k = m.T0[h].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if n != 0 {
		goto a
	}
	o = 0
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	z = m.T0[r].(func(*base.Module, i) j)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return z
a:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 680, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(y)
		return 0
	}
b:
	return 0
}
func Fn19253(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, l, n, o, q, e, r, f, s, d, t, g, w i
	var x, y i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 468, 4)))
	e = m.T0[q].(func(*base.Module, i, i, i) i)(m, c, l, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+260)) = f
	*B(p.Add(a, v(u(c))+177)) = b(f)
	*I(p.Add(a, v(u(c))+288)) = 1
a:
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 1))) = b(s)
	return 0
c:
	d = 0
	*I(p.Add(a, v(u(c))+260)) = d
	*B(p.Add(a, v(u(c))+177)) = b(d)
	t = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	m.T0[x].(func(*base.Module, i, i, i))(m, g, e, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 1
	}
b:
	return 0
}
func Fn19337(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var b, o, c, q, f, r, g, d, h, j, s, t, k, l, w, x i
	var y, z, n, e i
	_ = q
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	q = base.B2i32(c < b)
	if c < b {
		goto b
	}
	f = c
c:
	if f == 0 {
		e = b
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+8))
	if c < b {
		goto d
	}
	g = l1 + 8
e:
	d = g
	h = f * 40
f:
	j = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, v(u(l1))+12))
	k = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto g
	}
	l = k
h:
	w = Fn10167(m, s, l0, l2, d, base.B2i32(1 < u(l)), l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	if w != 0 {
		e = j
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if z == 3 {
		e = j
		goto a
	}
	n = h + -40
	if n != 0 {
		d = d + 40
		h = n
		goto f
	}
	e = 0
a:
	return e
b:
	f = o
	goto c
d:
	g = r
	goto e
g:
	l = t
	goto h
i:
	return 0
}
func Fn19376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, k, l, n, c, e, o, q, r, s, t, d, f, w i
	var x, y, z i
	var A j
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn20137(m, b+4, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn20138(m, l0, l1, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+4))
	f = 0
	*I(p.Add(a, v(u(b))+4)) = f
	if d == f {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+8)), 4, 1))))
	if w != 1 {
		goto g
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < x {
		goto b
	}
	y = *I(p.Add(a, v(u(d))+8))
	z = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, y, z&2147483647)
	a = m.M
b:
	Fn9018(m, d, 24)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	return
f:
	n = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = 0
	*I(p.Add(a, v(u(b))+4)) = e
	if c == e {
		goto d
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+8)), 4, 1))))
	if o != 1 {
		goto h
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < q {
		goto e
	}
	r = *I(p.Add(a, v(u(c))+8))
	s = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, r, s&2147483647)
	a = m.M
e:
	Fn9018(m, c, 24)
	a = m.M
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto c
h:
	if c == 0 {
		goto d
	}
	goto e
g:
	if d == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, c, g, k j
	var s, l, e, t, w, f, x, n, d, o, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = e
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	d = 1
	*I(p.Add(a, v(u(l0))+136)) = d
	*B(p.Add(a, v(u(l0))+132)) = b(d)
	*I(p.Add(a, v(u(l0))+128)) = d
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	o = 10
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+80)) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))) = b(d)
	*I(p.Add(a, u(l0))) = 9821384
	y = 256
	*H(p.Add(a, v(u(l0))+104)) = h(y)
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn19444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, r, s, t, k, w, x, e, y, c, l, g, z, n, h i
	var f, A, o j
	q = m.G0
	d = q - 32
	m.G0 = d
	if l3 == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if r == s {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	k = 0
	Fn52178(m, 1582, k, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = k
c:
	m.G0 = d + 32
	return h
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	l = 1
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	g = 0
	*I(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	A = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	o = A * 21
	if base.I32_wrap_i64(j(v(o)>>32)) != 0 {
		goto d
	}
	n = base.I32_wrap_i64(o)
e:
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9833532
	h = e
	goto c
b:
	return 0
d:
	n = -1
	goto e
}
func Fn19495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, r, s, t, k, w, x, e, y, c, l, g, z, n, h i
	var f, A, o j
	q = m.G0
	d = q - 32
	m.G0 = d
	if l3 == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if r == s {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	k = 0
	Fn52178(m, 1582, k, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = k
c:
	m.G0 = d + 32
	return h
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	l = 1
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	g = 0
	*I(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	A = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	o = A * 21
	if base.I32_wrap_i64(j(v(o)>>32)) != 0 {
		goto d
	}
	n = base.I32_wrap_i64(o)
e:
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9908416
	h = e
	goto c
b:
	return 0
d:
	n = -1
	goto e
}
func Fn19711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, r, s, t, k, w, x, e, y, c, l, g, z, n, h i
	var f, A, o j
	q = m.G0
	d = q - 32
	m.G0 = d
	if l3 == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if r == s {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	k = 0
	Fn52178(m, 1582, k, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = k
c:
	m.G0 = d + 32
	return h
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	l = 1
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	g = 0
	*I(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	A = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	o = A * 21
	if base.I32_wrap_i64(j(v(o)>>32)) != 0 {
		goto d
	}
	n = base.I32_wrap_i64(o)
e:
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9875264
	h = e
	goto c
b:
	return 0
d:
	n = -1
	goto e
}
func Fn20000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, r, s, t, k, w, x, e, y, c, l, g, z, n, h i
	var f, A, o j
	q = m.G0
	d = q - 32
	m.G0 = d
	if l3 == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if r == s {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	k = 0
	Fn52178(m, 1582, k, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = k
c:
	m.G0 = d + 32
	return h
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	l = 1
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	g = 0
	*I(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	A = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	o = A * 21
	if base.I32_wrap_i64(j(v(o)>>32)) != 0 {
		goto d
	}
	n = base.I32_wrap_i64(o)
e:
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9909192
	h = e
	goto c
b:
	return 0
d:
	n = -1
	goto e
}
func Fn20275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, g, r, e, s, k, t, l, w, f, x, y, z i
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
	x = 31
	*B(p.Add(a, v(u(l0))+104)) = b(x)
	y = 5
	*B(p.Add(a, v(u(l0))+98)) = b(y)
	*I(p.Add(a, u(l0))) = 9831892
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(z)
	return l0
}
func Fn20295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, e, g, x, k, f, y, l, n, d, z, o, q, c, r, h i
	var A, C, D i
	var s, E, t j
	w = m.G0
	e = w - 16
	m.G0 = e
	g = Fn9798(m, 168)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = Fn9798(m, 128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	l = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l
	*I(p.Add(a, v(u(e))+8)) = 1089314
	n = 8
	s = 0
	d = Fn12990(m, f)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = s
	*I(p.Add(a, u(d))) = 9948728
	*B(p.Add(a, v(u(d))+98)) = b(n)
	*I(p.Add(a, v(u(d))+80)) = l
	z = i(*B(p.Add(a, v(u(d))+107)))
	if z&1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(d))+80)) = 2
d:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 8)))
	o = 1
	*B(p.Add(a, v(u(d))+103)) = b(o)
	*B(p.Add(a, v(u(d))+64)) = b(o)
	*J(p.Add(a, v(u(d))+56)) = E
	*I(p.Add(a, u(d))) = 10115432
c:
	q = 0
	c = Fn12990(m, g)
	a = m.M
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = t
	*B(p.Add(a, v(u(c))+111)) = b(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = t
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(r)
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = q
	*I(p.Add(a, v(u(c))+124)) = f
	*I(p.Add(a, v(u(c))+120)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = h
	*I(p.Add(a, u(c))) = 9832664
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	C = r | A
	*B(p.Add(a, v(u(c))+111)) = b(C)
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 1))) = b(D)
	*I(p.Add(a, u(c))) = 9854852
b:
	m.G0 = e + 16
	return g
a:
	return 0
}
func Fn20321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, q, f, r, e, s, g, t, k, w, x, y, z, A, l i
	var C i
	var c, n, D j
	d = 0
	o = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	q = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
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
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	t = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = w
	*I(p.Add(a, v(u(k))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	x = 8
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	*I(p.Add(a, u(l0))) = 9948728
	Fn13154(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		z = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = o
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
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn20322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, q, r, f, s, e, t, g, w, k, x, y, z, A, l, C i
	var c, n, o, D j
	d = 0
	q = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	r = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if t&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	w = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, v(u(k))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = o
	*I(p.Add(a, u(l0))) = 9950068
	Fn13286(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		z = i(m.ExcTag)
		D = j(m.ExcVals[0])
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
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn20410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, g, l, c, d, n, e, o, f i
	var h j
	k = m.G0
	b = k - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if g != 0 {
		goto b
	}
	f = 0
a:
	m.G0 = b + 16
	return f
b:
	l = *I(p.Add(a, v(u(l0))+112))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = l
	d = g<<2 + -4
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, u(b))) = h
	e = Fn13113(m, n, l1, b, l3, c, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if e != 0 {
		f = e
		goto a
	}
	if d != 0 {
		c = c + 4
		d = d + -4
		goto c
	}
	f = e
	goto a
d:
	return 0
}
func Fn20545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, W, e, O, X, h, Y, d, Z, P, t, c, f, j, k, l i
	var n, Q, w, x, y, R, z, aa, A, C, D, o, E, F, G, S i
	var H, ab, J, K, q, T, L, r, s, N, ac, ad, ae, U, V i
	_, _, _ = Y, aa, ab
	g = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	O = e + 4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	Y = base.B2i32(h < g)
	if h < g {
		goto b
	}
	d = l1 + 8
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h < g {
		goto d
	}
	P = h
e:
	t = d + P<<2
	if t != d {
		goto f
	}
	r = d
	s = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = s
	*I(p.Add(a, u(O))) = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if N != ac {
		U = g
		V = N
		goto g
	}
	ad = Fn20547(m, l1, N, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto h
	}
	U = 1
	V = ad
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(U)
	*I(p.Add(a, u(l0))) = V
	m.G0 = e + 16
	return
b:
	d = X
	goto c
d:
	P = Z
	goto e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = d
	j = t
	k = (t - d) >> 2
i:
	l = i(u(k) >> 1)
	n = f + l<<2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if u(c) <= u(Q) {
		goto j
	}
	q = n + 4
	T = j
	L = k + (l ^ -1)
k:
	if L != 0 {
		f = q
		j = T
		k = L
		goto i
	}
	r = q
	s = q
	goto a
j:
	if !(u(Q) <= u(c)) {
		q = f
		T = n
		L = l
		goto k
	}
	if k == 1 {
		D = f
		goto l
	}
	w = f
	x = l
m:
	y = i(u(x) >> 1)
	R = w + y<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aa = base.B2i32(u(z) < u(c))
	if u(z) < u(c) {
		goto n
	}
	A = w
o:
	if u(z) < u(c) {
		goto p
	}
	C = y
q:
	if C != 0 {
		w = A
		x = C
		goto m
	}
	D = A
l:
	o = n + 4
	if j == o {
		r = D
		s = o
		goto a
	}
	E = o
	F = (j - o) >> 2
r:
	G = i(u(F) >> 1)
	S = E + G<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ab = base.B2i32(u(c) < u(H))
	if u(c) < u(H) {
		goto s
	}
	J = S + 4
t:
	if u(c) < u(H) {
		goto u
	}
	K = F + (G ^ -1)
v:
	if K != 0 {
		E = J
		F = K
		goto r
	}
	r = D
	s = J
	goto a
n:
	A = R + 4
	goto o
p:
	C = x + (y ^ -1)
	goto q
s:
	J = E
	goto t
u:
	K = G
	goto v
h:
	return
}
func Fn20552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, W, e, O, X, h, Y, d, Z, P, t, c, f, j, k, l i
	var n, Q, w, x, y, R, z, aa, A, C, D, o, E, F, G, S i
	var H, ab, J, K, q, T, L, r, s, N, ac, ad, ae, U, V i
	_, _, _ = Y, aa, ab
	g = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	O = e + 4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	Y = base.B2i32(h < g)
	if h < g {
		goto b
	}
	d = l1 + 8
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h < g {
		goto d
	}
	P = h
e:
	t = d + P<<2
	if t != d {
		goto f
	}
	r = d
	s = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = s
	*I(p.Add(a, u(O))) = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if N != ac {
		U = g
		V = N
		goto g
	}
	ad = Fn20553(m, l1, N, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto h
	}
	U = 1
	V = ad
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(U)
	*I(p.Add(a, u(l0))) = V
	m.G0 = e + 16
	return
b:
	d = X
	goto c
d:
	P = Z
	goto e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = d
	j = t
	k = (t - d) >> 2
i:
	l = i(u(k) >> 1)
	n = f + l<<2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if u(c) <= u(Q) {
		goto j
	}
	q = n + 4
	T = j
	L = k + (l ^ -1)
k:
	if L != 0 {
		f = q
		j = T
		k = L
		goto i
	}
	r = q
	s = q
	goto a
j:
	if !(u(Q) <= u(c)) {
		q = f
		T = n
		L = l
		goto k
	}
	if k == 1 {
		D = f
		goto l
	}
	w = f
	x = l
m:
	y = i(u(x) >> 1)
	R = w + y<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aa = base.B2i32(u(z) < u(c))
	if u(z) < u(c) {
		goto n
	}
	A = w
o:
	if u(z) < u(c) {
		goto p
	}
	C = y
q:
	if C != 0 {
		w = A
		x = C
		goto m
	}
	D = A
l:
	o = n + 4
	if j == o {
		r = D
		s = o
		goto a
	}
	E = o
	F = (j - o) >> 2
r:
	G = i(u(F) >> 1)
	S = E + G<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ab = base.B2i32(u(c) < u(H))
	if u(c) < u(H) {
		goto s
	}
	J = S + 4
t:
	if u(c) < u(H) {
		goto u
	}
	K = F + (G ^ -1)
v:
	if K != 0 {
		E = J
		F = K
		goto r
	}
	r = D
	s = J
	goto a
n:
	A = R + 4
	goto o
p:
	C = x + (y ^ -1)
	goto q
s:
	J = E
	goto t
u:
	K = G
	goto v
h:
	return
}
func Fn20696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, n, o, h, b, j, k, q, l, e, r, c i
	d = 0
	if l1&-3 == 8 {
		c = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, v(u(l0))+20))
	if f-g == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+16))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = f
d:
	b = h + -1
	j = 25
	k = base.I32_div_u_s(b, j)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<2+k<<2)), 0, 4)))
	l = q + (b-k*j)*40
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if 10 < u(e) {
		goto a
	}
	if e == 3 {
		goto e
	}
	if i(1)<<(uint(e)%32)&1968 == 0 {
		goto a
	}
	c = d
b:
	return c
c:
	c = 1
	goto b
a:
	if g != b {
		h = b
		goto d
	}
	goto c
e:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 1))))
	if r != 0 {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn20726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, j, k, l, n, e, o, q, f, r, s, t, w i
	var c i
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = Fn16390(m, h, 20000, b+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1108, 4)))
	if e == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = Fn23435(m, e, o, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = s
	Fn52178(m, 1327, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = w
	c = 0
	goto b
}
func Fn20823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, r, s, t, w, d, e i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 228, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if n == 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*J(p.Add(a, u(b))) = f
	o = Fn25571(m, c, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = 0
		goto c
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	t = Fn51967(m, l0+4, l1, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	d = 0
e:
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	d = l0 + 40
	goto e
}
func Fn20838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, r, s, t, w, d, e i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 228, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if n == 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*J(p.Add(a, u(b))) = f
	o = Fn25571(m, c, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = 0
		goto c
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	t = Fn51961(m, l0+4, l1, r, s, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	d = 0
e:
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	d = l0 + 40
	goto e
}
func Fn21517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, k, l, d, e, n, o, c, q, f i
	g = 9359917
	if l1 == 0 {
		f = g
		goto a
	}
	if l2 == 0 {
		f = g
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-1)), 0, 1))))
	if h != 0 {
		goto c
	}
	j = Fn52157(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return j
a:
	return f
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	e = l2&-8 + 8
	if u(l-d) < u(e) {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = d + e
	c = d
e:
	if c != 0 {
		goto f
	}
	return 0
b:
	return 0
d:
	n = Fn52150(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
	goto e
f:
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, c, l1, l2)
g:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+l2)), 0, 1))) = b(q)
	f = c
	goto a
}
func Fn22446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, l j
	var d, n, x, y, f, e, o, g, z, q, A, r, s, C, D, c i
	var h, E, t, F i
	_ = C
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if w != 0 {
		goto c
	}
	d = 1329
	n = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	f = n
	e = -40
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[10]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 4)))
	if d < g {
		goto a
	}
	if o+g <= d {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	q = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+(d-g)<<(uint(q)%32)+f<<(uint(q)%32))), 0, 4)))
	s = A
e:
	C = Fn24115(m, l1, d, n, 1, s, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	E = base.B2i32(h == 3)
	if h == 3 {
		goto b
	}
	l = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(l1))+v(k[12]))) = l
	if u(h+-3) < 2 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 616, 8))) = 0
	*J(p.Add(a, v(u(c))+608)) = l
	t = 0
	*I(p.Add(a, v(u(c))+588)) = t
	*B(p.Add(a, v(u(c))+76)) = b(t)
	*I(p.Add(a, v(u(c))+72)) = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = F
b:
	return E
g:
	s = 433701
	goto e
a:
	r = e + 4
	if r != 0 {
		f = o + f
		e = r
		goto d
	}
	goto g
f:
	return 0
}
func Fn22511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, e, b, j, k, l, n, o, c, q, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != h {
		e = 4
		*I(p.Add(a, v(u(l0))+4)) = d + e
		b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 2))))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = k
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = l
		n = *I(p.Add(a, v(u(b))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = n
		o = i(*H(p.Add(a, v(u(b))+10)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = o
		c = i(*H(p.Add(a, v(u(b))+12)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = c
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
		*I(p.Add(a, v(u(l1))+24)) = q
		if c&8 != 0 {
			f = e
		} else {
			f = 3
		}
		*I(p.Add(a, v(u(l1))+28)) = f
		if c&4 != 0 {
			g = 3
		} else {
			g = i(u(c^-1)>>5) & 1
		}
		*I(p.Add(a, v(u(l1))+12)) = g
		return 0
	}
	return 1
}
func Fn22643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, n, g, o, h, q, r, s, t, c i
	var w, x, k, d, l j
	e = 0
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	k = w & x
	if k == 0 {
		c = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if f == 0 {
		c = e
		goto b
	}
	b = 0
	d = 0
d:
	if j(v(k)>>(uint(d)%64))&1 == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 4)))
	if g == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o+b)), 0, 4)))
	if h == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 1))))
	if r != t {
		goto a
	}
	return 1
b:
	return c
c:
	c = 0
	goto b
a:
	l = d + 1
	if base.I64_extend_i32_u(f) != l {
		b = b + 4
		d = l
		goto d
	}
	goto c
	goto c
}
func Fn22740(m *base.Module, l0 int32) {
	a := m.M
	var b, w, h, x, j, y, z, A, C, l, c, n, D, E, f, d i
	var o, g, F, q, G, r, s, H, J, K, e, L, N, t, O i
	_ = H
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if w != 1 {
		t = b
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6340, 4)))
	if h == 0 {
		e = b
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if x != 1 {
		e = b
		goto b
	}
	j = Fn24176(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 100, 4)))
	m.T0[A].(func(*base.Module, i))(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+76))
	c = 6119
	n = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1756, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 52, 4)))
	f = n
	d = -40
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[11]))), 0, 4)))
	if c < g {
		goto c
	}
	if o+g <= c {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+(c-g)<<(uint(q)%32)+f<<(uint(q)%32))), 0, 4)))
	s = G
g:
	H = Fn24115(m, l, c, n, 1, s, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+76))
	e = K
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8964, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 72, 4)))
	if N == 3 {
		goto h
	}
	t = e
e:
	Fn24166(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	return
a:
	return
d:
	s = 433701
	goto g
c:
	r = d + 4
	if r != 0 {
		f = o + f
		d = r
		goto f
	}
	goto d
	goto d
}
func Fn23165(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 10274716
	*I(p.Add(a, v(u(l0))+4)) = 10275044
	*I(p.Add(a, u(l0))) = 10274696
	b = l0 + -8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10274676
	c = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+36))
	Fn9058(m, d)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	e = Fn8423(m, l0+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn8075(m, l0+56)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		Fn9018(m, b, 148)
		a = m.M
		return
	}
b:
	return
}
func Fn23172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, e, f, l, d, n, j, o, k, g i
	c = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = *I(p.Add(a, v(u(l0))+24))
	if u(e) <= u(h) {
		f = h
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = e
	f = e
b:
	l = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, v(u(l0))+12))
	if u(d) <= u(l) {
		g = -1
		goto a
	}
	if c != -1 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+12)) = d + -1
	return 0
a:
	return g
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if n&16 != 0 {
		goto d
	}
	j = -1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	if o != c&255 {
		g = j
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+16)) = f
	k = d + -1
	*I(p.Add(a, v(u(l0))+12)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(c)
	g = c
	goto a
}
func Fn23210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, g, h, j, k, e, l, n, o, q, r, f, s, t, c, w i
	var x, y, z i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = *I(p.Add(a, u(l2)))
	j = Fn52155(m, g, h, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+252)) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4))) = e
	l = *I(p.Add(a, v(u(l1))+12))
	n = *I(p.Add(a, v(u(l2))+8))
	o = Fn52155(m, l, n, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+260)) = o
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 1))))
	*B(p.Add(a, v(u(l0))+248)) = b(r)
	f = *I(p.Add(a, v(u(l2))+20))
	if f != 0 {
		c = f
		goto b
	}
	Fn23200(m, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l2))+20))
	c = t
b:
	*I(p.Add(a, v(u(l0))+244)) = c
	w = *I(p.Add(a, v(u(l1))+12))
	x = *I(p.Add(a, v(u(l2))+16))
	y = Fn52157(m, w, x, c+1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*I(p.Add(a, v(u(l0))+240)) = y
		return
	}
a:
	return
}
func Fn23214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, o, c, e, q, r, g, s, t, w, x, y, h, k, z i
	var A, l, C, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1256, 4)))
	if f == 0 {
	} else {
		d = f
		for {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			c = o
			for {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4)))
				if e == -1 {
				} else {
					q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
					r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
					g = r + i(u(e)>>3)
					s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
					t = i(j(s) | j(i(1)<<(uint(e&7)%32)))
					*B(p.Add(a, u(g))) = b(t)
					w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))))
					if w != 0 {
					} else {
						x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
						y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
						h = *I(p.Add(a, v(u(c))+228))
						k = y + i(u(h)>>3)
						z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
						A = i(j(z) | j(i(1)<<(uint(h&7)%32)))
						*B(p.Add(a, u(k))) = b(A)
					}
				}
				l = *I(p.Add(a, v(u(c))+220))
				if l != 0 {
					c = l
					continue
				}
				break
				break
			}
			C = *I(p.Add(a, v(u(d))+4))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 224, 4)))
			if n != 0 {
				d = n
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, d, b, c, e, k, l, f, n, o, q, r, s, t, g i
	var w i
	Fn23467(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = *I(p.Add(a, v(u(l0))+112))
	if d < 0 {
		goto c
	}
	b = d
d:
	if b < 1 {
		goto b
	}
	c = b<<2 + -4
	e = b + 1
e:
	k = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, v(u(l0))+112))
	if l < 0 {
		goto f
	}
	f = l0 + 116
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if r <= s {
		goto b
	}
	Fn23467(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = e + -1
	if 1 < u(g) {
		c = c + -4
		e = g
		goto e
	}
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 628, 4))) = 0
	return
a:
	return
c:
	b = j
	goto d
f:
	f = k
	goto g
}
func Fn23918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, g, e, h, j, k, l, n, o, f, q, r, s, t i
	var w, x, y, z, A i
	_, _, _, _ = j, l, s, y
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1808, 4))) = d
	*I(p.Add(a, v(u(b))+220)) = d
	c = l0 + 3128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g&15 != 0 {
		goto c
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto d
	}
c:
	j = Fn9547(m, c, 0)
	a = m.M
d:
	k = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, u(l1))) = k
	l = Fn9550(m, c)
	a = m.M
	n = *I(p.Add(a, v(u(b))+1676))
	if n == 0 {
		goto b
	}
	o = i(*B(p.Add(a, v(u(b))+1704)))
	if o&1 != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 260, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, f, 45)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn28102(m, b, 65536)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(b))+4))
	y = Fn14819(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	Fn23923(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
}
func Fn24068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, l, g, n, o, q, r, e, b, s, t, h, j, k i
	_ = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = l
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	n = Fn24067(m, l0, d<<1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		goto g
	}
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+4))
	e = q
	b = r
e:
	s = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
i:
	t = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto j
	}
	h = l0 + 8
k:
	if b < 0 {
		goto l
	}
	j = b
m:
	k = 36
	base.MemoryCopy(m, h+j*k, l1, k)
g:
	return
a:
	d = f
	goto b
c:
	g = 15
	goto d
f:
	return
h:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto i
j:
	h = t
	goto k
l:
	j = e
	goto m
}
func Fn24272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, o, f, q, r, e, s, g, t, w, x, y, k, z i
	var A, C, c, l, D j
	d = 0
	n = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = A
	o = 12
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = C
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
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	t = 8
	*B(p.Add(a, v(u(l0))+98)) = b(t)
	*I(p.Add(a, u(l0))) = 9948728
	Fn13154(m, l0, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		x = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if y != 1 {
		} else {
			k = 0
			*I(p.Add(a, v(u(l0))+36)) = k
			*B(p.Add(a, v(u(l0))+40)) = b(k)
			z = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, z)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn24274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, o, q, f, r, s, e, t, g, w, x, y, k, z i
	var A, C, c, l, n, D j
	d = 0
	o = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = A
	q = 12
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = C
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
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = n
	*I(p.Add(a, u(l0))) = 9950068
	Fn13286(m, l0, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		x = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = o
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if y != 1 {
		} else {
			k = 0
			*I(p.Add(a, v(u(l0))+36)) = k
			*B(p.Add(a, v(u(l0))+40)) = b(k)
			z = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, z)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn24309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, f, d, g i
	var k, e j
	a = Fn12992(m, l0, l1)
	c = m.M
	k = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = k
	f = 1
	*I(p.Add(c, v(u(a))+136)) = f
	*B(p.Add(c, v(u(a))+132)) = b(f)
	*I(p.Add(c, v(u(a))+128)) = f
	d = 0
	*I(p.Add(c, v(u(a))+112)) = d
	*I(p.Add(c, v(u(a))+120)) = l2
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 210, 1))) = b(d)
	*H(p.Add(c, v(u(a))+208)) = h(d)
	*B(p.Add(c, v(u(a))+198)) = b(f)
	*I(p.Add(c, v(u(a))+180)) = d
	*B(p.Add(c, v(u(a))+170)) = b(d)
	*H(p.Add(c, v(u(a))+168)) = h(d)
	*I(p.Add(c, v(u(a))+164)) = l3
	*I(p.Add(c, v(u(a))+160)) = d
	*I(p.Add(c, u(a))) = 9978124
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = k
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 216, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 264, 8))) = e
	g = 0
	*B(p.Add(c, v(u(a))+256)) = b(g)
	*B(p.Add(c, v(u(a))+248)) = b(g)
	*I(p.Add(c, v(u(a))+244)) = g
	*I(p.Add(c, v(u(a))+240)) = 15060140
	*I(p.Add(c, v(u(a))+236)) = 1
	*I(p.Add(c, u(a))) = 9993792
	*J(p.Add(c, base.MemoryEA(m, v(u(a+224)), 0, 8))) = e
	*I(p.Add(c, v(u(a))+232)) = a + 256
	*J(p.Add(c, base.MemoryEA(m, v(u(a+272)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+280)), 0, 8))) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a+288)), 0, 1))) = b(g)
	return a
}
func Fn24310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, e, d, f i
	var k, l, g j
	a = Fn12992(m, l0, l1)
	c = m.M
	k = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = k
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
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = k
	l = -1
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 216, 8))) = l
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 264, 8))) = g
	f = 0
	*B(p.Add(c, v(u(a))+256)) = b(f)
	*B(p.Add(c, v(u(a))+248)) = b(f)
	*I(p.Add(c, v(u(a))+244)) = f
	*I(p.Add(c, v(u(a))+240)) = 15060140
	*I(p.Add(c, v(u(a))+236)) = 1
	*I(p.Add(c, u(a))) = 9994648
	*J(p.Add(c, base.MemoryEA(m, v(u(a+224)), 0, 8))) = l
	*I(p.Add(c, v(u(a))+232)) = a + 256
	*J(p.Add(c, base.MemoryEA(m, v(u(a+272)), 0, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+280)), 0, 8))) = g
	*B(p.Add(c, base.MemoryEA(m, v(u(a+288)), 0, 1))) = b(f)
	return a
}
func Fn24323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, f, g j
	var r, k, d, s, t, e, w, l, n, x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	r = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = q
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
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	x = 31
	*B(p.Add(a, v(u(l0))+104)) = b(x)
	y = 5
	*B(p.Add(a, v(u(l0))+98)) = b(y)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9843980
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = g
	return l0
}
func Fn24325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, l, e j
	var s, n, f, t, w, g, x, o, d, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = f
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		o = g
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = e
	d = 1
	*I(p.Add(a, v(u(l0))+136)) = d
	*B(p.Add(a, v(u(l0))+132)) = b(d)
	*I(p.Add(a, v(u(l0))+128)) = d
	k = 0
	*I(p.Add(a, v(u(l0))+112)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+172)) = k
	*I(p.Add(a, v(u(l0))+168)) = 15060140
	*J(p.Add(a, v(u(l0))+160)) = e
	*I(p.Add(a, v(u(l0))+120)) = l3
	*I(p.Add(a, v(u(l0))+52)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = l2
	*I(p.Add(a, u(l0))) = 9816708
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = e
	return l0
}
func Fn25185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, h, j, k, l, n, g, d, o, e, q, r, s, t, w i
	var b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	h = Fn20626(m, l1, l0, 22, 33554432)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		b = c
		goto a
	}
	k = Fn25544(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		b = c
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 1))))
	if n&1 != 0 {
		b = c
		goto a
	}
	g = l0
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 524, 4)))
	if d == 0 {
		goto d
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 1))))
	if o == 0 {
		g = d
		goto c
	}
	b = c
a:
	return b & 1
b:
	return 0
d:
	e = *I(p.Add(a, v(u(l0))+148))
	if e == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if 1 < u(q) {
		b = c
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if r != 0 {
		b = c
		goto a
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 428, 4)))
	if t != 0 {
		b = c
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 1))))
	b = w ^ 1
	goto a
}
func Fn25198(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, d, j, k, e, f, l, q, r, n, s, o i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(base.B2i32(c == g))
	h = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 148, 4)))
	if d == g {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if u(j) < u(c) {
		goto c
	}
	k = j
d:
	e = c
	f = c << 2
e:
	if k == e {
		goto a
	}
	l = e + 1
	*I(p.Add(a, v(u(l0))+4)) = l
	q = *I(p.Add(a, v(u(d))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 4)))
	if n == 0 {
		e = l
		f = f + 4
		goto e
	}
	o = n
f:
	return o
g:
	s = *I(p.Add(a, v(u(h))+100))
	o = s
	goto f
a:
	return 0
b:
	*I(p.Add(a, v(u(l0))+4)) = c + 1
	if c == 0 {
		goto g
	}
	goto a
c:
	k = c
	goto d
}
func Fn25497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, o, c, d, q, r, e, s, h, t, w, j, x, k, l i
	var f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = *I(p.Add(a, u(l1)))
	c = g
	d = o
b:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+1+q)), 0, 1))))
	if r&8 != 0 {
		goto c
	}
	e = c
d:
	s = *I(p.Add(a, v(u(l0))+36))
	h = *I(p.Add(a, u(l1)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+e+-1)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+t)), 1, 1))))
	if w&8 == 0 {
		goto a
	}
	j = e + -1
	*I(p.Add(a, v(u(l1))+4)) = j
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+j)), 0, 1))) = b(x)
	k = *I(p.Add(a, v(u(l1))+4))
	if k != 0 {
		e = k
		goto d
	}
a:
	return
c:
	l = d + 1
	*I(p.Add(a, u(l1))) = l
	f = c + -1
	*I(p.Add(a, v(u(l1))+4)) = f
	if f != 0 {
		c = f
		d = l
		goto b
	}
	goto a
	goto a
}
func Fn25555(m *base.Module, l0 int32) {
	a := m.M
	var h, b, j, c, k, d, l, e, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	if b == 0 {
	} else {
		j = *I(p.Add(a, v(u(l0))+8))
		if j == b {
		} else {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			k = *I(p.Add(a, v(u(l0))+12))
			d = b + 4
			if k != d {
			} else {
				*I(p.Add(a, v(u(l0))+12)) = c
			}
			l = *I(p.Add(a, v(u(l0))+16))
			if l != d {
			} else {
				*I(p.Add(a, v(u(l0))+16)) = c
			}
			e = l0 + 8
			f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
			if f == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = c
			}
			g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = d
			*I(p.Add(a, v(u(b))+4)) = g
			*I(p.Add(a, u(e))) = b
			*I(p.Add(a, v(u(b))+8)) = e
		}
	}
	return
}
func Fn25759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, b, q, c, e, r, s, f, t, g, w, x, h i
	var y, j, z, A d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 15 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if c != 0 {
		g = c
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 668, 4)))
	f = m.T0[s].(func(*base.Module, i) i)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
c:
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 488, 1))))
	if w != 0 {
		goto d
	}
	j = d(1)
e:
	z = Fn25736(m, g, j, math.Float64frombits(v(0x7ff0000000000000)))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_add(z, A)
b:
	return 0
a:
	return 0
d:
	j = y
	goto e
}
func Fn25800(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, h, n, E, o, c, q, F, G, r, s, H, t, e, J, w i
	var j, x, K, y, d, z, L, N, A, O, P, Q, B, k, C, R i
	var b, f, S, g, T, D, U i
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4))) = l
	h = l0 + 316
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if n == l {
	} else {
		E = *I(p.Add(a, v(u(h))+4))
		o = n
		c = E + 56
		for {
			q = c + 16
			F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			if F == 0 {
			} else {
				*I(p.Add(a, u(q))) = 0
			}
			G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if G == 0 {
			} else {
				*I(p.Add(a, u(c))) = 0
			}
			r = o + -1
			if r != 0 {
				o = r
				c = c + 80
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(h))+8)) = 0
	}
	s = *I(p.Add(a, v(u(l0))+308))
	if s == 0 {
	} else {
		H = *I(p.Add(a, v(u(l0))+304))
		t = s
		e = H + 36
		for {
			J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if J == 0 {
			} else {
				*I(p.Add(a, u(e))) = 0
			}
			w = t + -1
			if w != 0 {
				t = w
				e = e + 56
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(l0))+308)) = 0
	}
	j = l0 + 284
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if x == 0 {
	} else {
		K = *I(p.Add(a, v(u(j))+4))
		y = x
		d = K + 16
		for {
			z = d + 16
			L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
			if L == 0 {
			} else {
				*I(p.Add(a, u(z))) = 0
			}
			N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if N == 0 {
			} else {
				*I(p.Add(a, u(d))) = 0
			}
			A = y + -1
			if A != 0 {
				y = A
				d = d + 48
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(j))+8)) = 0
	}
	O = *I(p.Add(a, v(u(l0))+24))
	if O == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+24)) = 0
	}
	P = *I(p.Add(a, v(u(l0))+8))
	if P == 0 {
	} else {
		Q = *I(p.Add(a, v(u(l0))+8))
		if Q == 0 {
		} else {
			B = 0
			k = B
			C = B
			for {
				R = *I(p.Add(a, v(u(l0))+4))
				b = R + k
				f = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
				if f == 0 {
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = f
					S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
					Fn9018(m, f, S-f)
					a = m.M
				}
				g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if g == 0 {
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = g
					T = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, g, T-g)
					a = m.M
				}
				D = C + 1
				U = *I(p.Add(a, v(u(l0))+8))
				if u(D) < u(U) {
					k = k + 64
					C = D
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	return l0
}
func Fn25836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, q, g, c, r, h, j, k, s, t, l, d, n, w, x i
	var e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == f {
		goto a
	}
	if u(l1) <= u(f) {
		goto c
	}
	o = Fn25851(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if l1 == g {
		goto a
	}
	c = g
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != r {
		d = c
		goto e
	}
	h = c << 1
	j = 20
	if u(j) < u(h) {
		goto f
	}
	k = j
g:
	s = Fn25851(m, l0, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+8))
	if s != 0 {
		e = l
		goto h
	}
	d = l
e:
	n = d + 1
	*I(p.Add(a, v(u(l0))+8)) = n
	w = *I(p.Add(a, v(u(l0))+4))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+d)), 0, 1))) = b(x)
	e = n
h:
	if l1 != e {
		c = e
		goto d
	}
a:
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
f:
	k = h
	goto g
}
func Fn25903(m *base.Module, l0 int32) {
	a := m.M
	var o, b, d, q, c, e, f, r, s, t, g, w, x, h, y i
	var k, z, l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 100 {
		goto b
	}
	b = l0
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if d != 0 {
		goto d
	}
	n = 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = n
	w = *I(p.Add(a, v(u(b))+32))
	Fn25903(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+36))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if y != 100 {
		b = h
		goto c
	}
b:
	return
d:
	q = *I(p.Add(a, v(u(b))+60))
	c = q
	k = 0
	e = d << 2
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 188, 4)))
	z = m.T0[s].(func(*base.Module, i) j)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = z | k
	g = e + -4
	if g != 0 {
		c = c + 4
		k = l
		e = g
		goto f
	}
	n = l
	goto e
a:
	return
}
func Fn26012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, l, e, b, n, f, g, h, o, q, r, c, s, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == d {
		goto a
	}
	if u(l1) <= u(d) {
		goto c
	}
	k = Fn26023(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if l1 == e {
		goto a
	}
	b = e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != n {
		c = b
		goto e
	}
	f = b << 1
	g = 20
	if u(g) < u(f) {
		goto f
	}
	h = g
g:
	o = Fn26023(m, l0, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto h
	}
	r = *I(p.Add(a, v(u(l0))+8))
	c = r
e:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	s = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+c<<3)), 0, 8))) = 0
h:
	j = *I(p.Add(a, v(u(l0))+8))
	if l1 != j {
		b = j
		goto d
	}
a:
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
f:
	h = f
	goto g
}
func Fn26082(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, V, h, j, f, k, J, W, s, X, K, L, o, q, Y, C i
	var Z, N, e, aa, O, r, ab, d, ac, D, t, c, w, ad, l, P i
	var Q, ae, n, R, x, af, E, S, y, ag, F, T, G, z, ah, A i
	var ai, H, aj, ak, U i
	g = 0
	V = m.G0
	h = V - 16
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l1
	j = l0 + 40
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if f == g {
		e = g
		goto a
	}
	k = *I(p.Add(a, u(h)))
	J = base.I32_popcnt(f)
	if 1 < u(J) {
		goto k
	}
	s = (f + -1) & k
c:
	X = *I(p.Add(a, u(j)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X+s<<2)), 0, 4)))
	if K == 0 {
		e = g
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 0 {
		e = g
		goto a
	}
	o = L
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == k {
		goto m
	}
	if 1 < u(J) {
		goto n
	}
	C = q & (f + -1)
d:
	if C != s {
		e = g
		goto a
	}
o:
	N = *I(p.Add(a, u(o)))
	if N != 0 {
		o = N
		goto l
	}
	e = g
a:
	if e == 0 {
		goto b
	}
	aa = *I(p.Add(a, u(h)))
	O = e
p:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if r == 0 {
		goto q
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if ab == aa {
		O = r
		goto p
	}
q:
	if e == r {
		goto b
	}
	d = e
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if ac != l2 {
		goto s
	}
	D = h + 4
	t = *I(p.Add(a, v(u(d))+4))
	c = *I(p.Add(a, v(u(j))+4))
	w = base.I32_popcnt(c)
	if 1 < u(w) {
		goto t
	}
	l = (c + -1) & t
e:
	P = *I(p.Add(a, u(j)))
	Q = P + l<<2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	n = ae
u:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if R != d {
		n = R
		goto u
	}
	if n == l0+52 {
		goto v
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(w) {
		goto w
	}
	E = x & (c + -1)
f:
	if E == l {
		goto g
	}
v:
	S = *I(p.Add(a, u(d)))
	if S == 0 {
		goto x
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if 1 < u(w) {
		goto y
	}
	F = y & (c + -1)
h:
	if F == l {
		goto g
	}
x:
	*I(p.Add(a, u(Q))) = 0
g:
	T = 0
	G = *I(p.Add(a, u(d)))
	if G == T {
		H = T
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if 1 < u(w) {
		goto z
	}
	A = z & (c + -1)
j:
	if A == l {
		H = G
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P+A<<2)), 0, 4))) = n
	ai = *I(p.Add(a, u(d)))
	H = ai
i:
	*I(p.Add(a, u(n))) = H
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 1))) = b(aj)
	*I(p.Add(a, u(D))) = d
	*I(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(D))+4)) = l0 + 56
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	*I(p.Add(a, v(u(j))+20)) = ak + -1
b:
	m.G0 = h + 16
	return
k:
	if u(k) < u(f) {
		s = k
		goto c
	}
	W = base.I32_rem_u_s(k, f)
	s = W
	goto c
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if Z != k {
		goto o
	}
	e = o
	goto a
n:
	if u(q) < u(f) {
		C = q
		goto d
	}
	Y = base.I32_rem_u_s(q, f)
	C = Y
	goto d
s:
	U = *I(p.Add(a, u(d)))
	if U != r {
		d = U
		goto r
	}
	goto b
t:
	if u(t) < u(c) {
		l = t
		goto e
	}
	ad = base.I32_rem_u_s(t, c)
	l = ad
	goto e
w:
	if u(x) < u(c) {
		E = x
		goto f
	}
	af = base.I32_rem_u_s(x, c)
	E = af
	goto f
y:
	if u(y) < u(c) {
		F = y
		goto h
	}
	ag = base.I32_rem_u_s(y, c)
	F = ag
	goto h
z:
	if u(z) < u(c) {
		A = z
		goto j
	}
	ah = base.I32_rem_u_s(z, c)
	A = ah
	goto j
}
func Fn26498(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var c, e, b, f, a, g, h, i d
	if l2&2147483648 != 0 {
		b = base.F64_reinterpret_i64(l1 + 4602678819172646912)
		f = base.F64_mul(b, l0)
		a = base.F64_add(f, b)
		if base.F64_lt(a, d(1)) == 0 {
			i = a
		} else {
			g = d(1)
			h = base.F64_add(a, g)
			i = base.F64_add(base.F64_add(h, base.F64_add(base.F64_add(f, base.F64_sub(b, a)), base.F64_add(a, base.F64_sub(g, h)))), d(-1))
		}
		return base.F64_mul(i, d(2.2250738585072014e-308))
	}
	c = base.F64_reinterpret_i64(l1 + -4503599627370496)
	e = base.F64_add(base.F64_mul(c, l0), c)
	return base.F64_add(e, e)
}
func Fn26832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, b, q, r i
	var s j
	_, _, _, _, _ = c, f, h, l, q
	c = Fn28764(m, l2, 1019851, 10)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 408, 1))))
	switch e {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
b:
	Fn26877(m, l0, l2, l1+252, l1+260)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 416, 8)))
	if s == 0 {
		goto f
	}
	b = 1530173
g:
	q = Fn28764(m, l2, b, 21)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
e:
	l = Fn28764(m, l2, 1534995, 6)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	h = Fn28764(m, l2, 1534564, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
c:
	f = Fn28764(m, l2, 1535558, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
f:
	b = 1530198
	goto g
}
func Fn26839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, c, l, d, n, o, e, q, r, s, t, w, b, f, x i
	var y, g, z, A, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 152, 4)))
	c = Fn26123(m, l1, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = Fn9471(m, d+100, n)
	a = m.M
	if o != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, e, q, d+564)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	g = 1
c:
	z = Fn16130(m, l1, c, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
d:
	return h
a:
	return 0
b:
	b = 0
	f = 1
	x = Fn15060(m, l1, f, 305464, b, b, f, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		h = b
		goto d
	}
	g = b
	goto c
}
func Fn26847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, h, j, l, c, n, o, q, r, e, s, t, w, x, b i
	var y, z, A, B, f i
	_ = g
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, k[13]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 228, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, d, h, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	e = *I(p.Add(a, k[14]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, e, 542566, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	b = 0
	y = Fn15060(m, l1, 67108864, c, b, b, b, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = 1
		goto c
	}
b:
	A = Fn26814(m, l1, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
c:
	return f
a:
	return 0
}
func Fn27194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, f, g, n, d, h, j, o, q, k, r, s, e i
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if g == c {
		e = c
		goto a
	}
	n = *I(p.Add(a, v(u(f))+4))
	d = n
	h = g << 2
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = Fn27193(m, j, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		goto d
	}
	k = h + -4
	if k == 0 {
		e = c
		goto a
	}
	d = d + 4
	h = k
	goto b
a:
	m.G0 = b + 16
	return e
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	*I(p.Add(a, u(b))) = r
	Fn52178(m, 3959, 0, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = 1
		goto a
	}
c:
	return 0
}
func Fn27228(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, c, e, k, f, g, l, n, o, q, d, r, s, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		goto c
	}
	d = 3119
a:
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	Fn52178(m, d, 0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = 1
d:
	m.G0 = b + 16
	return h
c:
	e = 1059
	if 192 < u(c) {
		d = e
		goto a
	}
	k = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, f, g, g+c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if u(o) < 65 {
		h = k
		goto d
	}
	d = e
	goto a
b:
	return 0
}
func Fn27676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, d, n, e, o, b i
	var f, g, h, q, k j
	l = m.G0
	c = l - 16
	m.G0 = c
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	g = 16777216
	h = f & g
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1392, 8)))
	k = q & g
	if k == 0 {
		goto b
	}
	if h != 0 {
		goto b
	}
	d = 0
	n = *I(p.Add(a, v(u(l2))+4))
	if n != 0 {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l2))+16)) = f | 16777216
	b = d
a:
	m.G0 = c + 16
	return b
b:
	e = 0
	if k != 0 {
		b = e
		goto a
	}
	if h == 0 {
		b = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 164690
	Fn52178(m, 3999, 0, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = 1
		goto a
	}
	return 0
}
func Fn27824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var t u
	a := m.M
	var w, h, x, y, z, A, C, j, l, D, E, e, F, n, G, o i
	var H, J, K, q, d, c, L, r, f, s, g, N, O i
	_, _, _, _ = x, z, H, O
	w = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	x = Fn9563(m, h+4, w)
	a = m.M
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(y)
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	C = i(*B(p.Add(a, k[15])))
	if C != 0 {
		goto c
	}
	j = 168
d:
	l = A + j
	D = Fn44924(m, l, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = Fn13858(m, l1+4, D+1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	n = 0
	Fn52178(m, 1041, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	K = 0
	q = *I(p.Add(a, k[16]))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(K)
	d = q + 4
g:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = 0
	f = c & 2147483647
	if f == 1 {
		goto h
	}
	s = c + -1
i:
	if f == 2147483647 {
		goto j
	}
	g = s
k:
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(g)))
	if c != N {
		goto g
	}
	if g != 0 {
		goto b
	}
	if L != 0 {
		goto l
	}
	if -1 < c {
		goto b
	}
l:
	O = Fn9368(m, d, f)
	a = m.M
b:
	return e
e:
	o = 0
	H = Fn44925(m, l, e, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
c:
	j = 72
	goto d
a:
	return 0
h:
	s = r
	goto i
j:
	g = r
	goto k
}
func Fn28094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, k, d, e, l, n, o i
	var c, q j
	_ = l
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	*J(p.Add(a, v(u(l1))+1432)) = c & -1048591
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 220, 4)))
	m.T0[h].(func(*base.Module, i, i, i, i))(m, b, l1, l2, 388)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	*J(p.Add(a, v(u(l1))+1432)) = c
	return
b:
	o = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1432, 8))) = c
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	l = Fn28764(m, l2, d, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn28102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, n, d, g, o, q, c, r, s, h, t, w, j, x, y i
	var k, z, A, C, D, E, F, G, H, l i
	_ = D
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 400, 4)))
	if f == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(e))+124))
	d = n
	g = f << 2
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	if u(r) <= u(l1) {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))))
	if s != 1 {
		goto e
	}
	h = 0
	*I(p.Add(a, v(u(c))+172)) = h
	*B(p.Add(a, v(u(c))+176)) = b(h)
	t = *I(p.Add(a, v(u(c))+160))
	Fn9058(m, t)
	a = m.M
	*J(p.Add(a, v(u(c))+160)) = 0
e:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))))
	if w != 1 {
		goto f
	}
	j = 0
	*I(p.Add(a, v(u(c))+192)) = j
	*B(p.Add(a, v(u(c))+196)) = b(j)
	x = *I(p.Add(a, v(u(c))+180))
	Fn9058(m, x)
	a = m.M
	*J(p.Add(a, v(u(c))+180)) = 0
f:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))))
	if y != 1 {
		goto a
	}
	k = 0
	*I(p.Add(a, v(u(c))+216)) = k
	*B(p.Add(a, v(u(c))+220)) = b(k)
	z = *I(p.Add(a, v(u(c))+204))
	Fn9058(m, z)
	a = m.M
	*J(p.Add(a, v(u(c))+204)) = 0
a:
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	F = *I(p.Add(a, v(u(c))+132))
	if F == 0 {
		goto b
	}
	G = i(*B(p.Add(a, v(u(c))+136)))
	if G&1 != 0 {
		goto b
	}
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))) = b(H)
b:
	l = g + -4
	if l != 0 {
		d = d + 4
		g = l
		goto d
	}
c:
	return
g:
	return
}
func Fn28140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, c, l, n, d, o, q, r, g, e, h, f, s, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if b == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 368, 4)))
	d = (n + 7) & -8
	if u(k-c) < u(d) {
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = c + d
	g = b
	e = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4))) = e
	if e != 0 {
		goto a
	}
e:
	return 1
a:
	return 0
b:
	h = l0 + 184
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if f == 0 {
		goto a
	}
	s = Fn28140(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	if s != 0 {
		goto e
	}
	h = f
	goto f
c:
	o = Fn52150(m, l1, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(a, v(u(l0))+100))
		g = r
		e = o
		goto d
	}
g:
	return 0
}
func Fn28154(m *base.Module, l0 int32) {
	a := m.M
	var d, j, k, l, e, n, o, q, r, f, s, b, t, w, g, h i
	var c, x, y, z i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	m.T0[k].(func(*base.Module, i))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+64))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l0))+12))
	if f == s {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 1))))
	if t != 0 {
		h = 40
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 4)))
	if w != 0 {
		goto d
	}
	g = 16
e:
	h = g
c:
	c = l0 + h
	*I(p.Add(a, v(u(l0))+64)) = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, c, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	return
a:
	return
d:
	g = 24
	goto e
}
func Fn28158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, o, f, g, d, q, h, e, r, s, k, l, t, w, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if l3 != 0 {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c+l1*112)), 16, 4)))
		if u(l3) < u(f) {
			g = l3
		} else {
			g = f
		}
		d = g
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c+l1*112)), 12, 4)))
		d = o
	}
	if d == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c+l1*112)), 52, 4)))
		h = d * 24
		e = q + 16
		for {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
			s = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
			k = s + -1
			l = r + i(u(k)>>3)
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			w = i(j(t) | j(i(1)<<(uint(k&7)%32)))
			*B(p.Add(a, u(l))) = b(w)
			n = h + -24
			if n != 0 {
				h = n
				e = e + 24
				continue
			}
			break
			break
		}
	}
	return
}
func Fn28265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, d, e, h, c, j, k, l, b, f i
	g = m.G0
	d = l0 + l2<<3 + l3<<2 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e != 0 {
		f = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(h-c) < 16 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 16
	b = c
c:
	if b != 0 {
		goto d
	}
	return 0
a:
	return f
b:
	j = Fn52150(m, l1, 16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto c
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
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, u(b))) = 14814388
	*I(p.Add(a, u(d))) = b
	*I(p.Add(a, v(u(b))+4)) = b
	f = b
	goto a
}
func Fn28361(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var b, f, g, h, c, w, x, y, z, A, d, l, e, B, C, D i
	var E, n i
	var F, o, G, q, r, s, t j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 8030 < u(b+-1969) {
		t = 0
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		h = base.B2i32(b == 9999) & base.B2i32(f == 1) & base.B2i32(4 < u(g))
		if h != 0 {
			c = 2
		} else {
			c = 0
		}
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		if b&3 == 0 {
			z = base.I32_rem_s(b, i(100))
			if z == 0 {
				A = base.I32_rem_s(b, i(400))
				d = base.B2i32(A == 0)
			} else {
				d = 1
			}
		} else {
			d = 0
		}
		l = -1
		e = b + l
		B = base.I32_div_s(e, i(4))
		C = base.I32_div_s(e, i(-100))
		D = base.I32_div_s(e, i(400))
		F = j(*U(p.Add(a, base.MemoryEA(m, v(u(f<<2+d*48+i(k[17]))), 0, 4))))
		o = 60
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
		if E == 3 {
			n = l1 + 36
		} else {
			n = l0 + 48
		}
		G = j(*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
		if h != 0 {
			q = base.I64_extend_i32_u(c * 86400)
		} else {
			q = 0
		}
		r = (((base.I64_extend_i32_s(b*365+B+C+D+-719527)+base.I64_extend_i32_s(g-c+l)+F)*24+base.I64_extend_i32_s(w))*o+base.I64_extend_i32_s(x))*o + base.I64_extend_i32_s(y) - G + q
		if v(r) < 32536771200 {
			s = r
		} else {
			s = 0
		}
		t = s
	}
	return t
}
func Fn28460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, k, e, l, n, d, o, q, r, s, t, f, w i
	_ = l
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	Fn28436(m, c+8, l1, h, j+40)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = l0 + 28
	l = Fn28461(m, e, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto b
	}
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		goto c
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))) = b(w)
c:
	m.G0 = c + 16
	return base.B2i32(f == 0)
a:
	return 0
}
func Fn28816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, r, s i
	var c, d, t j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = base.I64_extend_i32_u(f*100 + g*10000 + h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k < 1 {
		d = c
	} else {
		l = *I(p.Add(a, v(u(l0))+16))
		n = *I(p.Add(a, v(u(l0))+12))
		o = *I(p.Add(a, v(u(l0))+20))
		d = c*1000000 + base.I64_extend_i32_u(l*100+n*10000+o)
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	t = j(*U(p.Add(a, v(u(l0))+24)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t * 1000
	q = i(*B(p.Add(a, v(u(l0))+28)))
	r = Fn28817(m, b, q, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	m.G0 = b + 16
	return r
}
func Fn28853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ad, a2, ae, af, L, a3, ag, ah, a4, ai, a5, r, aj, a6, s i
	var ak, al, am, f, an, t, ao, w, N, a7, O, g, a8, a9, P, Q i
	var j, ap, R, l, c, x, y, h, n, aq, z, ar, ba, as, at, bb i
	var au, av, aw, bc, bd, ax, ay, A, az, aA, aB, o, aC, be, T, C i
	var aD, U, V, W, D, aE, aF, aG, aH, X, Y, E, aI, Z, aa, ab i
	var F, aJ, aK, aL, aM, aN, ac, aO, d, bf, bg, aP, aQ, aR, bh, bi i
	var aS, aT, G, aU, aV, aW, q, bj, aX, bk, bl, K, aY, aZ, a0, bm i
	var bn, a1, bo i
	if u(l1) < 2 {
		goto d
	}
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	ad = 9
	a2 = base.I32_div_s(e, ad)
	ae = base.I32_extend8_s(a2)
	af = -9
	L = 2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u((ae*af+e)<<(uint(L)%32)+i(k[18]))), 0, 4)))
	ag = i(*S(p.Add(a, u(l0))))
	ah = ag - e
	a4 = base.I32_div_s(ah, ad)
	ai = base.I32_extend16_s(a4)
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u((ai*af+ah)<<(uint(L)%32)+i(k[18]))), 0, 4)))
	if a3+a5+(ai+ae)<<(uint(L)%32) != l1+-2 {
		goto d
	}
	r = 2
	aj = l0 + r
	a6 = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	al = ag - e
	am = 9
	f = base.I32_div_s(al, am)
	an = -9
	t = f*an + al
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t<<(uint(r)%32)+i(k[18]))), 0, 4)))
	w = base.I32_div_s(e, am)
	N = w*an + e
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(N<<(uint(r)%32)+i(k[18]))), 0, 4)))
	O = ao + (f+w)<<(uint(r)%32) + a7
	g = a6 - (O+15)&-16
	if O == 0 {
		goto i
	}
	base.MemoryCopy(m, g, aj, O)
i:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	a9 = a8 ^ 128
	*B(p.Add(a, u(g))) = b(a9)
	P = 0
	Q = f + base.B2i32(P < t)
	j = *I(p.Add(a, v(u(l2))+8))
	if w+base.B2i32(P < N)+Q <= j {
		l = t
		c = g
		x = f
		y = w
		h = N
		n = P
		goto e
	}
	if j < Q {
		goto j
	}
	l = t
	c = g
	x = f
	y = j - Q
	h = 0
	n = 1
e:
	aq = -1
	z = ak>>7 ^ aq
	ar = 9
	*I(p.Add(a, v(u(l2))+4)) = y*ar + h
	*I(p.Add(a, u(l2))) = x*ar + l
	ba = i(u((ak^aq)&128) >> 7)
	*B(p.Add(a, v(u(l2))+12)) = b(ba)
	if l == 0 {
		goto k
	}
	as = l << 2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(k[18]))), 0, 4)))
	switch at + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
		o = 0
	}
a:
	aC = o ^ z
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = aC
	be = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(k[19]))), 0, 4)))
	if u(be) <= u(aC) {
		goto f
	}
	T = s + 4
	C = c + at
p:
	aD = x << 2
	if aD == 0 {
		Y = T
		E = C
		goto q
	}
	U = T
	V = C
r:
	W = 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aE = 24
	aF = 65280
	aG = D<<(uint(aE)%32) | D&aF<<(uint(W)%32) | (i(u(D)>>(uint(W)%32))&aF | i(u(D)>>(uint(aE)%32))) ^ z
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aG
	if 999999999 < u(aG) {
		K = W
		goto b
	}
	aH = U + 4
	X = V + 4
	if u(X) < u(C+aD) {
		U = aH
		V = X
		goto r
	}
	Y = aH
	E = X
q:
	aI = y << 2
	if aI == 0 {
		aO = Y
		d = E
		goto s
	}
	Z = Y
	aa = E
t:
	ab = 8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aJ = 24
	aK = 65280
	aL = F<<(uint(aJ)%32) | F&aK<<(uint(ab)%32) | (i(u(F)>>(uint(ab)%32))&aK | i(u(F)>>(uint(aJ)%32))) ^ z
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aL
	if 999999999 < u(aL) {
		K = ab
		goto b
	}
	aM = 4
	aN = Z + aM
	ac = aa + aM
	if u(ac) < u(E+aI) {
		Z = aN
		aa = ac
		goto t
	}
	aO = aN
	d = ac
s:
	if h == 0 {
		goto u
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2+i(k[18]))), 0, 4)))
	switch bf + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		q = 0
	}
c:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u((9-h)<<2+i(k[20]))), 0, 4)))
	aX = (q ^ z) * bj
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = aX
	if 999999999 < u(aX) {
		goto f
	}
u:
	bk = *I(p.Add(a, u(l2)))
	if bk == 0 {
		goto z
	}
	a0 = n
A:
	bm = Fn28811(m, l2, 31, a0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto g
	}
	if bm == 0 {
		return 0
	}
d:
	a1 = 0
	Fn52178(m, 3142, a1, a1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto g
	}
	return 1
j:
	ap = 2
	R = 0
	l = R
	c = g + ao + (f-j)<<(uint(ap)%32)
	x = j
	y = R
	h = R
	n = ap
	goto e
h:
	a0 = aZ
	goto A
b:
	aY = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = aY
	*B(p.Add(a, v(u(l2))+12)) = b(aY)
	*J(p.Add(a, u(l2))) = 1
	aZ = K
	goto h
f:
	K = 8
	goto b
k:
	T = s
	C = c
	goto p
o:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	az = 24
	aA = 65280
	aB = 8
	o = A<<(uint(az)%32) | A&aA<<(uint(aB)%32) | (i(u(A)>>(uint(aB)%32))&aA | i(u(A)>>(uint(az)%32)))
	goto a
n:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bd = i(*B(p.Add(a, v(u(c))+1)))
	ax = aw&255<<16 | bc | bd<<8
	if aw < 0 {
		goto B
	}
	ay = ax
C:
	o = ay
	goto a
m:
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	av = 8
	o = base.I32_extend16_s(au<<(uint(av)%32) | i(u(au)>>(uint(av)%32)))
	goto a
l:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	o = bb
	goto a
B:
	ay = ax | -16777216
	goto C
y:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aU = 24
	aV = 65280
	aW = 8
	q = G<<(uint(aU)%32) | G&aV<<(uint(aW)%32) | (i(u(G)>>(uint(aW)%32))&aV | i(u(G)>>(uint(aU)%32)))
	goto c
x:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bi = i(*B(p.Add(a, v(u(d))+1)))
	aS = aR&255<<16 | bh | bi<<8
	if aR < 0 {
		goto D
	}
	aT = aS
E:
	q = aT
	goto c
w:
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	aQ = 8
	q = base.I32_extend16_s(aP<<(uint(aQ)%32) | i(u(aP)>>(uint(aQ)%32)))
	goto c
v:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = bg
	goto c
D:
	aT = aS | -16777216
	goto E
z:
	bl = *I(p.Add(a, v(u(l2))+4))
	if bl != 0 {
		aZ = n
		goto h
	}
	K = n
	goto b
g:
	return 0
}
func Fn28918(m *base.Module, l0 float64, l1 int64) int32 {
	a := m.M
	var z, c, g, e, r, s, h, k, f, A, l, t, w, C, D, n i
	var x d
	var o, E, q, y, F j
	z = m.G0
	c = z - 64
	m.G0 = c
	x = base.F64_convert_i64_u(l1)
	if base.F64_lt(l0, x) == 0 {
		goto b
	}
	n = -1
a:
	m.G0 = c + 64
	return n
b:
	if base.F64_gt(l0, x) != 0 {
		n = 1
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	e = c + 8
	if base.B2i32(l1 == 0) == g {
		goto c
	}
	h = 1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if h < k {
		goto e
	}
	f = k
f:
	*I(p.Add(a, u(e))) = f * 9
	if k == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	q = l1
	l = f<<2 + A + -4
	t = f
h:
	y = base.I64_div_u_s(q, j(1000000000))
	F = y*3294967296 + q
	*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = u(F)
	w = t + -1
	if w != 0 {
		q = y
		l = l + -4
		t = w
		goto h
	}
g:
	C = Fn28916(m, c+8, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	n = 0 - C
	goto a
c:
	r = 0
	o = l1
j:
	s = r + 1
	E = base.I64_div_u_s(o, j(1000000000))
	if 999999999 < v(o) {
		r = s
		o = E
		goto j
	}
	h = s
	goto d
e:
	f = h
	goto f
i:
	return 0
}
func Fn29014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, d, g, b, r, s, t, e, h, w, k, c, l, n, x i
	var o i
	var y j
	q = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l0
	*I(p.Add(a, u(l0))) = l0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == l1 {
		goto b
	}
	d = f
c:
	g = 0
	b = Fn29015(m, l0, g, g, d+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = b
	x = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o != l1 {
		d = o
		goto c
	}
b:
	return l0
d:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	e = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = h
	if e == l0 {
		goto a
	}
	c = e
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn9779(m, c+8)
	a = m.M
	Fn9018(m, c, 32)
	a = m.M
	if l != l0 {
		c = l
		goto e
	}
a:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn29441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var a, b, f, g, e, h d
	var j, c i
	a = *D(p.Add(k, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *D(p.Add(k, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_eq(a, b) != 0 {
		c = 1
	} else {
		j = 0
		if 9218868437227405311 < base.I64_reinterpret_f64(a)&9223372036854775807 {
			c = j
		} else {
			if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
				c = j
			} else {
				f = base.F64_abs(b)
				g = base.F64_abs(a)
				if base.F64_lt(g, f) != 0 {
					e = f
				} else {
					e = g
				}
				if base.F64_lt(e, d(1)) != 0 {
					h = d(1)
				} else {
					h = e
				}
				c = base.F64_le(base.F64_abs(base.F64_sub(a, b)), base.F64_mul(h, d(2.220446049250313e-16)))
			}
		}
	}
	return c
}
func Fn29754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, n, k, b, o, c, q, r, l, s, t, w, x i
	var y, z, e, f, g, h d
	_, _ = s, w
	j = 0
	n = m.G0
	k = 16
	b = n - k
	m.G0 = b
	o = m.G0
	c = o - k
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(c))) = z
	q = Fn29370(m, c+8, c)
	a = m.M
	if q == j {
		l = j
		goto d
	}
	r = Fn29440(m, l0, l1)
	a = m.M
	l = r
d:
	m.G0 = c + 16
	if l != 0 {
		goto a
	}
	e = *D(p.Add(a, v(u(l0))+8))
	if base.F64_ne(e, e) != 0 {
		goto b
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ne(f, f) != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*D(p.Add(a, u(b))) = e
	s = Fn29755(m, l3, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	g = *D(p.Add(a, v(u(l1))+8))
	if base.F64_ne(g, g) != 0 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_ne(h, h) != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	*D(p.Add(a, u(b))) = g
	w = Fn29755(m, l3, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return
c:
	return
}
func Fn29889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, f, g, h, c, l i
	var n, o, q, r j
	var s, t, w, x, y, z, A, B d
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	f = 24
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = n
	g = 16
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = o
	h = 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = r
	s = *D(p.Add(a, u(l0)))
	if base.F64_ne(s, d(1.7976931348623157e+308)) != 0 {
		c = e
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ne(t, d(1.7976931348623157e+308)) != 0 {
		c = e
		goto a
	}
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ne(w, d(-1.7976931348623157e+308)) != 0 {
		c = e
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = base.F64_eq(x, d(-1.7976931348623157e+308))
a:
	if c != 0 {
		goto b
	}
	Fn29892(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	y = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = B
	m.G0 = b + 32
	return
c:
	return
}
func Fn30192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, j, b, o, k, c, l, q, r, s, t, w i
	var e, f, g, h d
	_, _ = r, t
	n = m.G0
	j = 16
	b = n - j
	m.G0 = b
	o = m.G0
	k = 32
	c = o - k
	m.G0 = c
	l = c + j
	Fn29839(m, l0, l)
	a = m.M
	Fn29839(m, l1, c)
	a = m.M
	q = Fn29840(m, l, c)
	a = m.M
	m.G0 = c + k
	if q != 0 {
		goto a
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ne(e, e) != 0 {
		goto b
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ne(f, f) != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*D(p.Add(a, u(b))) = e
	r = Fn30193(m, l3, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ne(g, g) != 0 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_ne(h, h) != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	*D(p.Add(a, u(b))) = g
	t = Fn30193(m, l3, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return
c:
	return
}
func Fn32349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var o, c, f, q, r, d, g, e, h, a, s, t, w, j, k, l i
	var n, x i
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 40, 4)))
	q = Fn32370(m, c, c+f*20, l4)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l2
	g = q
	e = f
c:
	h = c + e*20
	a = d
d:
	if a == l3 {
		goto b
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 4)))
	if s != e {
		goto b
	}
	a = a + 160
	goto d
a:
	return 0
e:
	return n
f:
	t = Fn30718(m, h, l1, d, a, g, l5)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if a != l3 {
		goto g
	}
	k = o
	l = -1
h:
	n = Fn32370(m, h+20, k, t)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if a != l3 {
		d = a
		g = n
		e = l
		goto c
	}
	goto e
b:
	goto f
g:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 4)))
	k = c + j*20
	l = j
	goto h
}
func Fn32377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var o, c, f, q, r, d, g, e, h, a, s, t, w, j, k, l i
	var n, x i
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 40, 4)))
	q = Fn32398(m, c, c+f*20, l4)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l2
	g = q
	e = f
c:
	h = c + e*20
	a = d
d:
	if a == l3 {
		goto b
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 4)))
	if s != e {
		goto b
	}
	a = a + 160
	goto d
a:
	return 0
e:
	return n
f:
	t = Fn31020(m, h, l1, d, a, g, l5)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if a != l3 {
		goto g
	}
	k = o
	l = -1
h:
	n = Fn32398(m, h+20, k, t)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if a != l3 {
		d = a
		g = n
		e = l
		goto c
	}
	goto e
b:
	goto f
g:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 4)))
	k = c + j*20
	l = j
	goto h
}
func Fn33743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, f, c, y, g, n, o, z, A, d, h, j, k, q, r, s i
	var t, w, l, e i
	x = m.G0
	f = x - 16
	m.G0 = f
	if l3 != l2 {
		goto c
	}
	e = l0
a:
	m.G0 = f + 16
	return e
c:
	c = l3 - l2
	if l1-l0 < c {
		e = l1
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))) = b(y)
	g = l0
d:
	n = l1 - g
	if n < c {
		e = l1
		goto a
	}
	o = n - c + 1
	if o != 0 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		e = l1
		goto a
	}
	h = 0
	if c == h {
		l = h
		goto b
	}
	j = d
	k = l2
	q = c
g:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if r != s {
		goto h
	}
	t = 1
	w = q + -1
	if w != 0 {
		j = j + t
		k = k + t
		q = w
		goto g
	}
	l = h
b:
	if l != 0 {
		goto i
	}
	e = d
	goto a
e:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+15)), 0, 1))))
	A = Fn33745(m, g, z, o)
	a = m.M
	d = A
	goto f
i:
	g = d + 1
	goto d
h:
	l = r - s
	goto b
}
func Fn34337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var o, c, f, q, r, d, g, e, h, a, s, t, w, j, k, l i
	var n, x i
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 40, 4)))
	q = Fn34358(m, c, c+f*20, l4)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l2
	g = q
	e = f
c:
	h = c + e*20
	a = d
d:
	if a == l3 {
		goto b
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 4)))
	if s != e {
		goto b
	}
	a = a + 160
	goto d
a:
	return 0
e:
	return n
f:
	t = Fn32757(m, h, l1, d, a, g, l5)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if a != l3 {
		goto g
	}
	k = o
	l = -1
h:
	n = Fn34358(m, h+20, k, t)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if a != l3 {
		d = a
		g = n
		e = l
		goto c
	}
	goto e
b:
	goto f
g:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 4)))
	k = c + j*20
	l = j
	goto h
}
func Fn34365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var o, c, f, q, r, d, g, e, h, a, s, t, w, j, k, l i
	var n, x i
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 40, 4)))
	q = Fn34386(m, c, c+f*20, l4)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l2
	g = q
	e = f
c:
	h = c + e*20
	a = d
d:
	if a == l3 {
		goto b
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 4)))
	if s != e {
		goto b
	}
	a = a + 160
	goto d
a:
	return 0
e:
	return n
f:
	t = Fn33053(m, h, l1, d, a, g, l5)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if a != l3 {
		goto g
	}
	k = o
	l = -1
h:
	n = Fn34386(m, h+20, k, t)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if a != l3 {
		d = a
		g = n
		e = l
		goto c
	}
	goto e
b:
	goto f
g:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 4)))
	k = c + j*20
	l = j
	goto h
}
func Fn35324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35325(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35328(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35329(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35328(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35329(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35385(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35328(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35329(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35328(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35329(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35490(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35328(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35329(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35328(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35329(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35504(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35328(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35329(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35328(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35329(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35523(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35527(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4032)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35528(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35527(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4032)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35528(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35610(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35328(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35329(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35328(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35329(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35627(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35527(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4032)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35528(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35527(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4032)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35528(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35677(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35328(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35329(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35328(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35329(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35691(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35328(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35329(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35328(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35329(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35707(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35527(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4032)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35528(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35527(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4032)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35528(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35725(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35728(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35729(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35728(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35729(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35784(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35728(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35729(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35728(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35729(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35865(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35728(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35729(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35728(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35729(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35879(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35728(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35729(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35728(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35729(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35895(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35899(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4032)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35900(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35899(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4032)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35900(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35949(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35728(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35729(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35728(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35729(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn35963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn35966(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35899(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4032)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35900(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35899(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4032)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35900(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn36016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn36017(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35728(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35729(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35728(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35729(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn36029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn36031(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35728(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4000)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35729(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35728(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4000)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35729(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn36045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, q, r, e, s, t, w, f, x, y, g i
	var z, A i
	var h, C j
	_, _ = t, A
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*B(p.Add(a, v(u(c))+7)) = b(k)
	Fn36047(m, 0, l0, 1, l1, l2, c+6, c+8, c+7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 8
		Fn35899(m, d)
		a = m.M
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		r = *I(p.Add(a, v(u(d))+4))
		e = r
		for {
			if e == q {
				break
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9018(m, s, 4032)
			a = m.M
			e = e + 4
			continue
			break
		}
		t = Fn35900(m, d)
		a = m.M
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(a, v(u(c))+7)))
	f = c + 8
	Fn35899(m, f)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	g = y
	for {
		if g == x {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9018(m, z, 4032)
		a = m.M
		g = g + 4
		continue
		break
	}
	A = Fn35900(m, f)
	a = m.M
	m.G0 = c + 32
	return (w ^ -1) & 1
}
func Fn36612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, P, Q, k, l, R, n, c, e, o, q, r, s, t, w, S i
	var T, b, U, V, x, y, W, z, f, g, A, B, C, D, E, F i
	var G, H i
	var X, Y d
	var K, Z, L, aa, N, ab, O, ac j
	h = l0 + 4
	Fn36620(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	X = Fn36621(m, h, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if base.F64_lt(X, d(0)) == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	R = m.G0
	n = R - 32
	if k == l {
		goto c
	}
	c = k
	e = l + -24
f:
	if u(e) <= u(c) {
		goto c
	}
	o = 16
	q = c + o
	K = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = e + o
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(q))) = Z
	s = 8
	t = c + s
	L = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = e + s
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = aa
	G = 24
	*J(p.Add(a, base.MemoryEA(m, v(u(n+G)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = L
	*J(p.Add(a, u(w))) = L
	*J(p.Add(a, u(r))) = K
	c = c + G
	e = e + -24
	goto f
a:
	return
b:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = S
g:
	if b == T {
		goto h
	}
	Fn36620(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Y = Fn36621(m, b, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if base.F64_gt(Y, d(0)) == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	W = m.G0
	z = W - 32
	if x == y {
		goto e
	}
	f = x
	g = y + -24
i:
	if u(g) <= u(f) {
		goto e
	}
	A = 16
	B = f + A
	N = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	C = g + A
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(B))) = ab
	D = 8
	E = f + D
	O = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	F = g + D
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = ac
	H = 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z+H)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(z+16)), 0, 8))) = O
	*J(p.Add(a, u(F))) = O
	*J(p.Add(a, u(C))) = N
	f = f + H
	g = g + -24
	goto i
c:
	goto b
h:
	return
d:
	b = b + 24
	goto g
e:
	goto d
}
func Fn36613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, P, Q, k, l, R, n, c, e, o, q, r, s, t, w, S i
	var T, b, U, V, x, y, W, z, f, g, A, B, C, D, E, F i
	var G, H i
	var X, Y d
	var K, Z, L, aa, N, ab, O, ac j
	h = l0 + 4
	Fn36622(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	X = Fn36623(m, h, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if base.F64_lt(X, d(0)) == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	R = m.G0
	n = R - 32
	if k == l {
		goto c
	}
	c = k
	e = l + -24
f:
	if u(e) <= u(c) {
		goto c
	}
	o = 16
	q = c + o
	K = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = e + o
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(q))) = Z
	s = 8
	t = c + s
	L = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = e + s
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = aa
	G = 24
	*J(p.Add(a, base.MemoryEA(m, v(u(n+G)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = L
	*J(p.Add(a, u(w))) = L
	*J(p.Add(a, u(r))) = K
	c = c + G
	e = e + -24
	goto f
a:
	return
b:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = S
g:
	if b == T {
		goto h
	}
	Fn36622(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Y = Fn36623(m, b, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if base.F64_gt(Y, d(0)) == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	W = m.G0
	z = W - 32
	if x == y {
		goto e
	}
	f = x
	g = y + -24
i:
	if u(g) <= u(f) {
		goto e
	}
	A = 16
	B = f + A
	N = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	C = g + A
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(B))) = ab
	D = 8
	E = f + D
	O = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	F = g + D
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = ac
	H = 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z+H)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(z+16)), 0, 8))) = O
	*J(p.Add(a, u(F))) = O
	*J(p.Add(a, u(C))) = N
	f = f + H
	g = g + -24
	goto i
c:
	goto b
h:
	return
d:
	b = b + 24
	goto g
e:
	goto d
}
func Fn36639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, e, q, r, s, t, w, x, y, z, g, h, d, c i
	var f, A i
	var k j
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = Fn9898(m, 240, o, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	t = *I(p.Add(a, v(u(l0))+80))
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 608, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	if s != 0 {
		goto c
	}
	h = g
d:
	d = 0
	c = Fn10646(m, e, g, t, h, d, d, r, 15060140)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(d)
	*I(p.Add(a, v(u(c))+216)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+212)) = f
	k = 0
	*J(p.Add(a, v(u(c))+204)) = k
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+188)) = f
	*J(p.Add(a, v(u(c))+180)) = k
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = f
	*I(p.Add(a, v(u(c))+164)) = d
	*J(p.Add(a, v(u(c))+156)) = 4
	*I(p.Add(a, u(c))) = 9774432
	A = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = A | 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = y
	*J(p.Add(a, v(u(c))+224)) = 0
	*I(p.Add(a, u(c))) = 9774836
	*I(p.Add(a, v(u(c))+24)) = l1
	*I(p.Add(a, v(u(c))+36)) = l1 + 232
b:
	return e
a:
	return 0
c:
	h = 14770904
	goto d
}
func Fn36755(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, o, d, e, B, f, g, C, h, D, k, E, q, r, c i
	var s, t, w, l, x, F, n, y, z, G i
	var H, K, L j
	A = m.G0
	b = A - 16
	m.G0 = b
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = H | 2199023255552
	o = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d != 0 {
		goto b
	}
	e = o
c:
	if d == 0 {
		f = o
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = B
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = e
	g = e
e:
	C = base.B2i32(g == f)
	if g == f {
		goto a
	}
	h = Fn36756(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = K | 2199023255552
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if k == 0 {
		q = -1
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	q = E
g:
	if k != 0 {
		goto h
	}
	r = -1
i:
	if base.B2i32(q == r) == 0 {
		goto a
	}
	c = b + 8
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t < s {
		z = s
		goto j
	}
	w = t + 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, v(u(l))+16)) = L | 2199023255552
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if x != 0 {
		goto k
	}
	n = 0
l:
	if w < n {
		goto m
	}
	y = n
n:
	z = y
j:
	*I(p.Add(a, u(c))) = z
	G = *I(p.Add(a, u(c)))
	g = G
	goto e
b:
	e = 0
	goto c
a:
	m.G0 = b + 16
	return C
f:
	return 0
h:
	r = 0
	goto i
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	n = F
	goto l
m:
	y = w
	goto n
}
func Fn36761(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, l, d, e, x, f, g, y, z, A, B, C, c, n, o i
	var q, h, r, D, k, s, t, E i
	var F, G j
	w = m.G0
	b = w - 16
	m.G0 = b
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = F | 2199023255552
	l = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d != 0 {
		goto c
	}
	e = l
d:
	if d == 0 {
		f = l
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = x
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = e
	g = e
f:
	y = base.B2i32(g == f)
	if g == f {
		goto a
	}
	z = Fn36762(m, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = Fn36759(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto a
	}
	c = b + 8
	n = -1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o < n {
		t = n
		goto g
	}
	q = o + 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = G | 2199023255552
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if r != 0 {
		goto h
	}
	k = 0
i:
	if q < k {
		goto j
	}
	s = k
k:
	t = s
g:
	*I(p.Add(a, u(c))) = t
	E = *I(p.Add(a, u(c)))
	g = E
	goto f
c:
	e = 0
	goto d
a:
	m.G0 = b + 16
	return y
b:
	return 0
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	k = D
	goto i
j:
	s = q
	goto k
}
func Fn37629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, r, b, s, t, w, x, j, e, f, k, y, g, c i
	var l, z, h, A, B, n i
	_ = A
	o = m.G0
	d = o - 32
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if q != r {
		goto b
	}
	n = 1
c:
	m.G0 = d + 32
	return n
b:
	b = Fn34767(m, d+12, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	x = m.G0
	j = 16
	e = x - j
	m.G0 = e
	Fn37632(m, t, w, e+15)
	a = m.M
	m.G0 = e + j
	f = *I(p.Add(a, v(u(b))+8))
	k = *I(p.Add(a, v(u(b))+4))
	y = base.I32_div_s(f-k, i(24))
	if u(y) < 2 {
		h = 0
		goto a
	}
	g = k
e:
	c = g + 24
	l = base.B2i32(c != f)
	if c == f {
		h = l
		goto a
	}
	z = Fn37152(m, g, c)
	a = m.M
	if z == 0 {
		g = c
		goto e
	}
	h = l
a:
	A = Fn34986(m, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		n = h ^ 1
		goto c
	}
d:
	return 0
}
func Fn37703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, k, l, n, o, q, r, s, t, w, x i
	var d i
	var y j
	_, _ = s, w
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != g {
		goto c
	}
	d = 1
d:
	m.G0 = b + 32
	return d
c:
	c = Fn34784(m, b+12, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn37704(m, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn37705(m, c, b+11, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = Fn35000(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = o ^ 1
	goto d
b:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn35000(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn38048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, c, l, n, o, d, q, r, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+12)) = l4
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	f = Fn38036(m, e, l2)
	a = m.M
	if f != 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = g | 1
	}
	b = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = Fn38029(m, h, b)
	a = m.M
	if j != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = k | 2
	}
	c = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = Fn38038(m, l, c)
	a = m.M
	if n != 0 {
	} else {
		o = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = o | 4
	}
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = Fn38030(m, q, d)
	a = m.M
	if r != 0 {
	} else {
		s = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = s | 8
	}
	return l0
}
func Fn38358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, c, l, n, o, d, q, r, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+12)) = l4
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	f = Fn38036(m, e, l2)
	a = m.M
	if f != 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = g | 1
	}
	b = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = Fn38029(m, h, b)
	a = m.M
	if j != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = k | 2
	}
	c = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = Fn38038(m, l, c)
	a = m.M
	if n != 0 {
	} else {
		o = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = o | 4
	}
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = Fn38030(m, q, d)
	a = m.M
	if r != 0 {
	} else {
		s = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = s | 8
	}
	return l0
}
func Fn38649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, c, l, n, o, d, q, r, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+12)) = l4
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	f = Fn38036(m, e, l2)
	a = m.M
	if f != 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = g | 1
	}
	b = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = Fn38029(m, h, b)
	a = m.M
	if j != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = k | 2
	}
	c = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = Fn38038(m, l, c)
	a = m.M
	if n != 0 {
	} else {
		o = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = o | 4
	}
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = Fn38030(m, q, d)
	a = m.M
	if r != 0 {
	} else {
		s = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = s | 8
	}
	return l0
}
func Fn38892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, c, l, n, o, d, q, r, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+12)) = l4
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	f = Fn38036(m, e, l2)
	a = m.M
	if f != 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = g | 1
	}
	b = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = Fn38029(m, h, b)
	a = m.M
	if j != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = k | 2
	}
	c = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = Fn38038(m, l, c)
	a = m.M
	if n != 0 {
	} else {
		o = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = o | 4
	}
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = Fn38030(m, q, d)
	a = m.M
	if r != 0 {
	} else {
		s = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = s | 8
	}
	return l0
}
func Fn39773(m *base.Module, l0 int32) {
	a := m.M
	var P, Q, b, R, S, T, U, h, k, V, l, c, d, n, o, q i
	var r, s, t, e, w, x, W, y, f, g, z, A, C, D, E, F i
	var G, H i
	var K, X, L, Y, N, Z, O, aa j
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, v(u(l0))+32))
	b = Q
	for {
		if b != P {
			T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+26)), 0, 1))))
			if T != 0 {
			} else {
				U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+25)), 0, 1))))
				if U&1 != 0 {
				} else {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					V = m.G0
					l = V - 32
					if h == k {
					} else {
						c = h
						d = k + -24
						for {
							if u(d) <= u(c) {
								break
							}
							n = 16
							o = c + n
							K = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
							q = d + n
							X = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
							*J(p.Add(a, u(o))) = X
							r = 8
							s = c + r
							L = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
							t = d + r
							Y = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
							*J(p.Add(a, u(s))) = Y
							G = 24
							*J(p.Add(a, base.MemoryEA(m, v(u(l+G)), 0, 8))) = K
							*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = L
							*J(p.Add(a, u(t))) = L
							*J(p.Add(a, u(q))) = K
							c = c + G
							d = d + -24
							continue
							break
						}
					}
				}
			}
			b = b + 28
			continue
		}
		break
		break
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	S = *I(p.Add(a, v(u(l0))+68))
	e = S
	for {
		if e == R {
			break
		}
		w = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
		W = m.G0
		y = W - 32
		if w == x {
		} else {
			f = w
			g = x + -24
			for {
				if u(g) <= u(f) {
					break
				}
				z = 16
				A = f + z
				N = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
				C = g + z
				Z = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
				*J(p.Add(a, u(A))) = Z
				D = 8
				E = f + D
				O = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				F = g + D
				aa = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
				*J(p.Add(a, u(E))) = aa
				H = 24
				*J(p.Add(a, base.MemoryEA(m, v(u(y+H)), 0, 8))) = N
				*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = O
				*J(p.Add(a, u(F))) = O
				*J(p.Add(a, u(C))) = N
				f = f + H
				g = g + -24
				continue
				break
			}
		}
		e = e + 24
		continue
		break
	}
	return
}
func Fn40021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, k, l, z, n, e, g, f, o, A, d, h, C, q, D i
	var E, j, F, G, r, H, s, J, t, K, w, x i
	y = m.G0
	c = y - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, v(u(l1))+4))
	z = base.I32_div_s(k-l, i(24))
	if u(z) < 4 {
		x = -1
		goto b
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	*I(p.Add(a, v(u(c))+8)) = n
	e = k + -48
c:
	g = e + 24
	if g == l {
		goto d
	}
	f = c + 8
	o = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(o)
	*B(p.Add(a, v(u(d))+14)) = b(o)
	h = Fn30697(m, l0, g, e, f, d+15, d+14)
	a = m.M
	switch h + 1 {
	case 0, 2:
		goto e
	case 1:
		goto a
	default:
	}
	E = Fn29558(m, g, e, l0)
	a = m.M
	j = E
f:
	if j == 0 {
		goto g
	}
	if j*h < 1 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = F + h
a:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	s = G ^ 1
h:
	m.G0 = d + 16
	if s&1 != 0 {
		e = e + -24
		goto c
	}
d:
	J = *I(p.Add(a, v(u(c))+8))
	if J != 0 {
		goto i
	}
	t = -1
j:
	K = i(*B(p.Add(a, v(u(c))+12)))
	if K != 0 {
		goto k
	}
	w = t
l:
	x = w
b:
	m.G0 = c + 16
	return x
g:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = r
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(H)
	s = r
	goto h
e:
	C = i(*B(p.Add(a, v(u(d))+15)))
	if C != 0 {
		goto m
	}
	q = e
n:
	D = Fn30698(m, l0, q, h)
	a = m.M
	j = D
	goto f
m:
	q = g
	goto n
i:
	t = 1
	goto j
k:
	w = 0
	goto l
}
func Fn40096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, r, k, b, l, s, c, t, w, x, y, e, z, n, f, o i
	var A, h, q i
	var B, C, E, F, G, H j
	var I, K d
	g = 0
	r = m.G0
	k = 16
	b = r - k
	m.G0 = b
	l = 8
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l3+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
	s = m.G0
	c = s - k
	m.G0 = c
	t = Fn29296(m, l2, l0)
	a = m.M
	if t != 0 {
		e = g
	} else {
		w = Fn29296(m, l2, l1)
		a = m.M
		if w != 0 {
			e = g
		} else {
			x = Fn29296(m, l0, l1)
			a = m.M
			if x != 0 {
				e = g
			} else {
				I = Fn30095(m, l0, l2, b)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = I
				K = Fn30095(m, l0, l1, b)
				a = m.M
				*D(p.Add(a, u(c))) = K
				y = Fn30049(m, c+8, c)
				a = m.M
				e = y
			}
		}
	}
	m.G0 = c + 16
	if e == 1 {
	} else {
		z = m.G0
		n = 32
		f = z - n
		m.G0 = f
		o = f + 16
		Fn29839(m, l1, o)
		a = m.M
		Fn29839(m, l2, f)
		a = m.M
		A = Fn29840(m, o, f)
		a = m.M
		m.G0 = f + n
		if A != 0 {
		} else {
			E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = E
			h = 16
			q = l1 + h
			F = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = F
			G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*J(p.Add(a, v(u(l1))+8)) = G
			H = *J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8)))
			*J(p.Add(a, u(q))) = H
		}
	}
	m.G0 = b + 16
	return base.B2i32(e != 1)
}
func Fn40216(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64, l4 int32) float64 {
	a := m.M
	var o, q, c, f, r, e, j, s, t, w, x i
	var g, h, k, y, z, l, A, C, n d
	o = 0
	q = m.G0
	c = q - 96
	m.G0 = c
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = l1
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = l0
	*D(p.Add(a, v(u(c))+72)) = l2
	*D(p.Add(a, v(u(c))+64)) = l3
	f = c + 48
	r = m.G0
	e = r - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(o)
	*J(p.Add(a, u(f))) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l2
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = l0
	j = base.F64_gt(l1, l3)
	if j != 0 {
		goto a
	}
	g = l1
b:
	if j != 0 {
		goto c
	}
	h = l3
d:
	k = Fn29860(m, e+8, e)
	a = m.M
	s = Fn40138(m, g, h, k)
	a = m.M
	if s == 0 {
		goto e
	}
	y = Fn40148(m, g, h, l4)
	a = m.M
	l = y
f:
	w = 1
	*B(p.Add(a, v(u(f))+8)) = b(w)
	*D(p.Add(a, u(f))) = l
g:
	m.G0 = e + 16
	x = i(*B(p.Add(a, v(u(c))+56)))
	if x != 1 {
		goto h
	}
	A = *D(p.Add(a, v(u(c))+48))
	n = A
i:
	m.G0 = c + 96
	return n
e:
	t = Fn40139(m, k)
	a = m.M
	if t == 0 {
		goto g
	}
	z = Fn40149(m, g, h, l4)
	a = m.M
	l = z
	goto f
a:
	g = l3
	goto b
c:
	h = l1
	goto d
h:
	Fn30067(m, c+8, c+88, c+80, c+72, c+64, l4)
	a = m.M
	C = *D(p.Add(a, v(u(c))+8))
	n = C
	goto i
}
func Fn40497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k j
	var c, l, d, n, o, e, q, r, f, s, t, g, w i
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	c = 5
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	n = *I(p.Add(a, v(u(l1))+16))
	if d == n {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
		e = 28
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))) = b(q)
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = f
	s = *I(p.Add(a, v(u(l1))+32))
	if f == s {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = t
		g = 44
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 1))) = b(w)
	}
	return l0
}
func Fn40750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k j
	var c, l, d, n, o, e, q, r, f, s, t, g, w i
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	c = 5
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	n = *I(p.Add(a, v(u(l1))+16))
	if d == n {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
		e = 28
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))) = b(q)
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = f
	s = *I(p.Add(a, v(u(l1))+32))
	if f == s {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = t
		g = 44
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 1))) = b(w)
	}
	return l0
}
func Fn40838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, f, g, h i
	var k, l j
	var n, o, q, r d
	e = m.G0
	b = e - 112
	m.G0 = b
	c = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = o
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = r
	Fn40839(m, b, b+80, b+96, b+16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn29889(m, l0, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn29890(m, b+16, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn41392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, k, H, K, L, aH, aI, N, O, P, aJ, aK, aL, aM, l, n i
	var Q, R, S, aN, aO, T, U, V, aP, aQ, aR, aS, h, aT, c, o i
	var W, q, X, Y, Z, aa, r, s, ab, ac, ad, aU, aV, ae, af, ag i
	var aW, aX, aY, aZ, t, a0, d, w, ah, x, ai, aj, ak, al, a1, e i
	var y, am, z, an, ao, ap, aq, a2, f, A, ar, B, as, at, au, av i
	var C, D, aw, ax, ay, a3, a4, az, aA, aB, a5, a6, a7, a8, E, a9 i
	var g, F, aC, G, aD, aE, aF, aG i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp j
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = 44
	K = b + H
	L = k + H
	aH = Fn29683(m, K, L)
	a = m.M
	if aH == 0 {
		goto f
	}
	l = 1
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Q = 44
	R = n + Q
	S = b + Q
	aN = Fn29683(m, R, S)
	a = m.M
	if aN == 0 {
		goto g
	}
	h = 1
c:
	if l != 0 {
		goto h
	}
	if h == 0 {
		goto a
	}
	aT = m.G0
	c = aT - 176
	m.G0 = c
	o = *I(p.Add(a, v(u(l2))+4))
	W = c + 168
	q = *I(p.Add(a, v(u(l1))+4))
	X = q + 16
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bb
	Y = q + 24
	base.MemoryCopy(m, c+8, Y, i(144))
	Z = o + 16
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(X))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, v(u(q))+8)) = bd
	aa = o + 24
	base.MemoryCopy(m, Y, aa, i(144))
	be = *J(p.Add(a, u(W)))
	*J(p.Add(a, u(Z))) = be
	bf = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(o))+8)) = bf
	base.MemoryCopy(m, aa, c+8, i(144))
	m.G0 = c + 176
	r = *I(p.Add(a, v(u(l1))+4))
	s = *I(p.Add(a, v(u(l0))+4))
	ab = 44
	ac = r + ab
	ad = s + ab
	aU = Fn29683(m, ac, ad)
	a = m.M
	if aU == 0 {
		goto i
	}
	t = 1
d:
	if t == 0 {
		goto a
	}
	a0 = m.G0
	d = a0 - 176
	m.G0 = d
	w = *I(p.Add(a, v(u(l1))+4))
	ah = d + 168
	x = *I(p.Add(a, v(u(l0))+4))
	ai = x + 16
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = bg
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = bh
	aj = x + 24
	base.MemoryCopy(m, d+8, aj, i(144))
	ak = w + 16
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(ai))) = bi
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(x))+8)) = bj
	al = w + 24
	base.MemoryCopy(m, aj, al, i(144))
	bk = *J(p.Add(a, u(ah)))
	*J(p.Add(a, u(ak))) = bk
	bl = *J(p.Add(a, v(u(d))+160))
	*J(p.Add(a, v(u(w))+8)) = bl
	base.MemoryCopy(m, al, d+8, i(144))
	m.G0 = d + 176
	return
f:
	aI = Fn29684(m, K, L)
	a = m.M
	if aI == 0 {
		l = 0
		goto b
	}
	N = 64
	O = b + N
	P = k + N
	aJ = Fn29687(m, O, P)
	a = m.M
	if aJ == 0 {
		goto j
	}
	aK = Fn29296(m, b, k)
	a = m.M
	if aK != 0 {
		aL = Fn33038(m, 18368308, b, k)
		a = m.M
		l = aL
		goto b
	}
j:
	aM = Fn29606(m, O, P)
	a = m.M
	l = aM
	goto b
g:
	aO = Fn29684(m, R, S)
	a = m.M
	if aO == 0 {
		h = 0
		goto c
	}
	T = 64
	U = n + T
	V = b + T
	aP = Fn29687(m, U, V)
	a = m.M
	if aP == 0 {
		goto k
	}
	aQ = Fn29296(m, n, b)
	a = m.M
	if aQ != 0 {
		aR = Fn33038(m, 18368308, n, b)
		a = m.M
		h = aR
		goto c
	}
k:
	aS = Fn29606(m, U, V)
	a = m.M
	h = aS
	goto c
a:
	return
h:
	if h == 0 {
		goto l
	}
	a1 = m.G0
	e = a1 - 176
	m.G0 = e
	y = *I(p.Add(a, v(u(l2))+4))
	am = e + 168
	z = *I(p.Add(a, v(u(l0))+4))
	an = z + 16
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = bm
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = bn
	ao = z + 24
	base.MemoryCopy(m, e+8, ao, i(144))
	ap = y + 16
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(an))) = bo
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(z))+8)) = bp
	aq = y + 24
	base.MemoryCopy(m, ao, aq, i(144))
	bq = *J(p.Add(a, u(am)))
	*J(p.Add(a, u(ap))) = bq
	br = *J(p.Add(a, v(u(e))+160))
	*J(p.Add(a, v(u(y))+8)) = br
	base.MemoryCopy(m, aq, e+8, i(144))
	m.G0 = e + 176
	return
i:
	aV = Fn29684(m, ac, ad)
	a = m.M
	if aV == 0 {
		t = 0
		goto d
	}
	ae = 64
	af = r + ae
	ag = s + ae
	aW = Fn29687(m, af, ag)
	a = m.M
	if aW == 0 {
		goto m
	}
	aX = Fn29296(m, r, s)
	a = m.M
	if aX != 0 {
		aY = Fn33038(m, 18368308, r, s)
		a = m.M
		t = aY
		goto d
	}
m:
	aZ = Fn29606(m, af, ag)
	a = m.M
	t = aZ
	goto d
l:
	a2 = m.G0
	f = a2 - 176
	m.G0 = f
	A = *I(p.Add(a, v(u(l1))+4))
	ar = f + 168
	B = *I(p.Add(a, v(u(l0))+4))
	as = B + 16
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bs
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = bt
	at = B + 24
	base.MemoryCopy(m, f+8, at, i(144))
	au = A + 16
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, u(as))) = bu
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, v(u(B))+8)) = bv
	av = A + 24
	base.MemoryCopy(m, at, av, i(144))
	bw = *J(p.Add(a, u(ar)))
	*J(p.Add(a, u(au))) = bw
	bx = *J(p.Add(a, v(u(f))+160))
	*J(p.Add(a, v(u(A))+8)) = bx
	base.MemoryCopy(m, av, f+8, i(144))
	m.G0 = f + 176
	C = *I(p.Add(a, v(u(l2))+4))
	D = *I(p.Add(a, v(u(l1))+4))
	aw = 44
	ax = C + aw
	ay = D + aw
	a3 = Fn29683(m, ax, ay)
	a = m.M
	if a3 == 0 {
		goto n
	}
	E = 1
e:
	if E == 0 {
		goto a
	}
	a9 = m.G0
	g = a9 - 176
	m.G0 = g
	F = *I(p.Add(a, v(u(l2))+4))
	aC = g + 168
	G = *I(p.Add(a, v(u(l1))+4))
	aD = G + 16
	by = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = by
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 8))) = bz
	aE = G + 24
	base.MemoryCopy(m, g+8, aE, i(144))
	aF = F + 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*J(p.Add(a, u(aD))) = bA
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*J(p.Add(a, v(u(G))+8)) = bB
	aG = F + 24
	base.MemoryCopy(m, aE, aG, i(144))
	bC = *J(p.Add(a, u(aC)))
	*J(p.Add(a, u(aF))) = bC
	bD = *J(p.Add(a, v(u(g))+160))
	*J(p.Add(a, v(u(F))+8)) = bD
	base.MemoryCopy(m, aG, g+8, i(144))
	m.G0 = g + 176
	goto a
n:
	a4 = Fn29684(m, ax, ay)
	a = m.M
	if a4 == 0 {
		E = 0
		goto e
	}
	az = 64
	aA = C + az
	aB = D + az
	a5 = Fn29687(m, aA, aB)
	a = m.M
	if a5 == 0 {
		goto o
	}
	a6 = Fn29296(m, C, D)
	a = m.M
	if a6 != 0 {
		a7 = Fn33038(m, 18368308, C, D)
		a = m.M
		E = a7
		goto e
	}
o:
	a8 = Fn29606(m, aA, aB)
	a = m.M
	E = a8
	goto e
}
func Fn41824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, o, k, c, l, e, n d
	var f, g, h i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_le(b, d(0)) != 0 {
		f = 4
	} else {
		f = 0
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_le(j, d(0)) != 0 {
		g = f | 8
	} else {
		g = f
	}
	if base.F64_lt(b, j) != 0 {
		h = g | 16
	} else {
		h = g
	}
	if h != 0 {
	} else {
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
		o = *D(p.Add(a, u(l2)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
		k = *D(p.Add(a, u(l1)))
		c = base.F64_mul(k, k)
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
		l = *D(p.Add(a, u(l2)))
		e = base.F64_mul(l, l)
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = e
		n = base.F64_sub(c, e)
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = base.F64_div(n, e)
		*D(p.Add(a, v(u(l0))+32)) = base.F64_div(n, c)
	}
	return h
}
func Fn42156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 328)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = 4600972580636247840
		*J(p.Add(a, v(u(b))+312)) = 4607182418800017408
		*J(p.Add(a, v(u(b))+304)) = 4605781586751691200
		*J(p.Add(a, v(u(b))+296)) = 4601277987124320704
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10909000
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 328)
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
func Fn42163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 328)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = 4599147340456662360
		*J(p.Add(a, v(u(b))+312)) = -4620693217682128896
		*J(p.Add(a, v(u(b))+304)) = 4606709090479180769
		*J(p.Add(a, v(u(b))+296)) = 4611212690106551265
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10909604
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 328)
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
func Fn42857(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var F, G, H, n, o, I, J, K, L, e, N, O, b, P, q, r d
	var Q, R, S, T, c, U, V, W, X, Y, s, Z, aa, t, w, ab d
	var ac, ad, ae, f, C, E, af d
	var ag, g, x, ah, ai, aj, h, y, ak, al, k, z, am, an, l, A i
	var ao i
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ag = m.G0
	g = ag - 16
	m.G0 = g
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(x) {
		if u(x) < 2146435072 {
			ah = Fn11984(m, l2, g)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			o = *D(p.Add(a, u(g)))
			switch ah & 3 {
			default:
				I = Fn11982(m, o, n)
				a = m.M
				e = I
			case 1:
				J = Fn11985(m, o, n, 1)
				a = m.M
				e = base.F64_neg(J)
			case 2:
				K = Fn11982(m, o, n)
				a = m.M
				e = base.F64_neg(K)
			case 3:
				L = Fn11985(m, o, n, 1)
				a = m.M
				e = L
			}
		} else {
			e = base.F64_sub(l2, l2)
		}
	} else {
		if u(x) < 1044816030 {
			e = d(1)
		} else {
			H = Fn11982(m, l2, d(0))
			a = m.M
			e = H
		}
	}
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(e, base.F64_mul(G, F))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = N
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	O = *D(p.Add(a, v(u(l0))+16))
	b = base.F64_mul(l2, O)
	aj = m.G0
	h = aj - 16
	m.G0 = h
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(y) {
		if u(y) < 2146435072 {
			ak = Fn11984(m, b, h)
			a = m.M
			q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			r = *D(p.Add(a, u(h)))
			switch ak & 3 {
			default:
				Q = Fn11982(m, r, q)
				a = m.M
				c = Q
			case 1:
				R = Fn11985(m, r, q, 1)
				a = m.M
				c = base.F64_neg(R)
			case 2:
				S = Fn11982(m, r, q)
				a = m.M
				c = base.F64_neg(S)
			case 3:
				T = Fn11985(m, r, q, 1)
				a = m.M
				c = T
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(y) < 1044816030 {
			c = d(1)
		} else {
			P = Fn11982(m, b, d(0))
			a = m.M
			c = P
		}
	}
	m.G0 = h + 16
	if ai != 1 {
		Z = *D(p.Add(a, u(l3)))
		an = m.G0
		l = an - 16
		m.G0 = l
		A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
		if 1072243195 < u(A) {
			if u(A) < 2146435072 {
				ao = Fn11984(m, b, l)
				a = m.M
				t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
				w = *D(p.Add(a, u(l)))
				switch ao & 3 {
				default:
					ab = Fn11985(m, w, t, 1)
					a = m.M
					f = ab
				case 1:
					ac = Fn11982(m, w, t)
					a = m.M
					f = ac
				case 2:
					ad = Fn11985(m, w, t, 1)
					a = m.M
					f = base.F64_neg(ad)
				case 3:
					ae = Fn11982(m, w, t)
					a = m.M
					f = base.F64_neg(ae)
				}
			} else {
				f = base.F64_sub(b, b)
			}
		} else {
			if u(A) < 1045430272 {
				f = b
			} else {
				aa = Fn11985(m, b, d(0), 0)
				a = m.M
				f = aa
			}
		}
		m.G0 = l + 16
		C = base.F64_div(Z, c)
		E = f
	} else {
		U = *D(p.Add(a, u(l3)))
		al = m.G0
		k = al - 16
		m.G0 = k
		z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
		if 1072243195 < u(z) {
			if u(z) < 2146435072 {
				am = Fn11984(m, b, k)
				a = m.M
				W = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
				X = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				Y = Fn11988(m, W, X, am&1)
				a = m.M
				s = Y
			} else {
				s = base.F64_sub(b, b)
			}
		} else {
			if u(z) < 1044381696 {
				s = b
			} else {
				V = Fn11988(m, b, d(0), 0)
				a = m.M
				s = V
			}
		}
		m.G0 = k + 16
		C = base.F64_mul(base.F64_mul(c, c), U)
		E = s
	}
	*D(p.Add(a, u(l3))) = C
	af = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_mul(E, af)
	return
}
func Fn43011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, k, c, l, n, o, g, q, r, e, s, t, f, w, x i
	var y j
	var z d
	_, _ = t, x
	h = m.G0
	b = h - 48
	m.G0 = b
	Fn43003(m, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn43012(m, b+4, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if o < 0 {
		goto d
	}
	g = l0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	Fn52178(m, 3902, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
f:
	f = b + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Fn43013(m, f, w)
	a = m.M
	x = Fn43014(m, f)
	a = m.M
	m.G0 = b + 48
	return base.B2i32(c == 0)
a:
	return 0
c:
	z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = z
	goto f
b:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = b + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn43013(m, e, s)
	a = m.M
	t = Fn43014(m, e)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
d:
	g = n
	goto e
}
func Fn43025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, f, E, g, q, k, r, F, l, s, n, G, K, t, d i
	var w, L, N i
	var e, x, y, z, o, A, C, O j
	D = m.G0
	c = D - 448
	m.G0 = c
	e = base.I64_extend_i32_u(l1)
	f = c + 437
	E = m.G0
	g = E - 16
	m.G0 = g
	if -1 < e {
	} else {
	}
	q = Fn65655(m, g+15, e)
	a = m.M
	k = f + q
	if q&1 != 0 {
		r = k + -1
		x = 10
		y = base.I64_div_u_s(e, x)
		F = base.I32_wrap_i64(e-y*x) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(F)
		l = r
		z = y
	} else {
		l = k
		z = e
	}
	if u(l) <= u(f) {
	} else {
		s = l
		o = z
		for {
			n = s + -2
			A = 100
			C = base.I64_div_u_s(o, A)
			G = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(o-C*A)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(G)
			if u(f) < u(n) {
				s = n
				o = C
				continue
			}
			break
			break
		}
	}
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(K)
	m.G0 = g + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 8))) = 0
	base.MemoryFill(m, c+12, i(0), i(413))
	t = 12
	d = c + t
	Fn12245(m, c+32, t, 9359917, c+437)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 420, 4))) = 71
	*I(p.Add(a, v(u(d))+416)) = 512536
	*I(p.Add(a, v(u(d))+16)) = 0
	*I(p.Add(a, v(u(d))+4)) = 1
	*I(p.Add(a, u(d))) = l2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(w)), 1500, 4))))
	L = Fn15017(m, w+776, c+12, O)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		return 0
	}
	m.G0 = c + 448
	return L
}
func Fn43595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, e, k, l, n, o, q i
	var r, s j
	f = m.G0
	c = f - 16
	m.G0 = c
	d = Fn9012(m, 24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))) = b(h)
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(d))) = r
	e = 8
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = -9223371933775560688
	k = Fn12247(m, c+15, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < n {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, o, q&2147483647)
	a = m.M
b:
	m.G0 = c + 16
	return k
a:
	return 0
}
func Fn43714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, c, e, b, k, l, n, f, o, g i
	var q j
	h = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l0
	*I(p.Add(a, u(l0))) = l0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d == l1 {
		goto a
	}
	c = d
b:
	e = 0
	b = Fn43553(m, l0, e, e, c+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = b
	o = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = o + 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g != l1 {
		c = g
		goto b
	}
a:
	return l0
c:
	l = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn43557(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn43774(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = 18082
	*I(p.Add(a, v(u(l0))+56)) = 18083
	*I(p.Add(a, v(u(l0))+52)) = 18084
	*I(p.Add(a, v(u(l0))+48)) = 18085
	*I(p.Add(a, v(u(l0))+40)) = 18086
	*I(p.Add(a, v(u(l0))+36)) = 18087
	*I(p.Add(a, v(u(l0))+32)) = 18088
	*I(p.Add(a, v(u(l0))+16)) = 18089
	*I(p.Add(a, v(u(l0))+12)) = 8
	*I(p.Add(a, v(u(l0))+4)) = 21
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = 40
	*I(p.Add(a, v(u(l0))+60)) = 18090
	c = i(*B(p.Add(a, k[15])))
	*I(p.Add(a, u(l0))) = c ^ 1
	return b
}
func Fn43911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h i
	var k j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 9916788
	*I(p.Add(a, v(u(l0))+8)) = 18161
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 10999204
	*I(p.Add(a, v(u(l0))+8)) = 18162
	b = Fn9012(m, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	k = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	g = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	c = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+8)) = 18163
	*I(p.Add(a, v(u(l1))+12)) = 9916788
c:
	*I(p.Add(a, u(l0))) = b
a:
	return l0
b:
	return 0
}
func Fn43995(m *base.Module, l0 int32) {
	a := m.M
	var s, t, k, l, c, d, w, x, n, y, e, z, o, A, C, q i
	var f, r, g, h, D, j i
	_ = C
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if s != 0 {
		goto a
	}
	t = 1
	*B(p.Add(a, v(u(l0))+16)) = b(t)
	k = *I(p.Add(a, u(l0)))
	l = l0 + 4
	if k == l {
		goto a
	}
	c = k
b:
	d = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	x = *I(p.Add(a, v(u(d))+36))
	if x < 0 {
		goto c
	}
	n = d + 40
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n+y<<2)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if z&15 != 0 {
		goto e
	}
	o = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if A == o {
		goto f
	}
e:
	C = Fn9547(m, e, 0)
	a = m.M
f:
	q = *I(p.Add(a, v(u(c))+4))
	if q == 0 {
		goto g
	}
	f = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r != 0 {
		f = r
		goto h
	}
	j = f
i:
	if j != l {
		c = j
		goto b
	}
a:
	return
c:
	n = w
	goto d
g:
	g = c
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != D {
		g = h
		goto j
	}
	j = h
	goto i
}
func Fn44044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, h, f, k, g, l, n, a i
	d = 0
	if l1 == d {
		a = d
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(c<<2)), 17905328, 4)))
	if h&524288 == 0 {
		goto b
	}
	if 52 <= u(c) {
		a = 1
		goto a
	}
	a = base.I32_wrap_i64(j(base.Ui64(j(2216065685782527)) >> (uint(base.I64_extend_i32_u(c)) % 64)))
a:
	return a & 1
b:
	if c == 9 {
		goto c
	}
	if c != 1 {
		a = d
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 524, 4)))
	k = i(*B(p.Add(b, base.MemoryEA(m, v(u(f)), 156, 1))))
	if k&1 != 0 {
		goto d
	}
	g = 1
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(f)), 169, 1))))
	if l != g {
		a = g
		goto a
	}
d:
	a = 0
	goto a
c:
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 1026, 1))))
	a = n ^ 1
	goto a
}
func Fn44143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, d, g, h, k i
	var e j
	a = Fn52690(m, l0, l1, l2)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 184, 4))) = d
	*I(p.Add(c, v(u(a))+152)) = d
	e = 0
	*J(p.Add(c, v(u(a))+144)) = e
	*I(p.Add(c, v(u(a))+132)) = d
	g = 1
	*B(p.Add(c, v(u(a))+128)) = b(g)
	*I(p.Add(c, v(u(a))+124)) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 256, 8))) = e
	*B(p.Add(c, v(u(a))+252)) = b(d)
	*I(p.Add(c, v(u(a))+120)) = 11010932
	*I(p.Add(c, u(a))) = 11010888
	*I(p.Add(c, v(u(a))+164)) = a + 88
	*I(p.Add(c, v(u(a))+160)) = a + 40
	h = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	k = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+136)) = h & k
	return a
}
func Fn44162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, e, k, d, l, n, o, q, r, s, t, f, w i
	var x, y, z, A, B, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	e = l0 + j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	d = 1
	l = *I(p.Add(a, v(u(e))+96))
	n = Fn44033(m, l0, l1, l+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = d
		goto b
	}
	q = Fn44031(m, l0, l1, b+12, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = d
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	f = l0 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	y = Fn44031(m, l0, l1, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = d
		goto b
	}
	A = Fn44032(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn44380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, d, k, l, n, o, q, r, s, t i
	e = m.G0
	c = e - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	g = Fn9478(m, f)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4))) = h
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(j)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	k = Fn44934(m, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(k)
	n = Fn44936(m, d, c+31, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+6)) = n
	q = *I(p.Add(a, v(u(l0))+120))
	*I(p.Add(a, v(u(c))+10)) = q
	r = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(c))+14)) = r
	s = Fn44031(m, l0+136, l1, c, 18)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 32
		return s
	}
a:
	return 0
}
func Fn44716(m *base.Module, l0 int32) {
	var c u
	a := m.M
	var aa, ab, ac, ad, ae, af, y, ag, ah, d, h, ai, j, k, aj, z i
	var ak, A, C, D, E, F, al, am, e, l, an, n, o, ao, G, ap i
	var H, J, K, L, N, aq, ar, f, q, as, r, s, at, O, au, P i
	var Q, R, S, av, T, aw, ax, g, t, ay, w, x, az, V, aA, W i
	var X, Y, Z, aB i
	_, _, _, _, _, _, _, _, _, _ = ac, ad, ae, af, ak, ap, au, av, aA, aB
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aa != 1 {
	} else {
		ab = 0
		*B(p.Add(a, u(l0))) = b(ab)
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+268)), 0, 4)))
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0+296)), 0, 4)))
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0+324)), 0, 4)))
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l0+352)), 0, 4)))
		y = l0 + 136
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
		if ag == 0 {
		} else {
			ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
			if ah == 0 {
			} else {
				d = l0 + 148
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(h), base.Ui32(h|-2147483648)))
					if h != ai {
						continue
					}
					break
					break
				}
				j = l0 + 144
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
					aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(k), base.Ui32(k+1)))
					if k != aj {
						continue
					}
					break
					break
				}
				z = 2147483647
				ak = Fn9368(m, j, z)
				a = m.M
				A = *I(p.Add(a, u(d)))
				if A&z == 0 {
				} else {
					C = A
					for {
						D = 0
						Fn9503(m, d, D, C, D)
						a = m.M
						E = *I(p.Add(a, u(d)))
						if E&2147483647 != 0 {
							C = E
							continue
						}
						break
						break
					}
				}
			}
		}
		F = l0 + 188
		al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
		if al == 0 {
		} else {
			am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
			if am == 0 {
			} else {
				e = l0 + 200
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					an = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(l), base.Ui32(l|-2147483648)))
					if l != an {
						continue
					}
					break
					break
				}
				n = l0 + 196
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(o), base.Ui32(o+1)))
					if o != ao {
						continue
					}
					break
					break
				}
				G = 2147483647
				ap = Fn9368(m, n, G)
				a = m.M
				H = *I(p.Add(a, u(e)))
				if H&G == 0 {
				} else {
					J = H
					for {
						K = 0
						Fn9503(m, e, K, J, K)
						a = m.M
						L = *I(p.Add(a, u(e)))
						if L&2147483647 != 0 {
							J = L
							continue
						}
						break
						break
					}
				}
			}
		}
		N = l0 + 84
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
		if aq == 0 {
		} else {
			ar = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
			if ar == 0 {
			} else {
				f = l0 + 96
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(q), base.Ui32(q|-2147483648)))
					if q != as {
						continue
					}
					break
					break
				}
				r = l0 + 92
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
					at = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(s), base.Ui32(s+1)))
					if s != at {
						continue
					}
					break
					break
				}
				O = 2147483647
				au = Fn9368(m, r, O)
				a = m.M
				P = *I(p.Add(a, u(f)))
				if P&O == 0 {
				} else {
					Q = P
					for {
						R = 0
						Fn9503(m, f, R, Q, R)
						a = m.M
						S = *I(p.Add(a, u(f)))
						if S&2147483647 != 0 {
							Q = S
							continue
						}
						break
						break
					}
				}
			}
		}
		av = *I(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 4)))
		T = l0 + 380
		aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
		if aw == 0 {
		} else {
			ax = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
			if ax == 0 {
			} else {
				g = l0 + 392
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
					ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(t), base.Ui32(t|-2147483648)))
					if t != ay {
						continue
					}
					break
					break
				}
				w = l0 + 388
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
					az = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(x), base.Ui32(x+1)))
					if x != az {
						continue
					}
					break
					break
				}
				V = 2147483647
				aA = Fn9368(m, w, V)
				a = m.M
				W = *I(p.Add(a, u(g)))
				if W&V == 0 {
				} else {
					X = W
					for {
						Y = 0
						Fn9503(m, g, Y, X, Y)
						a = m.M
						Z = *I(p.Add(a, u(g)))
						if Z&2147483647 != 0 {
							X = Z
							continue
						}
						break
						break
					}
				}
			}
		}
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0+432)), 0, 4)))
	}
	return
}
func Fn44758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, f, g, h, k, l, d, n i
	var o j
	_ = g
	c = 0
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+24)) = c
	*I(p.Add(a, v(u(l0))+20)) = 15060140
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if f == c {
		goto a
	}
	g = Fn28758(m, l0+12, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = l4
	return l0
b:
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if l != 1 {
		goto c
	}
	d = 0
	*I(p.Add(a, v(u(l0))+24)) = d
	*B(p.Add(a, v(u(l0))+28)) = b(d)
	n = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, n)
	a = m.M
	*J(p.Add(a, v(u(l0))+12)) = 0
c:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	return 0
}
func Fn44820(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, j, n, k, l, o, q, d, e, r i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
	} else {
		c = g
		for {
			h = c + -32
			*I(p.Add(a, v(u(l0))+8)) = h
			j = c + -4
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
			if n != 1 {
				d = h
			} else {
				k = 0
				*B(p.Add(a, u(j))) = b(k)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = k
				l = c + -20
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
				Fn9058(m, o)
				a = m.M
				*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 0
				q = *I(p.Add(a, v(u(l0))+8))
				d = q
			}
			if f != d {
				c = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, e, r-e)
		a = m.M
	}
	return l0
}
func Fn44853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, x, c, y, l, z, b, d, n, A, C, D, e, f, g, o i
	var q, r, s, t, h, j, k i
	_ = y
	w = m.G0
	if l0 == l1 {
		k = l0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	y = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	l = l2
e:
	z = *I(p.Add(a, v(u(l2))+4))
	if c < 0 {
		goto f
	}
	b = c
g:
	d = l0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = Fn9478(m, n)
	a = m.M
	if A != b {
		goto b
	}
	if b != -1 {
		goto i
	}
	Fn15192(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return k
d:
	l = x
	goto e
f:
	b = z
	goto g
k:
	k = j
	goto a
b:
	j = d + 4
	if j != l1 {
		d = j
		goto h
	}
	goto k
i:
	e = 0
	if b == e {
		h = e
		goto c
	}
	f = l
	g = n
	o = b
l:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto m
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto l
	}
	h = e
c:
	if h == 0 {
		k = d
		goto a
	}
	goto b
j:
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 0
m:
	h = q - r
	goto c
}
func Fn44866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, f, s, g, h, e, t, k, c, d, w, x, l, y, b i
	var z, n, o i
	var A, B j
	_ = z
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, v(u(l0))+8))
	if r < 0 {
		goto b
	}
	f = l0 + 12
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+s<<2+-4)), 0, 4)))
	h = l1 + 8
	e = Fn44867(m, g, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if e == 0 {
		goto a
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = e
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if c == 0 {
		goto f
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if B == A {
		k = c
		goto e
	}
f:
	if e == c {
		goto a
	}
	d = e
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if x != l2 {
		goto h
	}
	l = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *I(p.Add(a, u(d)))
	Fn44883(m, b+4, g, d)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = l
	if n == l {
		goto i
	}
	Fn44878(m, b+8, n)
	a = m.M
i:
	m.G0 = b + 16
	return
a:
	return
b:
	f = q
	goto c
d:
	return
h:
	o = *I(p.Add(a, u(d)))
	if o != c {
		d = o
		goto g
	}
	goto a
	goto a
}
func Fn44995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, h, j, e, l, f, n, o, q, r, c i
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6048, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 436, 4)))
	if j < 6 {
		c = d
		goto a
	}
	e = *I(p.Add(a, v(u(l2))+16))
	l = Fn9471(m, e, 462395)
	a = m.M
	if l != 0 {
		c = d
		goto a
	}
	f = 1
	n = *I(p.Add(a, v(u(l1))+v(k[21])))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 204, 4)))
	if o != f {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	Fn24116(m, l1, 3176, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = 2
a:
	m.G0 = b + 32
	return c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	Fn24117(m, l1, 3129, b+16)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = f
		goto a
	}
c:
	return 0
}
func Fn45047(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, d, x, O, e, P, Q, R, S, T, U, V, c, y, z, W i
	var X, A, Y, f, k, C, l, n, o, g, D, E, Z, F, q, G i
	var r, s, t, h, H, J, aa, K, ab, w, ac, L, ad, ae i
	var af j
	N = m.G0
	d = N - 16
	m.G0 = d
	x = Fn9012(m, 9272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	e = Fn24075(m, x, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 3380, 4))) = d + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	R = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4))) = e
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4404, 1))) = b(S)
	T = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+380)), 0, 4))) = e + 12
	U = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6204, 4))) = U
	V = *I(p.Add(a, v(u(d))+12))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4260, 4)))
	y = 228328
	z = 61366
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if X != 1 {
		goto f
	}
	A = 0
	*I(p.Add(a, v(u(c))+72)) = A
	*B(p.Add(a, v(u(c))+76)) = b(A)
	Y = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, Y)
	a = m.M
f:
	f = 0
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = f
	*I(p.Add(a, v(u(c))+64)) = f
	*I(p.Add(a, v(u(c))+60)) = 9359917
	*I(p.Add(a, v(u(c))+68)) = W
	k = Fn9478(m, y)
	a = m.M
	if k == f {
		goto g
	}
	C = 95
	if u(k) < u(C) {
		goto h
	}
	l = C
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = l
	n = y
	o = l
	g = c + 100
j:
	if o == 0 {
		goto k
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(D)
	E = 1
	if D != 0 {
		n = n + E
		o = o + -1
		g = g + E
		goto j
	}
a:
	q = Fn9478(m, z)
	a = m.M
	if q == 0 {
		goto l
	}
	G = 255
	if u(q) < u(G) {
		goto m
	}
	r = G
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = r
	s = r
	t = z
	h = c + 564
o:
	if s == 0 {
		goto p
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(H)
	J = 1
	if H != 0 {
		s = s + -1
		t = t + J
		h = h + J
		goto o
	}
b:
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 853, 1))) = b(ab)
	*I(p.Add(a, v(u(c))+824)) = 2147483647
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if w == 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4260, 4)))
	if ac != c {
		goto c
	}
	L = 1
	base.AtomicStore32_8(m, w, i(9081), L)
	ad = *I(p.Add(a, v(u(c))+872))
	base.AtomicStore32_8(m, ad, i(9082), L)
c:
	ae = *I(p.Add(a, v(u(d))+12))
	m.G0 = d + 16
	return ae
e:
	Q = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, x, 9272)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
d:
	return 0
g:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = F
	*B(p.Add(a, v(u(c))+100)) = b(F)
	goto a
h:
	l = k
	goto i
k:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Z)
	goto a
l:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = K
	*B(p.Add(a, v(u(c))+564)) = b(K)
	goto b
m:
	r = q
	goto n
p:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(aa)
	goto b
}
func Fn45352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, q, r, s, t, c i
	var w, x, y, z, A, B i
	_, _, _, _ = g, l, r, A
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = Fn45983(m, d, f, l0, 15060140)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = Fn45983(m, d, k, l0+12, 15060140)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = Fn45983(m, d, q, l0+24, 15060140)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(b)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if c == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 168, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 245 {
		goto b
	}
	A = Fn11016(m, c, l0+40)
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
func Fn45488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, W, e, O, X, h, Y, d, Z, P, t, c, f, j, k, l i
	var n, Q, w, x, y, R, z, aa, A, C, D, o, E, F, G, S i
	var H, ab, J, K, q, T, L, r, s, N, ac, ad, ae, U, V i
	_, _, _ = Y, aa, ab
	g = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	O = e + 4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	Y = base.B2i32(h < g)
	if h < g {
		goto b
	}
	d = l1 + 8
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h < g {
		goto d
	}
	P = h
e:
	t = d + P<<2
	if t != d {
		goto f
	}
	r = d
	s = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = s
	*I(p.Add(a, u(O))) = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if N != ac {
		U = g
		V = N
		goto g
	}
	ad = Fn45490(m, l1, N, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto h
	}
	U = 1
	V = ad
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(U)
	*I(p.Add(a, u(l0))) = V
	m.G0 = e + 16
	return
b:
	d = X
	goto c
d:
	P = Z
	goto e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = d
	j = t
	k = (t - d) >> 2
i:
	l = i(u(k) >> 1)
	n = f + l<<2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if u(c) <= u(Q) {
		goto j
	}
	q = n + 4
	T = j
	L = k + (l ^ -1)
k:
	if L != 0 {
		f = q
		j = T
		k = L
		goto i
	}
	r = q
	s = q
	goto a
j:
	if !(u(Q) <= u(c)) {
		q = f
		T = n
		L = l
		goto k
	}
	if k == 1 {
		D = f
		goto l
	}
	w = f
	x = l
m:
	y = i(u(x) >> 1)
	R = w + y<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aa = base.B2i32(u(z) < u(c))
	if u(z) < u(c) {
		goto n
	}
	A = w
o:
	if u(z) < u(c) {
		goto p
	}
	C = y
q:
	if C != 0 {
		w = A
		x = C
		goto m
	}
	D = A
l:
	o = n + 4
	if j == o {
		r = D
		s = o
		goto a
	}
	E = o
	F = (j - o) >> 2
r:
	G = i(u(F) >> 1)
	S = E + G<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ab = base.B2i32(u(c) < u(H))
	if u(c) < u(H) {
		goto s
	}
	J = S + 4
t:
	if u(c) < u(H) {
		goto u
	}
	K = F + (G ^ -1)
v:
	if K != 0 {
		E = J
		F = K
		goto r
	}
	r = D
	s = J
	goto a
n:
	A = R + 4
	goto o
p:
	C = x + (y ^ -1)
	goto q
s:
	J = E
	goto t
u:
	K = G
	goto v
h:
	return
}
func Fn45581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, l, c, d, n, o, q, r, f, s, t, b, w, x, y, z i
	var A, e, g, B j
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	A = *J(p.Add(a, base.MemoryEA(m, 0, 14769348, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4316, 8))) = A
	d = *I(p.Add(a, v(u(l1))+v(k[22])))
	if d == h {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(q))
b:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = f
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9712), 4)))))
	if s == f {
		goto d
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 10000000
	t = m.G0
	b = t - 16
	m.G0 = b
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if e < 1 {
		goto a
	}
	g = base.I64_div_u_s(e, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	B = g*3294967296 + e
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(B)
	w = m.G1
f:
	x = Fn9094(m, b, b)
	a = m.M
	if x != -1 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4)))
	if y == 27 {
		goto f
	}
a:
	m.G0 = b + 16
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9712), 4)))))
	if z != 0 {
		goto e
	}
d:
	*I(p.Add(a, v(u(l1))+v(k[23]))) = 0
	m.G0 = c + 16
	return
c:
	return
}
func Fn45613(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, j, k, l, n, o, q i
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if d != 1 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	if b == 0 {
		goto a
	}
	Fn28622(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
a:
	g = 0
	*H(p.Add(a, v(u(l0))+4)) = h(g)
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < j {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+32))
	l = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, k, l&2147483647)
	a = m.M
c:
	n = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, v(u(l0))+24))
	Fn9018(m, o, q&2147483647)
	a = m.M
d:
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn45722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, k, g, l, n, o, q, e, b, r, s, h, j, t i
	_ = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = k
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	l = Fn45753(m, l0, d<<1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	if l != 0 {
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, v(u(l0))+4))
	e = o
	b = q
e:
	r = *I(p.Add(a, v(u(l0))+8))
	s = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	h = l0 + 8
i:
	if b < 0 {
		goto j
	}
	j = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+j<<2)), 0, 4))) = t
g:
	return
a:
	d = f
	goto b
c:
	g = 4
	goto d
f:
	return
h:
	h = r
	goto i
j:
	j = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn45917(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q i
	var r, s, t j
	_, _, _ = e, h, o
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	*I(p.Add(a, v(u(b))+4)) = 11014632
	c = l0 + 128
	*I(p.Add(a, v(u(b))+8)) = c
	e = Fn45171(m, c, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	h = 0
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(0), 8)))))
	k = *I(p.Add(a, v(u(l0))+80))
	l = *I(p.Add(a, v(u(l0))+60))
	s = j(*U(p.Add(a, v(u(l0))+36)))
	t = base.I64_rem_u_s(r&9223372036854775807, s)
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+l*base.I32_wrap_i64(t), i(0), 4)))))
	*I(p.Add(a, v(u(b))+4)) = 11014632
	o = Fn45176(m, b+4)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 16
		return n
	}
a:
	return 0
}
func Fn45952(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, d, h, k, l, e, n, o, q, r, s, t, w i
	var x j
	_, _, _ = h, r, t
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	h = Fn9563(m, d+4, f)
	a = m.M
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	e = Fn44930(m, l0+8, l+168)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	Fn45951(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	t = Fn20357(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.G0 = c + 16
	return e
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = Fn20357(m, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn46274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, k, l, n, o, q, r, s, t, w i
	var x, y, z i
	var A, B, C, D j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	A = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	B = m.T0[g].(func(*base.Module, i) j)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	if A != B {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return base.B2i32(u(l) < u(r))
	}
a:
	return 0
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	C = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	D = m.T0[y].(func(*base.Module, i) j)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return base.B2i32(v(C) < v(D))
}
func Fn46369(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, d, q, f, g, b, h, e, r, s, t, w, x, y, z i
	var A, j, c, B, k, l i
	_ = B
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 304, 4)))
	d = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f == g {
		goto b
	}
	b = f
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = h + 32
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 1 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	return 1
b:
	return 0
a:
	return 0
c:
	j = b + 4
	c = *I(p.Add(a, v(u(d))+4))
	B = base.B2i32(b == c)
	if b == c {
		goto e
	}
	k = j
f:
	if b == c {
		goto g
	}
	l = j
h:
	if l != g {
		b = k
		goto d
	}
	goto b
e:
	k = b
	goto f
g:
	l = c
	goto h
}
func Fn46396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, d, e, j, k i
	c = l3
	if 2147483640 <= u(c) {
		goto b
	}
	if 10 < u(c) {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	d = l0
d:
	e = l2 - l1
	if l2 == l1 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, e)
a:
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(j)
	return
b:
	Fn11140(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = c | 7
	g = Fn11139(m, l0, f+1, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
		*I(p.Add(a, u(l0))) = g
		*I(p.Add(a, v(u(l0))+4)) = c
		d = g
		goto d
	}
e:
	return
}
func Fn46431(m *base.Module) int32 {
	c := m.M
	var f, a, g, h, k, d i
	var e j
	f = m.G0
	a = Fn52206(m, 104, 16)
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
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
			*J(p.Add(c, v(u(a))+8)) = -1
			k = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(k)
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 4))) = 11059424
			*I(p.Add(c, u(a))) = 11059244
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			base.MemoryFill(m, a+36, i(0), i(48))
			e = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a+96)), 0, 8))) = e
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 88, 8))) = e
		}
		if a != 0 {
			d = a + 32
		} else {
			d = 0
		}
		return d
	}
}
func Fn46441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, b, o, q, r, s, t, w, h, c, x, y, z, A i
	var B, C, j, d, D, E, k, e, F, G, f, H, J i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46515(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	b = *I(p.Add(a, v(u(l1))+100))
	if b == 0 {
		goto c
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
		goto d
	}
	s = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, s)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
c:
	t = *I(p.Add(a, v(u(l1))+84))
	Fn46465(m, l1+80, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = l1 + 64
	c = *I(p.Add(a, v(u(l1))+68))
	if c == 0 {
		goto e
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
		goto f
	}
	A = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, A)
	a = m.M
f:
	Fn9058(m, c)
	a = m.M
e:
	B = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46462(m, j, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46462(m, j, E)
	a = m.M
	Fn9058(m, d)
	a = m.M
g:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46467(m, k, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46467(m, k, G)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46461(m, l1, H)
	a = m.M
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46461(m, l1, J)
	a = m.M
	Fn9058(m, f)
	a = m.M
i:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46471(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46471(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46472(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46469(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46469(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46473(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46473(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46468(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46468(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46477(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46477(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46472(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46475(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46475(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46478(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46478(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46474(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46474(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46482(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46482(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46465(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46480(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46480(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46483(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46483(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46479(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46479(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46487(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46487(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46465(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46485(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46485(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46488(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46488(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46484(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46484(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46492(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46492(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46472(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46490(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46490(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46493(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46493(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46489(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46489(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46497(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46497(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46498(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+52))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46495(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46495(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46499(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46499(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46494(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46494(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46503(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46503(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46465(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46501(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46501(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46504(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46504(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46500(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46500(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46508(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46508(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46465(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46506(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46506(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46509(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46509(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46505(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46505(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, g, c, o, q, r, s, h, b, t, w, x, y, z, A i
	var j, d, B, C, k, e, D, E, f, F, G i
	if l1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	Fn46516(m, l1+112, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + 96
	c = *I(p.Add(a, v(u(l1))+100))
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46513(m, g, o)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46513(m, g, q)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	r = *I(p.Add(a, v(u(l1))+84))
	Fn46472(m, l1+80, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 64
	b = *I(p.Add(a, v(u(l1))+68))
	if b == 0 {
		goto d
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
		goto e
	}
	y = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, y)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	z = *I(p.Add(a, v(u(l1))+52))
	Fn46466(m, l1+48, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1 + 32
	d = *I(p.Add(a, v(u(l1))+36))
	if d == 0 {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46511(m, j, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46511(m, j, C)
	a = m.M
	Fn9058(m, d)
	a = m.M
f:
	k = l1 + 16
	e = *I(p.Add(a, v(u(l1))+20))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46514(m, k, D)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46514(m, k, E)
	a = m.M
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46510(m, l1, F)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46510(m, l1, G)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	Fn9018(m, l1, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn46575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, c, e, y, z, A, P, Q, C, h, j, R, S, k, l, n i
	var T, o, D, f, E, U, V, F, q, G, r, W, s, X, Y, d i
	var H, Z, aa, g, ab, K, ac, ad, ae, t, w, x, af, L, N i
	O = m.G0
	c = O - 32
	m.G0 = c
	e = c + 28
	y = c + 24
	z = l1 + 4
	if l2 == z {
		goto c
	}
	A = l2 + 16
	P = Fn25398(m, l3, A)
	a = m.M
	if -1 < base.I32_extend8_s(P) {
		goto d
	}
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == Q {
		s = l2
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C != 0 {
		goto f
	}
	h = l2
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h == R {
		h = j
		goto g
	}
	r = j
h:
	W = Fn25398(m, r+16, l3)
	a = m.M
	if -1 < base.I32_extend8_s(W) {
		goto b
	}
	s = r
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if X != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = l2
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if H != 0 {
		L = H
		N = 0
		goto j
	}
	Fn46577(m, c+12, l1, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto k
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	g = *I(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = aa
	*I(p.Add(a, u(d))) = g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if K == 0 {
		goto l
	}
	*I(p.Add(a, u(l1))) = K
l:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, ac, g)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ad + 1
	ae = *I(p.Add(a, v(u(c))+12))
	t = 0
	*I(p.Add(a, v(u(c))+12)) = t
	w = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(w))) = t
	if x == t {
		goto m
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))))
	if af != 1 {
		goto n
	}
	Fn46582(m, x+16)
	a = m.M
n:
	Fn9018(m, x, 40)
	a = m.M
m:
	L = ae
	N = 1
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(N)
	*I(p.Add(a, u(l0))) = L
	m.G0 = c + 32
	return
b:
	Y = Fn46580(m, l1, e, l3)
	a = m.M
	d = Y
	goto a
f:
	q = C
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if G != 0 {
		q = G
		goto o
	}
	r = q
	goto h
d:
	S = Fn25398(m, A, l3)
	a = m.M
	if -1 < base.I32_extend8_s(S) {
		goto p
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if k != 0 {
		goto q
	}
	l = l2
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != T {
		l = n
		goto r
	}
	f = n
s:
	E = l2 + 4
	if f == z {
		F = k
		goto t
	}
	U = Fn25398(m, l3, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(U) {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = V
t:
	if F != 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = E
	goto a
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = y
	goto a
q:
	o = k
v:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if D != 0 {
		o = D
		goto v
	}
	f = o
	goto s
u:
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
func Fn46672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, d, e, j, k i
	c = l3
	if 2147483640 <= u(c) {
		goto b
	}
	if 10 < u(c) {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	d = l0
d:
	e = l2 - l1
	if l2 == l1 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, e)
a:
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(j)
	return
b:
	Fn11140(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = c | 7
	g = Fn11139(m, l0, f+1, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
		*I(p.Add(a, u(l0))) = g
		*I(p.Add(a, v(u(l0))+4)) = c
		d = g
		goto d
	}
e:
	return
}
func Fn46674(m *base.Module, l0 int64) int64 {
	a := m.M
	var f, b, c, g, h, k, l, n, o, q, r, s, d, e i
	f = m.G0
	b = f - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i, i, j))(m, c, b+8, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	m.G0 = b + 48
	d = 100
	e = 10000
	return base.I64_extend_i32_u(o+(n*d+l*e))*1000000 + base.I64_extend_i32_u(s+(r*d+q*e))
}
func Fn47165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, d, n, o, e, q, r, f, k, G, b, s, t, H, K, L i
	var w, x, y, z, g, N, c, A, C, O, P, Q, R, S, D, E i
	var T i
	var h, l, U j
	_, _, _, _, _, _ = G, K, N, O, Q, T
	F = m.G0
	d = F - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o != 0 {
		goto f
	}
a:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if L != 0 {
		goto b
	}
	w = l0 + 32
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x != 0 {
		goto g
	}
b:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if P != 0 {
		goto h
	}
	Q = Fn47168(m, l0+64, l1+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
h:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if S != 0 {
		goto c
	}
	D = l0 + 96
	E = Fn47292(m, D, l1+88)
	a = m.M
	if E != l0+100 {
		goto j
	}
c:
	m.G0 = d + 16
	return
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	q = l0 + 4
	r = q
	f = o
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	G = base.B2i32(u(k) < u(e))
	if u(k) < u(e) {
		goto l
	}
	b = f
m:
	if u(k) < u(e) {
		goto n
	}
	s = 0
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 4)))
	if t != 0 {
		r = b
		f = t
		goto k
	}
	if b == q {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(e) < u(H) {
		goto d
	}
	K = Fn47287(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
l:
	b = r
	goto m
n:
	s = 4
	goto o
g:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	y = l0 + 36
	z = y
	g = x
p:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	N = base.B2i32(v(l) < v(h))
	if v(l) < v(h) {
		goto q
	}
	c = g
r:
	if v(l) < v(h) {
		goto s
	}
	A = 0
t:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = c
		g = C
		goto p
	}
	if c == y {
		goto e
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(h) < v(U) {
		goto e
	}
	O = Fn47288(m, w, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
q:
	c = z
	goto r
s:
	A = 4
	goto t
i:
	return
j:
	T = Fn47293(m, D, E)
	a = m.M
	goto c
}
func Fn47179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47182(m, l0+64, l1+36)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 64
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47314(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47315(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47319(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47194(m, l0+64, l1+36)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 64
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47333(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47334(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47338(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47206(m, l0+64, l1+40)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 84
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47352(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47353(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47357(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47218(m, l0+64, l1+40)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 84
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47371(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47372(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47376(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47230(m, l0+64, l1+36)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 64
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47390(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47391(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47395(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47242(m, l0+64, l1+40)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 100
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47409(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47410(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47414(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47254(m, l0+64, l1+40)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 84
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47428(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47429(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47433(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47266(m, l0+64, l1+40)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 84
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47447(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47448(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47452(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, f, r, s, g, t, w, h, o, Q, b, x, y, R, S, T i
	var z, A, C, D, k, U, c, E, F, V, W, X, Y, Z, G, l i
	var H, K, d, L, aa, e, N, O, ab i
	var n, q, ac j
	_, _, _, _, _, _, _ = Q, S, U, V, X, aa, ab
	P = m.G0
	f = P - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s != 0 {
		goto g
	}
a:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if T != 0 {
		goto b
	}
	z = l0 + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		goto h
	}
b:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if W != 0 {
		goto i
	}
	X = Fn47278(m, l0+64, l1+36)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 1))))
	if Z != 0 {
		goto c
	}
	G = l0 + 96
	l = l1 + 64
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		goto k
	}
c:
	m.G0 = f + 16
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	t = l0 + 4
	w = t
	h = s
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Q = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto m
	}
	b = h
n:
	if u(o) < u(g) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	if y != 0 {
		w = b
		h = y
		goto l
	}
	if b == t {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(g) < u(R) {
		goto d
	}
	S = Fn47466(m, l0, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
d:
	goto a
m:
	b = w
	goto n
o:
	x = 4
	goto p
h:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 8, 8)))
	C = l0 + 36
	D = C
	k = A
q:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	U = base.B2i32(v(q) < v(n))
	if v(q) < v(n) {
		goto r
	}
	c = k
s:
	if v(q) < v(n) {
		goto t
	}
	E = 0
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+E)), 0, 4)))
	if F != 0 {
		D = c
		k = F
		goto q
	}
	if c == C {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) < v(ac) {
		goto e
	}
	V = Fn47467(m, z, c)
	a = m.M
	Fn9058(m, c)
	a = m.M
e:
	goto b
r:
	c = D
	goto s
t:
	E = 4
	goto u
j:
	return
k:
	K = l0 + 100
	d = H
	L = K
v:
	aa = base.B2i32(u(d+16) < u(l))
	if u(d+16) < u(l) {
		goto w
	}
	e = d
x:
	if u(d+16) < u(l) {
		goto y
	}
	N = 0
z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	if O != 0 {
		d = O
		L = e
		goto v
	}
	if e == K {
		goto f
	}
	if u(l) < u(e+16) {
		goto f
	}
	ab = Fn47471(m, G, e)
	a = m.M
	Fn9058(m, e)
	a = m.M
f:
	goto c
w:
	e = L
	goto x
y:
	N = 4
	goto z
}
func Fn47306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, e i
	var o, q, r, s j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = r
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = s
	return l0
a:
	k = *I(p.Add(a, v(u(l1))+24))
	l = *I(p.Add(a, v(u(l1))+28))
	Fn16351(m, d, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn47368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, e i
	var o, q, r, s j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = r
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = s
	return l0
a:
	k = *I(p.Add(a, v(u(l1))+24))
	l = *I(p.Add(a, v(u(l1))+28))
	Fn16351(m, d, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn47387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, e i
	var o, q, r, s j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = r
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = s
	return l0
a:
	k = *I(p.Add(a, v(u(l1))+24))
	l = *I(p.Add(a, v(u(l1))+28))
	Fn16351(m, d, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn47444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, e i
	var o, q, r, s j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = r
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = s
	return l0
a:
	k = *I(p.Add(a, v(u(l1))+24))
	l = *I(p.Add(a, v(u(l1))+28))
	Fn16351(m, d, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn47463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, e i
	var o, q, r, s j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = r
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = s
	return l0
a:
	k = *I(p.Add(a, v(u(l1))+24))
	l = *I(p.Add(a, v(u(l1))+28))
	Fn16351(m, d, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn48384(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389440))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389440)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48385(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389436, 4))) = h
	Fn8949(m, 18389440)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389436, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389440)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48396(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389456))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389456)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48397(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389452, 4))) = h
	Fn8949(m, 18389456)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389452, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389456)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, l, n, o, c, q, r, d, e, s, f, t, w, x, g i
	var y, z i
	var h, A j
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b+8), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA32(m, u(b), 0, 8))) = 0
	l = Fn48410(m, l0, l1, l2, b, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		t = i(m.ExcTag)
		A = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		w = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
		if -1 < w {
		} else {
			x = *I(p.Add(a, u(b)))
			Fn9058(m, x)
			a = m.M
		}
		{
			m.ExcTag = u(t)
			m.ExcVals[0] = v(A)
			m.ExcPending = 1
		}
		return 0
	}
	if l != 0 {
		g = 1
	} else {
		o = m.G0
		c = o - 16
		m.G0 = c
		q = *I(p.Add(a, u(b)))
		r = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
		if r < 0 {
			d = q
		} else {
			d = b
		}
		e = 0
		h = Fn65659(m, d, e, c+12)
		a = m.M
		s = *I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16)))
		f = base.B2i32(4294967295 < v(h)) | base.B2i32(s != e)
		if f != 0 {
		} else {
			*U(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4))) = u(h)
		}
		m.G0 = c + 16
		g = f
	}
	y = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
	if -1 < y {
	} else {
		z = *I(p.Add(a, u(b)))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = b + 16
	return g
}
func Fn48425(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o, q j
	d = m.G0
	b = Fn9013(m, 24, 9685386)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 12884901893
	*I(p.Add(a, u(b))) = 11028120
	c = b + 12
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		goto c
	}
	o = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = g
	return b
b:
	return b
a:
	return 0
c:
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	Fn16351(m, c, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9016(m, b)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn48442(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389496))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389496)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48443(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389492, 4))) = h
	Fn8949(m, 18389496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389492, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389496)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48446(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389504))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389504)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48447(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389500, 4))) = h
	Fn8949(m, 18389504)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389500, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389504)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48475(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, g, h, k, d i
	var e j
	f = m.G0
	a = Fn52206(m, 104, 16)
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
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
			*J(p.Add(c, v(u(a))+8)) = -1
			k = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(k)
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 4))) = 11059424
			*I(p.Add(c, u(a))) = 11059244
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			base.MemoryFill(m, a+36, i(0), i(48))
			e = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a+96)), 0, 8))) = e
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 88, 8))) = e
		}
		if a != 0 {
			d = a + 32
		} else {
			d = 0
		}
		return d
	}
}
func Fn48507(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389560))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389560)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48508(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389556, 4))) = h
	Fn8949(m, 18389560)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389556, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48549(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389600))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389600)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48550(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389596, 4))) = h
	Fn8949(m, 18389600)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389596, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389600)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, c, e, y, z, A, P, Q, C, j, k, R, T, l, n, o i
	var U, q, D, f, E, V, W, F, r, G, s, X, t, Y, Z, d i
	var H, aa, ab, g, ac, K, ad, ae, af, w, x, h, ag, ah, ai, L i
	var N i
	O = m.G0
	c = O - 32
	m.G0 = c
	e = c + 28
	y = c + 24
	z = l1 + 4
	if l2 == z {
		goto d
	}
	A = l2 + 16
	P = Fn25398(m, l3, A)
	a = m.M
	if -1 < base.I32_extend8_s(P) {
		goto e
	}
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == Q {
		t = l2
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C != 0 {
		goto g
	}
	j = l2
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j == R {
		j = k
		goto h
	}
	s = k
i:
	X = Fn25398(m, s+16, l3)
	a = m.M
	if -1 < base.I32_extend8_s(X) {
		goto b
	}
	t = s
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if Y != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = l2
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if H != 0 {
		L = H
		N = 0
		goto k
	}
	Fn48848(m, c+12, l1, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	g = *I(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = ab
	*I(p.Add(a, u(d))) = g
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if K == 0 {
		goto m
	}
	*I(p.Add(a, u(l1))) = K
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, ad, g)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ae + 1
	af = *I(p.Add(a, v(u(c))+12))
	w = 0
	*I(p.Add(a, v(u(c))+12)) = w
	x = c + 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = w
	if h == w {
		goto n
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))))
	if ag != 1 {
		goto c
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 27, 1))))
	if -1 < ah {
		goto c
	}
	ai = *I(p.Add(a, v(u(h))+16))
	Fn9058(m, ai)
	a = m.M
c:
	Fn9018(m, h, 28)
	a = m.M
n:
	L = af
	N = 1
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(N)
	*I(p.Add(a, u(l0))) = L
	m.G0 = c + 32
	return
b:
	Z = Fn48851(m, l1, e, l3)
	a = m.M
	d = Z
	goto a
g:
	r = C
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if G != 0 {
		r = G
		goto o
	}
	s = r
	goto i
e:
	T = Fn25398(m, A, l3)
	a = m.M
	if -1 < base.I32_extend8_s(T) {
		goto p
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l != 0 {
		goto q
	}
	n = l2
r:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != U {
		n = o
		goto r
	}
	f = o
s:
	E = l2 + 4
	if f == z {
		F = l
		goto t
	}
	V = Fn25398(m, l3, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(V) {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = W
t:
	if F != 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = E
	goto a
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = y
	goto a
q:
	q = l
v:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D != 0 {
		q = D
		goto v
	}
	f = q
	goto s
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	d = f
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = t
	d = t + 4
	goto a
l:
	return
}
func Fn48756(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, l, d, n, o, q, c, r, s, t, e, w i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	f = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	d = Fn48549(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 91686
	if t < 0 {
		goto c
	}
	e = c
d:
	*I(p.Add(a, u(b))) = e
	Fn52178(m, 3506, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(f == -1)
a:
	return 0
c:
	e = s
	goto d
}
func Fn48768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, l, n, o, q, d, e, b, f, r, s, t, g, c, w, h i
	var j, x, y, z i
	_, _, _, _ = l, o, w, y
	Fn46690(m, l1, 5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn46691(m, l1, l3, base.I64_extend_i32_u(l4))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn48769(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if d == e {
		goto b
	}
	b = d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 336, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, f+32, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = b + 4
	c = *I(p.Add(a, v(u(l2))+4))
	w = base.B2i32(b == c)
	if b == c {
		goto d
	}
	h = g
e:
	if b == c {
		goto f
	}
	j = g
g:
	if j != e {
		b = h
		goto c
	}
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l1))+16)) = x + -8
	y = Fn48770(m, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
d:
	h = b
	goto e
f:
	j = c
	goto g
}
func Fn48858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, d, n, e, f, g, o, q, r, h, s i
	var t, w, k, x j
	l = m.G0
	b = l - 16
	m.G0 = b
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	d = c & 1024
	if d == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+16))
	e = c & 4096
	if e != 0 {
		goto b
	}
	f = n
c:
	t = j(*S(p.Add(a, v(u(l1))+21)))
	w = *J(p.Add(a, u(l1)))
	if e != 0 {
		goto d
	}
	k = w
e:
	g = Fn18321(m, b+4, f, base.I32_wrap_i64(k))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(a, u(l0)))
	Fn9058(m, r)
	a = m.M
g:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(l0))) = x
	h = 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = s
a:
	m.G0 = b + 16
	return base.B2i32(d == 0)
b:
	f = l1
	goto c
d:
	k = 21 - t
	goto e
f:
	return 0
}
func Fn48923(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11061292
	*I(p.Add(a, u(l0))) = 11061100
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+63)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+52))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+51)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+40))
		Fn9058(m, g)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11061592
	*I(p.Add(a, u(l0))) = 11061464
	h = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, j)
		a = m.M
	}
	return l0
}
func Fn49285(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, l, d, n, o, q, c, r, s, t, e, w i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	f = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	d = Fn48421(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 91686
	if t < 0 {
		goto c
	}
	e = c
d:
	*I(p.Add(a, u(b))) = e
	Fn52178(m, 3506, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(f == -1)
a:
	return 0
c:
	e = s
	goto d
}
func Fn49543(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, l, d, n, o, q, c, r, s, t, e, w i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 332, 4)))
	f = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	d = Fn48497(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 91652
	if t < 0 {
		goto c
	}
	e = c
d:
	*I(p.Add(a, u(b))) = e
	Fn52178(m, 3506, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(f == -1)
a:
	return 0
c:
	e = s
	goto d
}
func Fn50131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, l, n, o, q, d, e, b, f, r, s, t, g, c, w, h i
	var j, x, y, z i
	_, _, _, _ = l, o, w, y
	Fn46690(m, l1, 5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn46691(m, l1, l3, base.I64_extend_i32_u(l4))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn48769(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if d == e {
		goto b
	}
	b = d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 172, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, f+32, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = b + 4
	c = *I(p.Add(a, v(u(l2))+4))
	w = base.B2i32(b == c)
	if b == c {
		goto d
	}
	h = g
e:
	if b == c {
		goto f
	}
	j = g
g:
	if j != e {
		b = h
		goto c
	}
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l1))+16)) = x + -8
	y = Fn48770(m, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
d:
	h = b
	goto e
f:
	j = c
	goto g
}
func Fn50418(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x j
	_, _ = f, k
	d = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	*J(p.Add(a, v(u(l0))+8)) = -1
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11080912
	*I(p.Add(a, u(l0))) = 11080740
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = 0
	f = Fn11138(m, l0+36, 9359917)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		x = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = d
		k = 11081004
		c = *I(p.Add(a, base.MemoryEA(m, 11081004, 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, 11081004, 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = n
		o = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-20)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, 11081004, 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4))) = r
		s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
		if -1 < s {
		} else {
			t = *I(p.Add(a, v(u(l0))+16))
			Fn9058(m, t)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(x)
			m.ExcPending = 1
		}
		return 0
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))) = b(w)
	*I(p.Add(a, v(u(l0))+48)) = 1
	base.MemoryFill(m, l0+56, i(0), i(132))
	return l0
}
func Fn50479(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, l, d, n, o, q, c, r, s, t, e, w i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	f = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	d = Fn48497(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 91686
	if t < 0 {
		goto c
	}
	e = c
d:
	*I(p.Add(a, u(b))) = e
	Fn52178(m, 3506, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(f == -1)
a:
	return 0
c:
	e = s
	goto d
}
func Fn51221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, o, q, h, k, r, l, n, s i
	var t, e, w, x j
	var y d
	c = 0
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = t
	f = 8
	g = l1 + f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = o
	*I(p.Add(a, u(g))) = c
	e = 0
	*J(p.Add(a, u(l1))) = e
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = y
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(q)
	h = 36
	k = l1 + h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = r
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = w
	*J(p.Add(a, v(u(l1))+28)) = e
	*I(p.Add(a, u(k))) = c
	l = 48
	n = l1 + l
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = s
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = x
	*J(p.Add(a, v(u(l1))+40)) = e
	*I(p.Add(a, u(n))) = c
	return l0
}
func Fn51249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, o, q, h, k, r, l, n, s i
	var t, e, w, x j
	var y d
	c = 0
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = t
	f = 8
	g = l1 + f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = o
	*I(p.Add(a, u(g))) = c
	e = 0
	*J(p.Add(a, u(l1))) = e
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = y
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(q)
	h = 36
	k = l1 + h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = r
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = w
	*J(p.Add(a, v(u(l1))+28)) = e
	*I(p.Add(a, u(k))) = c
	l = 48
	n = l1 + l
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = s
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = x
	*J(p.Add(a, v(u(l1))+40)) = e
	*I(p.Add(a, u(n))) = c
	return l0
}
func Fn51698(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, d i
	e = m.G0
	c = e - 16
	m.G0 = c
	a = Fn52206(m, 48, 16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 11110744
	*I(p.Add(b, u(a))) = 11110628
	base.MemoryFill(m, a+8, i(0), i(36))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l0
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a
	Fn46123(m, l0+232, c+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = c + 16
	if a != 0 {
		goto d
	}
	d = 0
e:
	return d
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	b = m.M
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
	d = a + 4
	goto e
}
func Fn51700(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, d i
	e = m.G0
	c = e - 16
	m.G0 = c
	a = Fn52206(m, 48, 16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 11110460
	*I(p.Add(b, u(a))) = 11110344
	base.MemoryFill(m, a+8, i(0), i(36))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l0
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a
	Fn46118(m, l0+256, c+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = c + 16
	if a != 0 {
		goto d
	}
	d = 0
e:
	return d
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	b = m.M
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
	d = a + 4
	goto e
}
func Fn52034(m *base.Module, l0 int32) int32 {
	f := m.M
	var x, g, h, j, k, l, y, d, b, a, n, o, q, r, s, t i
	var w, c, e i
	x = m.G0
	g = x - 16
	m.G0 = g
	h = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = h + 8
	k = base.I32_rem_s(j, i(9))
	l = j - k
	if l < 1 {
		e = l
		goto b
	}
	y = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = y
	b = k ^ -1 + h
c:
	a = *I(p.Add(f, base.MemoryEA(m, v(u(d)), 0, 4)))
	if a != 0 {
		goto d
	}
	n = 9
	if n < b+n {
		d = d + 4
		b = b + -9
		goto c
	}
	e = b + 0
b:
	m.G0 = g + 16
	return e
d:
	if 99999 < u(a) {
		goto e
	}
	if 999 < u(a) {
		goto f
	}
	if u(a) < 10 {
		goto g
	}
	o = 2
h:
	if u(a) < 100 {
		goto i
	}
	q = 3
j:
	c = q
a:
	e = c + b
	goto b
e:
	if 99999999 < u(a) {
		goto k
	}
	if u(a) < 1000000 {
		goto l
	}
	s = 7
m:
	if u(a) < 10000000 {
		goto n
	}
	t = 8
o:
	c = t
	goto a
f:
	if u(a) < 10000 {
		goto p
	}
	r = 5
q:
	c = r
	goto a
g:
	o = 1
	goto h
i:
	q = o
	goto j
p:
	r = 4
	goto q
k:
	if u(a) < 1000000000 {
		goto r
	}
	w = 10
s:
	c = w
	goto a
l:
	s = 6
	goto m
n:
	t = s
	goto o
r:
	w = 9
	goto s
}
func Fn52197(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, h, j, o, c, d, q, e, k, l, f, g, r, s i
	_ = r
	n = m.G0
	b = n - 16
	m.G0 = b
	h = 10
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if j == 0 {
		f = l0
		g = h
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	c = l0
	d = j
b:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+1+d&255)), 0, 1))))
	if q&8 == 0 {
		goto c
	}
	e = c + 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if k != 0 {
		c = e
		d = k
		goto b
	}
	f = e
	g = h
a:
	r = Fn52295(m, f, g, 0, 2147483647, b+12)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	m.G0 = b + 16
	return s
c:
	if d&255 == 48 {
		goto d
	}
	l = 10
e:
	f = c
	g = l
	goto a
d:
	l = 8
	goto e
}
func Fn52371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, c, h, d, e, j, k, l, n, o, q, s, r i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto a
	}
	b = f
	c = g
c:
	if l1 == 0 {
		goto d
	}
	h = l1
	d = c
	e = l0
e:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j == 45 {
		goto f
	}
	k = j
g:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if l == 45 {
		goto h
	}
	n = l
i:
	if k != n {
		goto b
	}
	o = 1
	q = h + -1
	if q != 0 {
		h = q
		d = d + o
		e = e + o
		goto e
	}
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+l1)), 0, 1))))
	if s != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = b
	return 1
a:
	return 0
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if r != 0 {
		b = b + 72
		c = r
		goto c
	}
	goto a
f:
	k = 95
	goto g
h:
	n = 95
	goto i
}
func Fn52472(m *base.Module) {
	a := m.M
	var c, d, e, b, f, g i
	_, _ = d, f
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18402788, 4))) = 18402792
	*J(p.Add(a, base.MemoryEA(m, 0, 18402792, 8))) = 0
	d = Fn9255(m, 22631, c, 1024)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18402800, 4))) = b
	f = Fn9255(m, 22632, b, 1024)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn52513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r i
	_ = o
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 143)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = Fn52549(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	l = *I(p.Add(a, k[24]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	return h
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
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, k, l, n, o, c, q, f, r, d i
	var s, g j
	h = m.G0
	if l0 == 255 {
		goto c
	}
	if l0 != 0 {
		d = 0
		goto b
	}
	e = Fn9012(m, 84)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn52756(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	d = l
b:
	return d
c:
	c = Fn9012(m, 20)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	f = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	r = 1
	*B(p.Add(a, v(u(c))+5)) = b(r)
	*I(p.Add(a, u(c))) = 11147920
	*I(p.Add(a, u(f))) = -1
	d = c
	goto b
d:
	o = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn9018(m, e, 84)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn52897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, c, s, d, t, e, w, x, y, z, A, C, k, f, D, g i
	var E, F, l, n, h, j, o, q, G, J i
	_ = G
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+l1<<2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = t + l4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	switch w + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		k = 0
	}
g:
	f = k
b:
	if f != 0 {
		goto h
	}
	D = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(D)
	*I(p.Add(a, v(u(c))+8)) = 0
i:
	G = Fn52898(m, c+8, l3, d, l2, base.B2i32(l5 != 0), l6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	m.G0 = c + 32
	return
h:
	g = c + 8
	E = *I(p.Add(a, v(u(d))+4))
	F = *I(p.Add(a, v(u(d))+156))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E+F+l4)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	h = l + 1
	j = f + -1
	switch n {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	Fn28795(m, g, n, h, j)
	a = m.M
a:
	goto i
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = C
	goto g
e:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	f = z | A<<16
	goto b
d:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	f = y
	goto b
c:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	f = x
	goto b
n:
	q = 1
	Fn28798(m, g, q, h, j, q)
	a = m.M
	goto a
m:
	Fn28798(m, g, 1, h, j, 0)
	a = m.M
	goto a
l:
	Fn28798(m, g, 0, h, j, 1)
	a = m.M
	goto a
k:
	o = 0
	Fn28798(m, g, o, h, j, o)
	a = m.M
	goto a
j:
	return
}
func Fn53291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, h, j, k, l, n, o, b, d, e, f, q i
	c = l1 + 24
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	Fn57541(m, c, g&254, 1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(a, v(u(l1))+24)))
	Fn57541(m, c, j&251, 1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn57542(m, l1, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn57541(m, l1+20, 2, 4, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn54500(m, l0+40, l1+8, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = 24
	e = 65280
	f = 8
	Fn57541(m, l0+20, b<<(uint(d)%32)|b&e<<(uint(f)%32)|(i(u(b)>>(uint(f)%32))&e|i(u(b)>>(uint(d)%32)))+2, 4, l2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn53769(m *base.Module) float64 {
	var r u
	a := m.M
	var s, b, c, f, g, h, j, t, v, e, w, l, x, n, y, o i
	var q, z i
	_ = t
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if s != 0 {
		b = 0
		c = 8880
		f = b
		g = b
		h = b
		j = b
		for {
			r++
			if r&8191 == 0 {
				base.SpinRelax()
			}
			t = 0
			v = *I(p.Add(a, k[25]))
			e = v + c
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+136, i(0), 4)))))
			l = w + f
			x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+72, i(0), 4)))))
			n = x + g
			y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
			o = y + h
			q = j + 1
			z = *I(p.Add(a, k[26]))
			if u(q) < u(z) {
				c = c + 9120
				f = l
				g = n
				h = o
				j = q
				continue
			}
			break
			break
		}
		return base.F64_div(base.F64_convert_i32_u(o*100), base.F64_convert_i32_u(l+n+1))
	}
	return d(0)
}
func Fn53824(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, s, b, g, t, h, k, l, c, n, w, o, q j
	var d, e i
	f = 0
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	s = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	d = 14870720
	b = f
	g = f
	for {
		t = *J(p.Add(a, base.MemoryEA(m, v(u(d+base.I32_wrap_i64(j(v(s)>>(uint(b)%64)))&255<<6)), 0, 8)))
		h = t ^ g
		k = b + 8
		if k != 64 {
			d = d + 8
			b = k
			g = h
			continue
		}
		break
		break
	}
	l = 0
	e = 14870720
	c = l
	n = l
	for {
		w = *J(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(j(v(h^r)>>(uint(c)%64)))&255<<6)), 0, 8)))
		o = w ^ n
		q = c + 8
		if q != 64 {
			e = e + 8
			c = q
			n = o
			continue
		}
		break
		break
	}
	return base.I32_wrap_i64(o)
}
func Fn54231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, b, f, g, h, k, l, n, o, q, r i
	var s j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = Fn9646(m, c+4, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn54115(m, b, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	h = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn54571(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k i
	var l j
	d = m.G0
	a = d - 32
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 21474836480
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 1809
	*I(p.Add(b, v(u(a))+24)) = 507107
	l = *J(p.Add(b, v(u(a))+24))
	*J(p.Add(b, v(u(a))+8)) = l
	c = 0
	e = Fn53750(m, a+16, 18514668, 2, c, c, a+8, l0, c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		b = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *I(p.Add(b, base.MemoryEA(m, 0, 14870640, 4)))
		k = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 184, 4)))
		m.G0 = a + 32
		return k + h + -200
	}
}
func Fn54585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, d, g, c, h, j, k, e, l, n i
	f = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if u(b) < u(d) {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = d + g
	if u(b) <= u(c) {
		goto b
	}
a:
	Fn58989(m, 142647, 338697, 88)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *I(p.Add(a, u(l0)))
	e = b + k
	if u(c) < u(e) {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b, l1, l2)
e:
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+8)) = l + n
d:
	return base.B2i32(u(e) <= u(c))
c:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn54778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, g, c, h, d, k, l, e, n, o i
	var q j
	f = m.G0
	a = f - 368
	m.G0 = a
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 356, 4))) = a + 16
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = Fn52889(m, h, c+l2, c+g, a+356)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a+364)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 356, 8)))
	*J(p.Add(b, u(a))) = q
	if l1 != 0 {
		goto b
	}
	e = l0
c:
	n = *I(p.Add(b, v(u(a))+360))
	Fn54817(m, e, a, d+(l3+l2)-n)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 368
		return d
	}
a:
	return 0
b:
	e = l1
	goto c
}
func Fn54925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c, h i
	var k j
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if 7 < u(b) {
		goto c
	}
	if i(1)<<(uint(b)%32)&166 != 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
c:
	Fn58989(m, 889639, 504076, 723)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = 0
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if k == 0 {
		c = d
		goto a
	}
	f = base.AtomicLoad32_8u(m, l0, i(20))
	if f != 0 {
		c = d
		goto a
	}
	switch l1 {
	case 0, 2:
		c = 1
		goto a
	case 1:
		goto f
	default:
	}
	Fn58989(m, 0, 504076, 761)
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
a:
	return c
f:
	c = base.B2i32(b != 7)
	goto a
}
func Fn55058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, z, A, r, c, s, f, C, D, E, F, j, k, G, H i
	var ab, J, K, t, d, w, g, L, N, O, P, l, n, Q, R, ac i
	var S, T, x, e, y, h, U, V, W, X, o, q, Y, Z, ad, ae i
	var af, ag, ah i
	_, _ = ae, ag
	aa = m.G0
	b = aa - 128
	m.G0 = b
	z = 11158400
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if A != 0 {
		goto f
	}
	G = z
	H = 0
g:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if H-ab == 0 {
		goto d
	}
	J = 11158408
	K = i(*B(p.Add(a, u(l1))))
	if K != 0 {
		goto h
	}
	Q = J
	R = 0
i:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if R-ac == 0 {
		goto d
	}
	S = 11158417
	T = i(*B(p.Add(a, u(l1))))
	if T != 0 {
		goto j
	}
	Y = S
	Z = 0
k:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if Z-ad != 0 {
		goto l
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, v(u(b))+4)) = 47
	*I(p.Add(a, u(b))) = l0
	ae = Fn9423(m, b+16, 100, 172942, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	ag = Fn57602(m, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
l:
	m.G0 = b + 128
	return
f:
	r = l1 + 1
	c = z
	s = 6
	f = A
m:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&255 != C {
		j = c
		k = f
		goto a
	}
	if C == 0 {
		j = c
		k = f
		goto a
	}
	if s == 0 {
		j = c
		k = f
		goto a
	}
	D = 1
	E = c + D
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if F != 0 {
		r = r + D
		c = E
		s = s + -1
		f = F
		goto m
	}
	j = E
	k = 0
a:
	G = j
	H = k & 255
	goto g
h:
	t = l1 + 1
	d = J
	w = 7
	g = K
n:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g&255 != L {
		l = d
		n = g
		goto b
	}
	if L == 0 {
		l = d
		n = g
		goto b
	}
	if w == 0 {
		l = d
		n = g
		goto b
	}
	N = 1
	O = d + N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if P != 0 {
		t = t + N
		d = O
		w = w + -1
		g = P
		goto n
	}
	l = O
	n = 0
b:
	Q = l
	R = n & 255
	goto i
j:
	x = l1 + 1
	e = S
	y = 6
	h = T
o:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if h&255 != U {
		o = e
		q = h
		goto c
	}
	if U == 0 {
		o = e
		q = h
		goto c
	}
	if y == 0 {
		o = e
		q = h
		goto c
	}
	V = 1
	W = e + V
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if X != 0 {
		x = x + V
		e = W
		y = y + -1
		h = X
		goto o
	}
	o = W
	q = 0
c:
	Y = o
	Z = q & 255
	goto k
e:
	return
}
func Fn55125(m *base.Module, l0 int32) {
	a := m.M
	var b, c j
	var d, e, f, g i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(b+-1) <= 8190 {
		goto b
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(c) <= v(b) {
		goto c
	}
	if base.B2i32(b&511 == 0) == 0 {
		goto d
	}
	if base.B2i32(c&511 == 0) != 0 {
		return
	}
	Fn58989(m, 1086613, 338546, 511)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1086323, 338546, 510)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 260898, 338546, 509)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 259554, 338546, 508)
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
func Fn55493(m *base.Module) int32 {
	a := m.M
	var h, l, n, o, q, r, s, t, b, w, x, c, e, f, g i
	var d, y, z, A j
	_ = q
	h = Fn57620(m, 11162512)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		g = 114
		goto b
	}
	Fn55491(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	if o != 0 {
		goto c
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18516952, 4)))
	s = Fn55494(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, k[27])) = s
c:
	b = 0
	w = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18409552), 4))), u(w))
	base.AtomicStore32_8(m, b, i(17902488), b)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(17902484), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(17902520), 4))), u(b))
	*I(p.Add(a, k[28])) = b
	x = m.G0
	c = x - 32
	e = c + 16
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d
	f = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = d
	y = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, 17902492, 0, 8))) = y
	z = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, 17902500, 0, 8))) = z
	A = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, 17902508, 0, 8))) = A
	g = 10
b:
	return g
a:
	return 0
}
func Fn55838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, j, k, f, l, g, n, d, o, q, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == 2 {
		h = 0
		goto b
	}
	c = Fn9060(m, 1, 56)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 3
	k = *I(p.Add(a, u(l1)))
	f = Fn9055(m, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = Fn9055(m, e+-1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = e + -2
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	*I(p.Add(a, u(f))) = g
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, g, k+1, d)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = -1
	*I(p.Add(a, v(u(c))+4)) = f
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 1))) = b(o)
	Fn55834(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = c
b:
	return h
a:
	return 0
}
func Fn56089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, b, o, q, r, s, t, w, x i
	var c, y, z, A, B, C, d i
	_ = B
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	h = Fn26182(m, l1, f, g, l0+576)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = 122
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 4)))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 744, 4)))
	b = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, k, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		c = b
		goto c
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 248, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+36))
	w = Fn14705(m, l0, l1, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
c:
	y = *I(p.Add(a, v(u(l0))+576))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 752, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, l0, y, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = c
b:
	return d
a:
	return 0
}
func Fn56383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, g, h, l, n, e, o, q, r, s i
	var t j
	_, _ = g, h
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16388), 4)))))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16392), 4)))))
	if c == d {
		goto a
	}
	g = 16392
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(16392), 4))), base.Ui32(i(1))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16392), 4)))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16384, 4)))
	e = base.I32_rem_u_s(l, n)
	if 2048 <= u(e) {
		goto b
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e<<3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = t
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16388), 4)))))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16392), 4)))))
	r = *I(p.Add(a, v(u(l0))+v(k[29])))
	*B(p.Add(a, u(l2))) = b(base.B2i32(u(o-q) < u(i(u(r)>>1))))
a:
	return base.B2i32(c != d)
b:
	Fn58989(m, 805879, 518209, 2284)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn56453(m *base.Module) {
	a := m.M
	var d, e, b, c, f, g, h, j, l i
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if d == 1 {
		goto b
	}
	e = 0
	b = *I(p.Add(a, k[30]))
	if b == e {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	Fn9058(m, c)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
	f = 0
	*I(p.Add(a, k[30])) = f
	Fn53150(m, 18410472)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn57691(m, 18410508)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, k[31])) = j
c:
	return
b:
	Fn58989(m, 427958, 513693, 240)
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
}
func Fn56801(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, j, k, l, n, o, q, x, y, h, r, b, s i
	var t, w, z, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	f = 11179840
	g = e
	j = 20
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if k != l {
		goto c
	}
	n = 1
	o = j + -1
	if o != 0 {
		f = f + n
		g = g + n
		j = o
		goto b
	}
	q = 0
d:
	if q != 0 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 1))))
	if x != 0 {
		c = 0
		goto a
	}
	Fn58989(m, 321833, 512329, 144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return c & 1
e:
	h = 0
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if r < h {
		c = h
		goto a
	}
	b = *I(p.Add(a, v(u(e))+4))
	s = 24
	t = 65280
	w = 8
	if b<<(uint(s)%32)|b&t<<(uint(w)%32)|(i(u(b)>>(uint(w)%32))&t|i(u(b)>>(uint(s)%32))) == -1 {
		c = h
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 1))))
	c = base.B2i32(u(r) < 64) | (z ^ 1)
	goto a
c:
	q = k - l
	goto d
f:
	return 0
}
func Fn56833(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, g, c, h, a, j, d i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 48, 4)))
	c = i(u(g)>>1) & 15
	h = *I(p.Add(b, base.MemoryEA(m, 0, 18514668, 4)))
	if c != 0 {
		goto c
	}
	a = h & 131071
d:
	if 4095 < a {
		goto e
	}
	if a == 1024 {
		goto f
	}
	if a != 2048 {
		goto a
	}
	return 20
b:
	return d
g:
	d = 40
	goto b
a:
	Fn58989(m, 0, 504208, 59)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 5
e:
	if a == 4096 {
		goto g
	}
	if a == 16384 {
		d = 100
		goto b
	}
	if a != 8192 {
		goto a
	}
	return 80
c:
	a = i(512) << (uint(c) % 32) & 130048
	goto d
h:
	return 0
}
func Fn56834(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, g, c, h, a, j, d i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 48, 4)))
	c = i(u(g)>>1) & 15
	h = *I(p.Add(b, base.MemoryEA(m, 0, 18514668, 4)))
	if c != 0 {
		goto c
	}
	a = h & 131071
d:
	if 4095 < a {
		goto e
	}
	if a == 1024 {
		goto f
	}
	if a != 2048 {
		goto a
	}
	return 20
b:
	return d
g:
	d = 40
	goto b
a:
	Fn58989(m, 0, 504208, 86)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 5
e:
	if a == 4096 {
		goto g
	}
	if a == 16384 {
		d = 200
		goto b
	}
	if a != 8192 {
		goto a
	}
	return 100
c:
	a = i(512) << (uint(c) % 32) & 130048
	goto d
h:
	return 0
}
func Fn56912(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, g, h, e, k, n, l i
	var f j
	d = 0
a:
	c = l0 + d
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 8))) = f
	h = d + 96
	if h != 49152 {
		d = h
		goto a
	}
	e = 0
b:
	k = l0 + e
	base.MemoryFill(m, k, i(0), i(96))
	Fn53123(m, k, 32, 506824, 104)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	l = e + 96
	if l != 49152 {
		e = l
		goto b
	}
	return l0
c:
	return 0
}
func Fn56914(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, g, h, e, k, n, l i
	var f j
	d = 0
a:
	c = l0 + d
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 8))) = f
	h = d + 96
	if h != 49152 {
		d = h
		goto a
	}
	e = 0
b:
	k = l0 + e
	base.MemoryFill(m, k, i(0), i(96))
	Fn53123(m, k, 33, 506824, 116)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	l = e + 96
	if l != 49152 {
		e = l
		goto b
	}
	return l0
c:
	return 0
}
func Fn56924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var q, r, d, s, t, w, x, c i
	var a, e, f, g, h, l, n, o, y j
	q = 0
	r = i(*B(p.Add(b, base.MemoryEA(m, 0, 18416393, 1))))
	if r != 0 {
		c = q
	} else {
		d = 1
		s = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 20, 4)))
		t = i(*B(p.Add(b, base.MemoryEA(m, v(u(s)), 49, 1))))
		if t&d != 0 {
			c = d
		} else {
			w = 0
			x = *I(p.Add(b, k[32]))
			a = *J(p.Add(b, base.MemoryEA(m, v(u((w-x)&l0)), 56, 8)))
			e = 56
			f = 65280
			g = 40
			h = 16711680
			l = 24
			n = 4278190080
			o = 8
			y = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 8)))
			c = base.B2i32(v(a<<(uint(e)%64)|a&f<<(uint(g)%64)|(a&h<<(uint(l)%64)|a&n<<(uint(o)%64))|(j(v(a)>>(uint(o)%64))&n|j(v(a)>>(uint(l)%64))&h|(j(v(a)>>(uint(g)%64))&f|j(v(a)>>(uint(e)%64))))) < v(y))
		}
	}
	return c
}
func Fn56937(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, n, o, q, e, f, d, g, r, h, j, s, k, l, t, w i
	c = Fn56934(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	e = q + c<<2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == l1 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		*I(p.Add(a, u(e))) = h
		if h != 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			k = 9
			l = j + (s-j)>>(uint(k)%32)&67108856*(c&511) + i(u(c)>>12)
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			w = t & base.I32_rotl(i(-2), i(u(c)>>(uint(k)%32))&7)
			*B(p.Add(a, u(l))) = b(w)
		}
		return
	}
	d = f
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
		if g != l1 {
			d = g
			continue
		}
		break
		break
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = r
	return
}
func Fn56961(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, l, n i
	var c j
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = c
	*J(p.Add(a, v(u(b))+16)) = c
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56962(m, b+16, e+98376)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	g = *I(p.Add(a, k[33]))
	Fn56962(m, b+8, g+98392)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+24)) = c
	*J(p.Add(a, u(b))) = c
	l = *I(p.Add(a, k[33]))
	Fn56962(m, b, l+98408)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn56996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, g, e, h, j, f, k, c, l, n i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if b&26864 != 32 {
		c = d
		goto a
	}
	if b&512 != 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	if b&1024 != 0 {
		c = d
		goto a
	}
d:
	if l1 != 0 {
		goto e
	}
	if b&15 == 2 {
		goto c
	}
e:
	*I(p.Add(a, v(u(l0))+48)) = b | 1024
	Fn57022(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 1
	h = *I(p.Add(a, v(u(l0))+28))
	if u(h) < 2 {
		c = e
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if j&2 == 0 {
		c = e
		goto a
	}
	f = 1
	Fn56993(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = f
a:
	return c
c:
	Fn56958(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn57022(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 1
	}
b:
	return 0
}
func Fn57031(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, c, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, n, r, t
	d = m.G0
	b = d - 160
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411420, 4)))
	f = Fn9391(m, l0, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459670, 1))))
	if h != 1 {
		goto b
	}
	c = Fn52838(m, b+8, 3, 12469)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	l = Fn9478(m, l0)
	a = m.M
	n = Fn9639(m, c+4, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn59015(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
a:
	return
c:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn59015(m, c)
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
func Fn57050(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_, _ = g, j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 11176476
	*I(p.Add(a, u(b))) = 11176456
	*I(p.Add(a, v(u(b))+4)) = 11176664
	e = i(*S(p.Add(a, v(u(b))+47)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+36))
	Fn9058(m, f)
	a = m.M
a:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	g = Fn8423(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = Fn8075(m, b+56)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		Fn9018(m, b, 140)
		a = m.M
		return
	}
b:
	return
}
func Fn57056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, e, f, l, d, n, j, o, k, g i
	c = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = *I(p.Add(a, v(u(l0))+24))
	if u(e) <= u(h) {
		f = h
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = e
	f = e
b:
	l = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, v(u(l0))+12))
	if u(d) <= u(l) {
		g = -1
		goto a
	}
	if c != -1 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+12)) = d + -1
	return 0
a:
	return g
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if n&16 != 0 {
		goto d
	}
	j = -1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	if o != c&255 {
		g = j
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+16)) = f
	k = d + -1
	*I(p.Add(a, v(u(l0))+12)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(c)
	g = c
	goto a
}
func Fn57260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, c, d, z, e, A, l, f, C, n, D, o, g, h i
	var j, q, r, s, t, w, k, E, F, G, H, J i
	_, _, _ = y, A, G
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 27, 1))))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto c
	}
	c = b
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 2616, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 2623, 1))))
	A = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	l = e
f:
	if c != l {
		goto g
	}
	f = l2 + 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b < 0 {
		goto h
	}
	n = f
i:
	D = *I(p.Add(a, v(u(d))+2612))
	if e < 0 {
		goto j
	}
	o = d + 2612
k:
	g = 0
	if c == g {
		k = g
		goto a
	}
	h = n
	j = o
	q = c
l:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if r != s {
		goto m
	}
	t = 1
	w = q + -1
	if w != 0 {
		h = h + t
		j = j + t
		q = w
		goto l
	}
	k = g
a:
	if k == 0 {
		goto n
	}
g:
	Fn58989(m, 403380, 507661, 1841)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = Fn9696(m, f, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	*I(p.Add(a, v(u(l2))+28)) = J | 8
	return
c:
	c = x
	goto d
e:
	l = z
	goto f
h:
	n = C
	goto i
j:
	o = D
	goto k
m:
	k = r - s
	goto a
b:
	return
}
func Fn57270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, k, l, n, o, q, r, c i
	var s, t, w j
	_ = g
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if d != 1 {
		goto b
	}
	Fn57271(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = f
	b = 20
	g = Fn9696(m, l0+b, l1+b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = w
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, v(u(l1))+8))
	if l == n {
		goto c
	}
	Fn58989(m, 536687, 510431, 215)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	q = i(*H(p.Add(a, v(u(l1))+16)))
	*H(p.Add(a, v(u(l0))+16)) = h(q)
	r = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(l0))+32)) = r
	c = 0
	*H(p.Add(a, v(u(l1))+16)) = h(c)
	*I(p.Add(a, v(u(l1))+32)) = c
	return l0
}
func Fn57303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn57275(m, a+4, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn57300(m, a+4, 13890)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	n = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(b, v(u(a))+4))
	q = *I(p.Add(b, v(u(a))+12))
	Fn9018(m, o, q&2147483647)
	b = m.M
c:
	m.G0 = a + 16
	return e
a:
	return 0
b:
	g = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(b, v(u(a))+4))
	l = *I(p.Add(b, v(u(a))+12))
	Fn9018(m, k, l&2147483647)
	b = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn57306(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn57274(m, a+4, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn57307(m, a+4, l2, 13901)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	n = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(b, v(u(a))+4))
	q = *I(p.Add(b, v(u(a))+12))
	Fn9018(m, o, q&2147483647)
	b = m.M
c:
	m.G0 = a + 16
	return e
a:
	return 0
b:
	g = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(b, v(u(a))+4))
	l = *I(p.Add(b, v(u(a))+12))
	Fn9018(m, k, l&2147483647)
	b = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn57308(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn57275(m, a+4, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn57307(m, a+4, l2, 12888)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	n = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(b, v(u(a))+4))
	q = *I(p.Add(b, v(u(a))+12))
	Fn9018(m, o, q&2147483647)
	b = m.M
c:
	m.G0 = a + 16
	return e
a:
	return 0
b:
	g = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(b, v(u(a))+4))
	l = *I(p.Add(b, v(u(a))+12))
	Fn9018(m, k, l&2147483647)
	b = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn57463(m *base.Module) {
	a := m.M
	var g, e, h, l, f, c, n, o, q i
	var d j
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	if g != 0 {
		goto b
	}
	e = Fn9060(m, 1, 232)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, k[34])) = e
	Fn53123(m, e, 58, 503985, 347)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	c = *I(p.Add(a, k[34]))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(f)
	*I(p.Add(a, v(u(c))+56)) = f
	d = 0
	*J(p.Add(a, v(u(c))+32)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+45)), 0, 8))) = d
	Fn53123(m, c+32, 59, 503985, 348)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	q = *I(p.Add(a, k[34]))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 160, 4))) = o
b:
	return
a:
	return
}
func Fn57536(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, aa, ab, G, H, J, K, ac, ad, L, N, c, ae, w, g, q i
	var O, s, P, x, h, Q, y, e, z, r, t, A, j, C, f, R i
	var S, T, U, k, D, af, ag, ah, ai, aj, V, ak, al, l, n, d i
	var am, an, ao, ap, aq, W, ar, as, o, at, X, E, au, Y, av, Z i
	F = l1
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1089, 1))) = b(aa)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1100, 4)))
	G = -3
	if u(G) < u(ab+G) {
		goto c
	}
	H = *I(p.Add(a, v(u(l2))+552))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 520, 4)))
	if u(J+11) < 513 {
		L = H
		N = J
		goto d
	}
	K = Fn53450(m, l2+544)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 520, 4)))
	L = K
	N = ad
d:
	c = L + N
	ae = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = (ae - w) & l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	O = 16
	s = i(*B(p.Add(a, v(u(g))+4)))
	P = 24
	x = q<<(uint(O)%32) | s<<(uint(P)%32)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	Q = 8
	y = x | h<<(uint(Q)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	z = y | e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	t = i(*B(p.Add(a, v(u(g))+34)))
	A = r<<(uint(O)%32) | t<<(uint(P)%32)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	C = A | j<<(uint(Q)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	R = C | f
	if R != 0 {
		goto f
	}
	if u(w) < 32769 {
		goto g
	}
	S = 4194304
h:
	if u(w) < 16385 {
		goto i
	}
	T = S
j:
	U = base.I32_div_u_s(T, w)
	if u(z) < u(U) {
		goto k
	}
	if u(z) < u(U*3) {
		X = c
		goto l
	}
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(F)
	D = c + 1
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(f)
	l = D
	n = 1
a:
	d = l + n
	if 127 < u(z) {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	o = 1
b:
	at = *I(p.Add(a, v(u(l2))+1096))
	*I(p.Add(a, v(u(l2))+1096)) = at + 1
	X = d + o
l:
	E = *I(p.Add(a, v(u(l2))+552))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 520, 4)))
	Y = X - E
	*I(p.Add(a, v(u(E))+520)) = Y
	av = *I(p.Add(a, v(u(l2))+560))
	Z = -16777217
	*I(p.Add(a, v(u(l2))+560)) = av - au&Z + Y&Z
c:
	return
e:
	return
o:
	if 16383 < u(C) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	af = j | 128
	*B(p.Add(a, v(u(c))+1)) = b(af)
	l = k
	n = 2
	goto a
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(F)
	k = c + 1
	if 127 < u(R) {
		goto o
	}
	D = k
	goto m
g:
	S = 2097152
	goto h
i:
	T = 1048576
	goto j
p:
	if !(2097151 < u(A)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(j)
		ag = r | 192
		*B(p.Add(a, v(u(c))+1)) = b(ag)
		l = k
		n = 3
		goto a
	}
	if !(15 < u(t&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(j)
		*B(p.Add(a, v(u(c))+2)) = b(r)
		ah = t | 224
		*B(p.Add(a, v(u(c))+1)) = b(ah)
		l = k
		n = 4
		goto a
	}
	if !(u(C) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
		ai = j & 251
		*B(p.Add(a, v(u(c))+1)) = b(ai)
		l = k
		n = 2
		goto a
	}
	if !(u(A) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(j)
		aj = r & 253
		*B(p.Add(a, v(u(c))+1)) = b(aj)
		l = k
		n = 3
		goto a
	}
	V = 255
	if t&V == V {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(j)
		*B(p.Add(a, v(u(c))+2)) = b(r)
		ak = 254
		*B(p.Add(a, v(u(c))+1)) = b(ak)
		l = k
		n = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(j)
	*B(p.Add(a, v(u(c))+3)) = b(r)
	*B(p.Add(a, v(u(c))+2)) = b(t)
	al = 240
	*B(p.Add(a, v(u(c))+1)) = b(al)
	l = k
	n = 5
	goto a
n:
	if !(16383 < u(y)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		am = h | 128
		*B(p.Add(a, u(d))) = b(am)
		o = 2
		goto b
	}
	if !(2097151 < u(x)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(h)
		an = q | 192
		*B(p.Add(a, u(d))) = b(an)
		o = 3
		goto b
	}
	if !(15 < u(s&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(h)
		*B(p.Add(a, v(u(d))+1)) = b(q)
		ao = s | 224
		*B(p.Add(a, u(d))) = b(ao)
		o = 4
		goto b
	}
	if !(u(y) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		ap = h & 251
		*B(p.Add(a, u(d))) = b(ap)
		o = 2
		goto b
	}
	if !(u(x) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(h)
		aq = q & 253
		*B(p.Add(a, u(d))) = b(aq)
		o = 3
		goto b
	}
	W = 255
	if s&W == W {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(h)
		*B(p.Add(a, v(u(d))+1)) = b(q)
		ar = 254
		*B(p.Add(a, u(d))) = b(ar)
		o = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(e)
	*B(p.Add(a, v(u(d))+3)) = b(h)
	*B(p.Add(a, v(u(d))+2)) = b(q)
	*B(p.Add(a, v(u(d))+1)) = b(s)
	as = 240
	*B(p.Add(a, u(d))) = b(as)
	o = 5
	goto b
}
func Fn57564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, d, j, e, f, k, o, q, r, s, t, l, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto b
	}
	c = g
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	if h == 0 {
		goto d
	}
	d = h
e:
	j = c + d
	e = j + -8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	switch o + -2 {
	case 0, 2:
		goto f
	default:
	case 6:
		goto g
	}
a:
	l = d + -8
	if l != 0 {
		d = l
		goto e
	}
d:
	n = *I(p.Add(a, v(u(c))+512))
	if n != 0 {
		c = n
		goto c
	}
b:
	return
g:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 228, 1))))
	if r != 1 {
		goto a
	}
	Fn57572(m, k, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	t = 0
	*B(p.Add(a, v(u(f))+228)) = b(t)
	goto a
f:
	Fn57572(m, k, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
h:
	return
}
func Fn57592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, e, k, f, l, n, o, d, q i
	var r, s j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l2
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	*J(p.Add(a, v(u(b))+8)) = s
	c = Fn57580(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = (k + 511) & -512
	l = Fn57672(m, b+8, e, l2, f, b+28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o
	if l != 0 {
		goto b
	}
	d = e
c:
	q = *I(p.Add(a, u(l1)))
	if d == q {
		goto d
	}
	*I(p.Add(a, u(l1))) = d
d:
	m.G0 = b + 32
	return c
a:
	return 0
b:
	d = f
	goto c
}
func Fn57638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, o, c, q, f, g, d, h, k i
	var r j
	e = 0
	l = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	*J(p.Add(a, u(l0))) = 0
	if l1 == e {
		goto a
	}
	Fn57657(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+4))
	g = f + l1*76
	d = f
c:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(d+72)), 0, 1))) = b(h)
	k = d + 76
	if k != g {
		d = k
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
a:
	return l0
b:
	o = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, c, q-c)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn57662(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, j, l, d, n, o, q, r, e, s, t, w, b i
	_, _, _ = h, o, t
	if l0 == 0 {
		goto b
	}
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18424860, 4)))
	if c == f {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18424864, 4)))
	if d == l {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18424868, 4)))
	if e == r {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	b = 0
	*I(p.Add(a, k[35])) = b
	*I(p.Add(a, k[36])) = b
	*I(p.Add(a, k[37])) = b
b:
	return
a:
	return
}
func Fn57804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, h, c, k, d, q, r, e, f, b, s, g, l i
	var t j
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	t = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(k)+48) <= v(t) {
		e = c
		f = k
		goto b
	}
	d = Fn59052(m, h, 44)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		b = n
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = r
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 48
	b = e + f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	*I(p.Add(a, u(b))) = 1044
	Fn57792(m, 0, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	if l1 == 0 {
		goto d
	}
	g = l1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if l != 0 {
		g = l
		goto e
	}
d:
	return b
a:
	return 0
}
func Fn58603(m *base.Module) {
	a := m.M
	var r, g, h, j, b, l, c, n, o, s, t, w, x, y, d, e i
	var q, f, z i
	_ = w
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	h = *I(p.Add(a, k[38]))
	if h == r {
		f = g
		goto a
	}
	j = 0
	b = g
	l = h
	c = j
	n = j
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4)))
	if o == 0 {
		d = b
		e = l
		goto c
	}
	s = Fn58591(m, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	Fn9058(m, s)
	a = m.M
	w = 0
	x = *I(p.Add(a, k[38]))
	y = *I(p.Add(a, k[39]))
	d = y
	e = x
c:
	q = n + 1
	if u(q) < u(e) {
		b = d
		l = e
		c = c + 4
		n = q
		goto b
	}
	f = d
a:
	if f == 0 {
		goto e
	}
	Fn9058(m, f+-16)
	a = m.M
e:
	z = 0
	*I(p.Add(a, k[39])) = z
	return
d:
	return
}
func Fn58727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, l, n, o, q, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == d {
		goto a
	}
	e = c
	b = c + 4
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l != l1 {
		goto d
	}
	if l1 == 0 {
		f = d
		goto e
	}
	n = Fn52847(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	Fn9058(m, n)
	a = m.M
	q = *I(p.Add(a, v(u(l0))+4))
	f = q
e:
	g = f - b
	h = b + -4
	if f == b {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, h, b, g)
b:
	*I(p.Add(a, v(u(l0))+4)) = h + g
	return
a:
	return
d:
	j = 4
	k = e + j
	if k != d {
		e = k
		b = b + j
		goto c
	}
	goto a
f:
	return
}
func Fn58728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, n, d, b, g, o, q, r, h, j, e, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = c
	b = c + 4
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if o != n {
		goto d
	}
	q = Fn52847(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	Fn9058(m, q)
	a = m.M
	h = b + -4
	j = *I(p.Add(a, v(u(l0))+4))
	e = j - b
	if j == b {
		goto b
	}
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, h, b, e)
b:
	*I(p.Add(a, v(u(l0))+4)) = h + e
	return
a:
	return
d:
	k = 4
	l = d + k
	if l != f {
		d = l
		b = b + k
		goto c
	}
	goto a
e:
	return
}
func Fn58908(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, k i
	var l, c, d j
	if l0 == 0 {
		goto b
	}
	e = 0
	base.AtomicStore32_8(m, l0, i(196), e)
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if u(b) < 2 {
		goto c
	}
	if b != 2 {
		goto d
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8)))
	d = l
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if f == 0 {
		goto f
	}
	Fn54808(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
f:
	return
b:
	Fn58989(m, 34188, 503479, 2518)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 0, 503479, 2543)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4))) = 0
	c = 0
	*J(p.Add(a, v(u(l0))+360)) = c
	d = c
	goto e
a:
	return
}
func Fn59065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, h, j, k, l, n, o, q, d, r, s i
	_, _, _ = j, l, o
	e = m.G0
	b = e - 16
	m.G0 = b
	Fn8031(m, b+4, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = 0
	*I(p.Add(a, v(u(b))+4)) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	j = Fn8033(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn8033(m, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn8026(m, b+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = Fn9012(m, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 1
	Fn59066(m, l0+4, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn59505(m *base.Module, l0 int32) {
	a := m.M
	var e, n, o, q, c, f, r, s, t, g, d, h, j, k, l, w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, v(u(l0))+12))
	if e != n {
		goto a
	}
	o = Fn59528(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	f = 1
	r = o ^ f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 1))) = b(r)
	s = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(c))+136)) = s
	t = *I(p.Add(a, v(u(l0))+20))
	k = l0 + t<<(uint(f)%32) + 536
	l = c
c:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 140, 4))) = w
	return
a:
	g = 1
	d = (e + g) & 127
	*I(p.Add(a, v(u(l0))+20)) = d
	h = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 136, 4))) = j
	*I(p.Add(a, v(u(l0))+16)) = j
	k = l0 + d<<(uint(g)%32) + 536
	l = h
	goto c
b:
	return
}
func Fn59827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, k, l, b, n, d, o, e, f, q, r, s, t, w i
	var x, y i
	var z j
	_, _, _ = q, t, x
	g = m.G0
	c = g - 64
	m.G0 = c
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if h == 0 {
		goto b
	}
	Fn60339(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.G0 = c + 64
	return l1
b:
	l = *I(p.Add(a, v(u(l0))+32))
	b = Fn60345(m, c, l, -1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = i(*T(p.Add(a, v(u(b))+4)))
	if e < d {
		goto d
	}
	f = e >> 5
e:
	q = Fn60383(m, l1, b, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	x = Fn60353(m, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto c
	}
a:
	return 0
f:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = Fn60353(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
d:
	f = o
	goto e
}
func Fn60091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, j, k, d, b, r, e, l, s, n, o, f, q, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = -1
	j = Fn9478(m, l1)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(k) <= u(l2) {
		g = h
		goto a
	}
	if j == 0 {
		g = h
		goto a
	}
	d = c + k
	b = c + l2
b:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = l1
	l = j
c:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if r&255 == s {
		f = b
		goto d
	}
	n = l + -1
	if n != 0 {
		e = e + 1
		l = n
		goto c
	}
	o = b + 1
	if o != d {
		b = o
		goto b
	}
	f = d
d:
	if f == d {
		goto e
	}
	q = f - c
f:
	g = q
a:
	return g
e:
	q = -1
	goto f
}
func Fn60189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o, q i
	var r, s j
	_, _, _ = f, k, o
	d = m.G0
	a = d - 80
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	c = Fn60344(m, a+16, i(u(l2)>>31), a+12, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn60275(m, l0, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	o = Fn60353(m, c)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*I(p.Add(b, v(u(a))+4)) = l1
	m.G0 = a + 80
	return
a:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l1
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
c:
	return
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn60353(m, c)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn60210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o, q i
	var r, s j
	_, _, _ = f, k, o
	d = m.G0
	a = d - 80
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	c = Fn60344(m, a+16, i(u(l2)>>31), a+12, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn60275(m, l0, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	o = Fn60353(m, c)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*I(p.Add(b, v(u(a))+4)) = l1
	m.G0 = a + 80
	return
a:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l1
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
c:
	return
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn60353(m, c)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn60283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, l, a, c, g, d, h, e, j, k, n, o, q i
	_ = o
	f = 0
	l = m.G0
	a = l - 16
	m.G0 = a
	if f < l2 {
		goto b
	}
	c = f
c:
	g = 0
	if g < l1 {
		goto d
	}
	d = g
e:
	h = 1114111
	if d < h {
		goto f
	}
	e = h
g:
	if u(c) < u(e) {
		goto h
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 1114112
	*I(p.Add(b, v(u(a))+4)) = e
	j = 1114111
	if u(c) < u(j) {
		goto i
	}
	k = j
j:
	*I(p.Add(b, v(u(a))+8)) = k + 1
	Fn60279(m, l0, a+4, 2, 0)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
k:
	m.G0 = a + 16
	return l0
h:
	o = Fn60243(m, l0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
b:
	c = l2
	goto c
d:
	d = l1
	goto e
f:
	e = d
	goto g
i:
	k = c
	goto j
a:
	return 0
}
func Fn60311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, f, d, q, c, r, g, s, t, w, h i
	var j i
	k = m.G0
	b = k - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = -4294967296
	*I(p.Add(a, v(u(b))+4)) = 11294632
	Fn60312(m, l0, l1, b+4, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < n {
	} else {
		o = *I(p.Add(a, v(u(b))+8))
		*I(p.Add(a, u(b))) = o
		e = *I(p.Add(a, u(b)))
		f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
		d = base.I32_extend16_s(f)
		if f&17 != 0 {
			c = 0
		} else {
			if d&2 == 0 {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				c = q
			} else {
				c = l1 + 6
			}
		}
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if d < 0 {
			g = r
		} else {
			g = d >> 5
		}
		s = Fn59468(m, c+e<<1, g-e)
		a = m.M
		*I(p.Add(a, u(b))) = (s - c) >> 1
		t = *I(p.Add(a, u(b)))
		w = *I(p.Add(a, v(u(l1))+8))
		h = i(*T(p.Add(a, v(u(l1))+4)))
		if h < 0 {
			j = w
		} else {
			j = h >> 5
		}
		if t == j {
		} else {
			*I(p.Add(a, u(l2))) = 1
		}
	}
	m.G0 = b + 16
	return l0
}
func Fn60353(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, b, l, d, n, o, q i
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11515044
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if f&4 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = 1
	h = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g+-4, i(0), 4))), base.Ui32(c)))
	if h != c {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+16))
	b = j + -4
	if b == 11206224 {
		goto a
	}
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == l {
		goto b
	}
	n = *I(p.Add(a, k[40]))
	m.T0[d].(func(*base.Module, i, i))(m, n, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn60682(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, e, h, j, k, l, f, n, o, q, d i
	g = m.G0
	c = g - 512
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 664, 1))))
	if h == 0 {
		goto c
	}
	d = 0
a:
	m.G0 = c + 512
	return d
c:
	j = *I(p.Add(a, u(e)))
	k = Fn52070(m, c, j, 9359917, 843881, 6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = Fn52174(m, k, 0, 335577088, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4648, 4))) = f
	if 0 <= f {
		goto d
	}
	d = 1
	goto a
b:
	return 0
d:
	*J(p.Add(a, v(u(l0))+536)) = 0
	o = *I(p.Add(a, v(u(l0))+508))
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 664, 1))) = b(q)
	d = 0
	goto a
}
func Fn60761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var n, o, g, q, r, s, a, h, d, k, t i
	var f, e, l j
	n = m.G0
	o = *I(p.Add(c, base.MemoryEA(m, v(u(l3)), 8, 4)))
	g = *I(p.Add(c, v(u(l3))+4))
	if u(o-g) < 496 {
		goto a
	}
	*I(p.Add(c, v(u(l3))+4)) = g + 496
	a = g
b:
	if a == 0 {
		goto c
	}
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = f
	h = 0
	*I(p.Add(c, v(u(a))+8)) = h
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = 9958364
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8))) = f
	*I(p.Add(c, v(u(a))+36)) = h
	*I(p.Add(c, v(u(a))+32)) = l0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+56)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+64)), 0, 8))) = f
	base.MemoryFill(m, a+80, i(0), i(36))
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a+136)), 0, 4))) = d
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+128)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 296, 8))) = e
	*I(p.Add(c, v(u(a))+280)) = 8
	*J(p.Add(c, v(u(a))+272)) = 274877907008
	*B(p.Add(c, v(u(a))+264)) = b(d)
	*I(p.Add(c, v(u(a))+260)) = d
	*B(p.Add(c, v(u(a))+257)) = b(d)
	*I(p.Add(c, v(u(a))+248)) = d
	*I(p.Add(c, v(u(a))+240)) = d
	*I(p.Add(c, v(u(a))+220)) = d
	*J(p.Add(c, v(u(a))+144)) = -4616189618054758400
	*J(p.Add(c, v(u(a))+284)) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a+292)), 0, 1))) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 400, 4))) = d
	*J(p.Add(c, v(u(a))+392)) = e
	*I(p.Add(c, v(u(a))+384)) = d
	*I(p.Add(c, v(u(a))+368)) = d
	*J(p.Add(c, v(u(a))+360)) = e
	*I(p.Add(c, v(u(a))+304)) = 64
	base.MemoryFill(m, a+312, i(0), i(44))
	k = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 468, 4))) = k
	*B(p.Add(c, v(u(a))+464)) = b(k)
	*J(p.Add(c, v(u(a))+456)) = 2
	l = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 472, 8))) = l
	*I(p.Add(c, u(a))) = 11536444
	*I(p.Add(c, v(u(a))+280)) = 8
	*J(p.Add(c, base.MemoryEA(m, v(u(a+480)), 0, 8))) = l
	t = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a+488)), 0, 1))) = b(t)
c:
	return a
a:
	q = Fn52150(m, l3, 496)
	c = m.M
	r = m.ExcPending
	if r == 0 {
		a = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	c = m.M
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
func Fn60778(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, h, c, d, j, f, k, g, l, n i
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	if h == e {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+364))
	d = *I(p.Add(a, v(u(l0))+360))
	if d == 0 {
		f = c
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18527556, 4)))
	f = j
c:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
d:
	*I(p.Add(a, base.MemoryEA(m, 0, 18527556, 4))) = f
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	g = k + -1
	*I(p.Add(a, v(u(b))+156)) = g
	if g != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 276, 1))))
	if l != 1 {
		goto a
	}
	Fn60780(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	Fn9058(m, l0)
	a = m.M
	return 0
e:
	return 0
}
func Fn60785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, d, l, n, o, q, e, r i
	var s j
	f = m.G0
	b = f - 16
	m.G0 = b
	if l4 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4))) = 0
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = Fn60795(m, l1, h, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	n = *I(p.Add(a, v(u(l0))+44))
	o = Fn52313(m, l1+112, n, c, b+d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = *I(p.Add(a, u(l0)))
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8)))
		r = *I(p.Add(a, v(u(l1))+400))
		*J(p.Add(a, v(u(e))+104)) = s - base.I64_extend_i32_u(l-r)
		m.G0 = b + 16
		return o
	}
b:
	return 0
}
func Fn60800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	b = Fn52206(m, e<<1+372, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if b == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
		*I(p.Add(a, v(u(l0))+156)) = g + 1
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
		if h == 0 {
		} else {
			c = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4))) = c
			*I(p.Add(a, v(u(b))+324)) = c
			*J(p.Add(a, v(u(b))+340)) = 0
			*I(p.Add(a, v(u(b))+336)) = l0 + 176
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
		*I(p.Add(a, v(u(b))+12)) = -1
		*J(p.Add(a, v(u(b))+20)) = -1
		d = b + 372
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = d
		j = *I(p.Add(a, v(u(l0))+148))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d + j
	}
	return b
}
func Fn61124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, b, l, t, w, N, g, n, x, y, O, z, A, c, B i
	var h, o, C, d, q, D, E, P, j, r, F, G, Q, H, I, e i
	var J, K, L, f i
	k = i(*T(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if 0 <= k {
		goto d
	}
	h = 1
e:
	o = i(*T(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	if 0 <= o {
		goto f
	}
	return h
a:
	return f
d:
	s = 512
	if k == 0 {
		f = s
		goto a
	}
	b = l0 + k<<1&65534
	if u(l1) < u(b) {
		f = s
		goto a
	}
	l = i(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if 0 <= l {
		goto g
	}
	g = 1
h:
	n = i(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	if 0 <= n {
		goto i
	}
	B = g
j:
	h = B + 1
	goto e
b:
	B = c
	goto j
g:
	t = 512
	if l == 0 {
		c = t
		goto b
	}
	w = b + l<<1&65534
	if u(l1) < u(w) {
		c = t
		goto b
	}
	N = Fn61124(m, w, l1)
	a = m.M
	g = N + 1
	goto h
i:
	x = 512
	if n == 0 {
		c = x
		goto b
	}
	y = b + 2 + n<<1&65534
	if u(l1) < u(y) {
		c = x
		goto b
	}
	O = Fn61124(m, y, l1)
	a = m.M
	z = O + 1
	if u(z) < u(g) {
		goto k
	}
	A = z
l:
	c = A
	goto b
k:
	A = g
	goto l
f:
	C = 512
	if o == 0 {
		f = C
		goto a
	}
	d = l0 + 2 + o<<1&65534
	if u(l1) < u(d) {
		f = C
		goto a
	}
	q = i(*T(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if 0 <= q {
		goto m
	}
	j = 1
n:
	r = i(*T(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	if 0 <= r {
		goto o
	}
	J = j
p:
	K = J + 1
	if u(K) < u(h) {
		goto q
	}
	L = K
r:
	f = L
	goto a
c:
	J = e
	goto p
m:
	D = 512
	if q == 0 {
		e = D
		goto c
	}
	E = d + q<<1&65534
	if u(l1) < u(E) {
		e = D
		goto c
	}
	P = Fn61124(m, E, l1)
	a = m.M
	j = P + 1
	goto n
o:
	F = 512
	if r == 0 {
		e = F
		goto c
	}
	G = d + 2 + r<<1&65534
	if u(l1) < u(G) {
		e = F
		goto c
	}
	Q = Fn61124(m, G, l1)
	a = m.M
	H = Q + 1
	if u(H) < u(j) {
		goto s
	}
	I = H
t:
	e = I
	goto c
s:
	I = j
	goto t
q:
	L = h
	goto r
}
func Fn61202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, h, k, l, d, e, n, o, f, q, r i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(h+l1<<3)), 0, 8)))
	if g != -1 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
		d = l + l1*68
		e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
		if e == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
			base.MemoryCopy(m, n, l2, e)
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4))) = -1
		*I(p.Add(a, v(u(l0))+312)) = l3
		o = 1
		*B(p.Add(a, v(u(l0))+564)) = b(o)
		if l4&10240 != 0 {
			f = 2048
		} else {
			f = 1024
		}
		q = Fn61203(m, l0, d, l4, f, g, 0)
		a = m.M
		r = m.ExcPending
		if r != 0 {
			return 0
		}
		return q
	}
	k = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(k+496)), 0, 4))) = 137
	return -1
}
func Fn61362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, n, o, q, e, c, f, r, s, g, t, w, h, x, y i
	var z, b i
	var A j
	d = 137
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if l != 1 {
		b = d
		goto a
	}
	n = i(*B(p.Add(a, k[41])))
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 1))))
	if q != 1 {
		b = d
		goto a
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if c == 0 {
		goto b
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2080, 8)))
	*J(p.Add(a, v(u(c))+2080)) = A + 1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	g = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if g != 0 {
		b = g
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+512))
	h = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	y = Fn61661(m, w, h, l1, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	b = y
a:
	return b
c:
	return 0
}
func Fn61720(m *base.Module) {
	var o u
	a := m.M
	var q, e, aa, w, ab, ac, x, c, ad, ae, b, af, f, y, r, z i
	var A, C, s, D, E, g, h, d, F, G, H, K, L, N, ag, O i
	var P, t, ah, l, Q, ai, R, S i
	var T, aj, V, W, X, ak, al, am, Y, Z, an, n j
	_, _ = aa, af
	q = 0
e:
	o++
	if o&1023 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q<<2, i(18542488), 4)))))
	if e == 0 {
		goto b
	}
	aa = 68
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	x = ab + ac*768
	if u(x) <= u(w) {
		goto b
	}
	c = w
f:
	o++
	if o&2047 == 0 {
		base.SpinRelax()
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
	if ad&3 != 2 {
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	if ae != 1 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	if b == 0 {
		goto a
	}
	af = 18699968
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	T = 0
	r = y
	z = f
g:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	V = aj + T
	A = z + -1
	if A != 0 {
		T = V
		r = r + 32
		z = A
		goto g
	}
	if V == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, 18699968, 4, 4)))
	if C == 0 {
		goto c
	}
	s = *I(p.Add(a, k[42]))
	if s == 0 {
		goto c
	}
	if u(f) < u(s) {
		goto h
	}
	D = s
i:
	E = D
	g = 0
j:
	h = y + g
	W = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	if W|X == 0 {
		goto d
	}
	d = C + g
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = ak + W
	F = d + 8
	al = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(F))) = al + X
	G = 16
	H = d + G
	am = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+G)), 0, 8)))
	if v(am+-1) < v(Y) {
		goto k
	}
	*J(p.Add(a, u(H))) = Y
k:
	K = 24
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 8)))
	L = d + K
	an = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if v(Z) <= v(an) {
		goto d
	}
	*J(p.Add(a, u(L))) = Z
d:
	N = E + -1
	if N != 0 {
		E = N
		g = g + 32
		goto j
	}
	ag = *I(p.Add(a, u(b)))
	if ag == 0 {
		goto a
	}
c:
	O = 0
	P = O
	t = O
l:
	ah = *I(p.Add(a, v(u(b))+4))
	l = ah + t
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = n
	Q = P + 1
	ai = *I(p.Add(a, u(b)))
	if u(Q) < u(ai) {
		P = Q
		t = t + 32
		goto l
	}
a:
	R = c + 768
	if u(R) < u(x) {
		c = R
		goto f
	}
b:
	S = q + 1
	if S != 128 {
		q = S
		goto e
	}
	return
h:
	D = f
	goto i
}
func Fn61751(m *base.Module) {
	var f u
	a := m.M
	var g, e, E, n, F, G, o, d, H, K, b, L, q, r, s, t i
	var w i
	var x, h, N, O, P, Q, y, R, z, S, l, T, V, W, X, A j
	var Y, C, Z, aa, ab, ac, ad, ae, D, c j
	_, _ = E, L
	g = 0
	for {
		f++
		if f&2047 == 0 {
			base.SpinRelax()
		}
		e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g<<2, i(18542488), 4)))))
		if e == 0 {
		} else {
			E = 68
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
			F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
			G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
			o = F + G*768
			if u(o) <= u(n) {
			} else {
				d = n
				for {
					f++
					if f&2047 == 0 {
						base.SpinRelax()
					}
					H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
					if H&3 != 2 {
					} else {
						K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
						if K != 1 {
						} else {
							b = *I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4)))
							if b == 0 {
							} else {
								L = 18699840
								x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
								h = *J(p.Add(a, u(b)))
								if x == 0-h {
								} else {
									if h == 0 {
										l = x
									} else {
										N = *J(p.Add(a, base.MemoryEA(m, 18699840, 0, 8)))
										*J(p.Add(a, k[43])) = N + h
										O = *J(p.Add(a, base.MemoryEA(m, 18699840, 8, 8)))
										P = *J(p.Add(a, v(u(b))+8))
										*J(p.Add(a, k[44])) = O + P
										Q = *J(p.Add(a, base.MemoryEA(m, 18699840, 16, 8)))
										y = *J(p.Add(a, v(u(b))+16))
										if v(Q) <= v(y) {
										} else {
											*J(p.Add(a, k[45])) = y
										}
										R = *J(p.Add(a, base.MemoryEA(m, 18699840, 24, 8)))
										z = *J(p.Add(a, v(u(b))+24))
										if v(z) <= v(R) {
										} else {
											*J(p.Add(a, k[46])) = z
										}
										S = *J(p.Add(a, v(u(b))+32))
										l = S
									}
									if l == 0 {
									} else {
										T = *J(p.Add(a, base.MemoryEA(m, 18699840, 32, 8)))
										*J(p.Add(a, k[47])) = T + l
										V = *J(p.Add(a, base.MemoryEA(m, 18699840, 40, 8)))
										W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
										*J(p.Add(a, k[48])) = V + W
										X = *J(p.Add(a, base.MemoryEA(m, 18699840, 48, 8)))
										A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
										if v(X) <= v(A) {
										} else {
											*J(p.Add(a, k[49])) = A
										}
										Y = *J(p.Add(a, base.MemoryEA(m, 18699840, 56, 8)))
										C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
										if v(C) <= v(Y) {
										} else {
											*J(p.Add(a, k[50])) = C
										}
									}
									Z = *J(p.Add(a, base.MemoryEA(m, 18699840, 64, 8)))
									q = b + 64
									aa = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
									*J(p.Add(a, k[51])) = Z + aa
									ab = *J(p.Add(a, base.MemoryEA(m, 18699840, 72, 8)))
									r = b + 72
									ac = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
									*J(p.Add(a, k[52])) = ab + ac
									ad = *J(p.Add(a, base.MemoryEA(m, 18699840, 80, 8)))
									s = b + 80
									ae = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
									*J(p.Add(a, k[53])) = ad + ae
									D = -1
									*J(p.Add(a, v(u(b))+16)) = D
									c = 0
									*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
									*J(p.Add(a, u(b))) = c
									*J(p.Add(a, v(u(b))+24)) = c
									*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
									*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
									*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = c
									*J(p.Add(a, u(q))) = c
									*J(p.Add(a, u(r))) = c
									*J(p.Add(a, u(s))) = c
									*J(p.Add(a, v(u(b))+48)) = D
								}
							}
						}
					}
					t = d + 768
					if u(t) < u(o) {
						d = t
						continue
					}
					break
					break
				}
			}
		}
		w = g + 1
		if w != 128 {
			g = w
			continue
		}
		break
		break
	}
	return
}
func Fn61888(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, n, c, o, b, q, g, r, s, t, h, d, w, j, k i
	var l i
	_ = q
	e = 0
	f = 1
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e<<2)), 0, 4)))
	c = 0
c:
	o = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n+148+c<<2, i(0), 4)))))
	if b == o {
		goto a
	}
	q = 68
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	s = 72
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	h = r + t*s
	if u(h) <= u(g) {
		goto a
	}
	d = g
d:
	m.T0[l1].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	j = d + 72
	if u(j) < u(h) {
		d = j
		goto d
	}
a:
	k = c + 1
	if k != 1024 {
		c = k
		goto c
	}
	l = 1
	if f&l != 0 {
		e = l
		f = 0
		goto b
	}
	return
e:
	return
}
func Fn61920(m *base.Module) int32 {
	a := m.M
	var g, b, c, h, d, e, k, l i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn61921(m, 18592608, b+12, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c == 0 {
	} else {
		d = 32
		for {
			e = c + d
			f = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8))) = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8))) = f
			if u(d+-32) < 288 {
				d = d + 32
				continue
			}
			break
			break
		}
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		l = k&-4 + 6
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(l))
	}
	m.G0 = b + 16
	return c
}
func Fn61956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c i
	var e, h, k, l, n, f, o, g j
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(416), 4)))))
	if d == 0 {
	} else {
		b = 32
		for {
			c = d + b
			e = *J(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 8)))
			if e == 0 {
			} else {
				h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				*J(p.Add(a, u(l1))) = h + e
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
				l = *J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8)))
				*J(p.Add(a, v(u(l1))+8)) = k + l
				n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
				if v(n) <= v(f) {
				} else {
					*J(p.Add(a, v(u(l1))+16)) = f
				}
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
				if v(g) <= v(o) {
				} else {
					*J(p.Add(a, v(u(l1))+24)) = g
				}
			}
			if u(b+-32) < 288 {
				b = b + 32
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62139(m *base.Module, l0 int32) {
	var q u
	a := m.M
	var r, s, c, t, w, x, g, h, d, y, j, z, l, b, A, n i
	var e, o, f, C, D i
	_, _, _ = w, x, D
	r = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18733264, 1))))
	if t == r {
		goto a
	}
	w = Fn9563(m, 18733228, 0)
	a = m.M
	x = 0
	g = *I(p.Add(a, k[54]))
	h = *I(p.Add(a, k[55]))
	if g == h {
		goto b
	}
	d = g
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y == l0 {
		goto d
	}
	j = d + 4
	if j != h {
		d = j
		goto c
	}
b:
	Fn62140(m, 18733216, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
d:
	l = 18733228
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 18733228, 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 18733228, 4, 4)))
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
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(b), base.Ui32(f)))
	if b != C {
		goto f
	}
	if f != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	if -1 < b {
		goto a
	}
k:
	D = Fn9368(m, l, e)
	a = m.M
a:
	m.G0 = c + 16
	return
e:
	return
g:
	o = n
	goto h
i:
	f = n
	goto j
}
func Fn62840(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var g, h, b, l, e, n, o, c, q, r, s, t, d, w i
	var x j
	_ = n
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18666888, 4)))
	if h == g {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 4)))
	*I(p.Add(a, v(u(l0))+616)) = b
	l = *I(p.Add(a, k[56]))
	if u(l) <= u(b) {
		goto a
	}
	e = b
c:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	n = 0
	o = *I(p.Add(a, k[57]))
	c = o + e*4160
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if q&3 != 2 {
		goto b
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8)))
	if x == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+616))
	*I(p.Add(a, v(u(l0))+620)) = r + 1
	Fn62841(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return 0
a:
	return 137
b:
	t = *I(p.Add(a, v(u(l0))+616))
	d = t + 1
	*I(p.Add(a, v(u(l0))+616)) = d
	w = *I(p.Add(a, k[56]))
	if u(d) < u(w) {
		e = d
		goto c
	}
	goto a
d:
	return 0
}
func Fn63386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, z, n, b, o, q, e, r, N, O, A, C, D, E, f, g i
	var P, Q, R, F, G, s, c, t, w, h, x, S, T, H, I, J i
	var K, j, k, U, V, W, L, d, l i
	if l6 != 0 {
		goto e
	}
	y = l0 & l5
	if l0 != 0 {
		l = y
		goto a
	}
	if l5 != 0 {
		l = y
		goto a
	}
	if l4 == l2 {
		goto f
	}
	return 0
a:
	return l
e:
	if l5 == 0 {
		goto g
	}
	d = l0 ^ 1
d:
	switch l6 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		l = 0
		goto a
	}
f:
	if l4 != 0 {
		goto l
	}
	F = 0
m:
	return base.B2i32(F == 0)
l:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if z == 0 {
		E = l3
		goto n
	}
	n = l1 + 1
	b = l3
	o = l4 + -1
	q = z
o:
	e = q & 255
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if r == 0 {
		f = b
		g = e
		goto b
	}
	if o == 0 {
		f = b
		g = e
		goto b
	}
	if q&255 == r {
		goto p
	}
	N = Fn9245(m, e)
	a = m.M
	O = Fn9245(m, r)
	a = m.M
	if N != O {
		f = b
		g = e
		goto b
	}
p:
	A = 1
	C = b + A
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if D != 0 {
		n = n + A
		b = C
		o = o + -1
		q = D
		goto o
	}
	E = C
n:
	f = E
	g = 0
b:
	P = Fn9245(m, g)
	a = m.M
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	R = Fn9245(m, Q)
	a = m.M
	F = P - R
	goto m
g:
	if l0 != 0 {
		d = -1
		goto d
	}
	if l4 != 0 {
		goto q
	}
	L = 0
r:
	d = L
	goto d
q:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if G == 0 {
		K = l3
		goto s
	}
	s = l1 + 1
	c = l3
	t = l4 + -1
	w = G
t:
	h = w & 255
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if x == 0 {
		j = c
		k = h
		goto c
	}
	if t == 0 {
		j = c
		k = h
		goto c
	}
	if w&255 == x {
		goto u
	}
	S = Fn9245(m, h)
	a = m.M
	T = Fn9245(m, x)
	a = m.M
	if S != T {
		j = c
		k = h
		goto c
	}
u:
	H = 1
	I = c + H
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if J != 0 {
		s = s + H
		c = I
		t = t + -1
		w = J
		goto t
	}
	K = I
s:
	j = K
	k = 0
c:
	U = Fn9245(m, k)
	a = m.M
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	W = Fn9245(m, V)
	a = m.M
	L = U - W
	goto r
j:
	l = base.B2i32(0 < d)
	goto a
k:
	return i(u(d) >> 31)
i:
	return base.B2i32(d < 1)
h:
	return base.B2i32(-1 < d)
}
func Fn63489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, S, T, V, W, A, e, h, c, o, X, Y, C, Z, D, aa i
	var E, d, f, g, l, t, w, n, F, ab, ac, G, K, L, q, N i
	var O, r, ad, k, P, Q, x, s, ae, af, R, y i
	var ag, ah, ai, aj j
	_ = ad
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ag
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 420, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = S
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 424, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = ah
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 432, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 436, 4)))
	Fn63355(m, T, V, l0+44, 64, l0+108)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto m
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 440, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = u(ai)
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 448, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = u(aj)
	A = 134
	e = l0 + 120
	h = l1 + 24
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 588, 4))) = c
	*I(p.Add(a, v(u(e))+392)) = c
	*I(p.Add(a, v(u(e))+196)) = c
	o = l1 + 30
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	switch X {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		t = 11
		goto c
	case 3:
		d = c
		f = 8
		g = c
		goto a
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	case 9:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	case 15:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	default:
	}
	E = 0
	*B(p.Add(a, u(e))) = b(E)
	s = E
d:
	if s != 0 {
		y = A
		goto g
	}
	if z&3 != 2 {
		y = A
		goto g
	}
	ae = 0
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if z == af {
		goto D
	}
	R = 134
E:
	y = R
g:
	return y
m:
	return 0
e:
	s = 1
	goto d
f:
	s = x
	goto d
b:
	x = 0
	goto f
h:
	L = 0
	q = i(*H(p.Add(a, u(h))))
	N = i(*H(p.Add(a, v(u(h))+4)))
	O = i(*H(p.Add(a, v(u(h))+2)))
	r = N + O
	ad = base.B2i32(u(r+3) < u(q))
	if u(r+3) < u(q) {
		goto F
	}
	k = L
G:
	*I(p.Add(a, v(u(e))+588)) = k
	if 192 < u(k) {
		goto e
	}
	if k == 0 {
		x = L
		goto f
	}
	P = 0
	if k == P {
		x = P
		goto f
	}
	if u(r+3) < u(q) {
		goto H
	}
	Q = 0
I:
	base.MemoryCopy(m, l0+516, Q, k)
	s = 0
	goto d
i:
	if K == 0 {
		goto b
	}
	goto h
j:
	n = i(*H(p.Add(a, v(u(h))+4)))
	*I(p.Add(a, v(u(e))+392)) = n
	if 192 < u(n) {
		goto e
	}
	if n == 0 {
		K = w
		goto i
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if u(F+-5) < 4 {
		goto k
	}
	if F == 15 {
		goto k
	}
	ab = i(*H(p.Add(a, v(u(h))+2)))
	G = o + ab + 2
J:
	if n == 0 {
		goto K
	}
	base.MemoryCopy(m, l0+320, G, n)
K:
	if w != 0 {
		goto h
	}
	goto b
c:
	*B(p.Add(a, u(e))) = b(t)
	w = 0
	goto j
v:
	t = 10
	goto c
a:
	*B(p.Add(a, u(e))) = b(f)
	l = i(*H(p.Add(a, v(u(h))+2)))
	*I(p.Add(a, v(u(e))+196)) = l
	if 192 < u(l) {
		goto e
	}
	if l == 0 {
		goto l
	}
	if l == 0 {
		goto l
	}
	base.MemoryCopy(m, l0+121, l1+31, l)
l:
	if g != 0 {
		w = d
		goto j
	}
	K = d
	goto i
p:
	d = c
	f = 4
	g = 1
	goto a
C:
	d = c
	f = 19
	g = 1
	goto a
B:
	d = c
	f = 18
	g = 1
	goto a
A:
	d = c
	f = 17
	g = 1
	goto a
o:
	aa = 16
	*B(p.Add(a, u(e))) = b(aa)
	goto b
z:
	D = 1
	d = D
	f = 15
	g = D
	goto a
y:
	d = c
	f = 14
	g = 1
	goto a
x:
	t = 13
	goto c
w:
	d = c
	f = 12
	g = 1
	goto a
u:
	Z = 9
	*B(p.Add(a, u(e))) = b(Z)
	goto b
t:
	C = 1
	d = c
	f = C
	g = C
	goto a
s:
	d = c
	f = 5
	g = 1
	goto a
r:
	d = c
	f = 3
	g = 1
	goto a
q:
	d = c
	f = 2
	g = 1
	goto a
n:
	Y = 7
	*B(p.Add(a, u(e))) = b(Y)
	goto b
k:
	ac = i(*H(p.Add(a, u(h))))
	G = o + ac
	goto J
F:
	k = q - r + -4
	goto G
H:
	Q = o + O + N + 3
	goto I
D:
	R = ae
	goto E
}
func Fn63685(m *base.Module, l0 int32) int32 {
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
	*I(p.Add(c, v(u(a))+4)) = 15050292
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 460, 8))) = e
	d = 0
	*B(p.Add(c, v(u(a))+432)) = b(d)
	*I(p.Add(c, v(u(a))+428)) = d
	*I(p.Add(c, v(u(a))+424)) = 15060140
	*I(p.Add(c, v(u(a))+420)) = d
	*J(p.Add(c, v(u(a))+412)) = e
	*I(p.Add(c, v(u(a))+216)) = d
	*I(p.Add(c, u(a))) = 11566272
	*J(p.Add(c, v(u(a))+440)) = e
	*I(p.Add(c, v(u(a))+8)) = a + 460
	*J(p.Add(c, base.MemoryEA(m, v(u(a+448)), 0, 8))) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a+456)), 0, 1))) = b(d)
	return a
}
func Fn63690(m *base.Module, l0 int32) int32 {
	var s u
	a := m.M
	var t, w, x, e, l, y, f, z, A, C, n, g, D, o, d, c i
	var E, q, h, r, j, F, G i
	_, _ = x, G
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18381840, 4)))
	x = Fn9559(m, w+4, t)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	*I(p.Add(a, v(u(l0))+460)) = e
	l = 137
	y = 0
	f = *I(p.Add(a, k[58]))
	if f == y {
		g = l
		goto a
	}
	z = *I(p.Add(a, k[60]))
	if u((z-f)>>5) <= u(e) {
		g = l
		goto a
	}
	Fn63691(m, l0, f+e<<5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+460))
	n = C + 1
	*I(p.Add(a, v(u(l0))+464)) = n
	*I(p.Add(a, v(u(l0))+460)) = n
	g = 0
a:
	D = 0
	o = *I(p.Add(a, k[59]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(D)
	d = o + 4
d:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	h = c & 2147483647
	if h == 1 {
		goto e
	}
	r = c + -1
f:
	if h == 2147483647 {
		goto g
	}
	j = r
h:
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(j)))
	if c != F {
		goto d
	}
	if j != 0 {
		goto b
	}
	if E != 0 {
		goto i
	}
	if -1 < c {
		goto b
	}
i:
	G = Fn9368(m, d, h)
	a = m.M
b:
	return g
c:
	return 0
e:
	r = q
	goto f
g:
	j = q
	goto h
}
func Fn63692(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var t, j, w, x, y, z, l, A, e, C, n, D, E, f, F, o i
	var d, c, G, q, g, r, h, H, J i
	_, _ = z, J
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if j == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, w, l1, j)
c:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18381840, 4)))
	z = Fn9559(m, y+4, x)
	a = m.M
	l = 134
	A = 0
	e = *I(p.Add(a, k[58]))
	if e == A {
		f = l
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	n = C + -1
	D = *I(p.Add(a, k[60]))
	if u((D-e)>>5) <= u(n) {
		f = l
		goto a
	}
	Fn63691(m, l0, e+n<<5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	f = 0
a:
	F = 0
	o = *I(p.Add(a, k[59]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(F)
	d = o + 4
e:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	g = c & 2147483647
	if g == 1 {
		goto f
	}
	r = c + -1
g:
	if g == 2147483647 {
		goto h
	}
	h = r
i:
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(h)))
	if c != H {
		goto e
	}
	if h != 0 {
		goto b
	}
	if G != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	J = Fn9368(m, d, g)
	a = m.M
b:
	return f
d:
	return 0
f:
	r = q
	goto g
h:
	h = q
	goto i
}
func Fn63699(m *base.Module, l0 int32) int32 {
	var s u
	a := m.M
	var t, w, x, e, l, y, f, z, A, C, n, g, D, o, d, c i
	var E, q, h, r, j, F, G i
	_, _ = x, G
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17710612, 4)))
	x = Fn9559(m, w+4, t)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	*I(p.Add(a, v(u(l0))+260)) = e
	l = 137
	y = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17710956, 4)))
	if f == y {
		g = l
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17710960, 4)))
	if u((z-f)>>5) <= u(e) {
		g = l
		goto a
	}
	Fn63700(m, l0, f+e<<5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+260))
	n = C + 1
	*I(p.Add(a, v(u(l0))+264)) = n
	*I(p.Add(a, v(u(l0))+260)) = n
	g = 0
a:
	D = 0
	o = *I(p.Add(a, k[61]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(D)
	d = o + 4
d:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	h = c & 2147483647
	if h == 1 {
		goto e
	}
	r = c + -1
f:
	if h == 2147483647 {
		goto g
	}
	j = r
h:
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(j)))
	if c != F {
		goto d
	}
	if j != 0 {
		goto b
	}
	if E != 0 {
		goto i
	}
	if -1 < c {
		goto b
	}
i:
	G = Fn9368(m, d, h)
	a = m.M
b:
	return g
c:
	return 0
e:
	r = q
	goto f
g:
	j = q
	goto h
}
func Fn63701(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var t, j, w, x, y, z, l, A, e, C, n, D, E, f, F, o i
	var d, c, G, q, g, r, h, H, J i
	_, _ = z, J
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if j == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, w, l1, j)
c:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17710612, 4)))
	z = Fn9559(m, y+4, x)
	a = m.M
	l = 134
	A = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17710956, 4)))
	if e == A {
		f = l
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	n = C + -1
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17710960, 4)))
	if u((D-e)>>5) <= u(n) {
		f = l
		goto a
	}
	Fn63700(m, l0, e+n<<5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	f = 0
a:
	F = 0
	o = *I(p.Add(a, k[61]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(F)
	d = o + 4
e:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	g = c & 2147483647
	if g == 1 {
		goto f
	}
	r = c + -1
g:
	if g == 2147483647 {
		goto h
	}
	h = r
i:
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(h)))
	if c != H {
		goto e
	}
	if h != 0 {
		goto b
	}
	if G != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	J = Fn9368(m, d, g)
	a = m.M
b:
	return f
d:
	return 0
f:
	r = q
	goto g
h:
	h = q
	goto i
}
func Fn63717(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 1544)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15050676
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 1272, 8))) = e
	d = 0
	*I(p.Add(c, v(u(a))+1268)) = d
	*I(p.Add(c, v(u(a))+240)) = d
	*B(p.Add(c, v(u(a))+232)) = b(d)
	*J(p.Add(c, v(u(a))+224)) = e
	*I(p.Add(c, v(u(a))+216)) = d
	*I(p.Add(c, u(a))) = 11566720
	*I(p.Add(c, v(u(a))+8)) = a + 1528
	base.MemoryFill(m, a+1372, i(0), i(36))
	base.MemoryFill(m, a+1500, i(0), i(40))
	return a
}
func Fn64320(m *base.Module, l0 int32) {
	a := m.M
	var o, b, q, f, d, r, g, e, h, s, j, t, c, w, k, x i
	var l, n i
	_, _ = q, w
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	q = base.B2i32(b < 0)
	if b < 0 {
		f = o
	} else {
		f = b
	}
	if f == 0 {
		n = b
	} else {
		d = l0 + 8
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if b < 0 {
			g = r
		} else {
			g = d
		}
		e = g
		for {
			h = e + 72
			s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			Fn9058(m, s)
			a = m.M
			*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
			j = e + 80
			t = *I(p.Add(a, v(u(l0))+8))
			c = *I(p.Add(a, v(u(l0))+4))
			w = base.B2i32(c < 0)
			if c < 0 {
				k = t
			} else {
				k = d
			}
			x = *I(p.Add(a, v(u(l0))+12))
			if c < 0 {
				l = x
			} else {
				l = c
			}
			if j != k+l*80 {
				e = j
				continue
			}
			break
			break
		}
		n = c
	}
	if n < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn64351(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, x, d, y, e, z, A, f, h, b, l, C, D, g, E, n i
	var o, F, q, G, r, H, s, K, t, w i
	var L j
	_ = y
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004972, 4)))
	x = *I(p.Add(a, v(u(l0))+68))
	d = *I(p.Add(a, v(u(l0))+60))
	y = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	e = d
c:
	if u(e) <= u(c) {
		w = c
		goto a
	}
	z = i(*B(p.Add(a, v(u(l0))+v(k[62]))))
	A = *I(p.Add(a, v(u(l0))+64))
	if d < 0 {
		goto d
	}
	f = l0 + 64
e:
	h = e
f:
	if z&base.B2i32(f != 0) == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+v(k[63]))) = c
	*I(p.Add(a, v(u(l0))+v(k[64]))) = c + 1
	b = f + c*4592
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if l == 0 {
		goto h
	}
	base.MemoryCopy(m, l0+1003360, b, l)
h:
	C = *I(p.Add(a, v(u(b))+68))
	*I(p.Add(a, v(u(l0))+v(k[65]))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1116, 4)))
	*I(p.Add(a, v(u(l0))+v(k[66]))) = D
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2148, 4)))
	if g != 0 {
		goto i
	}
	n = 0
j:
	*I(p.Add(a, v(u(l0))+v(k[67]))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 3180, 4)))
	if o == 0 {
		goto k
	}
	base.MemoryCopy(m, l0+1004460, b+2152, o)
k:
	F = *I(p.Add(a, v(u(b))+3180))
	*I(p.Add(a, v(u(l0))+v(k[68]))) = F
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4212, 4)))
	if q == 0 {
		goto l
	}
	base.MemoryCopy(m, l0+1004528, b+3184, q)
l:
	G = *I(p.Add(a, v(u(b))+v(k[69])))
	*I(p.Add(a, v(u(l0))+v(k[70]))) = G
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4216, 8)))
	*J(p.Add(a, v(u(l0))+v(k[71]))) = L
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4320, 4)))
	if r == 0 {
		goto m
	}
	base.MemoryCopy(m, l0+1004608, b+4224, r)
m:
	H = *I(p.Add(a, v(u(b))+v(k[72])))
	*I(p.Add(a, v(u(l0))+v(k[73]))) = H
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4580, 4)))
	if s == 0 {
		goto n
	}
	base.MemoryCopy(m, l0+1004708, b+4324, s)
n:
	K = *I(p.Add(a, v(u(b))+v(k[74])))
	*I(p.Add(a, v(u(l0))+v(k[75]))) = K
	return 0
a:
	*I(p.Add(a, v(u(l0))+v(k[63]))) = w
	return 137
b:
	e = x
	goto c
d:
	f = A
	goto e
o:
	w = e
	goto a
g:
	t = h + -1
	if c != t {
		h = t
		goto f
	}
	goto o
i:
	if g == 0 {
		goto p
	}
	base.MemoryCopy(m, l0+1003432, b+1120, g)
p:
	E = *I(p.Add(a, v(u(b))+2148))
	n = E
	goto j
}
func Fn64457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, g, c, d, e, n, o, q, r, s, h, j, k i
	l = m.G0
	b = l - 16
	m.G0 = b
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if f != 0 {
		goto b
	}
	k = 0
c:
	m.G0 = b + 16
	return k
b:
	g = 0
	c = g
	d = g
	e = 20
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn64450(m, b+4, l1, d, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = Fn64458(m, q+e, b+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = c<<6 + i(u(c)>>2) + r + -1640531527 ^ c
	j = d + 1
	if f != j {
		c = h
		d = j
		e = e + 24
		goto d
	}
	k = h
	goto c
a:
	return 0
}
func Fn64578(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.M
	var c, e, g, d j
	var h, a, k, f, l, n, o i
	c = 0
	h = m.G0
	a = h - 112
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	k = Fn65674(m, l0, l1, a+72, 0, a+8)
	b = m.M
	if k != 0 {
		d = c
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, 0, 14841516, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = m.T0[n].(func(*base.Module, i, i, i) j)(m, f, a+72, a+7)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e < 1 {
		d = c
		goto a
	}
	g = j(*U(p.Add(b, base.MemoryEA(m, v(u(a)), 96, 4))))
	d = e*1000000 + g
a:
	m.G0 = a + 112
	return d
b:
	return 0
}
func Fn64661(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, q, r, g, s, c, h, l, n, o i
	var d, t, w, x, y j
	_ = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 511 < u(e) {
		o = 0
	} else {
		b = l0 + e*144
		f = b + 16
		base.MemoryFill(m, f, i(0), i(144))
		q = 0
		r = *I(p.Add(a, base.MemoryEA(m, 0, 23987840, 4)))
		g = r + 1
		*I(p.Add(a, k[76])) = g
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 60
		*I(p.Add(a, v(u(b))+16)) = g
		s = m.G0
		c = s - 32
		h = c + 8
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
		l = c + 16
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
		n = c + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
		t = *J(p.Add(a, u(c)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = t
		w = *J(p.Add(a, u(h)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = w
		x = *J(p.Add(a, u(l)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = x
		y = *J(p.Add(a, u(n)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = y
		o = f
	}
	return o
}
func Fn64714(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, g, h, k, l, n, o, q, d, f i
	var r j
	_ = k
	e = m.G0
	c = Fn9014(m, 24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(d)
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = 15060140
	*I(p.Add(a, v(u(c))+8)) = d
	*J(p.Add(a, u(c))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c + 4
	f = d
c:
	return f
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
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	if h != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = e
	k = Fn9042(m, i(r))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn52473(m, 376654)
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
	f = 1
	goto c
d:
	return 0
}
func Fn64822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, h, f, j, e, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(c) < u(d) {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = h - d
	if u(c) <= u(d+f+-1) {
		goto b
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 1))) = b(j)
	return
b:
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u(f) < u(e) {
		goto c
	}
	if u(c-d) <= u(f-e) {
		goto d
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 1))) = b(k)
	return
d:
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = c + g
	*I(p.Add(a, u(l1))) = c + e + g
	return
}
func Fn64891(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, b, h, e, c, f, n, o, g, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 9124, 4)))
	if u(b) <= u(d) {
		k = d
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	e = d
	c = h + 52
c:
	f = e + 1
	if u(b) <= u(f) {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	if o != 0 {
		goto d
	}
a:
	if b != f {
		e = f
		c = c + 28
		goto c
	}
	g = b
	j = h + d*-28 + b*28
e:
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, v(u(l0))+8)) = g
	k = g
b:
	return base.B2i32(u(b) <= u(k))
d:
	g = e + 1
	j = c + -24
	goto e
}
func Fn64979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var d, c, f, g, e, h, k, l, n, o, q, r, s i
	var t j
	_, _ = h, n
	d = m.G0
	if l0 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = l2
	*J(p.Add(a, v(u(c))+656)) = l3
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 856, 1))) = b(f)
	*I(p.Add(a, v(u(c))+708)) = l1
	*J(p.Add(a, v(u(c))+664)) = l4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l5 != 0 {
		goto c
	}
	e = 9359917
d:
	h = Fn7951(m, g, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
b:
	return
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
	goto a
c:
	e = l5
	goto d
g:
	m.G0 = d
	n = Fn9042(m, i(t))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn52473(m, 316364)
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
	goto b
f:
	return
}
func Fn64988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, O, g, P, Q, e, f, q, r, j, d, s, t, w, R i
	var k, x, y, l, n, z, A, S, C, D, E, T, F, G, U, o i
	var J, V, W, X, K, Y, Z, aa, L i
	N = m.G0
	c = N - 48
	m.G0 = c
	if l0 == 0 {
		L = 1
		goto a
	}
	O = m.G0
	g = O - 16
	m.G0 = g
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	if P != 1 {
		e = c
		goto b
	}
	Q = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Q)
	e = c + 1
b:
	f = *I(p.Add(a, v(u(l1))+12))
	q = Fn52020(m, g+15, f)
	a = m.M
	r = 2
	if r < q {
		goto c
	}
	j = r
d:
	d = e + j
	if j&1 != 0 {
		goto e
	}
	k = d
	x = f
f:
	if u(k) <= u(e) {
		goto g
	}
	y = k
	l = x
h:
	n = y + -2
	z = 100
	A = base.I32_div_u_s(l, z)
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u((l-A*z)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(S)
	if u(e) < u(n) {
		y = n
		l = A
		goto h
	}
g:
	C = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(C)
	D = *I(p.Add(a, v(u(l1))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(C)
	if 99 < u(D) {
		goto i
	}
	E = D
j:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(E<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(d))+1)) = h(T)
	F = *I(p.Add(a, v(u(l1))+20))
	if 99 < u(F) {
		goto k
	}
	G = F
l:
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(G<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(U)
	o = d + 6
	J = o - c
	if l2 == 0 {
		goto m
	}
	V = *I(p.Add(a, v(u(l1))+24))
	W = Fn65683(m, o, V, l2)
	a = m.M
	K = W + J
n:
	m.G0 = g + 16
	Y = Fn64982(m, l0, c, K)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto o
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = aa + 1
	L = Y
a:
	m.G0 = c + 48
	return L
c:
	j = q
	goto d
e:
	s = d + -1
	t = 10
	w = base.I32_div_u_s(f, t)
	R = f - w*t | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(R)
	k = s
	x = w
	goto f
i:
	E = 0
	goto j
k:
	G = 0
	goto l
m:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(X)
	K = J
	goto n
o:
	return 0
}
func Fn65084(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, d, e, l, n, f, o, g, q, h, b i
	j = m.G1
	c = 1
	if l0 == 0 {
		b = c
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
		if d == 0 {
			b = c
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9256, 4)))
			if e == 0 {
				b = c
			} else {
				l = *I(p.Add(a, v(u(d))+v(k[77])))
				n = *I(p.Add(a, v(u(d))+v(k[78])))
				f = e + n + -1
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(f)>>7)&33554428)), 0, 4)))
				g = o + f&511<<3
				q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				if q != 0 {
					b = c
				} else {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
					if h == 0 {
						b = c
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
						b = 0
					}
				}
			}
		}
	}
	return b
}
func Fn65088(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, d, e, n, o, f, q, g, h, r, j, b i
	l = m.G1
	c = 1
	if l0 == 0 {
		b = c
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
		if d == 0 {
			b = c
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9256, 4)))
			if e == 0 {
				b = c
			} else {
				n = *I(p.Add(a, v(u(d))+v(k[77])))
				o = *I(p.Add(a, v(u(d))+v(k[78])))
				f = e + o + -1
				q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>7)&33554428)), 0, 4)))
				g = 3
				h = q + f&511<<(uint(g)%32)
				r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				if r != g {
					b = c
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
					if j == 0 {
						b = c
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = j
						b = 0
					}
				}
			}
		}
	}
	return b
}
func Fn65102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, j, k, l, n, o, q i
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	if l0 != 0 {
		c = l0
	} else {
		e = m.G1
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6340, 4)))
		c = g
	}
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+l2<<2)), 0, 4)))
	o = Fn23120(m, j, 0, n, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = b + 16
	return o
}
func Fn65117(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var q, c, r, e, s, g, t, f, w, k, x, l, y, z, A, C i
	var E, F i
	var d, n, o j
	q = m.G0
	c = Fn9798(m, 136)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(c))+44)) = g
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	f = 1
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = d
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		goto c
	}
	k = 3
d:
	*I(p.Add(a, v(u(c))+52)) = k
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = n
	x = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(l))+8)) = c
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = o
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = l2
	*J(p.Add(a, v(u(c))+120)) = o
	*I(p.Add(a, u(c))) = 9950068
	z = 5
	*B(p.Add(a, v(u(c))+98)) = b(z)
	A = 7937
	*H(p.Add(a, v(u(c))+103)) = h(A)
	*I(p.Add(a, v(u(c))+80)) = 23
b:
	C = Fn65102(m, l0, c, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return C
	}
a:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = f
	goto d
e:
	return 0
}
func Fn65304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.M
	var l, j, a, c, d, e, f, g, n, k i
	l = m.G0
	j = l - 16
	if l2 == 0 {
		goto a
	}
	a = l2
	c = 0
b:
	*B(p.Add(h, base.MemoryEA(m, v(u(j+12+c)), 0, 1))) = b(a)
	d = c + 1
	if base.B2i32(u(a) < 256) == 0 {
		a = i(u(a) >> 8)
		c = d
		goto b
	}
	if l1 == 0 {
		goto a
	}
	e = l0
	f = 0
c:
	g = f + -1
	n = i(*B(p.Add(h, base.MemoryEA(m, v(u(g+(j+12+d))), 0, 1))))
	*B(p.Add(h, base.MemoryEA(m, v(u(e)), 0, 1))) = b(n)
	if d+f == 1 {
		goto d
	}
	k = e + 1
	if u(k) < u(l0+l1) {
		e = k
		f = g
		goto c
	}
d:
	return 0 - g
a:
	return 0
}
func Fn65419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c i
	var l, n, o j
	_ = g
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == l1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 14050640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	g = Fn9423(m, l0+124, 128, 468224, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = 0
c:
	m.G0 = b + 16
	return c
a:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, u(l0))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = o
	Fn65418(m, l0+24)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = 1
		goto c
	}
b:
	return 0
}
func Fn65475(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, e, f, c, g, h, j, k, l, x, n, o, q, r, s i
	var y, t, d, z i
	w = m.G0
	b = w - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == f {
	} else {
		c = f
		for {
			*I(p.Add(a, v(u(l0))+8)) = c + -84
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c + -68
			g = b + 8
			h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			if j == 0 {
			} else {
				Fn65470(m, h, j)
				a = m.M
				k = *I(p.Add(a, u(g)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
				Fn9018(m, l, x-l)
				a = m.M
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + -80
			n = b + 12
			o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
			if q == 0 {
			} else {
				Fn65470(m, o, q)
				a = m.M
				r = *I(p.Add(a, u(n)))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
				y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
				Fn9018(m, s, y-s)
				a = m.M
			}
			t = *I(p.Add(a, v(u(l0))+8))
			if e != t {
				c = t
				continue
			}
			break
			break
		}
	}
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, d, z-d)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn65657(m *base.Module, l0 int32, l1 int64) int32 {
	var a, b, c, d, e, f i
	if 999999999999999 < v(l1) {
		if 999999999999999999 < v(l1) {
			if v(l1) < 10000000000000000000 {
				f = 19
			} else {
				f = 20
			}
			return f
		}
		if v(l1) < 10000000000000000 {
			d = 16
		} else {
			d = 17
		}
		if v(l1) < 100000000000000000 {
			e = d
		} else {
			e = 18
		}
		return e
	}
	if 9999999999999 < v(l1) {
		if v(l1) < 100000000000000 {
			c = 14
		} else {
			c = 15
		}
		return c
	}
	if v(l1) < 100000000000 {
		a = 11
	} else {
		a = 12
	}
	if v(l1) < 1000000000000 {
		b = a
	} else {
		b = 13
	}
	return b
}
func Fn65688(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, b, g, c, h, k, l, n, o, q, r, s, t, w i
	var d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch e {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
		d = 0
	}
d:
	return d
c:
	s = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, v(u(l0))+20))
	d = base.I64_extend_i32_u(s*100 + t*10000 + w)
	goto d
a:
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+8))
	return base.I64_extend_i32_u(o*100 + q*10000 + r)
b:
	f = *I(p.Add(a, v(u(l0))+4))
	b = 100
	g = *I(p.Add(a, u(l0)))
	c = 10000
	h = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, v(u(l0))+20))
	return base.I64_extend_i32_u(f*b+g*c+h)*1000000 + base.I64_extend_i32_u(k*b+l*c+n)
}
func Fn65736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, d, e, n, o, q, r, s, t, w i
	var x j
	_ = o
	f = m.G0
	c = Fn9646(m, l0, 9359917)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < h {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	k = *I(p.Add(a, u(c)))
	d = k
c:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if n == e {
		goto d
	}
	o = Fn7951(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
d:
	return c
b:
	l = 0
	*B(p.Add(a, v(u(c))+11)) = b(l)
	d = c
	goto c
a:
	return 0
e:
	r = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn65744(m *base.Module, l0 int32) {
	a := m.M
	var g, d, b, e, f, h, k, l, n, o i
	var c, q j
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	e = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	f = Fn9646(m, b, 9359917)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+16))
		n = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = q
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = o
	m.G0 = b + 16
	return
}
func Fn66123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, b, j, d, k, l, n, o, q, r, s, g, h i
	if l3 != 0 {
		goto b
	}
	e = 0
c:
	f = -8
	if u(l2) < 9 {
		goto d
	}
	c = l1 + l2 + f
e:
	b = Fn66114(m, l0, l1+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if u(e+c) <= u(d-k) {
		goto f
	}
	l = Fn66120(m, b, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
f:
	o = 0
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	s = r + c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(s))
	g = d + -8
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))) = l3
	h = (l2 + q + -1) & (o - l2)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = h
	return h
b:
	e = 8
	goto c
d:
	c = (l1 + 7) & f
	goto e
a:
	return 0
}
func Fn66225(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_, _ = h, k
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 9686584
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+36))
	g = *I(p.Add(a, v(u(l0))+44))
	Fn9018(m, f, g&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	h = Fn8423(m, l0+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn8075(m, l0+56)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return l0
	}
b:
	return 0
}
func Fn66291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, r, c, f, s, l, n, g, t, h, o, q, d, e i
	j = 0
	k = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if r < l2 {
		d = k
		e = j
		goto a
	}
	c = l2
b:
	f = Fn66289(m, l1, c, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	if c != 0 {
		d = k
		e = j
		goto a
	}
	l = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4))) = l
	n = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = n
	d = l
	e = n
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(d)
	*I(p.Add(a, u(l0))) = e
	return
e:
	*I(p.Add(a, u(l1))) = g + h>>31&h
	d = 0
	e = o
	goto a
d:
	g = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, v(u(l1))+16))
	h = f - g + t
	*I(p.Add(a, v(u(l1))+16)) = h
	o = f + c
	q = o - g
	if -1 < q {
		c = q
		goto b
	}
	goto e
c:
	return
}
func Fn66517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, b, cI, cJ, cK, aB, r, s, aC, cL, O, P, aD, aE, aF, Q i
	var aG, aH, aI, aJ, aK, R, d, cM, aL, cN, aM, cO, aN, cP, aO, cQ i
	var aP, cR, aQ, cS, aR, cT, aS, cU, aT, cV, aU, cW, aV, cX, aW, cY i
	var aX, cZ, aY, c0, aZ, c1, S, a0, a1, a2, A, C, T, q, U, a3 i
	var a4, a5, c2, V, a6, a7, D, a8, c3, a9, ba, bb, bc, bd, c, be i
	var bf, bg, c4, bh, c5, bi, c6, bj, c7, bk, c8, bl, c9, bm, da, bn i
	var db, bo, dc, bp, dd, bq, de, br, df, bs, dg, bt, dh, bu, di, bv i
	var bw, dj, E, W, bx, F, by, bz, bA, bB, X, bC, bD, bE, dk, Y i
	var bF, bG, bH, bI, bJ, dl, dm, bK, bL, bM, Z, dn, aa, ab, ac, ad i
	var ae, do, dp, af, bN, ag, ah, t, G, H, ai, bO, J, K, bP, bQ i
	var bR, bS, bT, bU, j, dq, bV, w, x, dr, ds, bW, dt, du, bX, dv i
	var dw, bY, dx, dy, bZ, dz, l, n, b0, b1, b2, b3, b4, y, z, dA i
	var aj, dB, ak, dC, al, dD, am, dE, an, b5, b6, o, b7, b8, b9, ca i
	var cb, dF, ao, cc, dG, cd, ce, dH, ap, cf, dI, cg, ch, dJ, aq, ci i
	var dK, cj, ck, dL, ar, cl, dM, cm, cn, dN, co, as, dO, cp, cq, at i
	var L, au, e, cr, av, dP, h, f, dQ, g, cs, dR, dS, ct, dT, dU i
	var cu, dV, dW, cv, dX, dY, cw, dZ, d0, cx, d1, d2, cy, cz, d3, d4 i
	var cA, cB, aw, cC, ax, ay, az, cD, aA, d5, d6, cE, cF, cG, cH, d7 i
	var d8 i
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(N) < u(l2) {
		goto e
	}
	b = l2
f:
	if b == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+4)) = N - b
	if b == 0 {
		goto h
	}
	cI = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, l1, cI, b)
h:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 24, 4)))
	switch cK + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	d7 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d7 + b
	d8 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = d8 + b
g:
	return b
e:
	b = N
	goto f
j:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if l1 != 0 {
		goto k
	}
	cH = 0
l:
	*I(p.Add(a, v(u(l0))+48)) = cH
	goto a
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	r = aB & 65535
	s = i(u(aB) >> 16)
	aC = 1
	if b != aC {
		goto m
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	O = r + cL
	if 65520 < u(O) {
		goto n
	}
	P = O
o:
	aD = P + s
	aE = aD << 16
	if 65520 < u(aD) {
		goto p
	}
	aF = aE
q:
	Z = aF | P
b:
	*I(p.Add(a, v(u(l0))+48)) = Z
	goto a
m:
	if l1 == 0 {
		bM = aC
		goto r
	}
	if u(b) < 16 {
		goto s
	}
	if u(b) < 5552 {
		ba = l1
		bb = b
		bc = r
		bd = s
		goto c
	}
	Q = l1
	aG = b
	aH = r
	aI = s
t:
	aJ = aH
	aK = aI
	R = 0
u:
	d = Q + R
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aL = aJ + cM
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	aM = aL + cN
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	aN = aM + cO
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	aO = aN + cP
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	aP = aO + cQ
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))))
	aQ = aP + cR
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+6)), 0, 1))))
	aR = aQ + cS
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+7)), 0, 1))))
	aS = aR + cT
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))))
	aT = aS + cU
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+9)), 0, 1))))
	aU = aT + cV
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+10)), 0, 1))))
	aV = aU + cW
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	aW = aV + cX
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))))
	aX = aW + cY
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+13)), 0, 1))))
	aY = aX + cZ
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 1))))
	aZ = aY + c0
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+15)), 0, 1))))
	S = aZ + c1
	a0 = aL + aK + aM + aN + aO + aP + aQ + aR + aS + aT + aU + aV + aW + aX + aY + aZ + S
	a1 = R + 16
	if a1 != 5552 {
		aJ = S
		aK = a0
		R = a1
		goto u
	}
	a2 = 65521
	A = base.I32_rem_u_s(a0, a2)
	C = base.I32_rem_u_s(S, a2)
	T = Q + 5552
	q = aG + -5552
	if 5551 < u(q) {
		Q = T
		aG = q
		aH = C
		aI = A
		goto t
	}
	if q == 0 {
		bK = C
		bL = A
		goto v
	}
	if 15 < u(q) {
		ba = T
		bb = q
		bc = C
		bd = A
		goto c
	}
	by = T
	bz = q
	bA = C
	bB = A
w:
	X = by
	bC = bz
	bD = bA
	bE = bB
x:
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	Y = bD + dk
	bF = Y + bE
	bG = bC + -1
	if bG != 0 {
		X = X + 1
		bC = bG
		bD = Y
		bE = bF
		goto x
	}
	bH = Y
	bI = bF
y:
	bJ = 65521
	dl = base.I32_rem_u_s(bI, bJ)
	dm = base.I32_rem_u_s(bH, bJ)
	bK = dm
	bL = dl
v:
	bM = bL<<16 | bK
r:
	Z = bM
	goto b
n:
	P = O + -65521
	goto o
p:
	aF = aE + 983040
	goto q
c:
	c = ba
	be = bb
	bf = bc
	bg = bd
z:
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bh = bf + c4
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	bi = bh + c5
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
	bj = bi + c6
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	bk = bj + c7
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	bl = bk + c8
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	bm = bl + c9
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
	bn = bm + da
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))))
	bo = bn + db
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))))
	bp = bo + dc
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+9)), 0, 1))))
	bq = bp + dd
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+10)), 0, 1))))
	br = bq + de
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	bs = br + df
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	bt = bs + dg
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 1))))
	bu = bt + dh
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	bv = bu + di
	bw = 15
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+bw)), 0, 1))))
	E = bv + dj
	W = bh + bg + bi + bj + bk + bl + bm + bn + bo + bp + bq + br + bs + bt + bu + bv + E
	bx = c + 16
	F = be + -16
	if u(bw) < u(F) {
		c = bx
		be = F
		bf = E
		bg = W
		goto z
	}
	if F == 0 {
		bH = E
		bI = W
		goto y
	}
	by = bx
	bz = F
	bA = E
	bB = W
	goto w
s:
	if b == 0 {
		D = r
		a8 = s
		goto A
	}
	U = l1
	a3 = b
	a4 = r
	a5 = s
B:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	V = a4 + c2
	a6 = V + a5
	a7 = a3 + -1
	if a7 != 0 {
		U = U + 1
		a3 = a7
		a4 = V
		a5 = a6
		goto B
	}
	D = V
	a8 = a6
A:
	c3 = base.I32_rem_u_s(a8, i(65521))
	if 65520 < u(D) {
		goto C
	}
	a9 = D
D:
	Z = c3<<16 | a9
	goto b
C:
	a9 = D + -65521
	goto D
k:
	aa = dn ^ -1
	if u(b) < 23 {
		at = l1
		L = b
		au = aa
		goto E
	}
	if l1&3 != 0 {
		goto F
	}
	t = l1
	G = aa
	H = b
d:
	ai = base.I32_div_u_s(H, i(20))
	bO = ai + -1
	if bO != 0 {
		goto G
	}
	J = 0
	o = t
	b7 = G
	b8 = J
	b9 = J
	ca = J
	cb = J
H:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ao = dF ^ b7
	cc = 4
I:
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(ao&255<<2)), 14736624, 4)))
	cd = dG ^ i(u(ao)>>8)
	ce = cc + -1
	if ce != 0 {
		ao = cd
		cc = ce
		goto I
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ap = b9 ^ dH ^ cd
	cf = 4
J:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(ap&255<<2)), 14736624, 4)))
	cg = dI ^ i(u(ap)>>8)
	ch = cf + -1
	if ch != 0 {
		ap = cg
		cf = ch
		goto J
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	aq = b8 ^ dJ ^ cg
	ci = 4
K:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(aq&255<<2)), 14736624, 4)))
	cj = dK ^ i(u(aq)>>8)
	ck = ci + -1
	if ck != 0 {
		aq = cj
		ci = ck
		goto K
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	ar = ca ^ dL ^ cj
	cl = 4
L:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(ar&255<<2)), 14736624, 4)))
	cm = dM ^ i(u(ar)>>8)
	cn = cl + -1
	if cn != 0 {
		ar = cm
		cl = cn
		goto L
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	co = 4
	as = cb ^ dN ^ cm
M:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(as&255<<2)), 14736624, 4)))
	cp = dO ^ i(u(as)>>8)
	cq = co + -1
	if cq != 0 {
		co = cq
		as = cp
		goto M
	}
	at = o + 20
	L = ai*-20 + H
	au = cp
E:
	if u(L) < 8 {
		cC = at
		ax = L
		ay = au
		goto N
	}
	e = at
	cr = L
	av = au
O:
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	h = 255
	f = 2
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u((dP^av)&h<<(uint(f)%32))), 14736624, 4)))
	g = 8
	cs = dQ ^ i(u(av)>>(uint(g)%32))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u((dR^cs)&h<<(uint(f)%32))), 14736624, 4)))
	ct = i(u(cs)>>(uint(g)%32)) ^ dS
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u((dT^ct)&h<<(uint(f)%32))), 14736624, 4)))
	cu = i(u(ct)>>(uint(g)%32)) ^ dU
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u((dV^cu)&h<<(uint(f)%32))), 14736624, 4)))
	cv = i(u(cu)>>(uint(g)%32)) ^ dW
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 1))))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u((dX^cv)&h<<(uint(f)%32))), 14736624, 4)))
	cw = i(u(cv)>>(uint(g)%32)) ^ dY
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+5)), 0, 1))))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u((dZ^cw)&h<<(uint(f)%32))), 14736624, 4)))
	cx = i(u(cw)>>(uint(g)%32)) ^ d0
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+6)), 0, 1))))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u((d1^cx)&h<<(uint(f)%32))), 14736624, 4)))
	cy = i(u(cx)>>(uint(g)%32)) ^ d2
	cz = 7
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+cz)), 0, 1))))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u((d3^cy)&h<<(uint(f)%32))), 14736624, 4)))
	cA = i(u(cy)>>(uint(g)%32)) ^ d4
	cB = e + g
	aw = cr + -8
	if u(cz) < u(aw) {
		e = cB
		cr = aw
		av = cA
		goto O
	}
	cC = cB
	ax = aw
	ay = cA
N:
	if ax == 0 {
		cG = ay
		goto P
	}
	az = cC
	cD = ax
	aA = ay
Q:
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u((d5^aA)&255<<2)), 14736624, 4)))
	cE = d6 ^ i(u(aA)>>8)
	cF = cD + -1
	if cF != 0 {
		az = az + 1
		cD = cF
		aA = cE
		goto Q
	}
	cG = cE
P:
	cH = cG ^ -1
	goto l
F:
	ab = l1 + 1
	ac = l1
	ad = b
	ae = aa
R:
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u((do^ae)&255<<2)), 14736624, 4)))
	af = dp ^ i(u(ae)>>8)
	bN = 1
	ag = ac + bN
	ah = ad + -1
	if ad == bN {
		t = ag
		G = af
		H = ah
		goto d
	}
	if ab&3 != 0 {
		ab = ab + 1
		ac = ag
		ad = ah
		ae = af
		goto R
	}
	t = ag
	G = af
	H = ah
	goto d
G:
	K = 0
	bP = G
	bQ = K
	bR = bO
	bS = K
	bT = K
	bU = K
	j = t
S:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	bV = dq ^ bU
	w = 255
	x = 2
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(bV&w<<(uint(x)%32))), 14737648, 4)))
	ds = *I(p.Add(a, v(u(j))+12))
	bW = ds ^ bT
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(bW&w<<(uint(x)%32))), 14737648, 4)))
	du = *I(p.Add(a, v(u(j))+8))
	bX = du ^ bQ
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bX&w<<(uint(x)%32))), 14737648, 4)))
	dw = *I(p.Add(a, v(u(j))+4))
	bY = dw ^ bS
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(bY&w<<(uint(x)%32))), 14737648, 4)))
	dy = *I(p.Add(a, u(j)))
	bZ = dy ^ bP
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bZ&w<<(uint(x)%32))), 14737648, 4)))
	l = 0
	n = 8
	b0 = dz
	b1 = dv
	b2 = dx
	b3 = dt
	b4 = dr
T:
	y = 255
	z = 2
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(bV)>>(uint(n)%32))&y<<(uint(z)%32)+i(k[79]))), 0, 4)))
	aj = dA ^ b4
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(bW)>>(uint(n)%32))&y<<(uint(z)%32)+i(k[79]))), 0, 4)))
	ak = dB ^ b3
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(bX)>>(uint(n)%32))&y<<(uint(z)%32)+i(k[79]))), 0, 4)))
	al = dC ^ b1
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(bY)>>(uint(n)%32))&y<<(uint(z)%32)+i(k[79]))), 0, 4)))
	am = dD ^ b2
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(bZ)>>(uint(n)%32))&y<<(uint(z)%32)+i(k[79]))), 0, 4)))
	an = dE ^ b0
	b5 = l + 1024
	if b5 != 3072 {
		l = b5
		n = n + 8
		b0 = an
		b1 = al
		b2 = am
		b3 = ak
		b4 = aj
		goto T
	}
	b6 = bR + -1
	if b6 != 0 {
		bP = an
		bQ = al
		bR = b6
		bS = am
		bT = ak
		bU = aj
		j = j + 20
		goto S
	}
	o = t + ai*20 + -20
	b7 = an
	b8 = al
	b9 = am
	ca = ak
	cb = aj
	goto H
}
func Fn66519(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, t, w, j, x, y, l, n, z, A, C, D, o i
	var q, r, d, E, F, G, J, K, L, s, N i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5820, 4)))
	if e != 16 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+20))
	g = 1
	*I(p.Add(a, v(u(c))+20)) = f + g
	t = *I(p.Add(a, v(u(c))+8))
	w = i(*B(p.Add(a, v(u(c))+v(k[80]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 1))) = b(w)
	j = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = j + g
	x = *I(p.Add(a, v(u(c))+8))
	y = i(*B(p.Add(a, v(u(c))+v(k[81]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j+x)), 0, 1))) = b(y)
	l = 0
	*H(p.Add(a, v(u(c))+v(k[80]))) = h(l)
	o = l
c:
	*I(p.Add(a, v(u(c))+v(k[82]))) = o
d:
	q = *I(p.Add(a, v(u(c))+20))
	r = *I(p.Add(a, v(u(l0))+16))
	if u(q) < u(r) {
		goto e
	}
	d = r
f:
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(c))+16))
	base.MemoryCopy(m, E, F, d)
g:
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = G + d
	J = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = J + d
	K = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = K + d
	L = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = L - d
	s = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = s - d
	if s != d {
		goto a
	}
	N = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+16)) = N
a:
	return
b:
	if e < 8 {
		goto d
	}
	n = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = n + 1
	z = *I(p.Add(a, v(u(c))+8))
	A = i(*B(p.Add(a, v(u(c))+v(k[80]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+z)), 0, 1))) = b(A)
	C = i(*B(p.Add(a, v(u(c))+v(k[81]))))
	*H(p.Add(a, v(u(c))+v(k[80]))) = h(C)
	D = *I(p.Add(a, v(u(c))+v(k[82])))
	o = D + -8
	goto c
e:
	d = q
	goto f
}
