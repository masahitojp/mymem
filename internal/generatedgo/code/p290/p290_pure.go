package p290

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p289"
	"sync/atomic"
	p "unsafe"
)

func Fn151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c i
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
	if l1 == 79 {
		goto c
	}
	if l1 == 15 {
		goto d
	}
	if l1 == 56 {
		goto e
	}
	if l1 != 6 {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l2
b:
	c = 1
a:
	return c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4))) = l2
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2308, 4))) = l2
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2060, 4))) = l2
	goto b
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, g, b, j, y, l, e, n, o, q, z, c, r, A, B, s i
	var d, t, C, D, f, E, F, w i
	x = m.G0
	g = 16
	b = x - g
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 848, 4)))
	l = y + 1
	e = g
b:
	n = l + -1
	if n != 0 {
		goto c
	}
	c = 0
d:
	if c != 0 {
		goto e
	}
	w = 0
f:
	m.G0 = b + 16
	return w
e:
	r = 8
	A = l1<<(uint(r)%32) | i(u(l1)>>(uint(r)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(A)
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 2))))
	if s != 0 {
		goto g
	}
	f = 0
a:
	E = Fn218(m, l0, l2, B, f, b+14)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	w = E
	goto f
i:
	c = o + q + -56
	goto d
c:
	o = *I(p.Add(a, v(u(j))+844))
	q = e + 40
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 2))))
	if z != l1 {
		l = n
		e = q
		goto b
	}
	goto i
g:
	d = -368
j:
	t = d + 8
	if t == 0 {
		goto k
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 2))))
	if C != s {
		d = t
		goto j
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4)))
	f = D
	goto a
k:
	f = 0
	goto a
h:
	return 0
}
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, h, d, e, j, f, k, g i
	b = l2 << 1
	c = Fn3730(m, b, 531720, 3844)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l1, b)
b:
	if l3 != 0 {
		goto c
	}
	d = 36
d:
	e = l0 + d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l3 != 0 {
		goto e
	}
	f = 3853
f:
	Fn3734(m, j, 531720, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l3 != 0 {
		goto g
	}
	g = 40
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = l2
	*I(p.Add(a, u(e))) = c
	return 1
a:
	return 0
c:
	d = 44
	goto d
e:
	f = 3849
	goto f
g:
	g = 48
	goto h
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, d, f, l, n, g, h, j, e, o, q, r, s, t, w i
	var c i
	b = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	if l1 == b {
		c = b
		goto a
	}
	f = d + 12
	if l2 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if l != 0 {
		goto d
	}
	h = 0
e:
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = h
f:
	j = 1
g:
	if j == 0 {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if e == 0 {
		c = b
		goto a
	}
	o = Fn2821(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o < 1 {
		c = b
		goto a
	}
	r = Fn3275(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn2821(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = base.B2i32(t<<1+2 <= r)
a:
	m.G0 = d + 16
	return c
c:
	j = 0
	goto g
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	g = Fn230(m, l0, n)
	a = m.M
	if g == 0 {
		goto c
	}
	h = g
	goto e
b:
	return 0
}
func Fn677(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, l, d, n, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l0 != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = b + 16
	return e
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1008, 4)))
	if c != 0 {
		goto c
	}
	d = 1
d:
	Fn675(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	e = d
	goto b
c:
	g = *I(p.Add(a, v(u(l0))+44))
	h = *I(p.Add(a, v(u(l0))+992))
	j = *I(p.Add(a, v(u(l0))+1004))
	k = Fn1276(m, g, h+j, c, b+12)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto d
	}
e:
	return 0
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, g, h, f, j, k, l, d, n, b i
	c = 1
	if l2 != 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 1))))
	if h&8 != 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, u(e)))
	if f < 772 {
		b = c
		goto a
	}
	if f == 65536 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if j != 0 {
		b = c
		goto a
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn2573(m, 523407, 1292, 140637)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
	Fn863(m, l0, 109, 112, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, b, n, c i
	d = 2
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 221, 1))))
	if e&d == 0 {
		c = d
		goto b
	}
	f = Fn3788(m, l1, 23, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	h = Fn3788(m, l1, 0, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = 1
		goto b
	}
c:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 523925, 1920, 132128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = b
b:
	return c
a:
	return 0
}
func Fn910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch b + -4 {
	case 0, 1:
		goto c
	case 2, 3:
		goto d
	case 4:
		goto b
	default:
	}
	if b == 43 {
		goto b
	}
d:
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522379, 1162, 425793)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	j = Fn912(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
c:
	g = Fn911(m, l0, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.M
	var c, f, d, b, h, j, k, g, a i
	c = 0
	if l2 == c {
		a = c
		goto a
	}
	if l3 == 0 {
		a = c
		goto a
	}
	f = 0
	d = l2
	b = f
c:
	if l3 == b {
		a = f
		goto a
	}
	h = i(*H(p.Add(e, base.MemoryEA(m, v(u(d)), 0, 2))))
	if l1 != h {
		goto b
	}
	if l4 == 0 {
		goto d
	}
	j = Fn502(m, l0, l1, 131078)
	e = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j == 0 {
		goto b
	}
d:
	g = 1
	if l5 == 0 {
		a = g
		goto a
	}
	*I(p.Add(e, base.MemoryEA(m, v(u(l5)), 0, 4))) = b
	a = g
a:
	return a
b:
	d = d + 2
	b = b + 1
	goto c
e:
	return 0
}
func Fn1036(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var e, F, d, l, G, b, f, H, c, K, L, n, o, q, r, N i
	var s, t, w, O, x, y, z, A, g, P, B, C, D, h, E, Q i
	var R, j, S, T, k i
	e = 0
	F = m.G0
	d = F - 64
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = l1
	l = d + 8
	G = Fn9579(m, d+56, l)
	a = m.M
	if G != 0 {
		goto c
	}
	b = e
d:
	if b == 0 {
		k = e
		goto a
	}
	if l3|l2 == 0 {
		goto e
	}
	f = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	K = Fn3768(m, b, l2, l3, c+8, c+12)
	a = m.M
	if K == f {
		j = f
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	n = L + 68569
	o = 146097
	q = base.I32_div_s(n<<2, o)
	r = -4
	N = base.I32_div_s(q*o+3, r)
	s = N + n
	t = 4000
	w = base.I32_div_s(s*t+t, i(1461001))
	O = base.I32_div_s(w*1461, r)
	x = s + O + 31
	y = x * 80
	z = base.I32_div_s(y, i(26917))
	A = q*100 + w + z
	if u(A+-14900) < 4294959196 {
		j = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = A + -6800
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	P = base.I32_div_s(g, i(3600))
	*I(p.Add(a, v(u(b))+8)) = P
	B = 1
	C = 2447
	D = base.I32_div_s(y, C)
	*I(p.Add(a, v(u(b))+16)) = D + z*-12 + B
	h = 60
	E = base.I32_div_s(g, h)
	Q = base.I32_rem_s(E, h)
	*I(p.Add(a, v(u(b))+4)) = Q
	R = base.I32_div_s(D*C, i(-80))
	*I(p.Add(a, v(u(b))+12)) = R + x
	*I(p.Add(a, u(b))) = g - E*h
	j = B
b:
	m.G0 = c + 16
	if j == 0 {
		k = e
		goto a
	}
e:
	S = Fn1042(m, l0, b, 24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	k = S
a:
	m.G0 = d + 64
	return k
c:
	b = l
	goto d
f:
	return 0
}
func Fn1053(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var e, F, d, l, G, b, f, H, c, K, L, n, o, q, r, N i
	var s, t, w, O, x, y, z, A, g, P, B, C, D, h, E, Q i
	var R, j, S, T, k i
	e = 0
	F = m.G0
	d = F - 64
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = l1
	l = d + 8
	G = Fn9579(m, d+56, l)
	a = m.M
	if G != 0 {
		goto c
	}
	b = e
d:
	if b == 0 {
		k = e
		goto a
	}
	if l3|l2 == 0 {
		goto e
	}
	f = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	K = Fn3768(m, b, l2, l3, c+8, c+12)
	a = m.M
	if K == f {
		j = f
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	n = L + 68569
	o = 146097
	q = base.I32_div_s(n<<2, o)
	r = -4
	N = base.I32_div_s(q*o+3, r)
	s = N + n
	t = 4000
	w = base.I32_div_s(s*t+t, i(1461001))
	O = base.I32_div_s(w*1461, r)
	x = s + O + 31
	y = x * 80
	z = base.I32_div_s(y, i(26917))
	A = q*100 + w + z
	if u(A+-14900) < 4294959196 {
		j = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = A + -6800
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	P = base.I32_div_s(g, i(3600))
	*I(p.Add(a, v(u(b))+8)) = P
	B = 1
	C = 2447
	D = base.I32_div_s(y, C)
	*I(p.Add(a, v(u(b))+16)) = D + z*-12 + B
	h = 60
	E = base.I32_div_s(g, h)
	Q = base.I32_rem_s(E, h)
	*I(p.Add(a, v(u(b))+4)) = Q
	R = base.I32_div_s(D*C, i(-80))
	*I(p.Add(a, v(u(b))+12)) = R + x
	*I(p.Add(a, u(b))) = g - E*h
	j = B
b:
	m.G0 = c + 16
	if j == 0 {
		k = e
		goto a
	}
e:
	S = Fn1042(m, l0, b, 23)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	k = S
a:
	m.G0 = d + 64
	return k
c:
	b = l
	goto d
f:
	return 0
}
func Fn1060(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if b&2 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3734(m, c, 531443, 275)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3734(m, e, 531443, 276)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3734(m, l0, 531443, 277)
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
func Fn1093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, d, l i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = *I(p.Add(a, u(l0)))
	c = Fn1116(m, 0, b+12, g, l1)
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
	Fn2573(m, 526834, 59, 321683)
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
func Fn1096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, t, k, l, d, w, n, x, y, z, o, q, A, B, e i
	var f, g, C, r, D, E, s, F, G, h, b i
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j != t {
		b = c
		goto a
	}
	switch j + -1 {
	case 0:
		goto d
	default:
	case 4:
		b = 0
		goto a
	case 5:
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = g - C
	if r != 0 {
		h = r
		goto b
	}
	if g == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	s = Fn9463(m, D, E, g)
	a = m.M
	if s != 0 {
		h = s
		goto b
	}
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = F - G
b:
	b = h
a:
	return b
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	return A - B
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = d - w
	if n != 0 {
		o = n
		goto c
	}
	if d != 0 {
		goto g
	}
	q = 0
h:
	return q
c:
	q = o
	goto h
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	z = Fn9463(m, x, y, d)
	a = m.M
	o = z
	goto c
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	var c, d, a, e, b, f, g i
	if l0 == 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
b:
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 530909, 140, 261605)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 13, 786690, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
c:
	b = Fn1114(m, l0, l1, l2, l3, l4, l5, l6, l7, 0, l8, l9)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if 0 < b {
		goto d
	}
	Fn1133(m, l0, l3)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	return b
a:
	return 0
}
func Fn1465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, e, j, k, f, l, n, o, q, r, b i
	if l0 == l1 {
		goto c
	}
	c = 0
	d = 4
	g = Fn1369(m, l0+d, l1+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = c
		goto b
	}
	e = 24
	j = Fn1369(m, l0+e, l1+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = c
		goto b
	}
	f = 44
	l = Fn1369(m, l0+f, l1+f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = r
c:
	b = l0
b:
	return b
a:
	return 0
}
func Fn1556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, g, h, d, j, k, e, l i
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	g = Fn1557(m, l0, l1, c, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 525462, 95, 1056996)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, d, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn1672(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, b, f, g, h, d, k, l, n, a i
	e = 0
	b = base.I32_div_s(l1, i(32))
	if l1 < -31 {
		a = e
	} else {
		f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if f <= b {
			a = e
		} else {
			g = *I(p.Add(c, u(l0)))
			h = *I(p.Add(c, base.MemoryEA(m, v(u(g+b<<2)), 0, 4)))
			d = l1 - b<<5
			if d == 0 {
				a = h
			} else {
				k = i(u(h) >> (uint(d) % 32))
				l = b + 1
				if f <= l {
					a = k
				} else {
					n = *I(p.Add(c, base.MemoryEA(m, v(u(g+l<<2)), 0, 4)))
					a = i(j(n<<(uint(32-d)%32)) | j(k))
				}
			}
		}
	}
	return a
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, c, A, d, h, e, C, o, q, r, f, b, j, k, s i
	var D, l, E, F, G, t, w, H, J, K, n, x, g i
	_ = D
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	c = m.T0[z].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	if 1 <= c {
		d = *I(p.Add(a, v(u(l2))+8))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		e = h + -1
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
		if C&4 == 0 {
			if h != 0 {
				H = *I(p.Add(a, u(d)))
				J = *I(p.Add(a, base.MemoryEA(m, v(u(H+e<<2)), 0, 4)))
				K = Fn1357(m, J)
				a = m.M
				n = K + e<<5
			} else {
				n = 0
			}
		} else {
			o = *I(p.Add(a, v(u(d))+8))
			q = 0
			if q < o {
				r = o
			} else {
				r = q
			}
			f = 0
			b = f
			j = f
			k = f
			s = f
			for {
				if r == b {
					break
				}
				D = base.B2i32(e == b)
				if e == b {
					l = -1
				} else {
					l = s
				}
				E = *I(p.Add(a, u(d)))
				F = *I(p.Add(a, base.MemoryEA(m, v(u(E+j)), 0, 4)))
				G = Fn1357(m, F)
				a = m.M
				if e == b {
					t = G
				} else {
					t = 0
				}
				b = b + 1
				j = j + 4
				k = (l^-1)&32 + k + t
				s = l
				continue
				break
			}
			if h != 0 {
				w = k
			} else {
				w = 0
			}
			n = w
		}
		x = base.I32_div_s(n+7, i(8))
		g = x - c
		if g < 1 {
		} else {
			if c == 0 {
			} else {
				base.MemoryCopy(m, l0+g, l0, c)
			}
			if g == 0 {
			} else {
				base.MemoryFill(m, l0, i(0), g)
			}
		}
		return x
	}
	return c
}
func Fn1897(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, k, a, f, e, g, l, h, j, d i
	c = 0
	k = m.G0
	a = k - 16
	m.G0 = a
	if l0 == c {
		d = c
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		d = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if e == 0 {
		d = c
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = e
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = e
	g = Fn1896(m, a+8, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	h = 0
	if h < g {
		goto c
	}
	j = h
d:
	d = j
a:
	m.G0 = a + 16
	return d
b:
	return 0
c:
	j = g
	goto d
}
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, h, j, g, k, l, n, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	if f != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn2573(m, 520677, 949, 96578)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 16, 786689, g, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return 0
a:
	return c
c:
	l = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto a
	}
b:
	return 0
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, b, g, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn3734(m, e, 531602, 534)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	b = Fn3730(m, l2, 531602, 541)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = b
	if b != 0 {
		goto c
	}
	return 0
b:
	return 0
a:
	return c
c:
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, l2)
d:
	*I(p.Add(a, v(u(l0))+36)) = l2
	c = l2
	goto a
}
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, d, g, c, h, f, j, k, e i
	a = 0
	d = Fn2091(m, l0, l1, l2, a, a, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		e = a
		goto b
	}
	c = Fn3730(m, d, 523090, 147)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		e = a
		goto b
	}
	f = Fn2091(m, l0, l1, l2, c, d, l4)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	Fn3734(m, c, 523090, 151)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	return e
a:
	return 0
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	e = f
	goto b
}
func Fn2232(m *base.Module, l0 int32, l1 int32) {
	var c, a, b i
	var d j
	_ = d
	c = m.G0
	a = c - 128
	m.G0 = a
	b = a + 64
	Fn2198(m, b, l1)
	d = Fn2207(m, a, b)
	Fn2198(m, b, a)
	Fn2196(m, a, b, l1)
	base.MemoryCopy(m, l0, a, i(64))
	m.G0 = a + 128
	return
}
func Fn2580(m *base.Module) int32 {
	b := m.M
	var c, h, j, k, a, d, e, f, g i
	c = Fn2550(m)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c == 0 {
		return 0
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 580, 4)))
	k = *I(p.Add(b, v(u(c))+576))
	a = k
c:
	if j == a {
		g = 0
		goto a
	}
	d = c + 64 + a<<2
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e != 0 {
		goto d
	}
	if 0 < a {
		goto e
	}
	f = 15
f:
	a = f
	goto c
b:
	return 0
a:
	return g
d:
	*I(p.Add(b, u(d))) = e + -1
	g = 1
	goto a
e:
	f = a + -1
	goto f
}
func Fn2595(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, b, l, n, c, o, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h&6 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 526185, 22, 320791)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 147, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return -2
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if n != 0 {
		g = 1
		goto d
	}
	c = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if d == 920 {
		goto e
	}
	e = -1
f:
	if d == 28 {
		goto g
	}
	f = e
h:
	g = f
d:
	return g
a:
	return 0
e:
	e = c
	goto f
g:
	f = c
	goto h
}
func Fn2609(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, e, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 522186, 147, 33735)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 6, 134, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	return 1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if e == 0 {
		goto d
	}
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+28)) = 0
	goto b
a:
	return 0
}
func Fn2782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l0
	*I(p.Add(b, v(u(a))+24)) = l1
	*I(p.Add(b, v(u(a))+12)) = l2
	c = 4
	*I(p.Add(b, v(u(a))+8)) = c
	*I(p.Add(b, v(u(a))+4)) = l3
	*I(p.Add(b, v(u(a))+20)) = a + c
	*I(p.Add(b, v(u(a))+16)) = 0
	e = Fn1097(m, 9490580, a+20, a+28)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 32
	return base.B2i32(e != 0)
}
func Fn2795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var d, f, a, b, g, c i
	d = 0
	f = m.G0
	a = f - 32
	m.G0 = a
	if l1 == d {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	b = Fn2783(m, l1, a+28, a, 16)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if u(b+-17) < 4294967280 {
		c = -1
		goto a
	}
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, l2, a, b)
c:
	*I(p.Add(e, base.MemoryEA(m, v(u(l2)), 16, 4))) = b
	c = b
a:
	m.G0 = a + 32
	return c
b:
	return 0
}
func Fn3229(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	Fn3231(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3576(m, 17, l0, l0+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn4029(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn4796(m, j, 985)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, l0, 531237, 1862)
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
func Fn3329(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, d i
	if l0 == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if e&8 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 526231, 26, 137587)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 147, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return -2
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if c == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k != 408 {
		d = -1
		goto e
	}
b:
	d = 1
e:
	return d
a:
	return 0
}
func Fn3416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		goto e
	}
	if b == l1 {
		goto a
	}
	Fn3734(m, b, 523554, 88)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
e:
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	c = Fn3750(m, l1, l2, 523554, 92)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = c
	if c != 0 {
		e = l2
		goto d
	}
	return 0
a:
	return 1
b:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = e
	goto a
c:
	d = 0
	*I(p.Add(a, v(u(l0))+16)) = d
	e = d
	goto d
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, l, h, e, c, n, w, o, x, q, y, z, d, f, g, r i
	var A, k, C, s, D, E, F, G i
	var H j
	if l0 != 0 {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		l = t
	} else {
		l = 0
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if u(l3) < u(h) {
	} else {
		e = 0
		for {
			if u(l3-h) < u(e) {
				break
			}
			c = l1 + e
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
			w = *I(p.Add(a, v(u(l0))+100))
			o = w + 128
			x = *I(p.Add(a, v(u(l0))+100))
			q = x + 256
			y = *I(p.Add(a, v(u(l0))+8))
			z = m.G0
			d = z - 16
			m.G0 = d
			H = *J(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = H
			if y == 0 {
				Fn3609(m, d+8, n, o, q)
				a = m.M
			} else {
				Fn3608(m, d+8, n, o, q)
				a = m.M
			}
			f = *I(p.Add(a, v(u(d))+12))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
			g = *I(p.Add(a, v(u(d))+8))
			*B(p.Add(a, u(c))) = b(g)
			r = 24
			A = i(u(f) >> (uint(r) % 32))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(A)
			k = 16
			C = i(u(f) >> (uint(k) % 32))
			*B(p.Add(a, v(u(c))+6)) = b(C)
			s = 8
			D = i(u(f) >> (uint(s) % 32))
			*B(p.Add(a, v(u(c))+5)) = b(D)
			E = i(u(g) >> (uint(r) % 32))
			*B(p.Add(a, v(u(c))+3)) = b(E)
			F = i(u(g) >> (uint(k) % 32))
			*B(p.Add(a, v(u(c))+2)) = b(F)
			G = i(u(g) >> (uint(s) % 32))
			*B(p.Add(a, v(u(c))+1)) = b(G)
			m.G0 = d + k
			e = e + h
			continue
			break
		}
	}
	return 1
}
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, d, g, h, j, k, f i
	c = l3
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	d = 14 - e&7
	if u(l2) < u(d) {
		f = -1
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
		*B(p.Add(a, v(u(l0))+15)) = b(c)
		g = i(u(c) >> 8)
		*B(p.Add(a, v(u(l0))+14)) = b(g)
		h = i(u(c) >> 16)
		*B(p.Add(a, v(u(l0))+13)) = b(h)
		j = i(u(c) >> 24)
		*B(p.Add(a, v(u(l0))+12)) = b(j)
		k = e & 191
		*B(p.Add(a, u(l0))) = b(k)
		if d == 0 {
		} else {
			base.MemoryCopy(m, l0+1, l1, d)
		}
		f = 0
	}
	return f
}
func Fn4109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var j, n, a, c, o, k, d, e, f, g, q, r, l, s, h i
	j = 0
	n = m.G0
	a = n - 16
	m.G0 = a
	c = Fn4110(m, l0, a+8, l2, l3, l4, l5)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c == 0 {
		h = j
		goto a
	}
	if l1 != 0 {
		goto d
	}
	k = 9518064
e:
	d = a + 8
	e = k
	f = 8
	g = 0
f:
	if f == 0 {
		goto c
	}
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 1))))
	l = 1
	d = d + l
	e = e + l
	f = f + -1
	g = q ^ r | g
	goto f
a:
	m.G0 = a + 16
	return h
b:
	return 0
g:
	Fn3737(m, l2, c)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = j
	goto a
d:
	k = l1
	goto e
c:
	if g&255 != 0 {
		goto g
	}
	h = c
	goto a
	goto c
}
func Fn4421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, g, a, e, f, h, j, k, l, b i
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	if l0 == d {
		b = d
		goto a
	}
	if l2 == 0 {
		b = d
		goto a
	}
	e = 0
	f = Fn4437(m, l1, l2, e)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = f
	if f == 0 {
		b = e
		goto a
	}
	j = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = Fn4131(m, a+12, l0+8, j, 24, 1297, 0)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = k
a:
	m.G0 = a + 16
	return b
b:
	return 0
}
func Fn4457(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, g, h, k, d i
	var e j
	f = m.G0
	a = f - 64
	m.G0 = a
	c = a + 16
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(b, v(u(c))+8)) = a + 12
	*I(p.Add(b, v(u(c))+4)) = 1
	*I(p.Add(b, u(c))) = 375309
	*I(p.Add(b, base.MemoryEA(m, v(u(a+52)), 0, 4))) = 0
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+44)), 0, 8))) = e
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 8))) = e
	g = Fn4451(m, l0, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	k = *I(p.Add(b, v(u(a))+12))
	m.G0 = a + 64
	if g != 0 {
		d = k
	} else {
		d = 2
	}
	return d
}
func Fn4560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, d, j, k, e, f, l, n, o, g, b i
	switch l0 {
	case 0:
		goto c
	default:
		b = 1
	case 2:
		goto d
	case 5:
		goto e
	}
b:
	return b
e:
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l != e {
		b = e
		goto b
	}
	n = Fn4651(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 1 {
		goto f
	}
	g = 0
g:
	b = g
	goto b
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn4602(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = 0
	return 2
c:
	c = Fn4600(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	if c != 0 {
		goto h
	}
	d = 0
i:
	return d
a:
	return 0
h:
	d = 2
	goto i
f:
	g = 2
	goto g
}
func Fn4880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, f, g, h, j, c, k, d, l, e i
	b = Fn4881(m, l1, l2, l3, l4, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		return -1
	}
	g = Fn4882(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 <= g {
		goto b
	}
	d = -1
c:
	Fn4878(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = d
d:
	return e
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l8
	*I(p.Add(a, v(u(b))+24)) = l7
	*I(p.Add(a, v(u(b))+20)) = l6
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn4792(m, j, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < c {
		e = c
		goto d
	}
	d = c + -1
	goto c
}
func Fn4947(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, s, t, l, b, n, e, w, x, y, z, g, h, A, C, V i
	var D, E, o, c, q, f, F, G, J, K, j, k, L, N, W, O i
	var P, Q, r, R, X, T, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = 1028364
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if t != 0 {
		goto c
	}
	A = s
	C = 0
d:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if C-V == 0 {
		O = 4
		P = 1
		goto e
	}
	D = 1028586
	E = i(*B(p.Add(a, u(d))))
	if E != 0 {
		goto f
	}
	L = D
	N = 0
g:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if N-W != 0 {
		U = 0
		goto h
	}
	O = 5
	P = 2
e:
	Q = O + d + -1
i:
	r = Q + 1
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if 127 < u(R) {
		T = 0
		goto j
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(R<<1)), 9500240, 2))))
	T = base.B2i32(8&X != 0)
j:
	if T != 0 {
		Q = r
		goto i
	}
	*I(p.Add(a, u(l0))) = r
	U = P
h:
	return U
c:
	l = d + 1
	b = s
	n = 3
	e = t
k:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e&255 != w {
		g = b
		h = e
		goto a
	}
	if w == 0 {
		g = b
		h = e
		goto a
	}
	if n == 0 {
		g = b
		h = e
		goto a
	}
	x = 1
	y = b + x
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if z != 0 {
		l = l + x
		b = y
		n = n + -1
		e = z
		goto k
	}
	g = y
	h = 0
a:
	A = g
	C = h & 255
	goto d
f:
	o = d + 1
	c = D
	q = 4
	f = E
l:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&255 != F {
		j = c
		k = f
		goto b
	}
	if F == 0 {
		j = c
		k = f
		goto b
	}
	if q == 0 {
		j = c
		k = f
		goto b
	}
	G = 1
	J = c + G
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if K != 0 {
		o = o + G
		c = J
		q = q + -1
		f = K
		goto l
	}
	j = J
	k = 0
b:
	L = j
	N = k & 255
	goto g
}
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, j, k, l, c i
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 9359917
	*I(p.Add(b, u(a))) = l3
	f = Fn1302(m, l2, 172469, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 1 {
		c = d
		goto b
	}
	h = Fn5241(m, l2, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 1 {
		c = d
		goto b
	}
	k = Fn1278(m, l2, 9359890)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = base.B2i32(0 < k)
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn5175(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a, d, h, j, e, f, g i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a = b
a:
	if a < 1 {
		goto b
	}
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = i(*B(p.Add(c, base.MemoryEA(m, v(u(d+a+-1)), 0, 1))))
	if h != 64 {
		goto c
	}
	e = a
	f = d
d:
	g = f + e + -1
e:
	return g
b:
	if -1 < b {
		g = 0
		goto e
	}
	j = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = b >> 31 & b
	f = j
	goto d
c:
	a = a + -1
	goto a
}
func Fn5235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, k, f, e, l, n, o, d, g, h, q, r, s, t, j i
	b = 0
	c = l2
c:
	if l1 != 0 {
		goto d
	}
	f = -1
e:
	if f <= b {
		goto f
	}
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	if b < 0 {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l <= b {
		d = 0
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+b<<2)), 0, 4)))
	d = o
a:
	g = b + 1
	h = Fn5236(m, g, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h != 0 {
		b = g
		c = h
		goto c
	}
	if l2 != 0 {
		goto g
	}
	Fn4796(m, c, 459)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
g:
	return 0
f:
	if c != 0 {
		j = c
		goto h
	}
	s = Fn4780(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	j = s
h:
	return j
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = k
	goto e
b:
	return 0
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var A, V, C, d, D, W, h, E, F, j, X, k, G, H, l, Y i
	var n, J, K, L, o, Z, N, e, a, b, aa, r, w, ab, O, P i
	var Q, x, y, s, f, g, t, R, ac, S, T, q, ad, U, ae, af i
	var z i
	A = -2
	if l1 == 0 {
		z = A
		goto d
	}
	if l2 != 0 {
		goto g
	}
	V = Fn9478(m, l1)
	c = m.M
	q = V
h:
	if u(q) < 2 {
		U = q
		goto i
	}
	ad = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1+q+-1)), 0, 1))))
	U = q - base.B2i32(ad == 0)
i:
	ae = Fn5307(m, l0, l1, U, l3, 2, l4)
	c = m.M
	af = m.ExcPending
	if af != 0 {
		goto j
	}
	z = ae
d:
	return z
g:
	C = 1
	if l2 == C {
		goto k
	}
	d = l2 + -1
l:
	D = 0
	if l1&3 == D {
		goto e
	}
	if d == 0 {
		goto e
	}
	W = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if W != 0 {
		goto m
	}
	f = l1
	g = d
b:
	t = f
	R = g
n:
	ac = i(*B(p.Add(c, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ac != 0 {
		goto o
	}
	T = t
p:
	if T != 0 {
		z = A
		goto d
	}
	q = l2
	goto h
k:
	d = C
	goto l
c:
	T = 0
	goto p
a:
	if e == 0 {
		goto c
	}
	aa = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if aa == 0 {
		y = a
		s = b
		goto f
	}
	if u(b) < 4 {
		y = a
		s = b
		goto f
	}
	r = a
	w = b
q:
	ab = *I(p.Add(c, base.MemoryEA(m, v(u(r)), 0, 4)))
	O = ab ^ 0
	P = -2139062144
	if (16843008-O|O)&P != P {
		f = r
		g = w
		goto b
	}
	Q = r + 4
	x = w + -4
	if 3 < u(x) {
		r = Q
		w = x
		goto q
	}
	y = Q
	s = x
f:
	if s == 0 {
		goto c
	}
	f = y
	g = s
	goto b
e:
	e = base.B2i32(d != D)
	a = l1
	b = d
	goto a
m:
	h = d + -1
	E = 0
	F = base.B2i32(h != E)
	j = l1 + 1
	if j&3 == E {
		e = F
		a = j
		b = h
		goto a
	}
	if h == 0 {
		e = F
		a = j
		b = h
		goto a
	}
	X = i(*B(p.Add(c, base.MemoryEA(m, v(u(j)), 0, 1))))
	if X == 0 {
		f = j
		g = h
		goto b
	}
	k = d + -2
	G = 0
	H = base.B2i32(k != G)
	l = l1 + 2
	if l&3 == G {
		e = H
		a = l
		b = k
		goto a
	}
	if k == 0 {
		e = H
		a = l
		b = k
		goto a
	}
	Y = i(*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))))
	if Y == 0 {
		f = l
		g = k
		goto b
	}
	n = d + -3
	J = 0
	K = base.B2i32(n != J)
	L = 3
	o = l1 + L
	if o&L == J {
		e = K
		a = o
		b = n
		goto a
	}
	if n == 0 {
		e = K
		a = o
		b = n
		goto a
	}
	Z = i(*B(p.Add(c, base.MemoryEA(m, v(u(o)), 0, 1))))
	if Z == 0 {
		f = o
		g = n
		goto b
	}
	N = d + -4
	e = base.B2i32(N != 0)
	a = l1 + 4
	b = N
	goto a
o:
	S = R + -1
	if S != 0 {
		t = t + 1
		R = S
		goto n
	}
	goto c
j:
	return 0
}
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var A, V, C, d, D, W, h, E, F, j, X, k, G, H, l, Y i
	var n, J, K, L, o, Z, N, e, a, b, aa, r, w, ab, O, P i
	var Q, x, y, s, f, g, t, R, ac, S, T, q, ad, U, ae, af i
	var z i
	A = -2
	if l1 == 0 {
		z = A
		goto d
	}
	if l2 != 0 {
		goto g
	}
	V = Fn9478(m, l1)
	c = m.M
	q = V
h:
	if u(q) < 2 {
		U = q
		goto i
	}
	ad = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1+q+-1)), 0, 1))))
	U = q - base.B2i32(ad == 0)
i:
	ae = Fn5307(m, l0, l1, U, l3, 1, 0)
	c = m.M
	af = m.ExcPending
	if af != 0 {
		goto j
	}
	z = ae
d:
	return z
g:
	C = 1
	if l2 == C {
		goto k
	}
	d = l2 + -1
l:
	D = 0
	if l1&3 == D {
		goto e
	}
	if d == 0 {
		goto e
	}
	W = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if W != 0 {
		goto m
	}
	f = l1
	g = d
b:
	t = f
	R = g
n:
	ac = i(*B(p.Add(c, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ac != 0 {
		goto o
	}
	T = t
p:
	if T != 0 {
		z = A
		goto d
	}
	q = l2
	goto h
k:
	d = C
	goto l
c:
	T = 0
	goto p
a:
	if e == 0 {
		goto c
	}
	aa = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if aa == 0 {
		y = a
		s = b
		goto f
	}
	if u(b) < 4 {
		y = a
		s = b
		goto f
	}
	r = a
	w = b
q:
	ab = *I(p.Add(c, base.MemoryEA(m, v(u(r)), 0, 4)))
	O = ab ^ 0
	P = -2139062144
	if (16843008-O|O)&P != P {
		f = r
		g = w
		goto b
	}
	Q = r + 4
	x = w + -4
	if 3 < u(x) {
		r = Q
		w = x
		goto q
	}
	y = Q
	s = x
f:
	if s == 0 {
		goto c
	}
	f = y
	g = s
	goto b
e:
	e = base.B2i32(d != D)
	a = l1
	b = d
	goto a
m:
	h = d + -1
	E = 0
	F = base.B2i32(h != E)
	j = l1 + 1
	if j&3 == E {
		e = F
		a = j
		b = h
		goto a
	}
	if h == 0 {
		e = F
		a = j
		b = h
		goto a
	}
	X = i(*B(p.Add(c, base.MemoryEA(m, v(u(j)), 0, 1))))
	if X == 0 {
		f = j
		g = h
		goto b
	}
	k = d + -2
	G = 0
	H = base.B2i32(k != G)
	l = l1 + 2
	if l&3 == G {
		e = H
		a = l
		b = k
		goto a
	}
	if k == 0 {
		e = H
		a = l
		b = k
		goto a
	}
	Y = i(*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))))
	if Y == 0 {
		f = l
		g = k
		goto b
	}
	n = d + -3
	J = 0
	K = base.B2i32(n != J)
	L = 3
	o = l1 + L
	if o&L == J {
		e = K
		a = o
		b = n
		goto a
	}
	if n == 0 {
		e = K
		a = o
		b = n
		goto a
	}
	Z = i(*B(p.Add(c, base.MemoryEA(m, v(u(o)), 0, 1))))
	if Z == 0 {
		f = o
		g = n
		goto b
	}
	N = d + -4
	e = base.B2i32(N != 0)
	a = l1 + 4
	b = N
	goto a
o:
	S = R + -1
	if S != 0 {
		t = t + 1
		R = S
		goto n
	}
	goto c
j:
	return 0
}
func Fn5321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, f, g, d, k, c, e i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	f = j
	g = 0
b:
	if base.B2i32(u(base.I32_extend8_s(f)+-48) < 10) == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	c = g*10 + k + -48
	if 255 < u(c) {
		goto a
	}
	*I(p.Add(a, u(l1))) = d + 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if e == 46 {
		goto c
	}
	if e != 0 {
		goto d
	}
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(c)
	return 1
a:
	return 0
d:
	if c != 0 {
		f = e
		g = c
		goto b
	}
	goto a
	goto a
}
func Fn5572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, f, a, d, g, h, j, k, l, e, n, o i
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	d = Fn4263(m, l0, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d < 0 {
		e = c
		goto b
	}
	h = *I(p.Add(b, v(u(a))+12))
	j = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(b, v(u(a))+8)) = j
	k = Fn1082(m, l1, a+8, d, l2, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
b:
	n = *I(p.Add(b, v(u(a))+12))
	Fn1490(m, n)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 16
		return e
	}
a:
	return 0
}
func Fn5786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, f, j, c, g, k, l, e, n, o, q, r, h, s, t i
	var w i
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	b = l1
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		c = d
		goto b
	}
	j = Fn9471(m, 428097, f)
	a = m.M
	if j != 0 {
		goto e
	}
	c = b
b:
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if 2 < u(g) {
		e = 0
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 9635160, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	e = l
f:
	if e == 0 {
		goto g
	}
	n = Fn3859(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
g:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 499239, 56, 132978)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 104, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
c:
	t = Fn6065(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
e:
	b = b + 20
	goto d
a:
	return 0
}
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, c, l, U, n, Z, o, q, V, r, aa, X, s, W, t, ab i
	var d, w, x, y, z, A, C, D, e, f, E, F, G, H, I, K j
	var L, g, h, N, O, P, Q, R, S, T, k j
	Y = m.G0
	c = Y - 32
	m.G0 = c
	l = c + 16
	if (l1|l)&7 == 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		w = 56
		x = 65280
		y = 40
		z = 16711680
		A = 24
		C = 4278190080
		D = 8
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d<<(uint(w)%64) | d&x<<(uint(y)%64) | (d&z<<(uint(A)%64) | d&C<<(uint(D)%64)) | (j(v(d)>>(uint(D)%64))&C | j(v(d)>>(uint(A)%64))&z | (j(v(d)>>(uint(y)%64))&x | j(v(d)>>(uint(w)%64))))
		e = *J(p.Add(a, u(l1)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = e<<(uint(w)%64) | e&x<<(uint(y)%64) | (e&z<<(uint(A)%64) | e&C<<(uint(D)%64)) | (j(v(e)>>(uint(D)%64))&C | j(v(e)>>(uint(A)%64))&z | (j(v(e)>>(uint(y)%64))&x | j(v(e)>>(uint(w)%64))))
	} else {
		U = l
		n = 15
		for {
			if n == -1 {
				break
			}
			Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(Z)
			U = U + 1
			n = n + -1
			continue
			break
		}
	}
	o = 0
	for {
		if u(l3) <= u(o) {
			break
		}
		q = l2 + o
		if (q|c)&7 == 0 {
			f = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			E = 56
			F = 65280
			G = 40
			H = 16711680
			I = 24
			K = 4278190080
			L = 8
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f<<(uint(E)%64) | f&F<<(uint(G)%64) | (f&H<<(uint(I)%64) | f&K<<(uint(L)%64)) | (j(v(f)>>(uint(L)%64))&K | j(v(f)>>(uint(I)%64))&H | (j(v(f)>>(uint(G)%64))&F | j(v(f)>>(uint(E)%64))))
			g = *J(p.Add(a, u(q)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g<<(uint(E)%64) | g&F<<(uint(G)%64) | (g&H<<(uint(I)%64) | g&K<<(uint(L)%64)) | (j(v(g)>>(uint(L)%64))&K | j(v(g)>>(uint(I)%64))&H | (j(v(g)>>(uint(G)%64))&F | j(v(g)>>(uint(E)%64))))
		} else {
			V = c
			r = 15
			for {
				if r == -1 {
					break
				}
				aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aa)
				V = V + 1
				r = r + -1
				continue
				break
			}
		}
		X = 16
		Fn4082(m, c+X, l0, c, X)
		a = m.M
		o = o + 16
		continue
		break
	}
	s = c + 16
	if (s|l1)&7 == 0 {
		h = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
		N = 56
		O = 65280
		P = 40
		Q = 16711680
		R = 24
		S = 4278190080
		T = 8
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = h<<(uint(N)%64) | h&O<<(uint(P)%64) | (h&Q<<(uint(R)%64) | h&S<<(uint(T)%64)) | (j(v(h)>>(uint(T)%64))&S | j(v(h)>>(uint(R)%64))&Q | (j(v(h)>>(uint(P)%64))&O | j(v(h)>>(uint(N)%64))))
		k = *J(p.Add(a, u(s)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = k<<(uint(N)%64) | k&O<<(uint(P)%64) | (k&Q<<(uint(R)%64) | k&S<<(uint(T)%64)) | (j(v(k)>>(uint(T)%64))&S | j(v(k)>>(uint(R)%64))&Q | (j(v(k)>>(uint(P)%64))&O | j(v(k)>>(uint(N)%64))))
	} else {
		W = l1
		t = 15
		for {
			if t == -1 {
				break
			}
			ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(ab)
			W = W + 1
			t = t + -1
			continue
			break
		}
	}
	m.G0 = c + 32
	return
}
func Fn7026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, e, f, l, n, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1987(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = 0
	*I(p.Add(a, u(l0))) = c
	if l1 == c {
		b = 1
		goto a
	}
	d = -2
	j = Fn2005(m, l1)
	a = m.M
	k = Fn2047(m, j)
	a = m.M
	e = Fn1923(m, k)
	a = m.M
	if e == 0 {
		b = d
		goto a
	}
	f = Fn7008(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = f
	if f == 0 {
		b = d
		goto a
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(i(1))))
	if 0 < n {
		goto c
	}
	return 0
b:
	return 0
a:
	return b
c:
	*I(p.Add(a, v(u(l0))+32)) = 905907
	*I(p.Add(a, u(l0))) = l1
	b = 1
	goto a
}
func Fn7650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, h, j, g, k, l, n, o, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		d = c
		goto a
	}
	f = i(*B(p.Add(a, v(u(l0))+16)))
	if f&8 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn2573(m, 528226, 836, 377238)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 57, 240, g, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return 0
a:
	return d
c:
	l = f & 223
	*B(p.Add(a, v(u(l0))+16)) = b(l)
	n = Fn2615(m, e, l1, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = n
		goto a
	}
b:
	return 0
}
func Fn7756(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, b, 529383, 116)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn2384(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, g, 529383, 119)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+20))
	Fn3734(m, j, 529383, 120)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn3734(m, l0, 529383, 122)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn8025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l i
	var n j
	_ = k
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	b = l1 + 12
	Fn8039(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	if c&2 == 0 {
		goto b
	}
	Fn8020(m, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(l1))+84)) = c | 2
	Fn8040(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return l0
c:
	g = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn8040(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn8529(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n j
	b = m.G0
	c = base.AtomicLoad32_8u(m, i(0), i(17640500))
	if c&1 != 0 {
		goto b
	}
	d = Fn8947(m, 17640500)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	Fn8530(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640496, 4))) = 17640816
	Fn8949(m, 17640500)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17640496, 4)))
	return l
a:
	return 0
c:
	g = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640500)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn8535(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n j
	b = m.G0
	c = base.AtomicLoad32_8u(m, i(0), i(17640516))
	if c&1 != 0 {
		goto b
	}
	d = Fn8947(m, 17640516)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	Fn8536(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640512, 4))) = 17641296
	Fn8949(m, 17640516)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17640512, 4)))
	return l
a:
	return 0
c:
	g = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640516)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn8541(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n j
	b = m.G0
	c = base.AtomicLoad32_8u(m, i(0), i(17640532))
	if c&1 != 0 {
		goto b
	}
	d = Fn8947(m, 17640532)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	Fn8542(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640528, 4))) = 17641632
	Fn8949(m, 17640532)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17640528, 4)))
	return l
a:
	return 0
c:
	g = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640532)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn9290(m *base.Module) {
	var n u
	a := m.M
	var o, c, q, e, r, f, s, t, g, w, h, j, x, d, y, z i
	var l, A, C i
	_ = z
	o = m.G0
	c = o - 16
	m.G0 = c
	q = 1
	e = c + 12
	r = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r+376)), 0, 4)))
	if e == 0 {
	} else {
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 1))))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = s
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 1))) = b(q)
	Fn9501(m, 17643840)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14761848, 4)))
	g = Fn9118(m, t)
	a = m.M
	if g != 0 {
		w = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4))) = g
	} else {
	}
	h = -1
	*I(p.Add(a, k[2])) = h
	j = 17643840
	x = *I(p.Add(a, base.MemoryEA(m, 17643840, 0, 4)))
	if h < x {
	} else {
		for {
			n++
			if n&16383 == 0 {
				base.SpinRelax()
			}
			d = *I(p.Add(a, k[3]))
			y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(d), base.Ui32(d+2147483647)))
			if d != y {
				continue
			}
			break
			break
		}
		if d == -2147483647 {
		} else {
			z = Fn9368(m, j, 1)
			a = m.M
		}
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if 2 < u(l) {
	} else {
		A = m.G1
		C = *I(p.Add(a, base.MemoryEA(m, v(u(A+376)), 0, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 1))) = b(l)
	}
	m.G0 = c + 16
	return
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = m.G0
	a = d - 144
	m.G0 = a
	base.MemoryFill(m, a+8, i(0), i(136))
	c = -1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 4))) = c
	*I(p.Add(b, v(u(a))+64)) = l0
	*I(p.Add(b, v(u(a))+48)) = l1
	*I(p.Add(b, v(u(a))+40)) = 4184
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 84, 4))) = c
	e = Fn9430(m, a+8, l1, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 144
	return e
}
func Fn9953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l i
	c = Fn9947(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(e)
		return 1
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 232, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(k)
	return 1
a:
	return 0
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(l)
	return 0
}
func Fn9954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l i
	c = Fn9947(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(e)
		return 1
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 236, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(k)
	return 1
a:
	return 0
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(l)
	return 0
}
func Fn9981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g i
	var k, h, l, n, o j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = 4
	b = d + l1<<(uint(e)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	c = d + l2<<(uint(e)%32)
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if f == g {
		goto b
	}
	if f == 0 {
		goto c
	}
	k = *J(p.Add(a, u(b)))
	if k < 0 {
		goto a
	}
c:
	h = *J(p.Add(a, u(c)))
	if g == 0 {
		goto d
	}
	if h < 0 {
		goto a
	}
d:
	l = *J(p.Add(a, u(b)))
	return base.B2i32(l != h)
a:
	return 1
b:
	n = *J(p.Add(a, u(b)))
	o = *J(p.Add(a, u(c)))
	return base.B2i32(n != o)
}
func Fn10066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, f, o, e, q, g, r, k, s, t, w, x i
	var c, l j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	n = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	o = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(o)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	q = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if q&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	r = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = s
	*I(p.Add(a, v(u(k))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = base.I64_extend_i32_s(l1)
	*I(p.Add(a, u(l0))) = 9948728
	t = 8
	*B(p.Add(a, v(u(l0))+98)) = b(t)
	*I(p.Add(a, v(u(l0))+80)) = l2
	if l1 < 0 {
	} else {
		w = i(*B(p.Add(a, v(u(l0))+107)))
		if w&1 != 0 {
		} else {
			*I(p.Add(a, v(u(l0))+80)) = l2 + 1
		}
	}
	x = 1
	*B(p.Add(a, v(u(l0))+103)) = b(x)
	return l0
}
func Fn10080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, e, c, d, h, k i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = l0 + 164
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	h = Fn13113(m, d, l1, b, l3, c+4, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if h == 0 {
		e = c
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(d != 0)
c:
	return 0
}
func Fn10260(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, b, d, h, e, j, k, l, n, o, q, r, f, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if g == 0 {
		goto a
	}
	c = 0
	b = c
	d = c
c:
	h = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 1 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 98, 1))))
	if r != 7 {
		goto b
	}
	return 1
a:
	return 0
b:
	f = d + 1
	s = *I(p.Add(a, v(u(l0))+128))
	if u(f) < u(s) {
		b = b + 4
		d = f
		goto c
	}
	goto a
d:
	return 0
}
func Fn10616(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn10872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, h, k, f, g i
	var d j
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	k = i(*B(p.Add(a, v(u(c))+1)))
	f = i(*B(p.Add(a, u(c))))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = d
	*J(p.Add(a, v(u(l1))+12)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+28)), 0, 1))) = b(e)
	*I(p.Add(a, v(u(l1))+8)) = f & 31
	g = k << 8
	*I(p.Add(a, u(l1))) = i(u(h<<16|g) >> 9)
	*I(p.Add(a, v(u(l1))+4)) = i(u(g|f)>>5) & 15
	return e
}
func Fn10962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, j, k i
	c = l2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch e + -1 {
	case 0:
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	case 1:
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(c)
	case 2:
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
		f = i(u(c) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(f)
		g = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+1)) = b(g)
	case 3:
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	default:
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k)), 0, 4))) = l1
	return
}
func Fn11002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, o, q, r, c, h, k, s, d, f, t, w i
	var x, g j
	l = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	if u(n-e) < 224 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = e + 224
	c = e
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
	h = 4
	base.MemoryCopy(m, c+h, l0+h, i(140))
	*I(p.Add(a, u(c))) = 9767332
	k = 152
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4))) = s
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
	*I(p.Add(a, u(c))) = 9774432
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+188)) = f
	g = 0
	*J(p.Add(a, v(u(c))+180)) = g
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = f
	*J(p.Add(a, v(u(c))+160)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(d)
	*I(p.Add(a, v(u(c))+216)) = d
	*I(p.Add(a, v(u(c))+212)) = f
	*J(p.Add(a, v(u(c))+204)) = g
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	*B(p.Add(a, v(u(c))+200)) = b(t)
	w = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, v(u(c))+156)) = w
	*I(p.Add(a, u(c))) = 9774028
c:
	return c
a:
	o = Fn52150(m, l1, 224)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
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
func Fn11077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, z, k, l, n, A, o, C, q, b, c, d, r, s i
	var t, w, x, e, y i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+144))
	h = *I(p.Add(a, v(u(l0))+4))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+(l1-h))), 0, 2))))
	k = i(*B(p.Add(a, v(u(l0))+148)))
	l = -1
	n = i(j(l<<(uint(f)%32))^j(l)) & 255
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+(l2-h))), 0, 2))))
	o = i(u(z)>>(uint(k)%32))&n - i(u(A)>>(uint(k)%32))&n
	if o != 0 {
		y = o
		goto c
	}
b:
	C = *I(p.Add(a, v(u(l0))+96))
	q = i(u(C+7) >> 3)
	b = 0
	if q == b {
		e = b
		goto a
	}
	c = l1
	d = l2
	r = q
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if s != t {
		goto e
	}
	w = 1
	x = r + -1
	if x != 0 {
		c = c + w
		d = d + w
		r = x
		goto d
	}
	e = b
a:
	y = e
c:
	return y
e:
	e = s - t
	goto a
}
func Fn11507(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, j, C, D, d, b, l, e, E, n, F, o, q, r, s, t i
	var G, H, f, c, w, g, x, y, z, J, A, h i
	B = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(B+384)), 0, 4)))
	if j != 0 {
		goto d
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if s == r {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if G == 0 {
		goto a
	}
	H = Fn11504(m, t, l0)
	a = m.M
	h = H
b:
	return h
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1756, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	d = 0
	b = -40
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[4]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[5]))), 0, 4)))
	if l0 < e {
		goto c
	}
	if l+e <= l0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+(l0-e)<<(uint(n)%32)+d<<(uint(n)%32))), 0, 4)))
	q = F
f:
	return q
g:
	q = 433701
	goto f
c:
	o = b + 4
	if o != 0 {
		d = l + d
		b = o
		goto e
	}
	goto g
a:
	f = r
	c = -40
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	if l0 < g {
		goto i
	}
	if l0 < w+g {
		goto j
	}
i:
	x = c + 4
	if x != 0 {
		f = w + f
		c = x
		goto h
	}
	h = 0
	goto b
j:
	y = 0
	z = f + l0 - g
	if z < y {
		A = y
		goto k
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(z*24+i(k[6]))), 0, 4)))
	A = J
k:
	h = A
	goto b
}
func Fn11704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, k, l, e, n, o, q, r, f i
	var s j
	_ = q
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	e = m.T0[l].(func(*base.Module, i, i, i) i)(m, d, c+8, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		f = 0
		goto b
	}
	s = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))))
	o = *I(p.Add(a, v(u(l0))+44))
	q = Fn28753(m, l1, s, 0, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = l1
b:
	m.G0 = c + 48
	return f
a:
	return 0
}
func Fn11901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, h, j, k, c, l, n, g, d i
	e = 1
	f = Fn12006(m, l0, l1, 0, e, e, 246)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if f != 0 {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 1))))
		l = 11
		*B(p.Add(a, v(u(l0))+98)) = b(l)
		*J(p.Add(a, v(u(l0))+48)) = 4294967301
		*I(p.Add(a, v(u(l0))+44)) = 15078284
		n = 1
		*B(p.Add(a, v(u(l0))+105)) = b(n)
		g = 6
		if u(c) < u(g) {
			d = c
		} else {
			d = g
		}
		*B(p.Add(a, v(u(l0))+104)) = b(d)
		*I(p.Add(a, v(u(l0))+80)) = d + base.B2i32(c != 0) + 10
	}
	return f
}
func Fn11998(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn12078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, c, j, k, l, n, o, b, q, d, e, r, s i
	_, _, _, _ = f, n, q, r
	f = Fn28764(m, l2, 1475751, 5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28764(m, l2, 1514027, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = i(*B(p.Add(a, v(u(l0))+98)))
	q = base.B2i32(b == 4)
	if b == 4 {
		goto b
	}
	d = 1433669
c:
	if b == 4 {
		goto d
	}
	e = 7
e:
	r = Fn28764(m, l2, d, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
b:
	d = 1416802
	goto c
d:
	e = 6
	goto e
}
func Fn12135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, l, n, o, q, r, c i
	var s j
	_ = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if d != 2 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 4)))
	s = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 0 {
		c = 0
		goto b
	}
	h = i(*B(p.Add(a, v(u(l0))+107)))
	k = *I(p.Add(a, v(u(l0))+44))
	l = Fn28753(m, l1, s, h, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l1
b:
	return c
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 740, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
a:
	return 0
}
func Fn12213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, j, d, k, l, n, o, q, r, s, e, t i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = l1 << 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+b)), 0, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	d = m.T0[j].(func(*base.Module, i, i) i)(m, c, g+l1*20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	l = *I(p.Add(a, v(u(l0))+72))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+b)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	if o != 0 {
		e = 0
	} else {
		q = *I(p.Add(a, v(u(l0))+16))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4))) = r
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		e = s
	}
	t = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+b)), 0, 4))) = e
	return
}
func Fn12219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, d, j, e, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l1 != g {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))))
		if h != 1 {
		} else {
			d = 0
			*I(p.Add(a, v(u(l4))+12)) = d
			*B(p.Add(a, v(u(l4))+16)) = b(d)
			j = *I(p.Add(a, u(l4)))
			Fn9058(m, j)
			a = m.M
		}
		e = 0
		*B(p.Add(a, v(u(l4))+16)) = b(e)
		*I(p.Add(a, v(u(l4))+12)) = e
		*I(p.Add(a, v(u(l4))+4)) = l2
		*I(p.Add(a, u(l4))) = l1
		c = l4
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = l2
		c = l3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	return c
}
func Fn12586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, e, h, k, l, n, f, o, q, r, s i
	var t j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	*B(p.Add(a, v(u(l0))+98)) = b(g)
	t = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(l0))+44)) = t
	e = 52
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
	k = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(l0))+80)) = k
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	*B(p.Add(a, v(u(l0))+104)) = b(l)
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(n)
	f = *I(p.Add(a, u(d)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 244, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	return 0
}
func Fn13289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var b i
	var y, z d
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = c
		goto b
	}
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l != r {
		b = c
		goto b
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 128, 4)))
	y = m.T0[w].(func(*base.Module, i) d)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	b = base.F64_eq(y, z)
b:
	return b
a:
	return 0
}
func Fn13795(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn13883(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9950884
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+44)) = c
		*B(p.Add(a, v(u(l0))+48)) = b(c)
		f = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+32)) = 0
	}
	g = i(*B(p.Add(a, v(u(l0))+28)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+24)) = d
		*B(p.Add(a, v(u(l0))+28)) = b(d)
		h = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+12)) = 0
	}
	return l0
}
func Fn13884(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9950884
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+44)) = c
		*B(p.Add(a, v(u(l0))+48)) = b(c)
		f = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+32)) = 0
	}
	g = i(*B(p.Add(a, v(u(l0))+28)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+24)) = d
		*B(p.Add(a, v(u(l0))+28)) = b(d)
		h = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, h)
		a = m.M
	}
	Fn9018(m, l0, 52)
	a = m.M
	return
}
func Fn13928(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn14555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, l, g, h, j, n, o, q, c, k i
	_ = n
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(l1) {
		goto a
	}
	e = d
	b = l1 << 2
	f = l1
b:
	l = *I(p.Add(a, v(u(l0))+4))
	g = l + b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = 0
	*I(p.Add(a, u(g))) = j
	if h == j {
		c = e
		goto c
	}
	n = Fn28404(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+8))
	c = q
c:
	k = f + 1
	if u(k) < u(c) {
		e = c
		b = b + 4
		f = k
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = l1
	return
d:
	return
}
func Fn14556(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	_ = j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+152)) = 0
b:
	e = *I(p.Add(a, v(u(l0))+136))
	if e == 0 {
		goto c
	}
	Fn14555(m, l0+128, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, v(u(l0))+72))
	c = 0
	*I(p.Add(a, v(u(l0))+72)) = c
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
	Fn9018(m, l0, 176)
	a = m.M
	return
a:
	return
}
func Fn14662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, j, l, n, e, o, q, r, s i
	if l1 != 0 {
		f = 0
		g = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
		h = *I(p.Add(a, k[7]))
		if h < f {
			b = g
		} else {
			b = 17821000
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		d = b + c<<2
		j = 0
		l = *I(p.Add(a, base.MemoryEA(m, 0, 17821068, 4)))
		n = *I(p.Add(a, k[8]))
		if n < j {
			e = l
		} else {
			e = 17821068
		}
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 1))))
		if o != 1 {
			r = Fn26320(m, l0, d)
			a = m.M
			s = m.ExcPending
			if s != 0 {
				return 0
			}
			return r
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		return q
	}
	return 0
}
func Fn14731(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, q, c, e, f, d, g i
	var b, r, h j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 508, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+328)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+336)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+344)), 0, 8))) = b
	r = *J(p.Add(a, v(u(l0))+312))
	if r == b {
	} else {
		*J(p.Add(a, v(u(l0))+312)) = 0
		q = *I(p.Add(a, v(u(l0))+8))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 32, 4)))
		if e == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
			if f == 0 {
			} else {
				d = f
				for {
					g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
					Fn9018(m, d, 32)
					a = m.M
					if g != 0 {
						d = g
						continue
					}
					break
					break
				}
			}
		}
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 8))) = h
	}
	return
}
func Fn14752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e, f i
	d = m.G0
	a = d - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if c != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l1
	Fn52178(m, 1845, 0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
c:
	m.G0 = a + 32
	return
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l2
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, v(u(a))+16)) = l1
	Fn52178(m, 1846, 0, a+16)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	return
}
func Fn14789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, e, f, d, g, h, k, l i
	var n, o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if b == 0 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2176, 8)))
	*J(p.Add(a, v(u(b))+2176)) = n + 1
a:
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 4)))
	d = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4))) = l2
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 500, 4)))
	o = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+16)) = o
c:
	return d
b:
	return 0
}
func Fn14803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, j, k, l, n, o, q, e, r, s, f, b i
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 257, 1))))
	if g&1 != 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+j*112)), 6, 1))))
	if k&8 == 0 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1697, 1))))
	if l != 0 {
		b = -1
		goto a
	}
b:
	n = *I(p.Add(a, v(u(l0))+252))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16217(m, n, o, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+244))
	if e != 0 {
		goto d
	}
	f = s
e:
	b = f
a:
	return b
c:
	return 0
d:
	f = e
	goto e
}
func Fn14961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	c = l1
	if 2147483640 <= u(c) {
		goto a
	}
	if 10 < u(c) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	return l0
a:
	Fn9654(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = c | 7
	e = Fn9012(m, d+1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
		*I(p.Add(a, u(l0))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d + -2147483647
		return l0
	}
c:
	return 0
}
func Fn14967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, w, l, d, b, e, c, n, G, H, o, x, q, y, J, f i
	var z, A, r, K, L, s, B, t, C, N, g, D, E, F, h, j i
	k = l0 + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w != 0 {
		goto e
	}
	h = k
	j = k
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	return j
e:
	d = k
	e = w
	l = d
	b = e
d:
	c = b + 16
	n = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if G < H {
		f = n
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if o < x {
		f = n
		goto a
	}
	if o <= x {
		goto f
	}
	z = 0
g:
	if z == 0 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if A != 0 {
		d = b
		e = A
		l = d
		b = e
		goto d
	}
	h = b
	j = b
	goto c
i:
	h = b
	j = E
	goto c
h:
	r = 1
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, u(l2)))
	if K < L {
		g = r
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if s < B {
		g = r
		goto b
	}
	if s <= B {
		goto j
	}
	D = 0
k:
	if D == 0 {
		h = b
		j = l
		goto c
	}
	E = b + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if F != 0 {
		d = E
		e = F
		l = d
		b = e
		goto d
	}
	goto i
a:
	z = f
	goto g
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if q < y {
		f = n
		goto a
	}
	if y < q {
		f = 0
		goto a
	}
	J = Fn9463(m, l2+12, b+28, q+o)
	a = m.M
	f = i(u(J) >> 31)
	goto a
b:
	D = g
	goto k
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if t < C {
		g = r
		goto b
	}
	if C < t {
		g = 0
		goto b
	}
	N = Fn9463(m, b+28, l2+12, t+s)
	a = m.M
	g = i(u(N) >> 31)
	goto b
}
func Fn15029(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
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
		e = 0
		*I(p.Add(a, v(u(l0))+8)) = e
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
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return
}
func Fn15030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, w, x, l, f, b, y, P, j, Q, z, A, g, h, R, n i
	var C, S, T, D, c, E, F, e, G, o, U, q, r, s, J, K i
	var L, N, O, t, k i
	d = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = w + 6
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	f = Fn52212(m, x, l, d)
	a = m.M
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	y = base.I32_popcnt(b)
	if 1 < u(y) {
		goto g
	}
	j = (b + -1) & f
c:
	Q = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Q+j<<2)), 0, 4)))
	if z == 0 {
		c = d
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		c = d
		goto a
	}
	g = A
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == f {
		goto i
	}
	if 1 < u(y) {
		goto j
	}
	n = h & (b + -1)
d:
	if n != j {
		c = d
		goto a
	}
e:
	D = *I(p.Add(a, u(g)))
	if D != 0 {
		g = D
		goto h
	}
	c = d
a:
	if c != 0 {
		goto k
	}
	k = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = k
	*I(p.Add(a, u(l0))) = c
	return
k:
	E = *I(p.Add(a, u(l2)))
	F = c
l:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if e == 0 {
		k = e
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if o != U {
		k = e
		goto b
	}
	q = 0
	if o == q {
		t = q
		goto f
	}
	r = G + 6
	s = E + 6
	J = o
m:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if K != L {
		goto n
	}
	N = 1
	O = J + -1
	if O != 0 {
		r = r + N
		s = s + N
		J = O
		goto m
	}
	t = q
f:
	if t == 0 {
		F = e
		goto l
	}
	k = e
	goto b
g:
	if u(f) < u(b) {
		j = f
		goto c
	}
	P = base.I32_rem_u_s(f, b)
	j = P
	goto c
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if S != l {
		goto e
	}
	T = Fn9463(m, C+6, x, l)
	a = m.M
	if T != 0 {
		goto e
	}
	c = g
	goto a
j:
	if u(h) < u(b) {
		n = h
		goto d
	}
	R = base.I32_rem_u_s(h, b)
	n = R
	goto d
n:
	t = K - L
	goto f
}
func Fn15216(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, j, c, k, l, n, o, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
	} else {
		f = e
		g = 0
		b = 8
		for {
			j = *I(p.Add(a, v(u(l0))+4))
			c = j + b
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
			if -1 < k {
				d = f
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
				n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9018(m, l, n&2147483647)
				a = m.M
				o = *I(p.Add(a, v(u(l0))+8))
				d = o
			}
			h = g + 1
			if u(h) < u(d) {
				f = d
				g = h
				b = b + 16
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
}
func Fn15253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, d, k, l, n, o, e, q, f i
	var r j
	g = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(h) <= u(c) {
		goto a
	}
	d = Fn15512(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = d + 40
	*I(p.Add(a, v(u(l0))+4)) = e
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))) = b(q)
	f = e
c:
	*I(p.Add(a, v(u(l0))+4)) = f
	return
a:
	n = Fn15254(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = n
	goto c
b:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
d:
	return
}
func Fn15268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f, g, h, k, l i
	var n, o j
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto a
	}
	n = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	c = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = f
b:
	*I(p.Add(a, v(u(l0))+4)) = b + 12
	return
a:
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	return
}
func Fn15281(m *base.Module, l0 int32) {
	a := m.M
	var d, c, g, e, b, k, l, n, o, q, h, r, f, j, s i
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
				b = e + -272
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 267, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+256))
					n = *I(p.Add(a, v(u(b))+264))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				o = *I(p.Add(a, v(u(b))+16))
				Fn15085(m, e+-260, o)
				a = m.M
				q = *I(p.Add(a, v(u(b))+4))
				Fn15085(m, b, q)
				a = m.M
				if b != c {
					e = b
					continue
				}
				break
				break
			}
			h = *I(p.Add(a, u(l0)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			f = r
			j = h
		}
		*I(p.Add(a, v(u(d))+4)) = c
		s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, f, s-f)
		a = m.M
	}
	return
}
func Fn15365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, e, b, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K i
	var L j
	_, _ = h, l
	f = m.G0
	c = f - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn15512(m, c+12, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn15324(m, e, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn15324(m, d, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < B {
		goto c
	}
	C = *I(p.Add(a, v(u(b))+24))
	D = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, C, D&2147483647)
	a = m.M
c:
	E = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < E {
		goto d
	}
	F = *I(p.Add(a, v(u(b))+12))
	G = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, F, G&2147483647)
	a = m.M
d:
	H = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < H {
		goto e
	}
	J = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
e:
	m.G0 = c + 48
	return
a:
	return
b:
	o = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < q {
		goto f
	}
	r = *I(p.Add(a, v(u(b))+24))
	s = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, r, s&2147483647)
	a = m.M
f:
	t = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, v(u(b))+12))
	x = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	y = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn15433(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	*I(p.Add(a, v(u(l0))+12)) = 0
a:
	j = Fn8959(m, l0+4)
	a = m.M
	Fn9018(m, l0, 32)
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
func Fn15435(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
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
	*I(p.Add(a, v(u(l0))+8)) = 0
a:
	j = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0+-4, 32)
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
func Fn15471(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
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
	*I(p.Add(a, v(u(l0))+20)) = 0
a:
	j = Fn8959(m, l0+4)
	a = m.M
	Fn9018(m, l0, 40)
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
func Fn15473(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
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
	*I(p.Add(a, v(u(l0))+16)) = 0
a:
	j = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0+-4, 40)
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
func Fn15513(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn15995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, b, c, h, j, g, e i
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == d {
		e = d
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	*I(p.Add(a, u(l0))) = b + 1
	return b
a:
	return e
b:
	if u(f) <= u(c) {
		e = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	h = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = h + (c ^ -1)
	j = *I(p.Add(a, u(l2)))
	g = 1
	*I(p.Add(a, u(l0))) = b + j + g
	e = b + g
	goto a
}
func Fn16106(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn16175(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, j, k, l i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9971292
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if c == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+56))
	m.T0[c].(func(*base.Module, i))(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	return l0
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = d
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
func Fn16360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b, d, f, g, h, j i
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 9975576
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if d == c {
	} else {
		*I(p.Add(a, v(u(b))+12)) = d
	}
	*I(p.Add(a, v(u(l0))+v(k[12]))) = b + 8
	f = Fn16350(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(a, v(u(l0))+v(k[12])))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[12]))) = j
	m.G0 = b + 16
	return f
}
func Fn16478(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn16669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, j, k, d, l, n, o, q, r, b i
	c = 1
	e = Fn12006(m, l0, l1, 0, -1, c, 15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = c
		goto b
	}
	g = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 2))) = h(g)
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 732, 4)))
	d = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 24 < u(d) {
		goto c
	}
	if i(base.Ui32(i(16778243))>>(uint(d)%32))&1 != 0 {
		b = 0
		goto b
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	o = *I(p.Add(a, v(u(l0))+116))
	q = Fn12049(m, n, o, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
b:
	return b
a:
	return 0
}
func Fn16730(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e == 0 {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
		*J(p.Add(a, v(u(l0))+216)) = n + 1
	} else {
	}
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8964, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	return base.B2i32(l == 3)
}
func Fn16746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, j, k, l, n, o, q, e i
	c = 1
	f = Fn12006(m, l0, l1, 0, c, c, 246)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = c
		goto b
	}
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	j = 287
	*H(p.Add(a, v(u(l0))+104)) = h(j)
	k = 5
	*B(p.Add(a, v(u(l0))+98)) = b(k)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4))) = d
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	l = *I(p.Add(a, v(u(l0))+128))
	n = *I(p.Add(a, v(u(l0))+116))
	o = Fn12049(m, l, n, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = o
b:
	return e
a:
	return 0
}
func Fn16782(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, k, c, l, d i
	var n, e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if f != 2 {
		g = *I(p.Add(a, v(u(l0))+232))
		h = *I(p.Add(a, v(u(l0))+236))
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(g+h+-1)), 0, 1))) = b(k)
	} else {
		n = *J(p.Add(a, v(u(l0))+216))
		*J(p.Add(a, v(u(l0))+224)) = n
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+272)), 0, 8))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	if c == 0 {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
		d = l << 3
		if d == 0 {
		} else {
			base.MemoryFill(m, c, i(0), d)
		}
	}
	return
}
func Fn16810(m *base.Module, l0 int32) float64 {
	a := m.M
	var k, l, n, g, e, o i
	var q, r, h, f d
	var c j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if k != 4 {
		n = *I(p.Add(a, v(u(l0))+116))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
		r = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
		o = base.B2i32(v(c) <= v(base.I64_extend_i32_u(e)))
		*B(p.Add(a, v(u(l0))+106)) = b(o)
		h = d(0)
		if c == 1 {
			f = h
		} else {
			if v(c) <= v(base.I64_extend_i32_u(e)) {
				f = h
			} else {
				f = base.F64_div(r, base.F64_convert_i64_u(c-base.I64_extend_i32_u(base.B2i32(e != 0))))
			}
		}
		return f
	}
	q = Fn13007(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return d(0)
	}
	return q
}
func Fn16818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 320, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = Fn16665(m, d, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9996360
	e = 216
	base.MemoryCopy(m, c+e, l0+e, i(104))
	*I(p.Add(a, u(c))) = 9997216
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 1))) = b(j)
b:
	return d
a:
	return 0
}
func Fn16826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 320, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = Fn16665(m, d, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9996360
	e = 216
	base.MemoryCopy(m, c+e, l0+e, i(104))
	*I(p.Add(a, u(c))) = 9999800
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 1))) = b(j)
b:
	return d
a:
	return 0
}
func Fn16827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 320, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = Fn16665(m, d, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9996360
	e = 216
	base.MemoryCopy(m, c+e, l0+e, i(104))
	*I(p.Add(a, u(c))) = 9998080
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 1))) = b(j)
b:
	return d
a:
	return 0
}
func Fn16832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 320, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = Fn16665(m, d, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9996360
	e = 216
	base.MemoryCopy(m, c+e, l0+e, i(104))
	*I(p.Add(a, u(c))) = 9998940
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 1))) = b(j)
b:
	return d
a:
	return 0
}
func Fn17134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, j, k i
	_ = h
	c = m.G0
	a = c - 112
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 664, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = f
	h = Fn9423(m, a+32, 80, 268049, a+16)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(b, u(a))) = a + 32
	Fn52178(m, 1235, 0, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 112
		return 1
	}
a:
	return 0
}
func Fn17301(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn17377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k i
	var l j
	_ = h
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	c = Fn17305(m, l0, l1, l2, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = 10011108
	Fn25223(m, l1, 943975, 890359)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.G0 = a + 16
	return c
a:
	return 0
b:
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn17378(m, c)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
}
func Fn17637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, f, q, g, r, c, s, k, d, t, w, e, x i
	var l j
	n = m.G0
	b = n - 32
	m.G0 = b
	o = Fn9478(m, l1)
	a = m.M
	f = b + 24
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = l
	*I(p.Add(a, u(f))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	q = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 2))) = h(q)
	*J(p.Add(a, v(u(b))+8)) = base.I64_extend_i32_u(o)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, u(l0)))
	if r == 0 {
		e = g
		goto a
	}
	c = g
b:
	s = Fn17640(m, b+8, c)
	a = m.M
	if s != 0 {
		e = c
		goto a
	}
	k = 48
	d = c + k
	t = *I(p.Add(a, v(u(l0))+16))
	w = *I(p.Add(a, u(l0)))
	if d != t+w*k {
		c = d
		goto b
	}
	e = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = e
	x = *I(p.Add(a, v(u(b))+4))
	m.G0 = b + 32
	return x
}
func Fn17825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, b, k, l, n i
	var o j
	e = m.G0
	c = Fn9012(m, 92)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	d = *I(p.Add(a, v(u(l0))+12))
	b = Fn17850(m, c, l0, h, l1, d&1, i(u(d&8)>>3))
	a = m.M
	k = m.ExcPending
	if k == 0 {
		n = *I(p.Add(a, v(u(l0))+36))
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = b
		*I(p.Add(a, v(u(l0))+36)) = b
		return b
	}
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, c, 92)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn17885(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10039220
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	*I(p.Add(a, u(l0))) = 10037968
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	Fn9018(m, l0, 36)
	a = m.M
	return
a:
	return
}
func Fn17889(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10039220
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	*I(p.Add(a, u(l0))) = 10037968
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	Fn9018(m, l0, 12)
	a = m.M
	return
a:
	return
}
func Fn17893(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10039220
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	*I(p.Add(a, u(l0))) = 10037968
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	Fn9018(m, l0, 12)
	a = m.M
	return
a:
	return
}
func Fn17904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, f, b, e, g, a i
	if l1 == l2 {
		a = l1
		goto a
	}
	d = l1 + 1
	if d == l2 {
		a = l1
		goto a
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if f != 92 {
		a = l1
		goto a
	}
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = b + -91
	if 3 < u(e) {
		goto c
	}
	if e != 2 {
		goto b
	}
c:
	switch b + -42 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		a = l1
		goto a
	default:
	}
	if b != 36 {
		a = l1
		goto a
	}
b:
	Fn17829(m, l0, base.I32_extend8_s(b))
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	a = l1 + 2
a:
	return a
d:
	return 0
}
func Fn18107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, h, j, e, f, g, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = (b-c)>>2*78 + -1
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = *I(p.Add(a, v(u(l0))+16))
	e = d - (h + j)
	f = base.B2i32(u(e) < 156) & (l1 | base.B2i32(u(e) < 78))
	if f != 0 {
	} else {
		g = -4
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4)))
		Fn9018(m, k, 4056)
		a = m.M
		l = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = l + g
	}
	return f ^ 1
}
func Fn18196(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, b, a j
	var h, f, c, g i
	e = 0
	h = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 1))))
	f = -1
	b = *J(p.Add(d, u(l0)))
	c = (h ^ f) & base.B2i32(b < e)
	g = i(*B(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 1))))
	a = *J(p.Add(d, u(l1)))
	if c != (g^f)&base.B2i32(a < e) {
		goto c
	}
	if c == 0 {
		goto d
	}
	if a <= b {
		goto a
	}
b:
	return 1
a:
	return (c ^ (g | base.B2i32(-1 < a))) & base.B2i32(b == a)
c:
	if c != 0 {
		goto b
	}
	goto a
d:
	if v(b) < v(a) {
		goto b
	}
	goto a
	goto a
}
func Fn18497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, g, c, h, j, k, d i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = g << 8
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
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return d
}
func Fn18501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, g, c, h, j, k, d i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = g << 8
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
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return d
}
func Fn18505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 11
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
func Fn18517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 8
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
func Fn18521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 8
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
func Fn18525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 8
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
func Fn18529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 8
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
func Fn18533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 8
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
func Fn18537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 8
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
func Fn18552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 8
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
func Fn18560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 8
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
func Fn18572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, g, c, h, j, k, d i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = g << 8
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
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return d
}
func Fn18684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o i
	var c, q j
	_, _ = k, n
	d = m.G0
	b = Fn17736(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = c
	*I(p.Add(a, v(u(b))+12)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	f = Fn9478(m, l1)
	a = m.M
	Fn17737(m, b, l1, l1+f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return b
a:
	return 0
b:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = Fn17566(m, b+28)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn8423(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn18737(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n i
	var o j
	c = m.G0
	b = c - 16
	m.G0 = b
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = o
	*I(p.Add(a, u(b))) = g
	Fn52178(m, 3627, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return l0
b:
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
func Fn19048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, f, c, d, h, j, e, k i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	f = i(u(l2+63) >> 6)
	c = f << 3
	d = (c + 15) & 1073741816
	if u(g-b) < u(d) {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = b + d
	e = b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	if c == 0 {
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, k+8, i(0), c)
c:
	return
a:
	h = Fn52150(m, l1, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return
}
func Fn19268(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, c, k, l, n, d, o, q, r, s, t i
	_, _ = h, r
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = Fn13846(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+8))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1697, 1))))
	if k != 1 {
		goto b
	}
	l = 0
	*B(p.Add(a, v(u(c))+1697)) = b(l)
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if n != 1 {
		goto b
	}
	d = *I(p.Add(a, v(u(c))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 260, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, d, 8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn19328(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, k, d, e, l, n, o i
	var q j
	b = Fn19329(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if b != 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if c == 0 {
		} else {
			q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = q
		}
		g = *I(p.Add(a, v(u(l0))+8))
		if g == 6 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1484, 4)))
			if h != 2 {
			} else {
				k = *I(p.Add(a, v(u(l0))+1252))
				d = *I(p.Add(a, v(u(l0))+1244))
				if d < 0 {
					e = k
				} else {
					e = d
				}
				if e != 0 {
				} else {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1488, 4)))
					if l != 0 {
					} else {
						n = *I(p.Add(a, v(u(l0))+1200))
						o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
						if o == 0 {
						} else {
							*I(p.Add(a, v(u(l0))+8)) = 6
						}
					}
				}
			}
		}
	}
	return b
}
func Fn20196(m *base.Module, l0 int32) int32 {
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
	return l0
b:
	return 0
}
func Fn20276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, q, f, r, c, e, g, s, t, h, w, k i
	var l, x, n j
	d = Fn9798(m, 168)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = Fn20273(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	c = Fn12990(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	e = 1
	*I(p.Add(a, v(u(c))+136)) = e
	*B(p.Add(a, v(u(c))+132)) = b(e)
	*I(p.Add(a, v(u(c))+128)) = e
	g = 0
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, v(u(c))+120)) = f
	s = 8
	*B(p.Add(a, v(u(c))+98)) = b(s)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(t)
	x = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	n = x * 21
	if base.I32_wrap_i64(j(v(n)>>32)) != 0 {
		goto c
	}
	h = base.I32_wrap_i64(n)
d:
	*I(p.Add(a, v(u(c))+80)) = h
	w = 8
	*B(p.Add(a, v(u(c))+98)) = b(w)
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(k)
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9734424
b:
	return d
a:
	return 0
c:
	h = -1
	goto d
}
func Fn20572(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, e, j, c, k, f, l, n, o, q, r i
	_, _, _ = n, o, q
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if g == 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto c
	}
	Fn20573(m, l0, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
c:
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
		goto d
	}
	Fn20573(m, l0, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
d:
	c = l0 + 8
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if k&15 != 0 {
		goto e
	}
	f = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if l == f {
		goto f
	}
e:
	n = Fn9547(m, c, 0)
	a = m.M
f:
	o = Fn9550(m, c)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	*B(p.Add(a, v(u(l0))+36)) = b(r)
b:
	return
a:
	return
}
func Fn20704(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn20706(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn20782(m *base.Module, l0 int32, l1 int32) int32 {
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
		*J(p.Add(a, v(u(c))+112)) = l | 536870912
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
		*J(p.Add(a, v(u(c))+52)) = n
	}
	m.G0 = b + 16
	return d
}
func Fn20784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, v(u(c))+112))
		*J(p.Add(a, v(u(c))+112)) = n | 16777216
	}
	m.G0 = b + 16
	return d
}
func Fn20789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, l, n, o, q, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 4)))
	if g != 0 {
		e = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	switch h + -2 {
	case 0:
		goto c
	case 1:
		d = 1048576
		goto a
	default:
	}
d:
	k = 0
	*B(p.Add(a, v(u(c))+1040)) = b(k)
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	e = o
b:
	return e
a:
	j = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(c))+52)) = j | d
	goto d
c:
	d = 2097152
	goto a
e:
	return 0
}
func Fn20792(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, k, c, l, d, n i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	Fn20793(m, c+124)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = d
	e = 0
	*J(p.Add(a, v(u(c))+124)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*J(p.Add(a, u(b))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b
	Fn20794(m, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return l0
a:
	return 0
}
func Fn20844(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, k, c, l, d, n i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	Fn20793(m, c+124)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = d
	e = 0
	*J(p.Add(a, v(u(c))+124)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*J(p.Add(a, u(b))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b
	Fn20794(m, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return l0
a:
	return 0
}
func Fn20931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, k, b i
	var l j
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 1
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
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
func Fn20932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, k, b i
	var l j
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = base.I64_rotl(l, j(32))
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
func Fn20933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, k, b i
	var l j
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 1
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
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
func Fn20949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, e, h, d, k, l, n, o i
	var q, r j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, g, 20000, c+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if e != 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = k
		l = *I(p.Add(a, v(u(l1))+4))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4)))
		o = i(*B(p.Add(a, v(u(l0))+32)))
		*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1029, 1))) = b(o)
		q = *J(p.Add(a, v(u(d))+136))
		r = *J(p.Add(a, v(u(l0))+24))
		*J(p.Add(a, v(u(d))+136)) = q | r
	}
	m.G0 = c + 16
	return e
}
func Fn20956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, d, k, l, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn21347(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if u(h) < 65 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	d = 0
	Fn52178(m, 1059, d, b)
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
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 151
	c = l0 + 20
	goto b
}
func Fn20957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, d, k, l, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn21347(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if u(h) < 65 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	d = 0
	Fn52178(m, 1059, d, b)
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
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 152
	c = l0 + 20
	goto b
}
func Fn21304(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn21307(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn21313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, c i
	var d j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	g = Fn16390(m, f, 20000, b+31)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 1
		goto b
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*J(p.Add(a, v(u(b))+8)) = d
	l = m.T0[k].(func(*base.Module, i, i) i)(m, b+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn21318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, c i
	var d j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, b+31)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 1
		goto b
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*J(p.Add(a, v(u(b))+8)) = d
	l = m.T0[k].(func(*base.Module, i, i) i)(m, b+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn21337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, c i
	var d j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, b+31)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 1
		goto b
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*J(p.Add(a, v(u(b))+8)) = d
	l = m.T0[k].(func(*base.Module, i, i) i)(m, b+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn21347(m *base.Module) int32 {
	a := m.M
	var f, b, c, g, d, h, j, e, k i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn22698(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 123050
	if j < 0 {
		goto c
	}
	e = c + 76
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	Fn52178(m, 3658, 0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return d ^ 1
a:
	return 0
c:
	e = h
	goto d
}
func Fn21518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, f, k, d, l, g, n, o, q, r i
	e = Fn9798(m, 120)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
		return 1
	}
	c = Fn12990(m, e)
	a = m.M
	f = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(f)
	*I(p.Add(a, u(c))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*I(p.Add(a, v(u(c))+48)) = f
	*I(p.Add(a, v(u(c))+44)) = 15060140
	k = 257
	*H(p.Add(a, v(u(c))+105)) = h(k)
	*I(p.Add(a, v(u(c))+80)) = 0
	d = 1
	*B(p.Add(a, v(u(c))+103)) = b(d)
	*B(p.Add(a, v(u(c))+64)) = b(d)
	*J(p.Add(a, v(u(c))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	l = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if l&4096 != 0 {
		goto b
	}
	g = 3
c:
	*I(p.Add(a, v(u(c))+52)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	q = Fn24137(m, o, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return base.B2i32(q != 0)
	}
a:
	return 0
b:
	g = d
	goto c
}
func Fn22336(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, d, h, k, l i
	var n j
	e = m.G0
	b = Fn9012(m, 20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9959752
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = base.I32_div_s(d-c, i(12))
	Fn22263(m, b+8, c, d, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return b
a:
	return 0
b:
	l = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn22552(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn22555(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn22597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, e, f, o, g, h, j, q, r, s, d, k, t, l i
	var w i
	if l1 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1
	c = n
b:
	e = 2
	f = b << (uint(e) % 32)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4)))
	g = b + -1
	h = i(u(g) >> 1)
	j = h << (uint(e) % 32)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+j)), 0, 4)))
	r = Fn22605(m, l0, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	k = d + j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = d + f
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(k))) = w
	*I(p.Add(a, u(l))) = t
	if 1 < u(g) {
		b = h
		c = d
		goto b
	}
a:
	return
c:
	return
}
func Fn22653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, c, o, q, r, s, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = i(*B(p.Add(a, u(l0))))
	j = i(*B(p.Add(a, u(l1))))
	k = Fn22637(m, e, f, g, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k < 1 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = n
	c = i(*B(p.Add(a, u(l1))))
	*B(p.Add(a, u(l0))) = b(c)
	o = i(*B(p.Add(a, v(u(l0))+1)))
	if o&2 == 0 {
		goto a
	}
	if c&1 != 0 {
		d = 1
		goto c
	}
a:
	q = i(*B(p.Add(a, v(u(l0))+2)))
	r = i(*B(p.Add(a, v(u(l1))+2)))
	s = q | r
	*B(p.Add(a, v(u(l0))+2)) = b(s)
	d = 0
c:
	return d
b:
	return 0
}
func Fn22655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, n, o, c, d, q, r, s, t, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	j = i(*B(p.Add(a, v(u(l0))+1)))
	k = i(*B(p.Add(a, v(u(l1))+1)))
	l = Fn22637(m, f, g, h, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if 0 < l {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l0))+16)) = o
	c = i(*B(p.Add(a, v(u(l1))+1)))
	*B(p.Add(a, v(u(l0))+1)) = b(c)
	if c&2 == 0 {
		goto a
	}
	d = 1
	q = i(*B(p.Add(a, u(l0))))
	if q&d != 0 {
		e = d
		goto c
	}
a:
	r = i(*B(p.Add(a, v(u(l0))+2)))
	s = i(*B(p.Add(a, v(u(l1))+2)))
	t = r | s
	*B(p.Add(a, v(u(l0))+2)) = b(t)
	e = 0
c:
	return e
b:
	return 0
}
func Fn22718(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, b, g, h, c, j, k, l, n i
	_ = e
	e = Fn8038(m, l0+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = l0 + 36
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn18597(m, d, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn18597(m, d, h)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+24)) = c
		j = *I(p.Add(a, v(u(l0))+28))
		Fn9018(m, c, j-c)
		a = m.M
	}
	k = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < k {
	} else {
		l = *I(p.Add(a, u(l0)))
		n = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	return l0
}
func Fn22839(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, c, h, g, j, b, k, l, n, o, q i
	e = 0
	f = l0 + 32
	d = l0 + 20
	c = Fn22840(m, f, e, e, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, u(c))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
	*I(p.Add(a, v(u(l0))+32)) = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = j + 1
	b = *I(p.Add(a, v(u(l0))+24))
	if b == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn22824(m, d, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn22824(m, d, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(b))+16))
			q = *I(p.Add(a, v(u(b))+24))
			Fn9018(m, o, q&2147483647)
			a = m.M
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*J(p.Add(a, v(u(l0))+24)) = 0
	return
}
func Fn23300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, h, c, j, f, k, g, l, n, d, o, q, r, s, t i
	_ = j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if e != 0 {
		d = e
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
		c = *I(p.Add(a, v(u(b))+112))
		j = base.B2i32(c < 0)
		if c < 0 {
			f = h
		} else {
			f = b + 116
		}
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
		if c < 0 {
			g = k
		} else {
			g = c
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f+g<<2+-4)), 0, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		d = n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1348, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+d<<2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	Fn23468(m, b, l1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	return 0
}
func Fn23769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	switch b {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
b:
	Fn15517(m, l1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15518(m, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
c:
	return 1
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = Fn15266(m, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	goto b
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = Fn15265(m, l1, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	goto b
e:
	e = Fn15264(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	goto b
d:
	c = Fn15263(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	goto c
a:
	return 0
}
func Fn23861(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, c, n, o, d, q, r i
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4)))
	c = Fn14830(m, f, l0+8, 0, g, h, j, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	o = 1
	*B(p.Add(a, u(l0))) = b(o)
	return c
c:
	return c
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = 0
	Fn52178(m, 3177, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	return 0
}
func Fn24173(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, g, e, c, h, j, k, l, n, o, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4)))
	if f != 1 {
		goto b
	}
	d = 0
	g = *I(p.Add(a, v(u(l0))+1024))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == 1 {
		b = d
		goto a
	}
	if e == 6 {
		b = d
		goto a
	}
b:
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9076, 4)))
	if h == c {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+1912))
	if j == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+64))
	if k != 0 {
		b = c
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+1442)))
	if l&24 == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+1024))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o != 1 {
		b = c
		goto a
	}
c:
	b = 1
a:
	return b
}
func Fn24195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, f, e, g, h, c, l, d, n, o, q, r i
	var s j
	_, _ = h, l
	b = l0 + 4408
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[13]))), 0, 1))))
	if f&15 != 0 {
		goto b
	}
	e = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if g == e {
		goto c
	}
b:
	h = Fn9547(m, b, 0)
	a = m.M
c:
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4436), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4440), 4))), u(c))
	l = Fn9550(m, b)
	a = m.M
	if l1 == c {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = s
	d = *I(p.Add(a, v(u(l0))+v(k[14])))
	if d == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(q))
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = 0
	return
d:
	return
}
func Fn24243(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn24141(m, w+12, 0)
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
func Fn24275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	var k, l j
	d = m.G0
	b = d - 32
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn13301(m, b+16, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = l
	c = Fn24406(m, l0, l1, b+8, b+16, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10730624
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn24276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	var k, l j
	d = m.G0
	b = d - 32
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn13291(m, b+16, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = l
	c = Fn24406(m, l0, l1, b+8, b+16, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10729900
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn24336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var a, g, d, e i
	var f j
	a = Fn17414(m, l0, l1, l2, l3, l4, l5)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 196, 1))) = b(d)
	*I(p.Add(c, v(u(a))+192)) = d
	e = 15060140
	*I(p.Add(c, v(u(a))+188)) = e
	f = 0
	*J(p.Add(c, v(u(a))+180)) = f
	*B(p.Add(c, v(u(a))+176)) = b(d)
	*I(p.Add(c, v(u(a))+172)) = d
	*I(p.Add(c, v(u(a))+168)) = e
	*J(p.Add(c, v(u(a))+160)) = f
	*I(p.Add(c, u(a))) = 10055492
	return a
}
func Fn24420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, k, l, c i
	var n j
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
	k = *I(p.Add(a, v(u(l1))+80))
	if k == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 777354
	Fn52178(m, 1527, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, v(u(l1))+80)) = n
	c = 0
	goto b
}
func Fn24422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, k, l, c i
	var n j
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
	k = *I(p.Add(a, v(u(l1))+88))
	if k == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 927118
	Fn52178(m, 1527, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, v(u(l1))+88)) = n
	c = 0
	goto b
}
func Fn24424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, k, c i
	var l, n j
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
	l = *J(p.Add(a, v(u(l1))+64))
	if l == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 908696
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
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(l1))+64)) = n
	c = 0
	goto b
}
func Fn24523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, k, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 1
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if f != c {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 287002
	*I(p.Add(b, u(a))) = 778064
	Fn52178(m, 1221, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = c
c:
	m.G0 = a + 16
	return d
a:
	h = *I(p.Add(b, v(u(l1))+4))
	j = Fn16390(m, h, 20000, a+15)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
b:
	return 0
}
func Fn24527(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, k, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 1
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if f != c {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 287002
	*I(p.Add(b, u(a))) = 913672
	Fn52178(m, 1221, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = c
c:
	m.G0 = a + 16
	return d
a:
	h = *I(p.Add(b, v(u(l1))+4))
	j = Fn16390(m, h, 20000, a+15)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
b:
	return 0
}
func Fn24543(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, k, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 1
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if f != c {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 287002
	*I(p.Add(b, u(a))) = 788859
	Fn52178(m, 1221, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = c
c:
	m.G0 = a + 16
	return d
a:
	h = *I(p.Add(b, v(u(l1))+4))
	j = Fn16390(m, h, 20000, a+15)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
b:
	return 0
}
func Fn24547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, k, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 1
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if f != c {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 287002
	*I(p.Add(b, u(a))) = 946400
	Fn52178(m, 1221, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = c
c:
	m.G0 = a + 16
	return d
a:
	h = *I(p.Add(b, v(u(l1))+4))
	j = Fn16390(m, h, 20000, a+15)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
b:
	return 0
}
func Fn24719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
		*J(p.Add(a, v(u(c))+112)) = n | 64
	}
	m.G0 = b + 16
	return d
}
func Fn24721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
		*J(p.Add(a, v(u(c))+112)) = n | 131072
	}
	m.G0 = b + 16
	return d
}
func Fn24739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, v(u(c))+112))
		*J(p.Add(a, v(u(c))+112)) = n | 32768
	}
	m.G0 = b + 16
	return d
}
func Fn24741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, v(u(c))+112))
		*J(p.Add(a, v(u(c))+112)) = n | 8
	}
	m.G0 = b + 16
	return d
}
func Fn24743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
		*J(p.Add(a, v(u(c))+112)) = n | 1024
	}
	m.G0 = b + 16
	return d
}
func Fn24745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
		*J(p.Add(a, v(u(c))+112)) = n | 2048
	}
	m.G0 = b + 16
	return d
}
func Fn24747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
		*J(p.Add(a, v(u(c))+112)) = n | 33554432
	}
	m.G0 = b + 16
	return d
}
func Fn24751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, k, e i
	var l, n j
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
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = k
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		n = *J(p.Add(a, v(u(c))+112))
		*J(p.Add(a, v(u(c))+112)) = n | 524288
	}
	m.G0 = b + 16
	return d
}
func Fn24783(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o i
	var q j
	_ = n
	c = m.G0
	b = c - 656
	m.G0 = b
	d = Fn22698(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.MemoryFill(m, b, i(0), i(656))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	h = m.T0[g].(func(*base.Module, i, j, i) i)(m, 0, l1, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	n = Fn22739(m, l+20, q)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = b + 656
	return
a:
	return
}
func Fn25222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, q, r, d, c, f, e, s, g, t, h, j, l, w, x i
	var n, y, z i
	_, _ = w, y
	o = m.G0
	b = o - 528
	m.G0 = b
	if l3 != 0 {
		l = l3
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	d = 0
	c = -40
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	if l2 < e {
		goto a
	}
	if f+e <= l2 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	g = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(l2-e)<<(uint(g)%32)+d<<(uint(g)%32))), 0, 4)))
	j = t
e:
	l = j
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = l4
	w = Fn9444(m, b, 512, l, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l1 == 2 {
		goto f
	}
	n = l1
g:
	y = Fn24115(m, l0, l2, 0, n, b, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.G0 = b + 528
	return
h:
	j = 433701
	goto e
a:
	h = c + 4
	if h != 0 {
		d = f + d
		c = h
		goto d
	}
	goto h
b:
	return
f:
	n = 1
	goto g
}
func Fn25457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, l, g, n, d, e, o, h, j, k, b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if f == c {
		b = c
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 194, 1))))
	if l&4 == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if g != 0 {
		goto b
	}
	return 1
a:
	return b
b:
	n = *I(p.Add(a, v(u(l1))+36))
	d = n
	e = g<<2 + -4
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	j = 0
	k = base.B2i32(h != j)
	if h == j {
		b = k
		goto a
	}
	if e != 0 {
		d = d + 4
		e = e + -4
		goto c
	}
	b = k
	goto a
}
func Fn25499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var d, g, k, e, f, l, a, h, n, j, b i
	d = 0
	if l2 == d {
		b = d
		goto a
	}
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if g == 0 {
		b = d
		goto a
	}
	k = *I(p.Add(c, v(u(l2))+4))
	e = k
	f = g<<2 + -4
b:
	l = *I(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 4)))
	a = 0
	h = Fn26118(m, l0, l1, l, a, l3, l4, l5, a, a, a, a)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = base.B2i32(h == 0)
	if h == 0 {
		b = j
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -4
		goto b
	}
	b = j
a:
	return b
c:
	return 0
}
func Fn25540(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch a {
	case 0, 1, 4, 5, 6, 7, 11, 12, 13, 14, 25, 26, 28, 29, 30, 40, 41:
		goto a
	case 2, 3, 8, 9, 10, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 27, 31, 32, 33, 34, 35, 36, 37, 38, 39:
		goto b
	default:
	}
	b = a + -97
	if 29 < u(b) {
		goto c
	}
	if i(1)<<(uint(b)%32)&536870915 != 0 {
		goto a
	}
c:
	if u(a+-74) < 2 {
		goto a
	}
b:
	return 0
a:
	return 1
}
func Fn25626(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var c, a i
	if 97 < l1 {
		goto c
	}
	if l1 == 48 {
		goto d
	}
	if l1 == 78 {
		goto e
	}
	if l1 != 90 {
		goto a
	}
	return 26
b:
	return a
a:
	a = l1
	goto b
e:
	c = 1
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 262, 1))) = b(c)
	goto a
d:
	return 0
c:
	switch l1 + -110 {
	case 0:
		a = 10
		goto b
	case 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	if l1 != 98 {
		goto a
	}
	return 8
f:
	return 13
g:
	return 9
}
func Fn25725(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, k, l, n, c, o, d, q, r, s, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 532, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		return 1
	}
	b = 0
b:
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 536, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn25723(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = b + 1
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 532, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if u(d) < u(s) {
		b = d
		goto b
	}
c:
	return c
a:
	return 0
}
func Fn25827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, d, e, f, g, o, q, r, c, s, h, k, t, l i
	var w j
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
	o = Fn25828(m, l0, g)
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
	h = s + c*12
	k = 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4))) = t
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
func Fn25971(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var f, c, a, d, g, h, j, k, e, l i
	_, _ = g, j
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = l2
	*J(p.Add(b, u(a))) = l1
	d = l0 + c
	g = Fn25972(m, d, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*J(p.Add(b, v(u(a))+8)) = l1
	*J(p.Add(b, u(a))) = l2
	j = Fn25972(m, d, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn25973(m, l0, e+-2, e+-1, l1, l2)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn25972(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn25974(m, l0, g)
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
func Fn25986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, d, e, f, g, o, q, r, c, s, h, k, t, l i
	var w j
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
	o = Fn26033(m, l0, g)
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
	h = s + c*12
	k = 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4))) = t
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
func Fn25991(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn26011(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn26113(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, f, g, c, d, n, e, h, j, o, q i
	_ = q
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6216, 4)))
	f = l & 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6428, 4)))
	if g == 0 {
		j = f
	} else {
		c = f
		d = g
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 436, 4)))
			if 5 < n {
				e = c | 2
			} else {
				e = c
			}
			h = *I(p.Add(a, v(u(d))+4))
			if h != 0 {
				c = e
				d = h
				continue
			}
			break
			break
		}
		j = e
	}
	o = *I(p.Add(a, v(u(b))+v(k[15])))
	q = m.Wasi_snapshot_preview1.Mysql_command_gate(m, o, i(0), j)
	a = m.M
	return l0
}
func Fn26253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, d, e, r, b, c, f, s, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Fn26252(m, j, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26254(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+68))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+112))
	b = r
	c = d + 4
	f = e
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = s
	g = 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = b + g
		c = c + g
		f = h
		goto c
	}
b:
	return o
a:
	return 0
}
func Fn26256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, d, e, r, b, c, f, s, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Fn26252(m, j, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26257(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+68))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+112))
	b = r
	c = d + 4
	f = e
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = s
	g = 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = b + g
		c = c + g
		f = h
		goto c
	}
b:
	return o
a:
	return 0
}
func Fn26412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, l, d i
	e = m.G0
	b = e - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 80
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c = m.T0[f].(func(*base.Module, i, i, i) i)(m, l3, b+16, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, v(u(b))+12))
	k = Fn52155(m, h, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	m.G0 = b + 96
	return 0
a:
	return 0
}
func Fn26654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, d, e, f, g, h, j, k, l, n, a, o, q, b i
	_, _, _, _, _ = c, f, h, l, o
	if l3 == 0 {
		b = l1
		goto b
	}
	if l1 == 0 {
		goto c
	}
	c = Fn28764(m, l0, 1553880, 2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
c:
	e = Fn9478(m, l2)
	f = Fn28764(m, l0, l2, e)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn28764(m, l0, 1498851, 2)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9478(m, l3)
	l = Fn28764(m, l0, l3, k)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	a = 1
	o = Fn28764(m, l0, 1498852, a)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = a
b:
	return b
a:
	return 0
}
func Fn26726(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn26990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, c, f, a, g, h, j, d i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17820880, 4)))
	a = Fn27606(m, f, l0, 16043552, l1, l2, c+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn52148(m, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		d = a
		goto b
	}
	if u(l2) <= u(a+4) {
		d = a
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l1+a)), 0, 4))) = 4210752
	d = a + 3
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn27053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, g, c, h, d, e, j i
	if l2 == 0 {
		goto a
	}
	a = l1
c:
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	if f&65 != 1 {
		goto d
	}
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(a+92)), 0, 1))))
	if g != 0 {
		goto b
	}
	d = 3522
e:
	e = 0
	Fn52178(m, d, e, e)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	return 1
b:
	return 0
a:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h&16 == 0 {
		goto b
	}
	d = 1173
	goto e
d:
	c = a + 112
	if u(c) < u(l1+l2*112) {
		a = c
		goto c
	}
	goto a
f:
	return 0
}
func Fn27160(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn27277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, q, r, d, e, c, g, f, s, h, t, j, l, w i
	var x i
	n = m.G0
	b = n - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if o&64 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	d = 1441
	e = 0
	c = -40
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	if d < f {
		goto b
	}
	if g+f <= d {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	h = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(d-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	l = t
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 396564
	Fn25222(m, l0, 1, 1441, l, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = x & -65
a:
	m.G0 = b + 16
	return
f:
	l = 433701
	goto d
b:
	j = c + 4
	if j != 0 {
		e = g + e
		c = j
		goto c
	}
	goto f
e:
	return
}
func Fn27308(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn27445(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, d, e, j, k, b, f i
	g = 0
	a = l1 << 2
	if u(a) < u(l1) {
		f = g
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = (a + 7) & -8
	if u(h-d) < u(e) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	b = d
d:
	if b == 0 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	f = b
a:
	return f
c:
	j = Fn52150(m, l0, e)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	return 0
}
func Fn27506(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn27624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, d, g, h, e, j, k, l, n, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = 1
	g = Fn27620(m, d, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		c = d
		goto a
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(j+-2) < 3 {
		c = e
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if k&1 == 0 {
		c = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	Fn52178(m, 1766, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn27758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, b, e, h, j, k, l, n, o, q, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = c
	b = 4
b:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, e, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+964))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 4)))
	return o
a:
	return -1
d:
	q = *I(p.Add(a, v(u(l0))+964))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q+b+4)), 0, 4)))
	if f != 0 {
		d = f
		b = b + 8
		goto b
	}
	goto a
c:
	return 0
}
func Fn28148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, h, f, t, w, x, y, g, z, A, d, e, j, C i
	var D, E, F, G, k, H, J, K, l, L, N, O, P, c, n, o i
	var Q, R, S i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 220, 4)))
	f = Fn9798(m, 212)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4)))
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	g = Fn13122(m, f, l1, w+256, h, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 128, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 148, 4)))
	if e == 0 {
		goto d
	}
	j = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 396, 4)))
	if C != 5 {
		c = j
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 496, 1))))
	if D != 0 {
		goto e
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 496, 1))))
	if E != 1 {
		c = j
		goto a
	}
e:
	F = *I(p.Add(a, v(u(e))+156))
	n = base.B2i32(F == 0)
f:
	if n == 0 {
		goto c
	}
	o = 1
	*B(p.Add(a, v(u(g))+105)) = b(o)
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1688, 1))) = b(o)
c:
	return f
b:
	return 0
a:
	n = c
	goto f
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 396, 4)))
	if G == 5 {
		goto g
	}
	k = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 97, 1))))
	if J != 1 {
		c = k
		goto a
	}
	K = *I(p.Add(a, v(u(d))+140))
	if K == 0 {
		c = k
		goto a
	}
g:
	l = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 496, 1))))
	if L != 1 {
		c = l
		goto a
	}
	N = *I(p.Add(a, v(u(d))+156))
	if N != 0 {
		c = l
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 460, 4)))
	c = base.B2i32(P == 0)
	goto a
}
func Fn28319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, l, n, b, c, o, j, q, r, s, t, w, x, d i
	var k, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	g = f + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		e = g
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, u(l1)))
	b = h
	c = g
b:
	o = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i, i, i) i)(m, j, n, l, q, r, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == 0 {
		e = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		b = k
		c = d
		goto b
	}
	e = d
a:
	return e
c:
	return 0
}
func Fn28324(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, j, r, e, k, c, s, d, t, l, n, o, w, f i
	var q, x, y i
	_ = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10831632
	b = l0 + 220
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		r = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = r
		e = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9058(m, e)
			a = m.M
			if k != 0 {
				e = k
				continue
			}
			break
			break
		}
	}
	c = l0 + 320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10271828
	Fn22823(m, l0+352)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn22824(m, l0+340, s)
	a = m.M
	d = *I(p.Add(a, v(u(c))+4))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(c))+8)) = d
		t = *I(p.Add(a, v(u(c))+12))
		Fn9018(m, d, t-d)
		a = m.M
	}
	l = *I(p.Add(a, u(b)))
	if l == 0 {
	} else {
		n = 0
		*I(p.Add(a, u(b))) = n
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = n
		o = 18399584
		*I(p.Add(a, v(u(b))+8)) = o
		*I(p.Add(a, v(u(b))+4)) = o
		w = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = w
		f = l
		for {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			Fn9058(m, f)
			a = m.M
			if q != 0 {
				f = q
				continue
			}
			break
			break
		}
	}
	x = Fn8038(m, l0+180)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return 0
	}
	return l0
}
func Fn28404(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, b, d, e, f, n, c, g, o, q i
	h = m.G0
	Fn52066(m, l0+920)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn52310(m, l0+1104, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = l0 + 1404
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	f = 18399584
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(b))+4)) = f
	n = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = n
	c = d
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	if g != 0 {
		c = g
		goto c
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < o {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9058(m, q)
	a = m.M
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = h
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
}
func Fn28567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, g, h, e, j, f, k, b i
	c = 1
	if l0 == 0 {
		b = c
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if u(l2) < u(d) {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			if u(l5) < u(g) {
				b = c
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
				h = *I(p.Add(a, v(u(l0))+12))
				*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = h
				e = *I(p.Add(a, v(u(l0))+8))
				if e == 0 {
				} else {
					j = *I(p.Add(a, u(l0)))
					base.MemoryCopy(m, l1, j, e)
				}
				f = *I(p.Add(a, v(u(l0))+12))
				if f == 0 {
				} else {
					k = *I(p.Add(a, v(u(l0))+4))
					base.MemoryCopy(m, l4, k, f)
				}
				b = 0
			}
		}
	}
	return b
}
func Fn28760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, d, g, e, h, c, j, k i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	d = base.I32_rem_u_s(l2, f)
	if d != 0 {
		j = Fn28757(m, l0, l1, l2, d, l3)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		return j
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		*B(p.Add(a, v(u(l0))+16)) = b(e)
		h = *I(p.Add(a, u(l0)))
		Fn9058(m, h)
		a = m.M
	}
	c = 0
	*B(p.Add(a, v(u(l0))+16)) = b(c)
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, v(u(l0))+8)) = l3
	return c
}
func Fn28836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, j, k, l, n, o, h i
	_ = n
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == d {
		goto b
	}
	b = d
c:
	e = b + -92
	*I(p.Add(a, v(u(l0))+8)) = e
	f = b + -4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = 0
	*I(p.Add(a, u(f))) = g
	if c == g {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = Fn17281(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+8))
	if l1 != h {
		b = h
		goto c
	}
b:
	return
a:
	return
}
func Fn29051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, d, c, g, h, l, n, o i
	var q j
	_ = f
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6176, 1))))
	if e != 1 {
		goto a
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6932), 4)))))
	if l3 != 0 {
		goto b
	}
	d = 0
	*I(p.Add(a, v(u(l1))+v(k[17]))) = d
	q = *J(p.Add(a, base.MemoryEA(m, 0, 14770656, 8)))
	*J(p.Add(a, v(u(l1))+v(k[18]))) = q
	c = *I(p.Add(a, v(u(l1))+v(k[14])))
	if c == d {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	l = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(l))
c:
	*I(p.Add(a, v(u(l1))+v(k[19]))) = 0
b:
	o = 0
	*B(p.Add(a, v(u(l1))+v(k[16]))) = b(o)
a:
	return
d:
	return
}
func Fn29062(m *base.Module) {
	a := m.M
	var e, f, b, g, h, c, d, j, l, n i
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18367208, 4)))
	if e == 2 {
		goto b
	}
	f = 0
	b = *I(p.Add(a, k[20]))
	if b == f {
		goto c
	}
	g = Fn29125(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9018(m, g, 120)
	a = m.M
c:
	c = 0
	*I(p.Add(a, k[20])) = c
	d = *I(p.Add(a, k[21]))
	if d == c {
		goto d
	}
	j = Fn29096(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9018(m, j, 144)
	a = m.M
d:
	n = 0
	*I(p.Add(a, k[21])) = n
b:
	return
a:
	return
}
func Fn29207(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn29261(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, h, e, j, k, l, n, o, f i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(c)
	d = *I(p.Add(a, v(u(l0))+20))
	if d == c {
		f = c
		goto a
	}
	g = m.G1
	h = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6216, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8964, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 628, 4)))
	n = m.T0[d].(func(*base.Module, i, i, i) i)(m, h, j, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = base.B2i32(n != 0)
a:
	return f
b:
	return 0
}
func Fn29479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, c, q, r, f, g, b, s, h, j, e, k, l, n, t, w i
	var x, y, z, A, B, C, E, F, G, H, J, K, L, N, O, P d
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = r + 24
	g = 1
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(x, y) != 0 {
		b = g
		goto a
	}
	z = *D(p.Add(a, u(l0)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(z, A) != 0 {
		b = g
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	C = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(B, C) != 0 {
		b = g
		goto a
	}
	E = *D(p.Add(a, v(u(l0))+8))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(E, F) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	s = *I(p.Add(a, u(c)))
	h = s + 24
	j = 1
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if base.F64_lt(G, H) != 0 {
		e = j
		goto b
	}
	J = *D(p.Add(a, u(l1)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_gt(J, K) != 0 {
		e = j
		goto b
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	N = *D(p.Add(a, v(u(h))+8))
	if base.F64_lt(L, N) != 0 {
		e = j
		goto b
	}
	O = *D(p.Add(a, v(u(l1))+8))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(O, P) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	t = Fn29478(m, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn29598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, h, c, o, q, j, e, r, k, l i
	var b, f, g d
	n = m.G0
	h = 16
	c = n - h
	m.G0 = c
	o = Fn29441(m, l0, l1, c+15)
	a = m.M
	m.G0 = c + h
	if o != 0 {
		return 1
	}
	q = m.G0
	j = 16
	e = q - j
	m.G0 = e
	r = Fn29441(m, l0, l2, e+15)
	a = m.M
	m.G0 = e + j
	if r != 0 {
		return 3
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(f, g) == 0 {
		goto b
	}
	if base.F64_lt(b, f) != 0 {
		goto a
	}
	if base.F64_gt(b, g) != 0 {
		goto c
	}
	k = 2
d:
	return k
a:
	return 0
b:
	if base.F64_gt(b, f) != 0 {
		goto a
	}
	if base.F64_lt(b, g) != 0 {
		goto e
	}
	l = 2
f:
	return l
c:
	k = 4
	goto d
e:
	l = 4
	goto f
}
func Fn29617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, e, a, j, f, g, k d
	var h i
	c = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_lt(e, c) != 0 {
		a = c
	} else {
		a = e
	}
	if base.F64_le(a, d(0)) != 0 {
		h = 1
	} else {
		j = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
		f = d(5)
		g = d(1)
		k = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
		h = base.F64_gt(base.F64_add(base.F64_mul(j, f), base.F64_sub(g, base.F64_div(e, a))), base.F64_add(base.F64_mul(k, f), base.F64_sub(g, base.F64_div(c, a))))
	}
	return h
}
func Fn29876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, g, o, h, c, f, k, q, e, l, r i
	var s, t, w, x, y, z, A, B, C, E, F, G d
	var H, I j
	n = m.G0
	b = n - 48
	m.G0 = b
	g = b + 32
	o = m.G0
	h = 16
	c = o - h
	m.G0 = c
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(c))) = t
	Fn29842(m, c+8, c)
	a = m.M
	w = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = w
	x = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = x
	m.G0 = c + h
	f = 16
	k = b + f
	q = m.G0
	e = q - f
	m.G0 = e
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(e))) = z
	Fn29842(m, e+8, e)
	a = m.M
	A = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = A
	B = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = B
	m.G0 = e + f
	l = 8
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = H
	I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = I
	C = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	F = *D(p.Add(a, v(u(b))+16))
	G = *D(p.Add(a, v(u(b))+24))
	Fn29878(m, C, E, F, G, l3, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn29966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var O, e, P, Q, h, R, b, n, f, S, j, T, c, o, g, q i
	var r, s, U, V i
	var t, w, x, k, y, W, z, A, B, C, X, Y, Z, aa, E, F d
	var G, l, H, ab, J, K, L, N, ac, ad, ae, af d
	_ = U
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = Q + 24
	R = m.G0
	b = R - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	W = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(W, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(X, Y) != 0 {
		f = n
		goto b
	}
	Z = *D(p.Add(a, v(u(l0))+8))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(Z, aa) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	S = *I(p.Add(a, u(e)))
	j = S + 24
	T = m.G0
	c = T - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	ab = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(ab, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	if base.F64_lt(ac, ad) != 0 {
		g = o
		goto d
	}
	ae = *D(p.Add(a, v(u(l1))+8))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8)))
	if base.F64_gt(ae, af) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	U = Fn29965(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn30052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, h, c, o, q, j, e, r, k, l i
	var b, f, g d
	n = m.G0
	h = 16
	c = n - h
	m.G0 = c
	o = Fn29441(m, l0, l1, c+15)
	a = m.M
	m.G0 = c + h
	if o != 0 {
		return 1
	}
	q = m.G0
	j = 16
	e = q - j
	m.G0 = e
	r = Fn29441(m, l0, l2, e+15)
	a = m.M
	m.G0 = e + j
	if r != 0 {
		return 3
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(f, g) == 0 {
		goto b
	}
	if base.F64_lt(b, f) != 0 {
		goto a
	}
	if base.F64_gt(b, g) != 0 {
		goto c
	}
	k = 2
d:
	return k
a:
	return 0
b:
	if base.F64_gt(b, f) != 0 {
		goto a
	}
	if base.F64_lt(b, g) != 0 {
		goto e
	}
	l = 2
f:
	return l
c:
	k = 4
	goto d
e:
	l = 4
	goto f
}
func Fn30775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, g, h, j, k, e, f, l, c, d, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l2 <= b {
		goto a
	}
	if b < -1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j <= l2 {
		goto a
	}
	e = 1
	f = b + e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l + f*24
	d = l2 - f + e
c:
	if d == 0 {
		goto a
	}
	Fn30776(m, l5, c, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = c + 24
	d = d + -1
	goto c
a:
	return
b:
	return
}
func Fn30841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, c, q, r, f, g, b, s, h, j, e, k, l, n, t, w i
	var x, y, z, A, B, C, E, F, G, H, J, K, L, N, O, P d
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = r + 24
	g = 1
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(x, y) != 0 {
		b = g
		goto a
	}
	z = *D(p.Add(a, v(u(l0))+8))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(z, A) != 0 {
		b = g
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	C = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(B, C) != 0 {
		b = g
		goto a
	}
	E = *D(p.Add(a, v(u(l0))+16))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(E, F) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	s = *I(p.Add(a, u(c)))
	h = s + 24
	j = 1
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(G, H) != 0 {
		e = j
		goto b
	}
	J = *D(p.Add(a, v(u(l1))+8))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	if base.F64_gt(J, K) != 0 {
		e = j
		goto b
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	N = *D(p.Add(a, v(u(h))+16))
	if base.F64_lt(L, N) != 0 {
		e = j
		goto b
	}
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(O, P) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	t = Fn30840(m, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn30894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+24)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+40)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+104)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn30934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, c, d, n, o, q, e, f, g, r, h, k, s, t, l, w i
	var z, x i
	var A, C, D, E, F, G, H, K, L, N j
	y = m.G0
	c = y - 224
	m.G0 = c
	d = Fn30940(m, c+56)
	a = m.M
	n = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = n
	Fn30949(m, l2, d+8, l3, l4)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(n)
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(d))+56)) = A
	o = 64
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = C
	q = 72
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, v(u(d))+80)) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = G
	e = c + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, u(l1)))
	if f|g != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		k = *I(p.Add(a, v(u(l1))+4))
		if h|k != 0 {
			if f|k != 0 {
				if h|g != 0 {
					if f != 0 {
						if g != 0 {
							if h != 0 {
								if k != 0 {
									t = -1
									Fn29609(m, e, l1, 105, t, t)
									a = m.M
								} else {
									Fn29615(m, e, l1)
									a = m.M
								}
							} else {
								Fn29614(m, e, l1)
								a = m.M
							}
						} else {
							Fn29613(m, e, l1, 65, -1, 0)
							a = m.M
						}
					} else {
						Fn29613(m, e, l1, 66, 0, -1)
						a = m.M
					}
				} else {
					Fn29612(m, e, l1, 97, -1, 1)
					a = m.M
				}
			} else {
				Fn29611(m, e, l1, 97, 1, -1)
				a = m.M
			}
		} else {
			s = 1
			Fn29610(m, e, l1, 116, s, s)
			a = m.M
		}
	} else {
		r = -1
		Fn29609(m, e, l1, 102, r, r)
		a = m.M
	}
	l = c + 56
	w = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = w
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l0))) = z
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = w
	x = 10841320
	*I(p.Add(a, v(u(l0))+8)) = x
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = N
	*I(p.Add(a, v(u(l0))+32)) = x
	base.MemoryCopy(m, l0+56, c+112, i(49))
	base.MemoryCopy(m, l0+112, c+168, i(49))
	base.MemoryCopy(m, l0+168, c+12, i(44))
	m.G0 = c + 224
	return
}
func Fn30935(m *base.Module, l0 int32) {
	a := m.M
	var l, w, d, c, n, k, e, o, x, q, r, y, s, z i
	var f, g, t, A, C, D, E j
	l = 0
	w = m.G0
	d = w - 224
	m.G0 = d
	c = d + 56
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = f
	*J(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, u(c))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = f
	*J(p.Add(a, v(u(c))+40)) = f
	n = 10841320
	*I(p.Add(a, v(u(c))+8)) = n
	*I(p.Add(a, v(u(c))+32)) = n
	k = l
	for {
		e = c + k
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = g
		t = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = t
		o = 56
		*J(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = g
		x = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 1))) = b(x)
		*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = t
		q = k + o
		if q != 112 {
			k = q
			continue
		}
		break
		break
	}
	base.MemoryFill(m, d+16, i(0), i(40))
	r = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r
	y = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l0))) = y
	A = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = r
	s = 10841320
	*I(p.Add(a, v(u(l0))+8)) = s
	D = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = E
	*I(p.Add(a, v(u(l0))+32)) = s
	base.MemoryCopy(m, l0+56, d+112, i(49))
	base.MemoryCopy(m, l0+112, d+168, i(49))
	z = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 2))) = h(z)
	base.MemoryCopy(m, l0+170, d+14, i(42))
	m.G0 = d + 224
	return
}
func Fn31461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn31525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var b, a, d, e, f, g i
	var h, k j
	b = l1
	a = l3
	for {
		if b == l2 {
			break
		}
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 10842776
		d = 8
		h = *J(p.Add(c, base.MemoryEA(m, v(u(b+d)), 0, 8)))
		*J(p.Add(c, base.MemoryEA(m, v(u(a+d)), 0, 8))) = h
		e = 16
		k = *J(p.Add(c, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		*J(p.Add(c, base.MemoryEA(m, v(u(a+e)), 0, 8))) = k
		*I(p.Add(c, u(a))) = 10841320
		f = 24
		base.MemoryCopy(m, a+f, b+f, i(52))
		g = 80
		b = b + g
		a = a + g
		continue
		break
	}
	return
}
func Fn31582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn31630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, q, g, r, s, c, t, h, w, d, j, x, y, z i
	var k, A, e, B, l, n, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 4 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
	} else {
		b = 0
		for {
			if b == 208 {
				break
			}
			f = l1 + 136 + b
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if q != 0 {
			} else {
				*I(p.Add(a, u(f))) = 2
			}
			b = b + 104
			continue
			break
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g < 1 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
		s = m.G0
		c = s - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = Fn31452(m, t, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		d = w
		for {
			if d == h+24 {
				break
			}
			j = *I(p.Add(a, v(u(l0))+8))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			k = y + z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(k)>>2)&1073741820)), 0, 4)))
			e = 0
			for {
				if e != 208 {
					l = A + k&15*248 + e
					n = l + 136
					C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					if C != 0 {
					} else {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(l+120)), 0, 4)))
						if D != r {
						} else {
							*I(p.Add(a, u(n))) = 2
						}
					}
					e = e + 104
					continue
				}
				break
				break
			}
			B = Fn31077(m, d)
			a = m.M
			d = B
			continue
			break
		}
		m.G0 = c + 16
	}
	return
}
func Fn31676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, j, k, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	c = base.B2i32(b != -1) & base.B2i32(b == h)
	j = *I(p.Add(a, v(u(l1))+44))
	k = *I(p.Add(a, v(u(l1))+148))
	if j != k {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if c == 0 {
			return base.B2i32(g == f)
		}
		return base.B2i32(g != f)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == 0 {
		return base.B2i32(e == d)
	}
	return base.B2i32(e != d)
}
func Fn31694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn31821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn31825(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var c i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = d
	*J(p.Add(a, v(u(l0))+16)) = d
	c = 0
	*B(p.Add(a, u(l0))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = c
	e = 0
	*J(p.Add(a, v(u(l0))+64)) = e
	*J(p.Add(a, v(u(l0))+56)) = -4616189618054758400
	*I(p.Add(a, v(u(l0))+52)) = -1
	*J(p.Add(a, v(u(l0))+44)) = -1
	*H(p.Add(a, v(u(l0))+40)) = h(c)
	*J(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+8)) = 10841320
	return l0
}
func Fn31851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, c, q, r, f, g, b, s, h, j, e, k, l, n, t, w i
	var x, y, z, A, B, C, E, F, G, H, J, K, L, N, O, P d
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = r + 32
	g = 1
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(x, y) != 0 {
		b = g
		goto a
	}
	z = *D(p.Add(a, v(u(l0))+8))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(z, A) != 0 {
		b = g
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	C = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(B, C) != 0 {
		b = g
		goto a
	}
	E = *D(p.Add(a, v(u(l0))+16))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(E, F) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	s = *I(p.Add(a, u(c)))
	h = s + 32
	j = 1
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(G, H) != 0 {
		e = j
		goto b
	}
	J = *D(p.Add(a, v(u(l1))+8))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	if base.F64_gt(J, K) != 0 {
		e = j
		goto b
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	N = *D(p.Add(a, v(u(h))+16))
	if base.F64_lt(L, N) != 0 {
		e = j
		goto b
	}
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(O, P) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	t = Fn31850(m, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn31899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = l1 * 24
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	c = e
	b = d
	for {
		if c != 0 {
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10843264
			*I(p.Add(a, u(b))) = 10843180
			*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
			c = c + -24
			b = b + 24
			continue
		}
		break
		break
	}
	*I(p.Add(a, v(u(l0))+4)) = d + e
	return
}
func Fn31902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = l1 * 24
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	c = e
	b = d
	for {
		if c == 0 {
			break
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10843264
		*I(p.Add(a, u(b))) = 10843180
		*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
		c = c + -24
		b = b + 24
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = d + e
	return
}
func Fn32035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn32072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, q, g, r, s, c, t, h, w, d, j, x, y, z i
	var k, A, e, B, l, n, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 4 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
	} else {
		b = 0
		for {
			if b == 208 {
				break
			}
			f = l1 + 136 + b
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if q != 0 {
			} else {
				*I(p.Add(a, u(f))) = 2
			}
			b = b + 104
			continue
			break
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g < 1 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
		s = m.G0
		c = s - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = Fn31452(m, t, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		d = w
		for {
			if d == h+24 {
				break
			}
			j = *I(p.Add(a, v(u(l0))+8))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			k = y + z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(k)>>2)&1073741820)), 0, 4)))
			e = 0
			for {
				if e != 208 {
					l = A + k&15*248 + e
					n = l + 136
					C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					if C != 0 {
					} else {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(l+120)), 0, 4)))
						if D != r {
						} else {
							*I(p.Add(a, u(n))) = 2
						}
					}
					e = e + 104
					continue
				}
				break
				break
			}
			B = Fn31077(m, d)
			a = m.M
			d = B
			continue
			break
		}
		m.G0 = c + 16
	}
	return
}
func Fn32085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, j, k, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	c = base.B2i32(b != -1) & base.B2i32(b == h)
	j = *I(p.Add(a, v(u(l1))+44))
	k = *I(p.Add(a, v(u(l1))+148))
	if j != k {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if c == 0 {
			return base.B2i32(g == f)
		}
		return base.B2i32(g != f)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == 0 {
		return base.B2i32(e == d)
	}
	return base.B2i32(e != d)
}
func Fn32201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	d = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	*I(p.Add(a, u(b))) = 10841320
	c = b + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -24
a:
	f = Fn32202(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn32526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn32562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, q, g, r, s, c, t, h, w, d, j, x, y, z i
	var k, A, e, B, l, n, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 4 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
	} else {
		b = 0
		for {
			if b == 208 {
				break
			}
			f = l1 + 136 + b
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if q != 0 {
			} else {
				*I(p.Add(a, u(f))) = 2
			}
			b = b + 104
			continue
			break
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g < 1 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
		s = m.G0
		c = s - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = Fn31452(m, t, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		d = w
		for {
			if d == h+24 {
				break
			}
			j = *I(p.Add(a, v(u(l0))+8))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			k = y + z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(k)>>2)&1073741820)), 0, 4)))
			e = 0
			for {
				if e != 208 {
					l = A + k&15*248 + e
					n = l + 136
					C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					if C != 0 {
					} else {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(l+120)), 0, 4)))
						if D != r {
						} else {
							*I(p.Add(a, u(n))) = 2
						}
					}
					e = e + 104
					continue
				}
				break
				break
			}
			B = Fn31077(m, d)
			a = m.M
			d = B
			continue
			break
		}
		m.G0 = c + 16
	}
	return
}
func Fn32575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, j, k, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	c = base.B2i32(b != -1) & base.B2i32(b == h)
	j = *I(p.Add(a, v(u(l1))+44))
	k = *I(p.Add(a, v(u(l1))+148))
	if j != k {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if c == 0 {
			return base.B2i32(g == f)
		}
		return base.B2i32(g != f)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == 0 {
		return base.B2i32(e == d)
	}
	return base.B2i32(e != d)
}
func Fn32672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn32707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, q, g, r, s, c, t, h, w, d, j, x, y, z i
	var k, A, e, B, l, n, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 4 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
	} else {
		b = 0
		for {
			if b == 208 {
				break
			}
			f = l1 + 136 + b
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if q != 0 {
			} else {
				*I(p.Add(a, u(f))) = 2
			}
			b = b + 104
			continue
			break
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g < 1 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
		s = m.G0
		c = s - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = Fn31452(m, t, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		d = w
		for {
			if d == h+24 {
				break
			}
			j = *I(p.Add(a, v(u(l0))+8))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			k = y + z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(k)>>2)&1073741820)), 0, 4)))
			e = 0
			for {
				if e != 208 {
					l = A + k&15*248 + e
					n = l + 136
					C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					if C != 0 {
					} else {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(l+120)), 0, 4)))
						if D != r {
						} else {
							*I(p.Add(a, u(n))) = 2
						}
					}
					e = e + 104
					continue
				}
				break
				break
			}
			B = Fn31077(m, d)
			a = m.M
			d = B
			continue
			break
		}
		m.G0 = c + 16
	}
	return
}
func Fn32720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, j, k, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	c = base.B2i32(b != -1) & base.B2i32(b == h)
	j = *I(p.Add(a, v(u(l1))+44))
	k = *I(p.Add(a, v(u(l1))+148))
	if j != k {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if c == 0 {
			return base.B2i32(g == f)
		}
		return base.B2i32(g != f)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == 0 {
		return base.B2i32(e == d)
	}
	return base.B2i32(e != d)
}
func Fn32812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, g, h, j, k, e, f, l, c, d, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l2 <= b {
		goto a
	}
	if b < -1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j <= l2 {
		goto a
	}
	e = 1
	f = b + e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l + f*24
	d = l2 - f + e
c:
	if d == 0 {
		goto a
	}
	Fn32813(m, l5, c, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = c + 24
	d = d + -1
	goto c
a:
	return
b:
	return
}
func Fn32896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var O, e, P, Q, h, R, b, n, f, S, j, T, c, o, g, q i
	var r, s, U, V i
	var t, w, x, k, y, W, z, A, B, C, X, Y, Z, aa, E, F d
	var G, l, H, ab, J, K, L, N, ac, ad, ae, af d
	_ = U
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = Q + 24
	R = m.G0
	b = R - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	W = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(W, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_lt(X, Y) != 0 {
		f = n
		goto b
	}
	Z = *D(p.Add(a, v(u(l0))+16))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(Z, aa) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	S = *I(p.Add(a, u(e)))
	j = S + 24
	T = m.G0
	c = T - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	ab = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(ab, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	if base.F64_lt(ac, ad) != 0 {
		g = o
		goto d
	}
	ae = *D(p.Add(a, v(u(l1))+16))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 8)))
	if base.F64_gt(ae, af) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	U = Fn32895(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn32943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+24)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+40)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+104)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn32982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, c, n, d, o, e, f, g, q, h, k, r, s, l, t, y i
	var w i
	var z, A, C, D, E, F, G, H, K, L j
	x = m.G0
	c = x - 224
	m.G0 = c
	n = 56
	d = Fn32988(m, c+n)
	a = m.M
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	Fn32993(m, l2, d+8, l3, l4)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(o)
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(d))+56)) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+72)), 0, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, v(u(d))+80)) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = F
	e = c + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, u(l1)))
	if f|g != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		k = *I(p.Add(a, v(u(l1))+4))
		if h|k != 0 {
			if f|k != 0 {
				if h|g != 0 {
					if f != 0 {
						if g != 0 {
							if h != 0 {
								if k != 0 {
									s = -1
									Fn29609(m, e, l1, 105, s, s)
									a = m.M
								} else {
									Fn29615(m, e, l1)
									a = m.M
								}
							} else {
								Fn29614(m, e, l1)
								a = m.M
							}
						} else {
							Fn29613(m, e, l1, 65, -1, 0)
							a = m.M
						}
					} else {
						Fn29613(m, e, l1, 66, 0, -1)
						a = m.M
					}
				} else {
					Fn29612(m, e, l1, 97, -1, 1)
					a = m.M
				}
			} else {
				Fn29611(m, e, l1, 97, 1, -1)
				a = m.M
			}
		} else {
			r = 1
			Fn29610(m, e, l1, 116, r, r)
			a = m.M
		}
	} else {
		q = -1
		Fn29609(m, e, l1, 102, q, q)
		a = m.M
	}
	l = c + 56
	t = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = t
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l0))) = y
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = t
	w = 10841392
	*I(p.Add(a, v(u(l0))+8)) = w
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = L
	*I(p.Add(a, v(u(l0))+32)) = w
	base.MemoryCopy(m, l0+56, c+112, i(49))
	base.MemoryCopy(m, l0+112, c+168, i(49))
	base.MemoryCopy(m, l0+168, c+12, i(44))
	m.G0 = c + 224
	return
}
func Fn32983(m *base.Module, l0 int32) {
	a := m.M
	var l, w, d, c, n, k, e, o, x, q, r, y, s, z i
	var f, g, t, A, C, D, E j
	l = 0
	w = m.G0
	d = w - 224
	m.G0 = d
	c = d + 56
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = f
	*J(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, u(c))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = f
	*J(p.Add(a, v(u(c))+40)) = f
	n = 10841392
	*I(p.Add(a, v(u(c))+8)) = n
	*I(p.Add(a, v(u(c))+32)) = n
	k = l
	for {
		e = c + k
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = g
		t = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = t
		o = 56
		*J(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = g
		x = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 1))) = b(x)
		*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = t
		q = k + o
		if q != 112 {
			k = q
			continue
		}
		break
		break
	}
	base.MemoryFill(m, d+16, i(0), i(40))
	r = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r
	y = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l0))) = y
	A = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = r
	s = 10841392
	*I(p.Add(a, v(u(l0))+8)) = s
	D = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = E
	*I(p.Add(a, v(u(l0))+32)) = s
	base.MemoryCopy(m, l0+56, d+112, i(49))
	base.MemoryCopy(m, l0+112, d+168, i(49))
	z = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 2))) = h(z)
	base.MemoryCopy(m, l0+170, d+14, i(42))
	m.G0 = d + 224
	return
}
func Fn33403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn33465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var b, a, d, e, f, g i
	var h, k j
	b = l1
	a = l3
	for {
		if b == l2 {
			break
		}
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 10842776
		d = 8
		h = *J(p.Add(c, base.MemoryEA(m, v(u(b+d)), 0, 8)))
		*J(p.Add(c, base.MemoryEA(m, v(u(a+d)), 0, 8))) = h
		e = 16
		k = *J(p.Add(c, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		*J(p.Add(c, base.MemoryEA(m, v(u(a+e)), 0, 8))) = k
		*I(p.Add(c, u(a))) = 10841392
		f = 24
		base.MemoryCopy(m, a+f, b+f, i(52))
		g = 80
		b = b + g
		a = a + g
		continue
		break
	}
	return
}
func Fn33518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn33565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, q, g, r, s, c, t, h, w, d, j, x, y, z i
	var k, A, e, B, l, n, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 4 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
	} else {
		b = 0
		for {
			if b == 208 {
				break
			}
			f = l1 + 136 + b
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if q != 0 {
			} else {
				*I(p.Add(a, u(f))) = 2
			}
			b = b + 104
			continue
			break
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g < 1 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
		s = m.G0
		c = s - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = Fn31452(m, t, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		d = w
		for {
			if d == h+24 {
				break
			}
			j = *I(p.Add(a, v(u(l0))+8))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			k = y + z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(k)>>2)&1073741820)), 0, 4)))
			e = 0
			for {
				if e != 208 {
					l = A + k&15*248 + e
					n = l + 136
					C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					if C != 0 {
					} else {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(l+120)), 0, 4)))
						if D != r {
						} else {
							*I(p.Add(a, u(n))) = 2
						}
					}
					e = e + 104
					continue
				}
				break
				break
			}
			B = Fn31077(m, d)
			a = m.M
			d = B
			continue
			break
		}
		m.G0 = c + 16
	}
	return
}
func Fn33611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, j, k, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	c = base.B2i32(b != -1) & base.B2i32(b == h)
	j = *I(p.Add(a, v(u(l1))+44))
	k = *I(p.Add(a, v(u(l1))+148))
	if j != k {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if c == 0 {
			return base.B2i32(g == f)
		}
		return base.B2i32(g != f)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == 0 {
		return base.B2i32(e == d)
	}
	return base.B2i32(e != d)
}
func Fn33778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn33782(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var c i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = d
	*J(p.Add(a, v(u(l0))+16)) = d
	c = 0
	*B(p.Add(a, u(l0))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = c
	e = 0
	*J(p.Add(a, v(u(l0))+64)) = e
	*J(p.Add(a, v(u(l0))+56)) = -4616189618054758400
	*I(p.Add(a, v(u(l0))+52)) = -1
	*J(p.Add(a, v(u(l0))+44)) = -1
	*H(p.Add(a, v(u(l0))+40)) = h(c)
	*J(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+8)) = 10841392
	return l0
}
func Fn33822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var O, e, P, Q, h, R, b, n, f, S, j, T, c, o, g, q i
	var r, s, U, V i
	var t, w, x, k, y, W, z, A, B, C, X, Y, Z, aa, E, F d
	var G, l, H, ab, J, K, L, N, ac, ad, ae, af d
	_ = U
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = Q + 32
	R = m.G0
	b = R - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	W = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(W, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_lt(X, Y) != 0 {
		f = n
		goto b
	}
	Z = *D(p.Add(a, v(u(l0))+16))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(Z, aa) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	S = *I(p.Add(a, u(e)))
	j = S + 32
	T = m.G0
	c = T - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	ab = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(ab, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	if base.F64_lt(ac, ad) != 0 {
		g = o
		goto d
	}
	ae = *D(p.Add(a, v(u(l1))+16))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 8)))
	if base.F64_gt(ae, af) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	U = Fn33821(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn33860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = l1 * 24
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	c = e
	b = d
	for {
		if c != 0 {
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10843528
			*I(p.Add(a, u(b))) = 10843444
			*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
			c = c + -24
			b = b + 24
			continue
		}
		break
		break
	}
	*I(p.Add(a, v(u(l0))+4)) = d + e
	return
}
func Fn33863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = l1 * 24
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	c = e
	b = d
	for {
		if c == 0 {
			break
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10843528
		*I(p.Add(a, u(b))) = 10843444
		*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
		c = c + -24
		b = b + 24
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = d + e
	return
}
func Fn33985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn34022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, q, g, r, s, c, t, h, w, d, j, x, y, z i
	var k, A, e, B, l, n, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 4 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
	} else {
		b = 0
		for {
			if b == 208 {
				break
			}
			f = l1 + 136 + b
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if q != 0 {
			} else {
				*I(p.Add(a, u(f))) = 2
			}
			b = b + 104
			continue
			break
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g < 1 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
		s = m.G0
		c = s - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = Fn31452(m, t, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		d = w
		for {
			if d == h+24 {
				break
			}
			j = *I(p.Add(a, v(u(l0))+8))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			k = y + z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(k)>>2)&1073741820)), 0, 4)))
			e = 0
			for {
				if e != 208 {
					l = A + k&15*248 + e
					n = l + 136
					C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					if C != 0 {
					} else {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(l+120)), 0, 4)))
						if D != r {
						} else {
							*I(p.Add(a, u(n))) = 2
						}
					}
					e = e + 104
					continue
				}
				break
				break
			}
			B = Fn31077(m, d)
			a = m.M
			d = B
			continue
			break
		}
		m.G0 = c + 16
	}
	return
}
func Fn34035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, j, k, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	c = base.B2i32(b != -1) & base.B2i32(b == h)
	j = *I(p.Add(a, v(u(l1))+44))
	k = *I(p.Add(a, v(u(l1))+148))
	if j != k {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if c == 0 {
			return base.B2i32(g == f)
		}
		return base.B2i32(g != f)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == 0 {
		return base.B2i32(e == d)
	}
	return base.B2i32(e != d)
}
func Fn34160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	d = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	*I(p.Add(a, u(b))) = 10841392
	c = b + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -24
a:
	f = Fn34161(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn34510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn34546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, q, g, r, s, c, t, h, w, d, j, x, y, z i
	var k, A, e, B, l, n, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 4 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
	} else {
		b = 0
		for {
			if b == 208 {
				break
			}
			f = l1 + 136 + b
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if q != 0 {
			} else {
				*I(p.Add(a, u(f))) = 2
			}
			b = b + 104
			continue
			break
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g < 1 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
		s = m.G0
		c = s - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = Fn31452(m, t, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		d = w
		for {
			if d == h+24 {
				break
			}
			j = *I(p.Add(a, v(u(l0))+8))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			k = y + z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(k)>>2)&1073741820)), 0, 4)))
			e = 0
			for {
				if e != 208 {
					l = A + k&15*248 + e
					n = l + 136
					C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					if C != 0 {
					} else {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(l+120)), 0, 4)))
						if D != r {
						} else {
							*I(p.Add(a, u(n))) = 2
						}
					}
					e = e + 104
					continue
				}
				break
				break
			}
			B = Fn31077(m, d)
			a = m.M
			d = B
			continue
			break
		}
		m.G0 = c + 16
	}
	return
}
func Fn34559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, j, k, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	c = base.B2i32(b != -1) & base.B2i32(b == h)
	j = *I(p.Add(a, v(u(l1))+44))
	k = *I(p.Add(a, v(u(l1))+148))
	if j != k {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if c == 0 {
			return base.B2i32(g == f)
		}
		return base.B2i32(g != f)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == 0 {
		return base.B2i32(e == d)
	}
	return base.B2i32(e != d)
}
func Fn34656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, d, b, e, c, o, q, r, s, C, D, k, t, w i
	var x, y, z, E, F, l, A, B, f, g i
	h = l0 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	f = h
	g = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	d = h
	e = n
	j = d
	b = e
b:
	c = b + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == q {
		goto f
	}
	k = base.B2i32(o < q)
c:
	if k == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t != 0 {
		d = b
		e = t
		j = d
		b = e
		goto b
	}
	f = b
	g = b
	goto a
h:
	f = b
	g = A
	goto a
g:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(l2)))
	if w == x {
		goto i
	}
	l = base.B2i32(w < x)
d:
	if l == 0 {
		f = b
		g = j
		goto a
	}
	A = b + 4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B != 0 {
		d = A
		e = B
		j = d
		b = e
		goto b
	}
	goto h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != s {
		k = base.B2i32(r < s)
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.B2i32(C < D)
	goto c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y != z {
		l = base.B2i32(y < z)
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = base.B2i32(E < F)
	goto d
}
func Fn34691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, q, g, r, s, c, t, h, w, d, j, x, y, z i
	var k, A, e, B, l, n, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 4 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 2
	} else {
		b = 0
		for {
			if b == 208 {
				break
			}
			f = l1 + 136 + b
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if q != 0 {
			} else {
				*I(p.Add(a, u(f))) = 2
			}
			b = b + 104
			continue
			break
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g < 1 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
		s = m.G0
		c = s - 16
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = Fn31452(m, t, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		d = w
		for {
			if d == h+24 {
				break
			}
			j = *I(p.Add(a, v(u(l0))+8))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			k = y + z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(k)>>2)&1073741820)), 0, 4)))
			e = 0
			for {
				if e != 208 {
					l = A + k&15*248 + e
					n = l + 136
					C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					if C != 0 {
					} else {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(l+120)), 0, 4)))
						if D != r {
						} else {
							*I(p.Add(a, u(n))) = 2
						}
					}
					e = e + 104
					continue
				}
				break
				break
			}
			B = Fn31077(m, d)
			a = m.M
			d = B
			continue
			break
		}
		m.G0 = c + 16
	}
	return
}
func Fn34704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, j, k, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	c = base.B2i32(b != -1) & base.B2i32(b == h)
	j = *I(p.Add(a, v(u(l1))+44))
	k = *I(p.Add(a, v(u(l1))+148))
	if j != k {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if c == 0 {
			return base.B2i32(g == f)
		}
		return base.B2i32(g != f)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == 0 {
		return base.B2i32(e == d)
	}
	return base.B2i32(e != d)
}
func Fn34726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	d = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	*I(p.Add(a, u(b))) = 10841320
	c = b + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -24
a:
	f = Fn35079(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn34728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	d = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	*I(p.Add(a, u(b))) = 10841320
	c = b + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -24
a:
	f = Fn35080(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn34732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	d = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	*I(p.Add(a, u(b))) = 10841392
	c = b + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -24
a:
	f = Fn35081(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn34734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	d = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	*I(p.Add(a, u(b))) = 10841392
	c = b + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -24
a:
	f = Fn35082(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn35152(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, d, k i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = e + -56
b:
	if b+56 == c {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = b + -56
	goto b
a:
	return l0
c:
	*I(p.Add(a, v(u(l0))+4)) = c
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, d, k-d)
	a = m.M
	goto a
d:
	return 0
}
func Fn35156(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, d, k i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = e + -56
b:
	if b+56 == c {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = b + -56
	goto b
a:
	return l0
c:
	*I(p.Add(a, v(u(l0))+4)) = c
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, d, k-d)
	a = m.M
	goto a
d:
	return 0
}
func Fn35234(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		A = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
		return base.F64_ge(x, z) & base.F64_le(y, A)
	}
a:
	return 0
}
func Fn35236(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		A = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
		return base.F64_ge(x, z) & base.F64_le(y, A)
	}
a:
	return 0
}
func Fn35418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn35812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn36600(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var c, e, s, f, t, w i
	var x, g d
	var a, h, k, l, n, o, q, r j
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = c + 8
	s = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(s) < u(e) {
		goto b
	}
	if l1 != 1 {
		goto c
	}
	x = *D(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
	g = x
d:
	*I(p.Add(b, u(l0))) = e
	return g
b:
	f = Fn9036(m, 4)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	q = 4278190080
	r = 8
	g = base.F64_reinterpret_i64(a<<(uint(h)%64) | a&k<<(uint(l)%64) | (a&n<<(uint(o)%64) | a&q<<(uint(r)%64)) | (j(v(a)>>(uint(r)%64))&q | j(v(a)>>(uint(o)%64))&n | (j(v(a)>>(uint(l)%64))&k | j(v(a)>>(uint(h)%64)))))
	goto d
a:
	return d(0)
}
func Fn36607(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var c, e, s, f, t, w i
	var x, g d
	var a, h, k, l, n, o, q, r j
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = c + 8
	s = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(s) < u(e) {
		goto b
	}
	if l1 != 1 {
		goto c
	}
	x = *D(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
	g = x
d:
	*I(p.Add(b, u(l0))) = e
	return g
b:
	f = Fn9036(m, 4)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	q = 4278190080
	r = 8
	g = base.F64_reinterpret_i64(a<<(uint(h)%64) | a&k<<(uint(l)%64) | (a&n<<(uint(o)%64) | a&q<<(uint(r)%64)) | (j(v(a)>>(uint(r)%64))&q | j(v(a)>>(uint(o)%64))&n | (j(v(a)>>(uint(l)%64))&k | j(v(a)>>(uint(h)%64)))))
	goto d
a:
	return d(0)
}
func Fn36633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, j, k, e, l, n, o, q, r i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(c)
	d = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = d + c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4))) = j
	e = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = e + 4
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = o
		r = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = r + 4
		return 0
	}
a:
	return 0
}
func Fn37057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, n, o, q, r, s, af, t, w, x, y, z, ag, A, B, C i
	var E, F, ah, G, H, K, L, N, ai i
	var O, aj, b, ak, c, P, al, Q, am, R, S, an, e, ao, f, T d
	var ap, U, aq, V, W, ar, g, as, h, X, at, Y, au, Z, aa, av d
	var k, aw, l, ab, ax, ac, ay, ad d
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO j
	Fn37056(m, l0, l1, l2, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	O = d(0)
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	*J(p.Add(a, v(u(l4))+16)) = az | 2199023255552
	n = *I(p.Add(a, v(u(l4))+8))
	if n == 0 {
		b = O
		goto c
	}
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	b = aj
c:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l3))+16)) = aA | 2199023255552
	o = *I(p.Add(a, v(u(l3))+8))
	if o == 0 {
		c = O
		goto d
	}
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	c = ak
d:
	if base.F64_ne(b, c) != 0 {
		goto e
	}
	aB = *J(p.Add(a, v(u(l4))+16))
	*J(p.Add(a, v(u(l4))+16)) = aB | 2199023255552
	P = d(0)
	q = *I(p.Add(a, v(u(l4))+8))
	if q == 0 {
		Q = P
		goto f
	}
	al = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	Q = al
f:
	aC = *J(p.Add(a, v(u(l3))+16))
	*J(p.Add(a, v(u(l3))+16)) = aC | 2199023255552
	r = *I(p.Add(a, v(u(l3))+8))
	if r == 0 {
		R = P
		goto g
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	R = am
g:
	s = base.F64_lt(Q, R)
h:
	if s == 0 {
		goto b
	}
	Fn37046(m, l3, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	S = d(0)
	aD = *J(p.Add(a, v(u(l3))+16))
	*J(p.Add(a, v(u(l3))+16)) = aD | 2199023255552
	t = *I(p.Add(a, v(u(l3))+8))
	if t == 0 {
		e = S
		goto i
	}
	an = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	e = an
i:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l2))+16)) = aE | 2199023255552
	w = *I(p.Add(a, v(u(l2))+8))
	if w == 0 {
		f = S
		goto j
	}
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	f = ao
j:
	if base.F64_ne(e, f) != 0 {
		goto k
	}
	aF = *J(p.Add(a, v(u(l3))+16))
	*J(p.Add(a, v(u(l3))+16)) = aF | 2199023255552
	T = d(0)
	x = *I(p.Add(a, v(u(l3))+8))
	if x == 0 {
		U = T
		goto l
	}
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	U = ap
l:
	aG = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = aG | 2199023255552
	y = *I(p.Add(a, v(u(l2))+8))
	if y == 0 {
		V = T
		goto m
	}
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	V = aq
m:
	z = base.F64_lt(U, V)
n:
	if z == 0 {
		goto b
	}
	Fn37046(m, l2, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	W = d(0)
	aH = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = aH | 2199023255552
	A = *I(p.Add(a, v(u(l2))+8))
	if A == 0 {
		g = W
		goto o
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	g = ar
o:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = aI | 2199023255552
	B = *I(p.Add(a, v(u(l1))+8))
	if B == 0 {
		h = W
		goto p
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	h = as
p:
	if base.F64_ne(g, h) != 0 {
		goto q
	}
	aJ = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = aJ | 2199023255552
	X = d(0)
	C = *I(p.Add(a, v(u(l2))+8))
	if C == 0 {
		Y = X
		goto r
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	Y = at
r:
	aK = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aK | 2199023255552
	E = *I(p.Add(a, v(u(l1))+8))
	if E == 0 {
		Z = X
		goto s
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	Z = au
s:
	F = base.F64_lt(Y, Z)
t:
	if F == 0 {
		goto b
	}
	Fn37046(m, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aa = d(0)
	aL = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aL | 2199023255552
	G = *I(p.Add(a, v(u(l1))+8))
	if G == 0 {
		k = aa
		goto u
	}
	av = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	k = av
u:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aM | 2199023255552
	H = *I(p.Add(a, v(u(l0))+8))
	if H == 0 {
		l = aa
		goto v
	}
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	l = aw
v:
	if base.F64_ne(k, l) != 0 {
		goto w
	}
	aN = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aN | 2199023255552
	ab = d(0)
	K = *I(p.Add(a, v(u(l1))+8))
	if K == 0 {
		ac = ab
		goto x
	}
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ac = ax
x:
	aO = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = aO | 2199023255552
	L = *I(p.Add(a, v(u(l0))+8))
	if L == 0 {
		ad = ab
		goto y
	}
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ad = ay
y:
	N = base.F64_lt(ac, ad)
z:
	if N == 0 {
		goto b
	}
	Fn37046(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	return
a:
	return
e:
	s = base.F64_lt(b, c)
	goto h
k:
	z = base.F64_lt(e, f)
	goto n
q:
	F = base.F64_lt(g, h)
	goto t
w:
	N = base.F64_lt(k, l)
	goto z
}
func Fn37147(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a i
	var e, f j
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a = d
b:
	if a == c {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8)))
	if 9218868437227405311 < e&9223372036854775807 {
		goto a
	}
	f = *J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8)))
	if f&9223372036854775807 <= 9218868437227405311 {
		a = a + 24
		goto b
	}
a:
	return base.B2i32(a != c)
}
func Fn37368(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a i
	var e, f j
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a = d
b:
	if a == c {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8)))
	if 9218868437227405311 < e&9223372036854775807 {
		goto a
	}
	f = *J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8)))
	if f&9223372036854775807 <= 9218868437227405311 {
		a = a + 24
		goto b
	}
a:
	return base.B2i32(a != c)
}
func Fn37517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n i
	var o j
	c = m.G0
	b = Fn9012(m, 20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844076
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	Fn37526(m, l1, b, l0+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return b
a:
	return 0
b:
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn38098(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn38224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn38231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, H, J, f, h, K i
	var L, N, O, P, Q, R, S, T, U, g, y, j, k, z, V, A i
	var B, W, e, X, Y, C, Z, aa, ab, E i
	var ac, ad, ae, af, F, G d
	l = 36
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto c
	}
	f = base.B2i32(n < o)
a:
	if f != 0 {
		return 1
	}
	h = 0
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, u(c)))
	if K != L {
		g = h
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if N != O {
		g = h
		goto b
	}
	P = *I(p.Add(a, v(u(b))+8))
	Q = *I(p.Add(a, v(u(c))+8))
	if P != Q {
		g = h
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if R != S {
		g = h
		goto b
	}
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, v(u(c))+4))
	g = base.B2i32(T == U)
b:
	if g != 0 {
		goto d
	}
	return 0
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if q != r {
		f = base.B2i32(q < r)
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s != t {
		f = base.B2i32(s < t)
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w != x {
		f = base.B2i32(w < x)
		goto a
	}
	H = *I(p.Add(a, v(u(b))+12))
	J = *I(p.Add(a, v(u(c))+12))
	f = base.B2i32(H < J)
	goto a
d:
	y = 56
	j = l0 + y
	k = l1 + y
	z = 0
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ac, ad)), d(50)) == z {
		A = z
		goto e
	}
	V = Fn29690(m, j, k)
	a = m.M
	A = V
e:
	if A == 0 {
		goto f
	}
	B = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(e))) = af
	X = Fn29370(m, e+8, e)
	a = m.M
	if X == B {
		C = B
		goto g
	}
	Y = Fn29652(m, l0, l1)
	a = m.M
	C = Y
g:
	m.G0 = e + 16
	if C != 0 {
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		return base.B2i32(Z < aa)
	}
f:
	F = *D(p.Add(a, v(u(j))+16))
	G = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(F, G)), d(50)) == 0 {
		goto h
	}
	ab = Fn29607(m, j, k)
	a = m.M
	E = ab
i:
	return E
h:
	E = base.F64_lt(F, G)
	goto i
}
func Fn38406(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn38540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn38544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, H, J, e, h, K i
	var L, N, O, P, Q, R, S, T, U, f, y, j, k, z, V, A i
	var W, B, g, C, X, Y, Z, aa, E i
	var ab, ac, F, G d
	l = 36
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto c
	}
	e = base.B2i32(n < o)
a:
	if e != 0 {
		return 1
	}
	h = 0
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, u(c)))
	if K != L {
		f = h
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if N != O {
		f = h
		goto b
	}
	P = *I(p.Add(a, v(u(b))+8))
	Q = *I(p.Add(a, v(u(c))+8))
	if P != Q {
		f = h
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if R != S {
		f = h
		goto b
	}
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, v(u(c))+4))
	f = base.B2i32(T == U)
b:
	if f != 0 {
		goto d
	}
	return 0
c:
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
	H = *I(p.Add(a, v(u(b))+12))
	J = *I(p.Add(a, v(u(c))+12))
	e = base.B2i32(H < J)
	goto a
d:
	y = 56
	j = l0 + y
	k = l1 + y
	z = 0
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ab, ac)), d(50)) == z {
		A = z
		goto e
	}
	V = Fn29690(m, j, k)
	a = m.M
	A = V
e:
	if A == 0 {
		goto f
	}
	W = m.G0
	B = 32
	g = W - B
	m.G0 = g
	C = g + 16
	Fn29877(m, l0, C)
	a = m.M
	Fn29877(m, l1, g)
	a = m.M
	X = Fn29840(m, C, g)
	a = m.M
	m.G0 = g + B
	if X != 0 {
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		return base.B2i32(Y < Z)
	}
f:
	F = *D(p.Add(a, v(u(j))+16))
	G = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(F, G)), d(50)) == 0 {
		goto g
	}
	aa = Fn29607(m, j, k)
	a = m.M
	E = aa
h:
	return E
g:
	E = base.F64_lt(F, G)
	goto h
}
func Fn38693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn38806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn38851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	_ = t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = Fn38858(m, b, l2)
	a = m.M
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l2))+12))
	e = Fn38859(m, d, l2)
	a = m.M
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+12))
	g = Fn38860(m, f, l2)
	a = m.M
	if g == 0 {
		goto e
	}
b:
	h = Fn38856(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l2))+9)))
	if k&1 != 0 {
		goto a
	}
e:
	l = *I(p.Add(a, v(u(l2))+12))
	n = Fn38858(m, l, l2)
	a = m.M
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l2))+12))
	q = Fn38859(m, o, l2)
	a = m.M
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l2))+12))
	s = Fn38860(m, r, l2)
	a = m.M
	if s == 0 {
		goto a
	}
d:
	t = Fn38857(m, l1, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	return
c:
	return
}
func Fn38852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	_ = t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = Fn38858(m, b, l2)
	a = m.M
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l2))+12))
	e = Fn38859(m, d, l2)
	a = m.M
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+12))
	g = Fn38860(m, f, l2)
	a = m.M
	if g == 0 {
		goto e
	}
b:
	h = Fn38857(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l2))+9)))
	if k&1 != 0 {
		goto a
	}
e:
	l = *I(p.Add(a, v(u(l2))+12))
	n = Fn38858(m, l, l2)
	a = m.M
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l2))+12))
	q = Fn38859(m, o, l2)
	a = m.M
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l2))+12))
	s = Fn38860(m, r, l2)
	a = m.M
	if s == 0 {
		goto a
	}
d:
	t = Fn38856(m, l1, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	return
c:
	return
}
func Fn38936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn39056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(c+-1) < 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 1 < u(e+-1) {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = f
c:
	g = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(g)
	if c != 3 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		d = 4
		goto a
	default:
	}
f:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto f
e:
	d = 1
	goto a
}
func Fn39115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	_ = t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = Fn38858(m, b, l2)
	a = m.M
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l2))+12))
	e = Fn38859(m, d, l2)
	a = m.M
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+12))
	g = Fn38860(m, f, l2)
	a = m.M
	if g == 0 {
		goto e
	}
b:
	h = Fn39117(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l2))+9)))
	if k&1 != 0 {
		goto a
	}
e:
	l = *I(p.Add(a, v(u(l2))+12))
	n = Fn38858(m, l, l2)
	a = m.M
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l2))+12))
	q = Fn38859(m, o, l2)
	a = m.M
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l2))+12))
	s = Fn38860(m, r, l2)
	a = m.M
	if s == 0 {
		goto a
	}
d:
	t = Fn39118(m, l1, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	return
c:
	return
}
func Fn39116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	_ = t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = Fn38858(m, b, l2)
	a = m.M
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l2))+12))
	e = Fn38859(m, d, l2)
	a = m.M
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+12))
	g = Fn38860(m, f, l2)
	a = m.M
	if g == 0 {
		goto e
	}
b:
	h = Fn39118(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l2))+9)))
	if k&1 != 0 {
		goto a
	}
e:
	l = *I(p.Add(a, v(u(l2))+12))
	n = Fn38858(m, l, l2)
	a = m.M
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l2))+12))
	q = Fn38859(m, o, l2)
	a = m.M
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l2))+12))
	s = Fn38860(m, r, l2)
	a = m.M
	if s == 0 {
		goto a
	}
d:
	t = Fn39117(m, l1, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	return
c:
	return
}
func Fn39644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var O, e, P, Q, h, R, b, n, f, S, j, T, c, o, g, q i
	var r, s, U, V i
	var t, w, x, k, y, W, z, A, B, C, X, Y, Z, aa, E, F d
	var G, l, H, ab, J, K, L, N, ac, ad, ae, af d
	_ = U
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = Q + 24
	R = m.G0
	b = R - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	W = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(W, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(X, Y) != 0 {
		f = n
		goto b
	}
	Z = *D(p.Add(a, v(u(l0))+8))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(Z, aa) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	S = *I(p.Add(a, u(e)))
	j = S + 24
	T = m.G0
	c = T - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	ab = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(ab, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	if base.F64_lt(ac, ad) != 0 {
		g = o
		goto d
	}
	ae = *D(p.Add(a, v(u(l1))+8))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8)))
	if base.F64_gt(ae, af) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	U = Fn29965(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn39874(m *base.Module, l0 int32) {
	a := m.M
	var e, c, d, h, b, f, g, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = e + 1
	*I(p.Add(a, v(u(l0))+12)) = c
	d = *I(p.Add(a, v(u(l0))+8))
	if e < -1 {
		goto a
	}
	if !(d <= c) {
		h = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = h + 20
		return
	}
a:
	b = c
b:
	if !(-1 < b) {
		f = b + d
		*I(p.Add(a, v(u(l0))+12)) = f
		b = f
		goto b
	}
	g = base.I32_rem_s(b, d)
	*I(p.Add(a, v(u(l0))+12)) = g
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j + g*20
	return
}
func Fn39909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, c, q, r, f, g, b, s, h, j, e, k, l, n, t, w i
	var x, y, z, A, B, C, E, F, G, H, J, K, L, N, O, P d
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = r + 24
	g = 1
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(x, y) != 0 {
		b = g
		goto a
	}
	z = *D(p.Add(a, v(u(l0))+8))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(z, A) != 0 {
		b = g
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	C = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(B, C) != 0 {
		b = g
		goto a
	}
	E = *D(p.Add(a, v(u(l0))+16))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(E, F) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	s = *I(p.Add(a, u(c)))
	h = s + 24
	j = 1
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(G, H) != 0 {
		e = j
		goto b
	}
	J = *D(p.Add(a, v(u(l1))+8))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	if base.F64_gt(J, K) != 0 {
		e = j
		goto b
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	N = *D(p.Add(a, v(u(h))+16))
	if base.F64_lt(L, N) != 0 {
		e = j
		goto b
	}
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(O, P) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	t = Fn30840(m, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn39939(m *base.Module, l0 int32, l1 int32) {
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
func Fn39941(m *base.Module, l0 int32, l1 int32) {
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
func Fn39950(m *base.Module, l0 int32, l1 int32) {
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
func Fn39961(m *base.Module, l0 int32, l1 int32) {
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
func Fn40003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, c, q, r, f, g, b, s, h, j, e, k, l, n, t, w i
	var x, y, z, A, B, C, E, F, G, H, J, K, L, N, O, P d
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = r + 32
	g = 1
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(x, y) != 0 {
		b = g
		goto a
	}
	z = *D(p.Add(a, v(u(l0))+8))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(z, A) != 0 {
		b = g
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	C = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(B, C) != 0 {
		b = g
		goto a
	}
	E = *D(p.Add(a, v(u(l0))+16))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(E, F) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	s = *I(p.Add(a, u(c)))
	h = s + 32
	j = 1
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(G, H) != 0 {
		e = j
		goto b
	}
	J = *D(p.Add(a, v(u(l1))+8))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	if base.F64_gt(J, K) != 0 {
		e = j
		goto b
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	N = *D(p.Add(a, v(u(h))+16))
	if base.F64_lt(L, N) != 0 {
		e = j
		goto b
	}
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(O, P) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	t = Fn31850(m, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn40016(m *base.Module, l0 int32, l1 int32) {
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
func Fn40018(m *base.Module, l0 int32, l1 int32) {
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
func Fn40068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, c, q, r, f, g, b, s, h, j, e, k, l, n, t i
	var w, x, y, z, A, B, C, E, F, G, H, J, K, L, N, O d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = r + 16
	g = 1
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(w, x) != 0 {
		b = g
		goto a
	}
	y = *D(p.Add(a, v(u(l0))+8))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(y, z) != 0 {
		b = g
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	B = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(A, B) != 0 {
		b = g
		goto a
	}
	C = *D(p.Add(a, v(u(l0))+16))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(C, E) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	s = *I(p.Add(a, u(c)))
	h = s + 16
	j = 1
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(F, G) != 0 {
		e = j
		goto b
	}
	H = *D(p.Add(a, v(u(l1))+8))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	if base.F64_gt(H, J) != 0 {
		e = j
		goto b
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	L = *D(p.Add(a, v(u(h))+16))
	if base.F64_lt(K, L) != 0 {
		e = j
		goto b
	}
	N = *D(p.Add(a, v(u(l1))+16))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(N, O) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	Fn40056(m, n, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn40116(m *base.Module, l0 int32) {
	a := m.M
	var e, c, d, h, b, f, g, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = e + 1
	*I(p.Add(a, v(u(l0))+12)) = c
	d = *I(p.Add(a, v(u(l0))+8))
	if e < -1 {
		goto a
	}
	if !(d <= c) {
		h = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = h + 20
		return
	}
a:
	b = c
b:
	if !(-1 < b) {
		f = b + d
		*I(p.Add(a, v(u(l0))+12)) = f
		b = f
		goto b
	}
	g = base.I32_rem_s(b, d)
	*I(p.Add(a, v(u(l0))+12)) = g
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j + g*20
	return
}
func Fn40163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, e, P, Q, h, R, b, n, f, S, j, T, c, o, g, q i
	var r, s, U, V i
	var t, w, x, k, y, W, z, A, B, C, X, Y, Z, aa, E, F d
	var G, l, H, ab, J, K, L, N, ac, ad, ae, af d
	_ = U
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = Q + 24
	R = m.G0
	b = R - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	W = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(W, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_lt(X, Y) != 0 {
		f = n
		goto b
	}
	Z = *D(p.Add(a, v(u(l0))+16))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(Z, aa) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	S = *I(p.Add(a, u(e)))
	j = S + 24
	T = m.G0
	c = T - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	ab = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(ab, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	if base.F64_lt(ac, ad) != 0 {
		g = o
		goto d
	}
	ae = *D(p.Add(a, v(u(l1))+16))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 8)))
	if base.F64_gt(ae, af) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	U = Fn32895(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn40190(m *base.Module, l0 int32, l1 int32) {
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
	Fn40164(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn40192(m *base.Module, l0 int32, l1 int32) {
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
	Fn40164(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn40201(m *base.Module, l0 int32, l1 int32) {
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
	Fn40215(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn40213(m *base.Module, l0 int32, l1 int32) {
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
	Fn40215(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn40260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, e, P, Q, h, R, b, n, f, S, j, T, c, o, g, q i
	var r, s, U, V i
	var t, w, x, k, y, W, z, A, B, C, X, Y, Z, aa, E, F d
	var G, l, H, ab, J, K, L, N, ac, ad, ae, af d
	_ = U
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = Q + 32
	R = m.G0
	b = R - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	W = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(W, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_lt(X, Y) != 0 {
		f = n
		goto b
	}
	Z = *D(p.Add(a, v(u(l0))+16))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(Z, aa) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	S = *I(p.Add(a, u(e)))
	j = S + 32
	T = m.G0
	c = T - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	ab = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(ab, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	if base.F64_lt(ac, ad) != 0 {
		g = o
		goto d
	}
	ae = *D(p.Add(a, v(u(l1))+16))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 8)))
	if base.F64_gt(ae, af) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	U = Fn33821(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn40273(m *base.Module, l0 int32, l1 int32) {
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
	Fn40261(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn40275(m *base.Module, l0 int32, l1 int32) {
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
	Fn40261(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn40580(m *base.Module, l0 int32, l1 int32) {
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
	Fn40587(m, l0, l1, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn40588(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn40592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, c, q, r, f, g, b, s, h, j, e, k, l, n, t, w i
	var x, y, z, A, B, C, E, F, G, H, J, K, L, N, O, P d
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = r + 24
	g = 1
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(x, y) != 0 {
		b = g
		goto a
	}
	z = *D(p.Add(a, u(l0)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(z, A) != 0 {
		b = g
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	C = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(B, C) != 0 {
		b = g
		goto a
	}
	E = *D(p.Add(a, v(u(l0))+8))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(E, F) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	s = *I(p.Add(a, u(c)))
	h = s + 24
	j = 1
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if base.F64_lt(G, H) != 0 {
		e = j
		goto b
	}
	J = *D(p.Add(a, u(l1)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_gt(J, K) != 0 {
		e = j
		goto b
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	N = *D(p.Add(a, v(u(h))+8))
	if base.F64_lt(L, N) != 0 {
		e = j
		goto b
	}
	O = *D(p.Add(a, v(u(l1))+8))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(O, P) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	t = Fn29478(m, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn40654(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, g, h, j i
	_, _ = e, g
	c = l0 + 8
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b>>31 != b {
		goto b
	}
	if b < 0 {
		goto c
	}
	e = Fn40647(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
b:
	if -1 < b {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9018(m, j, 368)
	a = m.M
d:
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto e
	}
	g = Fn40647(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
e:
	Fn9018(m, d, 224)
	a = m.M
	return
a:
	return
}
func Fn40656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, c, f, g, h i
	var k, l, n, o j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = 8
	e = b + d
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = c + d
	l = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = o
	*J(p.Add(a, u(c))) = n
	*J(p.Add(a, u(f))) = k
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, v(u(c))+16)) = g
	return
}
func Fn40769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, h, c, o, q, j, e, r, k, l i
	var b, f, g d
	n = m.G0
	h = 16
	c = n - h
	m.G0 = c
	o = Fn29441(m, l0, l1, c+15)
	a = m.M
	m.G0 = c + h
	if o != 0 {
		return 1
	}
	q = m.G0
	j = 16
	e = q - j
	m.G0 = e
	r = Fn29441(m, l0, l2, e+15)
	a = m.M
	m.G0 = e + j
	if r != 0 {
		return 3
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(f, g) == 0 {
		goto b
	}
	if base.F64_lt(b, f) != 0 {
		goto a
	}
	if base.F64_gt(b, g) != 0 {
		goto c
	}
	k = 2
d:
	return k
a:
	return 0
b:
	if base.F64_gt(b, f) != 0 {
		goto a
	}
	if base.F64_lt(b, g) != 0 {
		goto e
	}
	l = 2
f:
	return l
c:
	k = 4
	goto d
e:
	l = 4
	goto f
}
func Fn40839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, g, o, h, c, f, k, q, e, l, r i
	var s, t, w, x, y, z, A, B, C, E, F, G d
	var H, I j
	n = m.G0
	b = n - 48
	m.G0 = b
	g = b + 32
	o = m.G0
	h = 16
	c = o - h
	m.G0 = c
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(c))) = t
	Fn29842(m, c+8, c)
	a = m.M
	w = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = w
	x = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = x
	m.G0 = c + h
	f = 16
	k = b + f
	q = m.G0
	e = q - f
	m.G0 = e
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(e))) = z
	Fn29842(m, e+8, e)
	a = m.M
	A = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = A
	B = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = B
	m.G0 = e + f
	l = 8
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = H
	I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = I
	C = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	F = *D(p.Add(a, v(u(b))+16))
	G = *D(p.Add(a, v(u(b))+24))
	Fn40801(m, C, E, F, G, l3, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn40841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, e, P, Q, h, R, b, n, f, S, j, T, c, o, g, q i
	var r, s, U, V i
	var t, w, x, k, y, W, z, A, B, C, X, Y, Z, aa, E, F d
	var G, l, H, ab, J, K, L, N, ac, ad, ae, af d
	_ = U
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = Q + 24
	R = m.G0
	b = R - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	W = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(W, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(X, Y) != 0 {
		f = n
		goto b
	}
	Z = *D(p.Add(a, v(u(l0))+8))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(Z, aa) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	S = *I(p.Add(a, u(e)))
	j = S + 24
	T = m.G0
	c = T - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	ab = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(ab, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	if base.F64_lt(ac, ad) != 0 {
		g = o
		goto d
	}
	ae = *D(p.Add(a, v(u(l1))+8))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8)))
	if base.F64_gt(ae, af) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	U = Fn29965(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn40906(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, g, h, j i
	_, _ = e, g
	c = l0 + 8
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b>>31 != b {
		goto b
	}
	if b < 0 {
		goto c
	}
	e = Fn40899(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
b:
	if -1 < b {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9018(m, j, 368)
	a = m.M
d:
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto e
	}
	g = Fn40899(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
e:
	Fn9018(m, d, 224)
	a = m.M
	return
a:
	return
}
func Fn40910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, c, f, g, h i
	var k, l, n, o j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = 8
	e = b + d
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = c + d
	l = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = o
	*J(p.Add(a, u(c))) = n
	*J(p.Add(a, u(f))) = k
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, v(u(c))+16)) = g
	return
}
func Fn40979(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, g, h, j i
	_, _ = e, g
	c = l0 + 8
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b>>31 != b {
		goto b
	}
	if b < 0 {
		goto c
	}
	e = Fn40899(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
b:
	if -1 < b {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9018(m, j, 368)
	a = m.M
d:
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto e
	}
	g = Fn40899(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
e:
	Fn9018(m, d, 224)
	a = m.M
	return
a:
	return
}
func Fn41216(m *base.Module, l0 int32, l1 int32) {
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
func Fn41220(m *base.Module, l0 int32, l1 int32) {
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
func Fn41280(m *base.Module, l0 int32, l1 int32) {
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
func Fn41285(m *base.Module, l0 int32, l1 int32) {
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
func Fn41310(m *base.Module, l0 int32, l1 int32) {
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
func Fn41314(m *base.Module, l0 int32, l1 int32) {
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
func Fn41362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, g, h, j, k, e, f, l, c, d, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l2 <= b {
		goto a
	}
	if b < -1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j <= l2 {
		goto a
	}
	e = 1
	f = b + e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l + f*24
	d = l2 - f + e
c:
	if d == 0 {
		goto a
	}
	Fn41363(m, l3, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = c + 24
	d = d + -1
	goto c
a:
	return
b:
	return
}
func Fn41364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, e, P, Q, h, R, b, n, f, S, j, T, c, o, g, q i
	var r, s, U, V i
	var t, w, x, k, y, W, z, A, B, C, X, Y, Z, aa, E, F d
	var G, l, H, ab, J, K, L, N, ac, ad, ae, af d
	_ = U
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = Q + 24
	R = m.G0
	b = R - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	W = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(W, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_lt(X, Y) != 0 {
		f = n
		goto b
	}
	Z = *D(p.Add(a, v(u(l0))+16))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	if base.F64_gt(Z, aa) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	S = *I(p.Add(a, u(e)))
	j = S + 24
	T = m.G0
	c = T - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	ab = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(ab, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	if base.F64_lt(ac, ad) != 0 {
		g = o
		goto d
	}
	ae = *D(p.Add(a, v(u(l1))+16))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 8)))
	if base.F64_gt(ae, af) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	U = Fn32895(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn41365(m *base.Module, l0 int32, l1 int32) {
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
	Fn41366(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn41382(m *base.Module, l0 int32, l1 int32) {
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
	Fn41366(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn41423(m *base.Module, l0 int32, l1 int32) {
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
	Fn41430(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn41428(m *base.Module, l0 int32, l1 int32) {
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
	Fn41430(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn41488(m *base.Module, l0 int32, l1 int32) {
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
	Fn41496(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn41494(m *base.Module, l0 int32, l1 int32) {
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
	Fn41496(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn41524(m *base.Module, l0 int32, l1 int32) {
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
	Fn41531(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn41529(m *base.Module, l0 int32, l1 int32) {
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
	Fn41531(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn41599(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, d, k i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = e + -44
b:
	if b+44 == c {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = b + -44
	goto b
a:
	return l0
c:
	*I(p.Add(a, v(u(l0))+4)) = c
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, d, k-d)
	a = m.M
	goto a
d:
	return 0
}
func Fn41609(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, d, k i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = e + -44
b:
	if b+44 == c {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = b + -44
	goto b
a:
	return l0
c:
	*I(p.Add(a, v(u(l0))+4)) = c
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, d, k-d)
	a = m.M
	goto a
d:
	return 0
}
func Fn41914(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, l, e, a, b, f, h, g, n, j, k, o i
	_ = n
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(c, u(l0)))
	if u(d) < 9 {
		e = l0
	} else {
		e = l
	}
	a = e
	b = d
	for {
		if b == 0 {
			break
		}
		f = i(u(b) >> 1)
		h = a + f
		g = i(*S(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))))
		n = base.B2i32(g < l1)
		if g < l1 {
			j = b + (f ^ -1)
		} else {
			j = f
		}
		if g < l1 {
			k = h + 1
		} else {
			k = a
		}
		a = k
		b = j
		continue
		break
	}
	if a != e+d {
		o = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
		return base.B2i32(o <= l1)
	}
	return 0
}
func Fn41973(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	c := m.M
	var a, e, f, b, g, h d
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ge(e, d(1e-07)) == 0 {
		return base.F64_add(a, a)
	}
	f = d(1)
	b = base.F64_mul(e, a)
	g = Fn9283(m, base.F64_div(base.F64_sub(f, b), base.F64_add(b, f)))
	c = m.M
	h = *D(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	return base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), e), g), base.F64_div(a, base.F64_sub(f, base.F64_mul(b, b)))), h)
}
func Fn42309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, e, f, c d
	var g, h i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_le(base.F64_abs(b), d(0.7109307819790236)) == 0 {
		goto b
	}
	Fn42266(m, l0+296, l2, b, l4, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	Fn42310(m, l0+328, l2, b, l4, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	f = *D(p.Add(a, u(l3)))
	if base.F64_ge(f, d(0)) != 0 {
		goto c
	}
	c = d(-0.0528)
d:
	*D(p.Add(a, u(l5))) = base.F64_sub(e, c)
	return
a:
	return
c:
	c = d(0.0528)
	goto d
}
func Fn42915(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var t, s, h, w, f, q, x, y, z, g, r, A i
	var B, C, k, l, E, F, G, H, b, e, I, J, n, o, K, L d
	var N, O, c, P d
	t = m.G0
	s = 16
	h = t - s
	m.G0 = h
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	w = m.G0
	f = w - s
	m.G0 = f
	q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(q) {
		if u(q) < 2146435072 {
			x = Fn11984(m, l2, f)
			a = m.M
			k = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			l = *D(p.Add(a, u(f)))
			switch x & 3 {
			default:
				E = Fn11985(m, l, k, 1)
				a = m.M
				b = E
			case 1:
				F = Fn11982(m, l, k)
				a = m.M
				b = F
			case 2:
				G = Fn11985(m, l, k, 1)
				a = m.M
				b = base.F64_neg(G)
			case 3:
				H = Fn11982(m, l, k)
				a = m.M
				b = base.F64_neg(H)
			}
		} else {
			b = base.F64_sub(l2, l2)
		}
	} else {
		if u(q) < 1045430272 {
			b = l2
		} else {
			C = Fn11985(m, l2, d(0), 0)
			a = m.M
			b = C
		}
	}
	m.G0 = f + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.F64_mul(B, b)
	e = Fn42012(m, h+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return
	}
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = m.G0
	g = z - 16
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			A = Fn11984(m, e, g)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			o = *D(p.Add(a, u(g)))
			switch A & 3 {
			default:
				K = Fn11982(m, o, n)
				a = m.M
				c = K
			case 1:
				L = Fn11985(m, o, n, 1)
				a = m.M
				c = base.F64_neg(L)
			case 2:
				N = Fn11982(m, o, n)
				a = m.M
				c = base.F64_neg(N)
			case 3:
				O = Fn11985(m, o, n, 1)
				a = m.M
				c = O
			}
		} else {
			c = base.F64_sub(e, e)
		}
	} else {
		if u(r) < 1044816030 {
			c = d(1)
		} else {
			J = Fn11982(m, e, d(0))
			a = m.M
			c = J
		}
	}
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(c, base.F64_mul(I, d(0.8773826753)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(e, P)
	m.G0 = h + 16
	return
}
func Fn42917(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var t, s, h, w, f, q, x, y, z, g, r, A i
	var B, C, b, E, k, l, F, G, H, I, c, J, K, n, o, L d
	var N, O, P, e, Q d
	t = m.G0
	s = 16
	h = t - s
	m.G0 = h
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = base.F64_div(l2, C)
	w = m.G0
	f = w - s
	m.G0 = f
	q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(q) {
		if u(q) < 2146435072 {
			x = Fn11984(m, b, f)
			a = m.M
			k = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			l = *D(p.Add(a, u(f)))
			switch x & 3 {
			default:
				F = Fn11985(m, l, k, 1)
				a = m.M
				c = F
			case 1:
				G = Fn11982(m, l, k)
				a = m.M
				c = G
			case 2:
				H = Fn11985(m, l, k, 1)
				a = m.M
				c = base.F64_neg(H)
			case 3:
				I = Fn11982(m, l, k)
				a = m.M
				c = base.F64_neg(I)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(q) < 1045430272 {
			c = b
		} else {
			E = Fn11985(m, b, d(0), 0)
			a = m.M
			c = E
		}
	}
	m.G0 = f + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.F64_div(c, B)
	J = Fn42012(m, h+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = J
	z = m.G0
	g = z - 16
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			A = Fn11984(m, b, g)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			o = *D(p.Add(a, u(g)))
			switch A & 3 {
			default:
				L = Fn11982(m, o, n)
				a = m.M
				e = L
			case 1:
				N = Fn11985(m, o, n, 1)
				a = m.M
				e = base.F64_neg(N)
			case 2:
				O = Fn11982(m, o, n)
				a = m.M
				e = base.F64_neg(O)
			case 3:
				P = Fn11985(m, o, n, 1)
				a = m.M
				e = P
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(r) < 1044816030 {
			e = d(1)
		} else {
			K = Fn11982(m, b, d(0))
			a = m.M
			e = K
		}
	}
	m.G0 = g + 16
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_div(Q, base.F64_mul(e, d(0.8773826753)))
	m.G0 = h + 16
	return
}
func Fn43008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, j, d, k, e, l, n, o i
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1
	*J(p.Add(a, u(b))) = 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	j = base.B2i32(c < 0)
	if c < 0 {
		d = h
	} else {
		d = l1
	}
	k = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		e = k
	} else {
		e = c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[l].(func(*base.Module, i, i, i, i, i))(m, g, d, e, b+8, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = *I(p.Add(a, v(u(b))+8))
	m.G0 = b + 16
	return o
}
func Fn43580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = 8
	base.MemoryCopy(m, l0+b, l1+b, i(84))
	c = 96
	base.MemoryCopy(m, l0+c, l1+c, i(62))
	if l0 == l1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	Fn43564(m, l0+160, d, e, e-d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = g
	return l0
b:
	return 0
}
func Fn43586(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	_ = g
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10996144
	Fn43558(m, l0)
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
func Fn43667(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, s, h, j, k, l, d, n, t, o, q, r i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	if f == b {
		k = b
	} else {
		c = f
		g = 0
		for {
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
			h = g + s&1
			j = *I(p.Add(a, u(c)))
			if j != 0 {
				c = j
				g = h
				continue
			}
			break
			break
		}
		k = h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if l == 0 {
		r = b
	} else {
		d = l
		n = 0
		for {
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
			o = n + t&1
			q = *I(p.Add(a, u(d)))
			if q != 0 {
				d = q
				n = o
				continue
			}
			break
			break
		}
		r = o
	}
	return base.B2i32(k == 0-r)
}
func Fn43843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, f, b, g, h, e, j, k, l, n i
	if l1 != 0 {
		goto a
	}
	c = 40
b:
	d = l0 + c
c:
	f = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if b == f {
		goto d
	}
	g = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(b), base.Ui32(g)))
	if h == b {
		goto e
	}
d:
	e = Fn9143(m)
	a = m.M
	if e != 0 {
		goto f
	}
g:
	goto c
a:
	c = 44
	goto b
e:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto h
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
h:
	Fn9018(m, b, 40)
	a = m.M
	return
f:
	j = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(j+28)), 0, 4))) = e
	goto g
}
func Fn43955(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, c, h, j, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11000040
	Fn43946(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < e {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+20))
	g = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, f, g&2147483647)
	a = m.M
b:
	b = *I(p.Add(a, v(u(l0))+16))
	c = 0
	*I(p.Add(a, v(u(l0))+16)) = c
	if b == c {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	m.T0[j].(func(*base.Module, i))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn44026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, j, c, k, l, e, n, o, q, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	if g != h {
		goto b
	}
	d = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1848, 1))))
	if j != d {
		b = d
		goto a
	}
b:
	c = 1
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6984), 4)))))
	if k != c {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14200, 1))))
	if l&1 != 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+1492))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1442, 1))))
	if n&16 != 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6544, 4)))
	if o != 0 {
		b = c
		goto a
	}
c:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6984), 4)))))
	if q != 0 {
		goto d
	}
	f = 0
e:
	b = f
a:
	return b
d:
	f = 2
	goto e
}
func Fn44096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, f, d, k, l, n, o, q, r, e i
	var s j
	g = m.G0
	c = g - 16
	m.G0 = c
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(h)
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
	f = 1
	d = l0 + 104
	k = Fn44033(m, d, l1, 9)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = f
		goto b
	}
	n = Fn44031(m, d, l1, c+7, 9)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = f
		goto b
	}
	q = Fn44032(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 16
	return e
a:
	return 0
}
func Fn44451(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, at, au, O, b, P, Q, R, x, c, y, g, S, T, U, V i
	var j, k, W, X, av, Y, Z, aa, z, d, A, C, l, D, aw, ax i
	var ab, ac, ad, ae, n, o, ay, az, aA, af, ag, E, e, F, G, q i
	var H, aB, aC, ah, ai, aj, ak, r, s, aD, aE, aF, al, am, J, f i
	var K, h, an, ao, ap, aq, t, w, ar, as, aG, L i
	N = 1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+-12)), 0, 4)))
	O = l0 + au
	b = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 92, 4)))
	P = 781868
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 144, 4)))
	if Q != 0 {
		goto f
	}
	Y = 0
g:
	if Y == 0 {
		L = N
		goto e
	}
	Z = 886421
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aa == 0 {
		ae = Z
		goto h
	}
	z = b + 1
	d = Z
	A = 7
	C = aa
i:
	l = C & 255
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if D == 0 {
		n = d
		o = l
		goto a
	}
	if A == 0 {
		n = d
		o = l
		goto a
	}
	if C&255 == D {
		goto j
	}
	aw = Fn9245(m, l)
	a = m.M
	ax = Fn9245(m, D)
	a = m.M
	if aw != ax {
		n = d
		o = l
		goto a
	}
j:
	ab = 1
	ac = d + ab
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if ad != 0 {
		z = z + ab
		d = ac
		A = A + -1
		C = ad
		goto i
	}
	ae = ac
h:
	n = ae
	o = 0
a:
	ay = Fn9245(m, o)
	a = m.M
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aA = Fn9245(m, az)
	a = m.M
	if ay-aA != 0 {
		goto k
	}
	af = 1531645
	ag = i(*B(p.Add(a, u(b))))
	if ag == 0 {
		ak = af
		goto l
	}
	E = b + 1
	e = af
	F = 11
	G = ag
m:
	q = G & 255
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if H == 0 {
		r = e
		s = q
		goto b
	}
	if F == 0 {
		r = e
		s = q
		goto b
	}
	if G&255 == H {
		goto n
	}
	aB = Fn9245(m, q)
	a = m.M
	aC = Fn9245(m, H)
	a = m.M
	if aB != aC {
		r = e
		s = q
		goto b
	}
n:
	ah = 1
	ai = e + ah
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aj != 0 {
		E = E + ah
		e = ai
		F = F + -1
		G = aj
		goto m
	}
	ak = ai
l:
	r = ak
	s = 0
b:
	aD = Fn9245(m, s)
	a = m.M
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aF = Fn9245(m, aE)
	a = m.M
	if aD-aF != 0 {
		L = N
		goto e
	}
k:
	al = 886418
	am = i(*B(p.Add(a, u(b))))
	if am != 0 {
		goto o
	}
	ar = al
	as = 0
p:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	L = base.B2i32(as-aG == 0)
e:
	return L
f:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if R != 0 {
		goto q
	}
	W = P
	X = 0
r:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	Y = X - av
	goto g
q:
	x = b + 1
	c = P
	y = Q + -1
	g = R
s:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g&255 != S {
		j = c
		k = g
		goto c
	}
	if S == 0 {
		j = c
		k = g
		goto c
	}
	if y == 0 {
		j = c
		k = g
		goto c
	}
	T = 1
	U = c + T
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if V != 0 {
		x = x + T
		c = U
		y = y + -1
		g = V
		goto s
	}
	j = U
	k = 0
c:
	W = j
	X = k & 255
	goto r
o:
	J = b + 1
	f = al
	K = 10
	h = am
t:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if h&255 != an {
		t = f
		w = h
		goto d
	}
	if an == 0 {
		t = f
		w = h
		goto d
	}
	if K == 0 {
		t = f
		w = h
		goto d
	}
	ao = 1
	ap = f + ao
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if aq != 0 {
		J = J + ao
		f = ap
		K = K + -1
		h = aq
		goto t
	}
	t = ap
	w = 0
d:
	ar = t
	as = w & 255
	goto p
}
func Fn44633(m *base.Module, l0 int32) {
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
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44634(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn44964(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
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
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return
}
func Fn45038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, g, e, h i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = f & 2147483647
	if u(c) <= u(l2) {
		e = *I(p.Add(a, v(u(l0))+4))
		Fn43967(m, l0, c+-1, l2-c+1, e, 0, e, l2, l1)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return l0
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	d = *I(p.Add(a, u(l0)))
	if l2 == 0 {
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, d, l1, l2)
		}
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+l2)), 0, 1))) = b(g)
	return l0
}
func Fn45276(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	_ = g
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11015400
	Fn45275(m, l0)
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
func Fn45313(m *base.Module, l0 int32) {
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
	d = g + -72
	Fn45324(m, d)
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
func Fn45355(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn45356(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn45391(m *base.Module, l0 int32) int32 {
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
	e = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+20))
		g = *I(p.Add(a, v(u(l0))+28))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+4))
		k = *I(p.Add(a, v(u(l0))+12))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return l0
}
func Fn45526(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn45556(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		d = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+16))
		g = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+4))
		k = *I(p.Add(a, v(u(l0))+12))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return l0
}
func Fn45870(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l i
	_ = f
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d < 1 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn9550(m, e)
	a = m.M
	g = *I(p.Add(a, v(u(l0))+32))
	if g != 2 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	m.T0[j].(func(*base.Module, i, i, i, i, i))(m, b, l0+12, 229838, 509491, 62)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn45981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, h, j, k, l, n, c, o, e, q, f, r, s, t, w i
	_ = o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == 0 {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
		if k != 1 {
		} else {
			l = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(l)
		}
	} else {
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
		j = g & (h ^ -1)
		*B(p.Add(a, u(d))) = b(j)
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	o = base.B2i32(c < 0)
	if c < 0 {
		e = n
	} else {
		e = l2
	}
	q = *I(p.Add(a, v(u(l2))+4))
	if c < 0 {
		f = q
	} else {
		f = c
	}
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l1, e, f, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return base.B2i32(t != 0)
}
func Fn46394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, k, l, n, o, q, r, s, t, w, c i
	var x, y j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 4)))
	m.T0[e].(func(*base.Module, i))(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-148)), 0, 4)))
	b = l1 + h
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4528, 8)))
	y = Fn46674(m, x)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	m.T0[n].(func(*base.Module, i, j))(m, b, y)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn46395(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 1
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+1028))
	t = Fn47000(m, s, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = t
b:
	return c
a:
	return 0
}
func Fn46583(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn46858(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+88)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(s)
		return
	}
a:
	return
}
func Fn46882(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(s)
		return
	}
a:
	return
}
func Fn46896(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(s)
		return
	}
a:
	return
}
func Fn46910(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+84)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(s)
		return
	}
a:
	return
}
func Fn46927(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+84)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(s)
		return
	}
a:
	return
}
func Fn46986(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(s)
		return
	}
a:
	return
}
func Fn47018(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+84)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(s)
		return
	}
a:
	return
}
func Fn47035(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+100)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(s)
		return
	}
a:
	return
}
func Fn47066(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, e, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l0+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	d = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l0+36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0+64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(s)
		return
	}
a:
	return
}
func Fn47090(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w i
	a = Fn47076(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn47077(m, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn47078(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn47079(m, l0, l1)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn47080(m, l0, l1)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn47082(m, l0, l1)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn47085(m, l0, l1)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn47083(m, l0, l1)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn47084(m, l0, l1)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn47081(m, l0, l1)
	w = m.ExcPending
	if w == 0 {
		return a + c + e + g + j + l + o + r + t + v
	}
a:
	return 0
}
func Fn47300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47136(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47136(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47303(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47304(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47310(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47311(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027536
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47137(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47137(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47327(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47328(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027416
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47137(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47137(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47346(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47347(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027416
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47136(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47136(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47365(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47366(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47136(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47136(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47382(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47384(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47385(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47137(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47137(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47401(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47403(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47404(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027416
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47942(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47942(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47422(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47423(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027920
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+52))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47136(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47136(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47441(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47442(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47136(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47136(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47460(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47461(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47137(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47137(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47477(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	d = l1 + 8
	c = Fn47479(m, d, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	Fn47480(m, d, c+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027416
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, o)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(k)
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
func Fn47773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47136(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47136(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47137(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47137(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, q, r, l, s, t, n, o, e, f i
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
	q = Fn47942(m, l2, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l != 0 {
		c = a
		d = l
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
f:
	e = a
	f = n
	goto a
e:
	s = Fn47942(m, k, l2)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = a
		f = h
		goto a
	}
	n = a + 4
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if o != 0 {
		c = n
		d = o
		h = c
		a = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn47988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, c, e, n, o, q, r, s, t, w, f, x, d, y, g i
	var z, h, A, C, D, E, F, j i
	_ = y
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	Fn10633(m, c, 0)
	a = m.M
a:
	if l3 != 0 {
		j = 0
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w+l1<<2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	y = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	g = l2
e:
	z = *I(p.Add(a, v(u(l2))+4))
	if d < 0 {
		goto f
	}
	h = d
g:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, f, g, h, A)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	j = base.B2i32(E != 0)
c:
	return j
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e != 0 {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		q = n & (o ^ -1)
		*B(p.Add(a, u(e))) = b(q)
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if r != 1 {
		goto i
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(s)
i:
	goto a
d:
	g = x
	goto e
f:
	h = z
	goto g
h:
	return 0
}
func Fn47993(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, e, b, c, f, g, h, k, l, n, o, q, r i
	var s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e+l1<<2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&g == 0 {
		goto a
	}
b:
	return -1
a:
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	s = m.T0[q].(func(*base.Module, i) j)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return s
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if h != 1 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if k != 0 {
		goto b
	}
	goto a
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn48419(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn48793(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46046(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA32(m, u(l0), 12, 16)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA32(m, u(l0), 16, 20))) = b
			g = *I(p.Add(a, base.MemoryEA32(m, u(l0), 20, 24)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn49013(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46052(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn49265(m *base.Module, l0 int32) int32 {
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
func Fn49445(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g i
	var h, k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	h = m.T0[e].(func(*base.Module, i) j)(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))))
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
func Fn49485(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46064(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn49837(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46074(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn49980(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46084(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn50109(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46088(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn50110(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46096(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn50111(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46103(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn50248(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, k, l, n, o, g, d, q, r, h, c, s, t, w, x i
	var j, e, y, z i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 11021644
	*I(p.Add(a, v(u(l0))+4)) = 11077432
	*I(p.Add(a, u(l0))) = 11077284
	f = l0 + 56
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, f, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, f, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	g = l0 + 44
	d = *I(p.Add(a, v(u(l0))+48))
	if d == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46564(m, g, q)
		a = m.M
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46564(m, g, r)
		a = m.M
		Fn46582(m, d+16)
		a = m.M
		Fn9018(m, d, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+8)) = 11021644
	h = l0 + 24
	c = *I(p.Add(a, v(u(l0))+28))
	if c == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46572(m, h, s)
		a = m.M
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46572(m, h, t)
		a = m.M
		w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < w {
		} else {
			x = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, x)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	j = l0 + 12
	e = *I(p.Add(a, v(u(l0))+16))
	if e == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn46564(m, j, y)
		a = m.M
		z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn46564(m, j, z)
		a = m.M
		Fn46582(m, e+16)
		a = m.M
		Fn9018(m, e, 40)
		a = m.M
	}
	return l0
}
func Fn50285(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, k i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	l = m.T0[e].(func(*base.Module, i) j)(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, v(u(l0))+12))
	b = Fn9013(m, 24, 9685386)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = g
	*I(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, u(b))) = 11055216
b:
	return b
a:
	return 0
}
func Fn50474(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46079(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn50663(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, j, k, l, n, e i
	var f, g, h, b d
	c = l0 + -32
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 140, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return d(0)
	}
	if l == 0 {
		b = d(0)
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
		f = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		if base.F64_eq(g, d(0)) != 0 {
			b = f
		} else {
			h = d(1)
			b = base.F64_mul(f, base.F64_sub(h, base.F64_div(h, g)))
		}
	}
	return b
}
func Fn50700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 1024 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 1027 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 1028 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 1029 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9805 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9806 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9811 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9816 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9818 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9820 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9828 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9829 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9830 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9831 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9832 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9833 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9834 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn50811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9835 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	b = base.F64_eq(t, w)
a:
	return b
b:
	return 0
}
func Fn51007(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _ = h, l
	c = m.G0
	a = c - 16
	m.G0 = a
	if l1 == l0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
	Fn51169(m, a, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn51169(m, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn51169(m, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	l = Fn51008(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	m.G0 = a + 16
	return
a:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn51008(m, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return
}
func Fn51093(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _ = h, l
	c = m.G0
	a = c - 16
	m.G0 = a
	if l1 == l0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
	Fn51237(m, a, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn51237(m, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn51237(m, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	l = Fn51094(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	m.G0 = a + 16
	return
a:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn51094(m, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return
}
func Fn51147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, e, n, o, q, j, c, b, r, d, s, k, t, l, w i
	var x, f i
	_, _ = s, w
	g = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if e == o {
		f = g
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q == j {
		f = g
		goto a
	}
	*I(p.Add(a, u(h))) = e + 1
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	s = base.B2i32(d < c)
	if d < c {
		goto b
	}
	k = b
c:
	t = *I(p.Add(a, v(u(b))+4))
	if d < c {
		goto d
	}
	l = d
e:
	w = Fn7967(m, b, k+l, base.I32_extend8_s(j))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	f = c
a:
	return f
b:
	k = r
	goto c
d:
	l = t
	goto e
f:
	return 0
}
func Fn51181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	k = Fn51174(m, c+16, g, h, b+4, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		d = 0
		goto c
	}
a:
	d = 1
c:
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn51186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	k = Fn51174(m, c+16, g, h, b+4, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		d = 0
		goto c
	}
a:
	d = 1
c:
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn51260(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46132(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn51261(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46125(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn51262(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46056(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn51263(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46069(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn51537(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46111(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn51703(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46116(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn51704(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	d = m.G0
	Fn46121(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		c = *I(p.Add(a, u(l0)))
		if c == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, c, h-c)
			a = m.M
		}
		return l0
	}
}
func Fn52385(m *base.Module, l0 int32) float64 {
	c := m.M
	var g, a, h, j, k, l, e i
	var f d
	g = m.G0
	a = g - 16
	m.G0 = a
	h = Fn4485(m, a+12, 4)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	Fn2549(m)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = d(0)
	e = 1
c:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	m.G0 = a + 16
	return f
b:
	l = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4)))
	f = base.F64_div(base.F64_convert_i32_u(l), d(4.294967295e+09))
	e = 0
	goto c
a:
	return d(0)
}
func Fn52442(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, c, d, e, b, k, l, f, n, o, q, g i
	_ = n
	h = m.G0
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if j != 0 {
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
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if f == 0 {
		goto c
	}
	n = m.T0[f].(func(*base.Module) i)(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
c:
	g = b + 4
	if g != e {
		b = g
		goto b
	}
a:
	return l0
d:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn52666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, d j
	var c, e, g, h, k, l i
	_ = g
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) < u(e) {
		d = 0
	} else {
		d = f - base.I64_extend_i32_s(c-e)
	}
	if v(base.I64_extend_i32_u(l2)) <= v(d) {
		if l2 == 0 {
		} else {
			g = Fn9466(m, l1, c, l2)
			a = m.M
		}
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l1+l3+-1)), 0, 1))) = b(h)
		k = *I(p.Add(a, v(u(l0))+4))
		l = Fn9478(m, l1)
		a = m.M
		*I(p.Add(a, v(u(l0))+4)) = k + l + 1
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
	return
}
func Fn52712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, o, k, l, c, d, q, r, n i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e != -1 {
		d = e
		goto a
	}
	f = 0
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, v(u(l0))+12))
	if g == h {
		c = f
		goto b
	}
	j = f
	b = g
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	k = o + j
	l = b + 12
	if l != h {
		j = k
		b = l
		goto c
	}
	c = k
b:
	*I(p.Add(a, v(u(l0))+16)) = c
	d = c
a:
	if u(d^-1) < u(l1) {
		n = 1
		goto d
	}
	q = Fn52716(m, l0, d+l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	n = q
d:
	return n
e:
	return 0
}
func Fn52753(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, h, j, d, k, l, n i
	b = m.G0
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, c, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	return
b:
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
	return
d:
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
func Fn53030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, f, g, h, r, k, l, n, c, s, t, w, x, d i
	var e, y j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 49, 1))))
	if q&1 != 0 {
		h = 4
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if f&4096 != 0 {
		goto c
	}
	g = i(u(f)>>11) & 4
d:
	h = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 4))) = h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4))) = r
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if k == 1 {
		goto e
	}
	l = 0
f:
	if k == 2 {
		goto g
	}
	n = l
h:
	*I(p.Add(a, v(u(b))+228)) = n
	c = 1
	if l2 != c {
		d = c
		goto a
	}
	e = *J(p.Add(a, v(u(l1))+112))
	if e&1 == 0 {
		goto i
	}
	y = *J(p.Add(a, v(u(l1))+96))
	if y != 0 {
		d = c
		goto a
	}
i:
	if e&32768 == 0 {
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 4)))
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 328, 4)))
	if s != x {
		d = c
		goto a
	}
j:
	d = base.I32_wrap_i64(j(v(e&524288) >> 19))
a:
	return d
c:
	g = 2
	goto d
e:
	l = 2
	goto f
g:
	n = 4
	goto h
}
func Fn53047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, k, l i
	var d, n j
	_ = k
	e = m.G0
	b = e - 32
	m.G0 = b
	f = Fn52798(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(464), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = d
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, u(b))) = n
	k = Fn57029(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn53330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, h, j, g, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(b) < 32769 {
		goto b
	}
	c = 4194304
c:
	if u(b) < 16385 {
		goto d
	}
	d = c
e:
	e = base.I32_div_u_s(d, b)
	f = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = base.I32_div_u_s(h&131071, e)
	g = l0 + (i(u(e<<(uint(f)%32)+7)>>3)+24)*j
	Fn57541(m, g+265, f, 4, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn57541(m, g+269, l2, 4, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	c = 2097152
	goto c
d:
	d = 1048576
	goto e
a:
	return
}
func Fn53369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, c, a, d, f, g, h, j, k i
	_ = f
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	d = l0 + 24
	f = Fn53370(m, d, l1+c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	*I(p.Add(b, u(a))) = l2
	Fn53371(m, a+8, d, a, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	if j != 0 {
		goto b
	}
	Fn58989(m, 445619, 512239, 2103)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = a + 16
	return
}
func Fn53546(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn53569(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				Fn9018(m, b, 16)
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
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return
}
func Fn53907(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, a, j, b, c, k, g, d, h i
	f = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f&1072693248 == 0 {
		h = l1
		goto b
	}
	a = i(u(f)>>20) & 1023
	if a != 0 {
		goto c
	}
	d = 0
a:
	h = l1 - d
b:
	return h
c:
	j = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = j + 12
	c = 0
d:
	k = i(*H(p.Add(e, base.MemoryEA(m, v(u(b)), 0, 2))))
	if u(l1) < u(k&1023) {
		d = c
		goto a
	}
	g = c + 1
	if a != g {
		b = b + 40
		c = g
		goto d
	}
	d = a
	goto a
}
func Fn54310(m *base.Module, l0 int32) {
	a := m.M
	var d, f, e, g, c i
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	Fn9058(m, f)
	a = m.M
	*I(p.Add(a, v(u(l0))+140)) = d
	e = *I(p.Add(a, v(u(l0))+76))
	if e == d {
		goto a
	}
	Fn54401(m, e, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+76)) = 0
a:
	c = 0
	*I(p.Add(a, v(u(l0))+96)) = c
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+8)) = c
	*B(p.Add(a, v(u(l0))+92)) = b(c)
	*I(p.Add(a, v(u(l0))+136)) = c
	*I(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+88)) = 8
	return
b:
	return
}
func Fn54570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, c, d, l, n, e i
	var f, o, q, r j
	_ = r
	g = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = 0
	o = Fn9101(m, b, f, 1)
	a = m.M
	q = Fn9101(m, b, f, 2)
	a = m.M
	r = Fn9101(m, b, o, 0)
	a = m.M
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	k = i(*S(p.Add(a, v(u(l0))+15)))
	if k < 0 {
		goto b
	}
	c = l0 + 4
c:
	d = Fn57623(m, b, c, l2, 0, l2*l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if d != 10 {
		e = d
		goto e
	}
a:
	e = 10
e:
	return e
d:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = h
	goto c
f:
	return 0
}
func Fn54985(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var e, b, d, c, f i
	e = m.G0
	b = e - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	c = *I(p.Add(a, v(u(l0))+80))
	if d == c {
		goto a
	}
	if (d-c)>>3+-1 == l1 {
		goto b
	}
a:
	Fn22829(m, l0+80, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l1<<3)), 0, 8))) = l2
	goto d
c:
	return
}
func Fn55057(m *base.Module) int32 {
	a := m.M
	var d, e, g, h, j, l, b, n, f, o, q, r, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18514616, 4)))
	if e == d {
		b = d
		goto a
	}
	g = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if h&-2 != 2 {
		b = g
		goto a
	}
	j = *I(p.Add(a, k[22]))
	Fn57688(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = 1
a:
	n = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18514628, 4)))
	if f == n {
		c = b
		goto c
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if o&-2 != 2 {
		c = b
		goto c
	}
	q = *I(p.Add(a, k[23]))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = 1
c:
	return c
b:
	return 0
}
func Fn55098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, k, l i
	var n j
	_ = d
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 9916788
	*I(p.Add(a, v(u(l0))+8)) = 18245
	d = Fn52650(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return l0
	}
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	m.T0[c].(func(*base.Module, i))(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
c:
	return 0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55136(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, b, e, f, c j
	var g, h, l, n, o, q, r i
	_, _ = g, n
	d = l1
	g = Fn55057(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn7920(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if e+2000000 < b {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	c = f
c:
	*J(p.Add(a, v(u(l0))+8)) = b
	if b <= c+2000000 {
		goto d
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(104), 8))), v(d))
	q = *I(p.Add(a, k[22]))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	return
a:
	return
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	c = b
	goto c
}
func Fn55621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, c, d, b, l, n, e, o, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch h + -2 {
	case 0:
		goto b
	default:
		g = 0
	case 2:
		goto c
	}
d:
	return g
a:
	return 0
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if c == d {
		goto a
	}
	b = c
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = m.T0[n].(func(*base.Module, i, i) i)(m, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if e != 0 {
		g = e
		goto d
	}
	f = b + 4
	if f == d {
		goto a
	}
	b = f
	goto e
b:
	j = Fn55622(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
f:
	return 0
}
func Fn55767(m *base.Module, l0 int32) {
	a := m.M
	var l, f, n, o, q, g, b, c, d, e, h i
	var k j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = i(u(l)>>13) & 1023
	if f == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
		o = *I(p.Add(a, v(u(l0))+364))
		q = *I(p.Add(a, v(u(l0))+360))
		g = f
		b = n
		c = o
		d = q
		for {
			k = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = k
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 1
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
			e = 8
			h = g + -1
			if h != 0 {
				g = h
				b = b + e
				c = c + e
				d = d + e
				continue
			}
			break
			break
		}
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 8))) = 4294967297
	return
}
func Fn55841(m *base.Module, l0 int32) {
	a := m.M
	var d, e, g, c, f, h, j, k, l i
	if l0 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 5 {
		c = l0
		f = d
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = e
	f = g
c:
	if f != 2 {
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if h == 1 {
		goto e
	}
	j = 1
	*B(p.Add(a, v(u(c))+16)) = b(j)
b:
	return
e:
	Fn58989(m, 443260, 504523, 376)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 863523, 504523, 375)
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
func Fn55857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, k, l, n, o, q, r, d i
	_, _, _, _ = f, j, l, q
	c = Fn9055(m, 8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = c + 4
	if l0 == 0 {
		goto b
	}
	f = Fn55870(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = Fn55869(m, l1, l2, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 23522
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	return c
a:
	return 0
b:
	l = Fn55883(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = Fn55882(m, l1, l2, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 23523
	goto c
}
func Fn55869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, j, k i
	d = l1 + 2
	b = Fn9055(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if l1 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, l1)
b:
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+l1)), 0, 2))) = h(f)
	c = Fn55868(m, b, d, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1
		return c
	}
	Fn55863(m, 1466498)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn55863(m, 1466454)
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
func Fn55882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, j, k i
	d = l1 + 2
	b = Fn9055(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if l1 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, l1)
b:
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+l1)), 0, 2))) = h(f)
	c = Fn55881(m, b, d, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1
		return c
	}
	Fn55876(m, 1466421)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn55876(m, 1466377)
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
func Fn56348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, h, d, g, e, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	c = base.I32_div_s(b-f, i(176))
	if u(l1) <= u(c) {
		goto b
	}
	Fn56350(m, l0, l1-c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	if u(c) <= u(l1) {
		goto c
	}
	d = f + l1*176
	if d == b {
		goto d
	}
	g = b
e:
	e = g + -176
	Fn56321(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != d {
		g = e
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+4)) = d
c:
	return
a:
	return
}
func Fn56743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, d, r, s, t, g, w, x, y, z, k, e, l, A i
	var n, C, f, D, E i
	var F, G j
	_, _ = x, D
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = c + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	g = i(u(t)>>1) & 15
	if g != 0 {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		*I(p.Add(a, u(d))) = w&-131072 | i(512)<<(uint(g)%32)&130048
		x = 0
		y = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		k = (y | z<<16) & 131071
		if k != 0 {
			e = k | 131072
		} else {
			e = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(e)
		l = c + 22
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
		n = 16
		C = i(u(A<<(uint(n)%32)&16515072|e) >> (uint(n) % 32))
		*B(p.Add(a, u(l))) = b(C)
	} else {
		F = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 172
	*I(p.Add(a, v(u(c))+24)) = 337946
	G = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = G
	f = 0
	D = Fn53750(m, q, c+16, 2, f, f, c+8, l1, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return
	}
	m.G0 = c + 32
	return
}
func Fn56841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, d, r, s, t, g, w, x, y, z, k, e, l, A i
	var n, C, f, D, E i
	var F, G j
	_, _ = x, D
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = c + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	g = i(u(t)>>1) & 15
	if g != 0 {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		*I(p.Add(a, u(d))) = w&-131072 | i(512)<<(uint(g)%32)&130048
		x = 0
		y = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		k = (y | z<<16) & 131071
		if k != 0 {
			e = k | 131072
		} else {
			e = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(e)
		l = c + 22
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
		n = 16
		C = i(u(A<<(uint(n)%32)&16515072|e) >> (uint(n) % 32))
		*B(p.Add(a, u(l))) = b(C)
	} else {
		F = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 168
	*I(p.Add(a, v(u(c))+24)) = 337895
	G = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = G
	f = 0
	D = Fn53750(m, q, c+16, 2, f, f, c+8, l1, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return
	}
	m.G0 = c + 32
	return
}
func Fn56934(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var w, a, x, y i
	var e, g, c, h, k, d, l, n, o, q, r, f, z, s, t j
	w = m.G0
	a = w - 48
	m.G0 = a
	x = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn52871(m, a+24, x+16, a+47)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		return 0
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8)))
	g = 0
	c = 32
	h = j(v(l1) >> (uint(c) % 64))
	k = j(v(e) >> (uint(c) % 64))
	d = 4294967295
	l = l1 & d
	n = e & d
	o = l * n
	q = j(v(o)>>(uint(c)%64)) + l*k
	r = q&d + h*n
	*J(p.Add(b, v(u(a))+8)) = g*e + g*l1 + h*k + j(v(q)>>(uint(c)%64)) + j(v(r)>>(uint(c)%64))
	*J(p.Add(b, u(a))) = r<<(uint(c)%64) | o&d
	f = *J(p.Add(b, v(u(a))+24))
	z = *J(p.Add(b, v(u(a))+8))
	m.G0 = a + 48
	s = l1 - f*z
	if v(s) < v(f) {
		t = 0
	} else {
		t = f
	}
	return base.I32_wrap_i64(s - t)
}
func Fn56939(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				Fn9018(m, b, 16)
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
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return
}
func Fn57226(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, d, e, l, c, j, k, n, o, q i
	_ = l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto a
	}
	g = l0 + 8
	h = g
	d = f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	l = base.B2i32(u(e) < u(l1))
	if u(e) < u(l1) {
		goto c
	}
	c = d
d:
	if u(e) < u(l1) {
		goto e
	}
	j = 0
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 4)))
	if k != 0 {
		h = c
		d = k
		goto b
	}
	if c == g {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(n) <= u(l1) {
		goto g
	}
a:
	Fn58989(m, 1470654, 505583, 136)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(q)
	return
c:
	c = h
	goto d
e:
	j = 4
	goto f
h:
	return
}
func Fn57227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, d, e, l, c, j, k, n, o, q i
	_ = l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto a
	}
	g = l0 + 8
	h = g
	d = f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	l = base.B2i32(u(e) < u(l1))
	if u(e) < u(l1) {
		goto c
	}
	c = d
d:
	if u(e) < u(l1) {
		goto e
	}
	j = 0
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 4)))
	if k != 0 {
		h = c
		d = k
		goto b
	}
	if c == g {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(n) <= u(l1) {
		goto g
	}
a:
	Fn58989(m, 1470654, 505583, 142)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))) = b(q)
	return
c:
	c = h
	goto d
e:
	j = 4
	goto f
h:
	return
}
func Fn57228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, d, e, l, c, j, k, n, o, q i
	_ = l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto a
	}
	g = l0 + 8
	h = g
	d = f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	l = base.B2i32(u(e) < u(l1))
	if u(e) < u(l1) {
		goto c
	}
	c = d
d:
	if u(e) < u(l1) {
		goto e
	}
	j = 0
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 4)))
	if k != 0 {
		h = c
		d = k
		goto b
	}
	if c == g {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(n) <= u(l1) {
		goto g
	}
a:
	Fn58989(m, 1470654, 505583, 148)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))) = b(q)
	return
c:
	c = h
	goto d
e:
	j = 4
	goto f
h:
	return
}
func Fn57252(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var e, f, g, h, l, n, o, q, r i
	var s, t, w, d, x, c, y j
	_ = n
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if f == e {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1644, 4)))
	if g != 1 {
		goto c
	}
	Fn57204(m, l0+1680, l0+1648, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn57111(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = i(*B(p.Add(a, k[24])))
	*B(p.Add(a, k[25])) = b(o)
	s = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 4))))
	*J(p.Add(a, k[26])) = s
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	*J(p.Add(a, k[27])) = t
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	*J(p.Add(a, k[28])) = w
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < d {
		c = d
		goto d
	}
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	c = x
d:
	y = base.I64_div_u_s(c, j(496))
	*J(p.Add(a, k[29])) = c + y<<4 + 12
	return
c:
	Fn58989(m, 776548, 507661, 2014)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 465463, 507661, 2013)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57316(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = c, f
	b = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18411744, 4))) = 9916788
	*I(p.Add(a, k[30])) = 23938
	c = Fn9255(m, 23939, b, 1024)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18411760, 4))) = 9916788
	*I(p.Add(a, k[31])) = 23938
	f = Fn9255(m, 23940, e, 1024)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn57384(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, h, k, e, l i
	var c j
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*J(p.Add(a, v(u(l0))+4)) = -1
	f = Fn57687(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = f
	h = Fn57687(m, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, v(u(l0))+48)) = b(e)
	*I(p.Add(a, v(u(l0))+44)) = e
	*I(p.Add(a, v(u(l0))+52)) = h
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+33)), 0, 8))) = c
	Fn53123(m, l0+20, 121, 518255, 214)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn57474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, J, g, K, y, c, h, z, L, r, N, A, B, l, n, O i
	var t, P, C, e, D, j, d, k, E, Q, s, R, F, G, o, q i
	var S, w, T, H, f, U, x i
	b = 0
	J = m.G0
	g = J - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if c == b {
		e = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	z = base.I32_popcnt(c)
	if 1 < u(z) {
		goto h
	}
	r = (c + -1) & h
c:
	N = *I(p.Add(a, u(y)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(N+r<<2)), 0, 4)))
	if A == 0 {
		e = b
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if B == 0 {
		e = b
		goto a
	}
	l = B
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == h {
		goto j
	}
	if 1 < u(z) {
		goto k
	}
	t = n & (c + -1)
d:
	if t != r {
		e = b
		goto a
	}
l:
	C = *I(p.Add(a, u(l)))
	if C != 0 {
		l = C
		goto i
	}
	e = b
a:
	if e == 0 {
		x = b
		goto e
	}
	D = e + 16
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if d == j {
		f = j
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	E = base.I32_popcnt(d)
	if 1 < u(E) {
		goto m
	}
	s = (d + -1) & k
f:
	R = *I(p.Add(a, u(D)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(R+s<<2)), 0, 4)))
	if F == 0 {
		f = j
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if G == 0 {
		f = j
		goto b
	}
	o = G
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == k {
		goto o
	}
	if 1 < u(E) {
		goto p
	}
	w = q & (d + -1)
g:
	if w != s {
		f = j
		goto b
	}
q:
	H = *I(p.Add(a, u(o)))
	if H != 0 {
		o = H
		goto n
	}
	f = j
b:
	if f == 0 {
		x = b
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	x = U
e:
	m.G0 = g + 16
	return x
h:
	if u(h) < u(c) {
		r = h
		goto c
	}
	L = base.I32_rem_u_s(h, c)
	r = L
	goto c
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if P != h {
		goto l
	}
	e = l
	goto a
k:
	if u(n) < u(c) {
		t = n
		goto d
	}
	O = base.I32_rem_u_s(n, c)
	t = O
	goto d
m:
	if u(k) < u(d) {
		s = k
		goto f
	}
	Q = base.I32_rem_u_s(k, d)
	s = Q
	goto f
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if T != k {
		goto q
	}
	f = o
	goto b
p:
	if u(q) < u(d) {
		w = q
		goto g
	}
	S = base.I32_rem_u_s(q, d)
	w = S
	goto g
}
func Fn57648(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s i
	_, _ = f, o
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18424748, 4)))
	Fn57647(m, b, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18424752, 4)))
	if e == d {
		goto b
	}
	f = Fn9391(m, 1027134, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, k[32]))
	Fn57647(m, h, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18424756, 4)))
	if n == l {
		goto c
	}
	o = Fn9391(m, 1027232, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, k[33]))
	Fn57647(m, r, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn57721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, g, l, z, n, d, A, o, c, q, C, D, E, F, G, K i
	var L, r, e, s, t, N, O, w, x, P i
	var Q, f, R, S, T, U, V, W, X j
	_, _ = G, L
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	switch l3 + -17853 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	Fn58989(m, 0, 515924, 275)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn57536(m, y, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 0
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	*J(p.Add(a, v(u(l0))+232)) = Q + 1
	c = *I(p.Add(a, v(u(l0))+184))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+46)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 38, 8))) = f
	q = 8
	C = l3<<(uint(q)%32) | i(u(l3)>>(uint(q)%32))
	*H(p.Add(a, v(u(c))+24)) = h(C)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+54)), 0, 8))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(c+62)), 0, 2))) = h(o)
	D = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))) = b(D)
	E = 2
	*B(p.Add(a, v(u(c))+39)) = b(E)
	if l2 == o {
		goto f
	}
	F = 128
	*B(p.Add(a, v(u(c))+42)) = b(F)
	G = 0
	R = *J(p.Add(a, base.MemoryEA(m, 0, 11179680, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 94, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, 0, 11179688, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, 0, 11179696, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+110)), 0, 8))) = T
	K = i(*H(p.Add(a, base.MemoryEA(m, 0, 11179704, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+118)), 0, 2))) = h(K)
	r = 99
	e = 120
	s = 112
	t = -128
g:
	*B(p.Add(a, v(u(c))+41)) = b(e)
	N = 2
	*B(p.Add(a, v(u(c))+43)) = b(N)
	O = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	x = w + t
	if x == O {
		goto h
	}
	base.MemoryFill(m, c+e, i(0), x)
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+w+-11)), 0, 1))) = b(s)
	P = *I(p.Add(a, k[37]))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+P+-9)), 0, 1))) = b(r)
	return c
e:
	if l2 != 0 {
		goto i
	}
	n = 19
j:
	d = n
	goto a
c:
	if l2 != 0 {
		goto k
	}
	l = 63
l:
	d = l
	goto a
d:
	if l2 != 0 {
		goto m
	}
	g = 57
n:
	d = g
	goto a
m:
	g = 58
	goto n
k:
	l = 64
	goto l
b:
	return 0
i:
	n = 37
	goto j
f:
	L = 0
	U = *J(p.Add(a, base.MemoryEA(m, 0, 11179735, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+117)), 0, 8))) = U
	V = *J(p.Add(a, k[34]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+110)), 0, 8))) = V
	W = *J(p.Add(a, k[35]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = W
	X = *J(p.Add(a, k[36]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 94, 8))) = X
	r = 101
	e = 125
	s = 116
	t = -133
	goto g
}
func Fn57798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, g, c, h, d, n, o, e, f, b i
	var q j
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	q = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(h)+48) <= v(q) {
		e = c
		f = h
		goto a
	}
	d = Fn59052(m, g, 44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		b = k
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 48
	b = e + f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	*I(p.Add(a, v(u(b))+36)) = l0
	*I(p.Add(a, u(b))) = 24
	return b
b:
	return 0
}
func Fn57963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, z, f, g, h, j, A, k, C, b, D, c, l, n, E i
	var F, o, q, r, s, d, e, t, G, w, J i
	if l0 == 0 {
		e = l2
	} else {
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if x&4 == 0 {
			e = l2
		} else {
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-6)), 0, 1))))
			if y&64 == 0 {
				f = 255
			} else {
				z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-7)), 0, 1))))
				f = z
			}
			g = f & 255
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			j = h + l2*12
			A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
			C = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 2))))
			if C&4095 != 0 {
				b = i(u(k) >> 16)
			} else {
				b = k & 32767
			}
			if g != 255 {
				if b != 0 {
					D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
					c = D
					l = b
					n = b
					for {
						E = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
						F = *I(p.Add(a, base.MemoryEA(m, v(u(h+E*12)), 0, 4)))
						o = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 21, 1))))
						q = -1
						r = n - base.B2i32(u(o) <= u(g))&base.B2i32(u((o+q)&255) < 254)
						s = l + q
						if s != 0 {
							c = c + 2
							l = s
							n = r
							continue
						}
						break
						break
					}
					d = r
				} else {
					d = 0
				}
			} else {
				d = b
			}
			e = d & 65535
		}
	}
	t = -6
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 1))))
	if G&64 != 0 {
		w = -7
	} else {
		w = t
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+(w-e<<1)+-2)), 0, 1))))
	return J << 8 & 16384
}
func Fn58200(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h i
	var k j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 465
	*I(p.Add(b, v(u(a))+8)) = 517356
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = k
	f = Fn54335(m, e, 1, d, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		b = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		return f
	}
}
func Fn58381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g i
	var h, k, l, c, n, d, o j
	_ = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 30
	*J(p.Add(a, u(l0))) = 0
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(e)
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 8)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 408, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = h - k
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(64), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	l = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(0), 8)))))
	n = *J(p.Add(a, v(u(l0))+8))
	d = base.I64_div_u_s(l, j(1000000000))
	if v(d) <= v(c+n) {
	} else {
		o = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, l0, i(0), 8))), base.Ui64(c), base.Ui64(d)))
	}
	return l0
}
func Fn58938(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, g, h, k i
	var c j
	_ = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 504 < u(e) {
		goto b
	}
	Fn58989(m, 1430954, 339501, 295)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+40)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+16)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = c
	Fn53123(m, l0+16, 75, 503479, 406)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn58924(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn59075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, k, d, l, n, e, f, g i
	var o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	b = l2 * l1
	k = (b + 7) & -8
	o = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(o) {
		e = c
		f = h
		goto a
	}
	d = Fn59052(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	g = 0
d:
	if b == 0 {
		goto e
	}
	base.MemoryFill(m, g, i(0), b)
e:
	return g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + k
	g = e + f
	goto d
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = n
	goto a
b:
	return 0
}
func Fn59114(m *base.Module, l0 int32) int32 {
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
	g = *I(p.Add(a, k[38]))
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
func Fn59116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, k, l, n, o i
	var b j
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = e
	*I(p.Add(a, u(l0))) = 11201360
	c = l0 + 260
	*I(p.Add(a, v(u(l0))+32)) = e
	*J(p.Add(a, v(u(l0))+4)) = 0
	base.MemoryFill(m, l0+40, i(0), i(65))
	b = 0
	*J(p.Add(a, v(u(l0))+240)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = b
	*J(p.Add(a, v(u(l0))+112)) = b
	f = 1
	*H(p.Add(a, v(u(l0))+105)) = h(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8))) = b
	d = 0
	*H(p.Add(a, v(u(l0))+256)) = h(d)
	*J(p.Add(a, v(u(l0))+232)) = 34359738368000000
	*J(p.Add(a, v(u(l0))+224)) = b
	*H(p.Add(a, v(u(l0))+144)) = h(d)
	*J(p.Add(a, v(u(l0))+136)) = b
	*J(p.Add(a, v(u(l0))+128)) = -1
	*I(p.Add(a, v(u(l0))+156)) = l0 + 160
	*J(p.Add(a, v(u(l0))+148)) = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8))) = b
	*I(p.Add(a, v(u(l0))+260)) = g
	*J(p.Add(a, v(u(l0))+12)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = d
	k = *I(p.Add(a, v(u(l0))+260))
	if 0 < k {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = 1
	return l0
a:
	return l0
b:
	*I(p.Add(a, v(u(l0))+4)) = l1
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 3008, 4)))
	Fn59118(m, l0, n, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	return 0
}
func Fn59225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, d, e, h i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b < g {
		e = b
		goto b
	}
	if 16777216 <= l2 {
		goto a
	}
	if l2 <= -1 {
		goto c
	}
	d = l1
d:
	e = d<<24 | l2
b:
	return e
a:
	Fn9185(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = 255
	if l1&c == 0 {
		goto f
	}
	if l1 != 255 {
		goto a
	}
f:
	if u(l2) <= 4278190079 {
		goto a
	}
	d = c
	goto d
e:
	return 0
}
func Fn59311(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == l0+24 {
		goto a
	}
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, k[38]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	return
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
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
	return
}
func Fn59425(m *base.Module, l0 int32) int32 {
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
	g = *I(p.Add(a, k[38]))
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
func Fn59558(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11255472
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, k[38]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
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
func Fn59600(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_, _, _, _ = f, h, k, n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11256320
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = Fn60245(m, l0+460)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn60245(m, l0+308)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn60245(m, l0+156)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11256124
	n = Fn60245(m, l0+4)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l0
	}
a:
	return 0
}
func Fn59604(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_, _, _, _ = f, h, k, n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11256480
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = Fn60245(m, l0+460)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn60245(m, l0+308)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn60245(m, l0+156)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11256124
	n = Fn60245(m, l0+4)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l0
	}
a:
	return 0
}
func Fn59608(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_, _, _, _ = f, h, k, n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11256640
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = Fn60245(m, l0+460)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn60245(m, l0+308)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn60245(m, l0+156)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11256124
	n = Fn60245(m, l0+4)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l0
	}
a:
	return 0
}
func Fn59627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, k, l, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	if u(l1+-6) < 4294967292 {
		c = 1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = Fn59624(m, l1, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+12))
	if 0 < g {
		c = 2
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, d, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn59915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, e, d, g, h, j, k i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = 0
b:
	e = 0
	d = Fn60027(m, 11355788, c, e, e, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d < 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[j].(func(*base.Module, i, i))(m, h, c<<4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if u(d) < 69631 {
		c = d + 1
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
}
func Fn59983(m *base.Module, l0 int32) int32 {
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
	g = *I(p.Add(a, k[38]))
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
func Fn59985(m *base.Module, l0 int32) int32 {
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
	g = *I(p.Add(a, k[38]))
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
func Fn60118(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, k, c, l, n, o, q, d, j, r, s i
	_, _ = l, r
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < 1 {
		goto b
	}
	f = 0
	g = e
	b = f
	h = f
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k+b)), 0, 4)))
	if c == 0 {
		d = g
		goto d
	}
	l = Fn59114(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn60393(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	d = q
d:
	j = h + 1
	if j < d {
		g = d
		b = b + 4
		h = j
		goto c
	}
b:
	r = Fn60119(m, l0+4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return l0
	}
a:
	return 0
}
func Fn60119(m *base.Module, l0 int32) int32 {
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
	g = *I(p.Add(a, k[38]))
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
func Fn60121(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, b, a, g, c, d i
	if -1 < l1 {
		b = l1
		goto a
	}
	f = Fn9478(m, l0)
	e = m.M
	b = f
a:
	if b != 4 {
		goto b
	}
	a = 0
c:
	g = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0+a)), 0, 1))))
	c = g&-33 + -65
	if 25 < u(c&255) {
		goto d
	}
	if a != 3 {
		a = a + 1
		goto c
	}
d:
	if u(c&255) < 26 {
		d = 1
		goto e
	}
b:
	d = 0
e:
	return d
}
func Fn60221(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h, j, l i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn60048(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 11206224 {
		goto b
	}
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == g {
		goto c
	}
	h = *I(p.Add(a, k[38]))
	m.T0[c].(func(*base.Module, i, i))(m, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return l0
c:
	Fn9058(m, b)
	a = m.M
	goto b
a:
	m.ExcPending = 0
	m.G0 = d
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
func Fn60331(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == l0+16 {
		goto a
	}
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, k[38]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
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
func Fn60377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, A, l, j, n, B, o, c, q, k, r, s, t, d, w, C i
	var e, D, f, x, E, y, b, z i
	g = l1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = i(*H(p.Add(a, v(u(l0))+4)))
	if l&2 != 0 {
		goto b
	}
	j = A
c:
	n = 0
	B = *I(p.Add(a, v(u(l0))+8))
	o = base.I32_extend16_s(l)
	if o < n {
		goto d
	}
	c = o >> 5
e:
	if l2 < c {
		goto f
	}
	q = c
g:
	if l2 < 0 {
		goto h
	}
	k = q
i:
	r = j + k<<1
	s = c - k
	if l3 < s {
		goto j
	}
	t = s
k:
	if l3 < 0 {
		goto l
	}
	d = t
m:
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
		goto n
	}
	D = Fn60547(m, r, d, e+14, 1)
	a = m.M
	b = D
a:
	m.G0 = e + 16
	if b != 0 {
		goto o
	}
	z = -1
p:
	return z
b:
	j = l0 + 6
	goto c
d:
	c = B
	goto e
f:
	q = l2
	goto g
h:
	k = n
	goto i
j:
	t = l3
	goto k
l:
	d = 0
	goto m
n:
	f = r
	x = d << 1
q:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if E != g {
		goto r
	}
	b = f
	goto a
s:
	b = w
	goto a
r:
	y = x + -2
	if y != 0 {
		f = f + 2
		x = y
		goto q
	}
	goto s
o:
	z = (b - j) >> 1
	goto p
}
func Fn60541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, l, n, o, e, f, q, r, b i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	d = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < k {
		b = c
		goto b
	}
	l = Fn60348(m, l0+4, d, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*T(p.Add(a, v(u(l0))+8)))
	if e < 0 {
		goto d
	}
	f = e >> 5
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
c:
	q = Fn60379(m, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
b:
	return b
a:
	return 0
d:
	f = o
	goto e
}
func Fn60969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var g, b, d, h, j, e, k, l, n, o, c, f, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == 0 {
		return 0
	}
	b = l3
	d = 0
b:
	h = Fn60967(m, l0, l1, l2, b, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	l = *I(p.Add(a, v(u(e))+124))
	n = Fn61020(m, l0, k+l1*68, l2, h, l+l1<<3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	c = d
d:
	f = b + 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q != 0 {
		b = f
		d = c
		goto b
	}
	return c
a:
	return 0
c:
	c = 1
	goto d
}
func Fn61830(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, d, e i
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
	if u(j+k<<6) <= u(l1) {
		goto a
	}
	if (l1-c)&63 == 0 {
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
func Fn61834(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, d, e i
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
	if u(j+k<<9) <= u(l1) {
		goto a
	}
	if (l1-c)&511 == 0 {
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
func Fn62035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, k, l, f, n, o, q, r, c, s, e i
	var t, w, x, y, z, A, h, d j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto d
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if k&l == 0 {
		goto b
	}
	e = 1
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(e)
	return
b:
	c = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch s + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		h = 0
	case 7:
		goto i
	}
j:
	d = h
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = d
	e = 0
	goto c
d:
	f = 1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if n != f {
		goto k
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if o == 0 {
		goto b
	}
	e = f
	goto c
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1690, 1))))
	if r != 0 {
		e = f
		goto c
	}
	goto b
i:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = A
	goto j
h:
	z = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	d = z
	goto a
g:
	x = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	y = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	d = x | y<<16
	goto a
f:
	w = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	d = w
	goto a
e:
	t = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	d = t
	goto a
}
func Fn62259(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b i
	var c, h, k, l, n, d, o, e j
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = f + g<<5
	c = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if c == 0 {
	} else {
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = h + c
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		*J(p.Add(a, v(u(l0))+16)) = k + l
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		if v(n) <= v(d) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = d
		}
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		if v(e) <= v(o) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = e
		}
	}
	return
}
func Fn62678(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, b, g, a i
	var c, d j
	f = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == 0 {
		goto a
	}
	c = *J(p.Add(e, base.MemoryEA(m, v(u(l0)), 64, 8)))
	d = *J(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = 0
	g = *I(p.Add(e, v(u(l0))+48))
	switch g {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	default:
		a = b
	}
b:
	return a
a:
	a = 1
	goto b
f:
	if v(d) <= v(c) {
		a = b
		goto b
	}
	goto a
g:
	if v(d) < v(c) {
		goto a
	}
	a = b
	goto b
e:
	if v(d) <= v(c) {
		goto a
	}
	a = b
	goto b
d:
	if v(c) <= v(d) {
		goto a
	}
	a = b
	goto b
c:
	if d == c {
		goto a
	}
	a = b
	goto b
}
func Fn62707(m *base.Module, l0 int32, l1 int32) int32 {
	var y u
	a := m.M
	var z, A, l, B, b, C, D, n, E, d, o, F, G, H, K, q i
	var e, f, L, N, O, P, r, s, c, Q, t, g, w, h, R, S i
	var T, x, V, W j
	_, _ = z, S
	z = Fn9559(m, 23987892, 0)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if l == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, B, l1, l)
c:
	b = l0 + 24
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch C + 1 {
	case 0:
		e = 0
		goto a
	case 1:
		goto d
	default:
	}
	o = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 23987948, 4)))
	if F == o {
		e = o
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	K = *I(p.Add(a, k[39]))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	if v(V) < v(W) {
		goto e
	}
	q = H
f:
	e = q
a:
	f = e
g:
	if f != 0 {
		goto h
	}
	r = 134
i:
	s = 23987892
j:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 23987892, 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, 23987892, 4, 4)))
	t = 0
	g = c & 2147483647
	if g == 1 {
		goto k
	}
	w = c + -1
l:
	if g == 2147483647 {
		goto m
	}
	h = w
n:
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(c), base.Ui32(h)))
	if c != R {
		goto j
	}
	if h != 0 {
		goto b
	}
	if Q != 0 {
		goto o
	}
	if -1 < c {
		goto b
	}
o:
	S = Fn9368(m, s, g)
	a = m.M
b:
	return r
h:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 68, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto p
	}
	r = O
	goto i
d:
	D = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 23987928, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 0, 23987948, 4)))
	if E != 0 {
		goto q
	}
	d = D
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if d != 0 {
		goto s
	}
	x = 0
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	f = d
	goto g
q:
	d = n
	goto r
s:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	x = T
	goto t
e:
	q = G
	goto f
p:
	return 0
k:
	w = t
	goto l
m:
	h = t
	goto n
}
func Fn62916(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, d, h, j, k, e, l, n, o, b i
	f = 0
	c = 137
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	if g == f {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	*I(p.Add(a, v(u(l0))+256)) = d
	if d == 0 {
		b = c
		goto a
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(h) < u(d) {
		b = c
		goto a
	}
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	e = k + d*192 + -192
	if e == j {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+256))
	*I(p.Add(a, v(u(l0))+260)) = l + 1
	n = Fn62917(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = n
a:
	return b
b:
	return 0
}
func Fn63317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, n, z, o, q, A, e, C, r, D, g, c, E, d, s, h i
	var t, F, G, w, j, H, f, x, l i
	_ = C
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	if n == 0 {
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, z, l1, n)
	}
	o = 134
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297216, 4)))
	A = *I(p.Add(a, v(u(l0))+68))
	e = *I(p.Add(a, v(u(l0))+60))
	C = base.B2i32(e < 0)
	if e < 0 {
		r = A
	} else {
		r = e
	}
	if u(r) <= u(q) {
		l = o
	} else {
		D = *I(p.Add(a, v(u(l0))+64))
		if e < 0 {
			g = D
		} else {
			g = l0 + 64
		}
		if g == 0 {
			l = o
		} else {
			c = g + q*1056
			E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1052, 1))))
			if E != 1 {
				x = 134
			} else {
				d = *I(p.Add(a, v(u(c))+4))
				s = 64
				if u(d) < u(s) {
					h = d
				} else {
					h = s
				}
				*I(p.Add(a, v(u(l0))+v(k[40]))) = h
				t = l0 + 296112
				if d == 0 {
					w = h
				} else {
					if d == 0 {
					} else {
						F = *I(p.Add(a, u(c)))
						base.MemoryCopy(m, t, F, d)
					}
					G = *I(p.Add(a, v(u(l0))+v(k[40])))
					w = G
				}
				j = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))) = b(j)
				H = *I(p.Add(a, v(u(c))+1048))
				f = *I(p.Add(a, v(u(c))+1036))
				if f == j {
				} else {
					if f == 0 {
					} else {
						base.MemoryCopy(m, l0+296184, c+8, f)
					}
				}
				*I(p.Add(a, v(u(l0))+v(k[41]))) = H
				*I(p.Add(a, v(u(l0))+v(k[42]))) = f
				x = j
			}
			l = x
		}
	}
	return l
}
func Fn63333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, f, g, l, b, n, h, o, c, q, r, d i
	_ = n
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	f = 134
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004464, 4)))
	l = *I(p.Add(a, v(u(l0))+68))
	b = *I(p.Add(a, v(u(l0))+60))
	n = base.B2i32(b < 0)
	if b < 0 {
		goto c
	}
	h = b
d:
	if u(h) <= u(g) {
		d = f
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+64))
	if b < 0 {
		goto e
	}
	c = l0 + 64
f:
	if c == 0 {
		d = f
		goto a
	}
	q = Fn63332(m, l0, c+g*4592)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	d = q
a:
	return d
c:
	h = l
	goto d
e:
	c = o
	goto f
g:
	return 0
}
func Fn63401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, f, r, l, s, n, g, h, o, t, w, c, j, b, d i
	q = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18699176, 4)))
	if u(l1) < u(e) {
		d = q
		goto b
	}
	f = 0
	r = *I(p.Add(a, k[43]))
	if u(e+r<<8) <= u(l1) {
		d = f
		goto b
	}
	if l1 == 0 {
		d = f
		goto b
	}
	if (l1-e)&255 != 0 {
		d = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 4)))
	n = l0 + 13
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	h = i(*B(p.Add(a, v(u(l0))+12)))
	o = *I(p.Add(a, v(u(l0))+8))
	if o != 0 {
		goto d
	}
	if h != 0 {
		j = 0 & h
		goto c
	}
	if g == s {
		goto e
	}
	b = 0
a:
	d = b
b:
	return d
c:
	b = j
	goto a
d:
	if h == 0 {
		goto f
	}
	c = 1
g:
	switch o + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		j = 0
		goto c
	}
e:
	t = Fn9479(m, l, n, g)
	a = m.M
	b = base.B2i32(t == 0)
	goto a
f:
	w = Fn9479(m, l, n, g)
	a = m.M
	c = w
	goto g
j:
	j = base.B2i32(0 < c)
	goto c
k:
	b = i(u(c) >> 31)
	goto a
i:
	b = base.B2i32(c < 1)
	goto a
h:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, f, r, l, s, n, g, h, o, t, w, c, j, b, d i
	q = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18699180, 4)))
	if u(l1) < u(e) {
		d = q
		goto b
	}
	f = 0
	r = *I(p.Add(a, k[44]))
	if u(e+r<<8) <= u(l1) {
		d = f
		goto b
	}
	if l1 == 0 {
		d = f
		goto b
	}
	if (l1-e)&255 != 0 {
		d = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 4)))
	n = l0 + 13
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	h = i(*B(p.Add(a, v(u(l0))+12)))
	o = *I(p.Add(a, v(u(l0))+8))
	if o != 0 {
		goto d
	}
	if h != 0 {
		j = 0 & h
		goto c
	}
	if g == s {
		goto e
	}
	b = 0
a:
	d = b
b:
	return d
c:
	b = j
	goto a
d:
	if h == 0 {
		goto f
	}
	c = 1
g:
	switch o + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		j = 0
		goto c
	}
e:
	t = Fn9479(m, l, n, g)
	a = m.M
	b = base.B2i32(t == 0)
	goto a
f:
	w = Fn9479(m, l, n, g)
	a = m.M
	c = w
	goto g
j:
	j = base.B2i32(0 < c)
	goto c
k:
	b = i(u(c) >> 31)
	goto a
i:
	b = base.B2i32(c < 1)
	goto a
h:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, c, s, t, d, w, T, x, U, y, g, V, W, z, A, X i
	var Y, h, k, e, l, C, D, n, o, q, E, F, Z, G, aa, r i
	var K, ab, L, N, ac, ad, O, P, f, ae, af, ag, Q, R i
	var ah j
	S = m.G0
	c = S - 272
	m.G0 = c
	s = 12
	t = l0 + s
	d = c + 16
	w = c + s
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	x = *I(p.Add(a, v(u(l1))+16))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 14, 2))))
	if u(T) < u(U) {
		N = -1
		goto c
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(y)
	g = *I(p.Add(a, v(u(l1))+20))
	V = *I(p.Add(a, u(x)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	if W != 0 {
		goto d
	}
	h = y
	k = 2
a:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 2))))
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, d, g+k, e)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = e
	l = e
f:
	if l < 8 {
		n = d + e&7
		goto g
	}
	C = l + -8
	D = C + d
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	if ah == 2314885530818453536 {
		l = C
		goto f
	}
	n = D + 8
g:
	o = n
	q = n - d
h:
	if u(o) <= u(d) {
		goto i
	}
	E = -1
	F = o + E
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if Z == 32 {
		o = F
		q = q + E
		goto h
	}
i:
	*I(p.Add(a, u(w))) = q
	G = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l1))+16)) = G + 24
	aa = *I(p.Add(a, v(u(l1))+20))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 14, 2))))
	*I(p.Add(a, v(u(l1))+20)) = aa + r
	K = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l1))+24)) = K - r
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(l1))+28)) = ab + 1
	if K == r {
		goto j
	}
	L = 0
k:
	N = L
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = N
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if ac != 1 {
		goto l
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))) = b(ad)
b:
	m.G0 = c + 272
	return
d:
	z = 3
	A = 1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if X == 0 {
		h = A
		k = z
		goto a
	}
	Y = 1
	*B(p.Add(a, u(t))) = b(Y)
	h = A
	k = z
	goto a
j:
	L = l2
	goto k
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	P = 1
	f = 11561772
m:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	if ae != O {
		goto n
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 4)))
	ag = Fn9479(m, af, c+16, O)
	a = m.M
	if ag == 0 {
		R = P
		goto o
	}
n:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if Q != 0 {
		P = Q
		f = f + 12
		goto m
	}
	R = 0
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+13)), 0, 1))) = b(R)
	goto b
	goto b
}
func Fn63460(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn64121(m *base.Module) int64 {
	var o u
	a := m.M
	var d, e, f, g, h, b, j, k, q, r, c, l, n i
	d = 0
	e = d
	f = 1
	g = d
	for {
		o++
		if o&8191 == 0 {
			base.SpinRelax()
		}
		h = 0
		b = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 18543032, 4)))
		j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
		if j == h {
			c = h
		} else {
			k = j << 10
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
			if q == 1024 {
				c = k
			} else {
				r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
				c = k + r + -1024
			}
		}
		l = c + g
		n = 1
		if f&n != 0 {
			e = n
			f = 0
			g = l
			continue
		}
		break
		break
	}
	return base.I64_extend_i32_u(l)
}
func Fn64261(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn64592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, A, n, o, h, b, j, k, d, l, C, D, q, r, s i
	var t, e, f, E, F, G, w, x, y, z i
	g = 0
	c = 11578960
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if A != l1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l1 != 0 {
		goto d
	}
	w = 0
e:
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	if x&1040187392 == 0 {
		goto f
	}
	return -2
g:
	return -1
b:
	z = g + 1
	if z != 31 {
		g = z
		c = c + 16
		goto c
	}
	goto g
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if o == 0 {
		t = l0
		goto h
	}
	h = n + 1
	b = l0
	j = l1 + -1
	k = o
i:
	d = k & 255
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l == 0 {
		e = b
		f = d
		goto a
	}
	if j == 0 {
		e = b
		f = d
		goto a
	}
	if k&255 == l {
		goto j
	}
	C = Fn9245(m, d)
	a = m.M
	D = Fn9245(m, l)
	a = m.M
	if C != D {
		e = b
		f = d
		goto a
	}
j:
	q = 1
	r = b + q
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s != 0 {
		h = h + q
		b = r
		j = j + -1
		k = s
		goto i
	}
	t = r
h:
	e = t
	f = 0
a:
	E = Fn9245(m, f)
	a = m.M
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	G = Fn9245(m, F)
	a = m.M
	w = E - G
	goto e
f:
	if x != 0 {
		goto k
	}
	y = -2
l:
	return y
k:
	y = g
	goto l
}
func Fn64656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, a i
	_, _ = f, g
	c = -1
	if l0 == 0 {
		a = c
		goto a
	}
	d = 0
	e = i(*B(p.Add(b, base.MemoryEA(m, 0, 23987832, 1))))
	if e&1 == d {
		a = c
		goto a
	}
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		a = -2
	}
a:
	return a
b:
	a = 0
	goto a
d:
	g = Fn9563(m, l0+73744, 0)
	b = m.M
	goto b
c:
	f = Fn9559(m, l0+73744, 0)
	b = m.M
	goto b
	goto b
}
func Fn64955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn28621(m, e, l1, l2)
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
	Fn52473(m, 22206)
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
func Fn65136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, b, j, k, l, n, o, c, f, q, g, d i
	h = m.G0
	e = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		d = e
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = e
		goto a
	}
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4)))
	if f == c {
		g = c
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	g = q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	d = c
a:
	return d
b:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn65266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	if u(l2) < u(l5) {
		goto c
	}
	c = l5
d:
	if u(l3) < u(c) {
		goto e
	}
	a = c
f:
	if l1 == l4 {
		goto a
	}
	if a == 0 {
		goto a
	}
	if a == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, l4, a)
a:
	if l6&128 == 0 {
		goto b
	}
	if u(l2) <= u(a) {
		goto b
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 104, 1))))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 72, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i))(m, l0, l1+a, l2-a, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto g
	}
	return l2
c:
	c = l2
	goto d
e:
	a = l3
	goto f
b:
	return a
g:
	return 0
}
func Fn65282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var c, d, e, a, f, b i
	c = i(*S(p.Add(g, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if -1 < c {
		goto a
	}
	d = c & 255
	if d == 128 {
		goto a
	}
	if d == 255 {
		goto a
	}
	e = 2
	if l2-l1 < e {
		goto a
	}
	a = i(*B(p.Add(g, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((a&223+-65)&255) < 26 {
		b = e
		goto b
	}
	if u(a) < 129 {
		b = 0
		goto b
	}
	if a == 255 {
		goto c
	}
	f = 2
d:
	b = f
b:
	return b
a:
	return 0
c:
	f = 0
	goto d
}
func Fn65649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, e, f, g, q, h, b, c, j, k, l, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = o - d
	if e != 0 {
		n = e
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = d << 2
	q = *I(p.Add(a, u(l1)))
	h = f + g
	b = g + q + -4
b:
	c = h + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j == k {
		goto c
	}
	if u(j) < u(k) {
		goto d
	}
	l = 1
e:
	return l
a:
	return n
f:
	n = 0
	goto a
c:
	if u(f) < u(c) {
		h = c
		b = b + -4
		goto b
	}
	goto f
d:
	l = -1
	goto e
}
func Fn65732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, d, c, q, f, r, g, h, j, s, k, l, n i
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if d < e {
		c = o
	} else {
		c = d
	}
	if c == 0 {
		n = e
	} else {
		if c == 0 {
		} else {
			q = *I(p.Add(a, u(l0)))
			if d < 0 {
				f = q
			} else {
				f = l0
			}
			base.MemoryCopy(m, l1, f, c)
		}
		r = *I(p.Add(a, v(u(l0))+4))
		g = i(*S(p.Add(a, v(u(l0))+11)))
		if g < 0 {
			h = r
		} else {
			h = g
		}
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 1))) = b(j)
		s = *I(p.Add(a, v(u(l0))+4))
		k = i(*S(p.Add(a, v(u(l0))+11)))
		if k < j {
			l = s
		} else {
			l = k
		}
		n = l
	}
	return n
}
func Fn66019(m *base.Module, l0 int32) {
	a := m.M
	var c, e, d, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c&1 == 0 {
		d = c
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c&-2)), 0, 4)))
		d = e
	}
	if d != 0 {
	} else {
		b = c & -2
		if b == 0 {
		} else {
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+4))
				h = *I(p.Add(a, v(u(b))+12))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 16)
			a = m.M
		}
		*I(p.Add(a, u(l0))) = 0
	}
	return
}
func Fn66135(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d&1 == 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	c = e
a:
	if c != 0 {
		goto b
	}
	f = Fn9012(m, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = f
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, u(l0))) = b | 1
	return b + 4
b:
	h = Fn66122(m, c, 16, 4, 28820)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = h
		goto d
	}
c:
	return 0
}
func Fn66160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n, o, q, r, s i
	var t j
	_, _, _ = k, o, r
	d = m.G0
	b = d - 64
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn66328(m, b+4, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn8133(m, g+156, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn66329(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 64
	return l0
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = Fn66329(m, c)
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
func Fn66162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n, o, q, r, s i
	var t j
	_, _, _ = k, o, r
	d = m.G0
	b = d - 64
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn66328(m, b+4, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn8133(m, g+156, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn66329(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 64
	return l0
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = Fn66329(m, c)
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
func Fn66251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, x, y, k, l, z, d, e, A, n, C, b, D, f, E, c i
	var F, o, G, q, r, s, H, K, t, L, w i
	var g j
	if -1 < l1 {
		goto c
	}
	h = l1
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 7, 1))))
	if y == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k + -1
	if 0 < k {
		goto a
	}
e:
	l = *I(p.Add(a, u(l0)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	if z == 0 {
		goto f
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if -1 < g {
		goto a
	}
	d = base.I32_wrap_i64(g)
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))))
	if A != 0 {
		goto h
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+4)) = n + -1
	if n == 0 {
		d = e
		goto g
	}
a:
	q = h + 1
	if q != 0 {
		h = q
		goto d
	}
b:
	return
c:
	if l1 == 0 {
		goto b
	}
	r = l1 + 1
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 7, 1))))
	if H == 0 {
		goto j
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = K + 1
	*I(p.Add(a, v(u(l0))+4)) = t
	L = i(*B(p.Add(a, v(u(s))+6)))
	if t < L {
		goto k
	}
j:
	Fn66264(m, l0)
	a = m.M
k:
	w = r + -1
	if 1 < u(w) {
		r = w
		goto i
	}
	goto b
f:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l+C<<2+248)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	if D != 0 {
		o = b
		goto l
	}
	f = b
m:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+E<<2+248)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if F == 0 {
		f = c
		goto m
	}
	o = c
l:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 6, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = G + -1
	goto a
h:
	*J(p.Add(a, u(l0))) = g
	goto a
}
func Fn66327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n, o, q, r, s i
	var t j
	_, _, _ = k, o, r
	d = m.G0
	b = d - 64
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn66328(m, b+4, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn8117(m, g+156, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn66329(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 64
	return l0
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = Fn66329(m, c)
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
func Fn66330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n, o, q, r, s i
	var t j
	_, _, _ = k, o, r
	d = m.G0
	b = d - 64
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn66328(m, b+4, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn8123(m, g+156, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn66329(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 64
	return l0
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = Fn66329(m, c)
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
func Fn66336(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j i
	d = m.G0
	Fn66337(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = 0
	*I(p.Add(a, v(u(l0))+4)) = c
	if b == c {
		goto c
	}
	Fn66338(m, l0+4, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, u(l0)))
	j = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = h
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
func Fn66338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = b
	if l1 == 0 {
		goto a
	}
	b = Fn8107(m, l1+156)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 1))))
	if d&1 == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	Fn9018(m, e, f<<2)
	a = m.M
c:
	g = i(*S(p.Add(a, v(u(l1))+79)))
	if -1 < g {
		goto d
	}
	h = *I(p.Add(a, v(u(l1))+68))
	j = *I(p.Add(a, v(u(l1))+76))
	Fn9018(m, h, j&2147483647)
	a = m.M
d:
	Fn9018(m, l1, 30252)
	a = m.M
a:
	return
b:
	return
}
