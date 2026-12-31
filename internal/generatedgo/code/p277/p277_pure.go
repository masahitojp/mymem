package p277

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p276"
	"sync/atomic"
	p "unsafe"
)

func Fn187(m *base.Module, l0 int32) {
	a := m.M
	var c, d, j, k, b, e, l, n, f, o, q, g, r, s, h, t i
	var w i
	if l0 == 0 {
		goto b
	}
	c = 16
	d = 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if u(j) <= u(d) {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+20))
	b = k + c
	e = b + -16
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn5659(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(e))) = 0
	f = b + -12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn3229(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(f))) = 0
	g = b + -8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn4942(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(g))) = 0
	h = b + -4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn3734(m, t, 522226, 257)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	c = c + 20
	d = d + 1
	goto c
b:
	return
a:
	return
}
func Fn283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, b, j, k, l, d, n, o, q, r i
	_ = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 129 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531362, 1716, 460022)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 20, 356, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	b = Fn1259(m, 9377160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531362, 1723, 460022)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 524295, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	o = Fn1281(m, b, 104, 0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn278(m, l0, b, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 1
}
func Fn314(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, t, w, k, l, n, b, x, y, o, f, c, z, q, j, A i
	var B, C, g, D, E, r, F, h, G, H, J, s, d i
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t != 0 {
		d = e
		goto a
	}
	if l0 == 0 {
		goto c
	}
	w = *I(p.Add(a, u(l0)))
	if w != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	if k != 0 {
		b = k
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if n != 0 {
		b = n
		goto e
	}
c:
	b = 0
e:
	if b == 0 {
		d = e
		goto a
	}
	x = Fn529(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		d = e
		goto a
	}
	o = 0
	f = o
	c = o
g:
	if b != 0 {
		goto h
	}
	q = -1
i:
	if q <= c {
		d = f
		goto a
	}
	j = 0
	if b == j {
		g = j
		goto d
	}
	if c < 0 {
		g = j
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if A <= c {
		g = 0
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+c<<2)), 0, 4)))
	g = C
d:
	D = Fn531(m, l0, g, 65537, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		s = f
		goto f
	}
	if f != 0 {
		h = f
		goto j
	}
	r = Fn4780(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if r == 0 {
		goto k
	}
	h = r
j:
	G = Fn4792(m, h, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		s = h
		goto f
	}
	Fn4778(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
k:
	d = 0
a:
	return d
b:
	return 0
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = z
	goto i
f:
	f = s
	c = c + 1
	goto g
}
func Fn463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 784, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, v(u(l1))+780))
		if c == 0 {
		} else {
			d = l0 + 32
			e = l0 + 36
			if b != e {
				if c != d {
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 780, 4))) = c
					g = *I(p.Add(a, v(u(l1))+780))
					*I(p.Add(a, base.MemoryEA(m, v(u(g)), 784, 4))) = b
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 780, 4))) = d
					*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
				}
			} else {
				if c != d {
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 784, 4))) = e
					*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
				} else {
					f = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
					*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = f
				}
			}
			*I(p.Add(a, v(u(l1))+784)) = 0
			*J(p.Add(a, v(u(l1))+776)) = 0
		}
	}
	return
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, j, k, c, d, l, n, e, o, q, f, g, r i
	b = Fn617(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 532120, 159, 316311)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	c = 10
d:
	d = 0
	Fn863(m, l0, c, 164, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3716, 4)))
	e = n + l1
	if v(base.I64_extend_i32_u(e)) <= v(base.I64_extend_i32_u(b)+base.I64_extend_i32_u(l2)) {
		goto e
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 532120, 168, 316311)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l3 != 0 {
		goto f
	}
	f = 10
g:
	g = 0
	Fn863(m, l0, f, 164, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
c:
	c = 80
	goto d
e:
	*I(p.Add(a, v(u(l0))+3716)) = e
	return 1
f:
	f = 80
	goto g
}
func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, b, y i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 892, 4)))
	if c == 0 {
		return 2
	}
	d = Fn3788(m, l1, 16, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn3774(m, l1, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = Fn3774(m, l1, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+892))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 4)))
	n = Fn3793(m, l1, k, l, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = Fn3775(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn3775(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		return 1
	}
b:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 523925, 1852, 261756)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
}
func Fn919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d j
	var e, f, c, g, l, n, o, q, k, r, s, t, w, x, y, z i
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8))) = d
	e = 16
	f = l1 + e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	c = 8
	g = l1 + c
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	*B(p.Add(a, u(l1))) = b(l)
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	o = i(*B(p.Add(a, v(u(l0))+1)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	*I(p.Add(a, v(u(l1))+4)) = n<<(uint(c)%32) | o<<(uint(e)%32) | q
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	r = k<<(uint(c)%32) | i(u(k)>>(uint(c)%32))
	*H(p.Add(a, u(g))) = h(r)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	t = i(*B(p.Add(a, v(u(l0))+6)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = s<<(uint(c)%32) | t<<(uint(e)%32) | w
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))))
	y = i(*B(p.Add(a, v(u(l0))+9)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	*I(p.Add(a, u(f))) = x<<(uint(c)%32) | y<<(uint(e)%32) | z
	return
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, j, k, l, b, n, o, q, d, r, s, t, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f&-257 == l2 {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 522427, 515, 296225)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 13, 225, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	b = Fn1374(m, k, l, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 522427, 521, 296225)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 13, 105, d, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
c:
	s = i(*B(p.Add(a, v(u(l0))+5)))
	if s&1 == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if t != 0 {
		e = 1
		goto e
	}
	e = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
d:
	return b
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, b, h, d, j, k, l, e, n, o, q, r, s, t, f i
	_ = q
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn1016(m, c, c, h, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		f = c
		goto b
	}
	if u(d) < 9 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 522427, 632, 77621)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 223, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = e
b:
	m.G0 = b + 16
	return f
a:
	return 0
c:
	o = *I(p.Add(a, u(l2)))
	q = Fn1016(m, b+8, l1, o, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn1019(m, l0, b+8, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
}
func Fn1397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, c, k, l, n, o, q, r, s, t i
	if l2 == 0 {
		return 0
	}
	d = l2 << 2
	e = d + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	if f == g {
		goto a
	}
	if u(g) < u(f) {
		goto b
	}
	h = -1
c:
	return h
a:
	j = d + -8
	b = l0 + j
	c = l1 + j
	k = l2 + -1
d:
	l = 0
	n = k + -1
	if n < l {
		t = l
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = -4
	if q == o {
		b = b + r
		c = c + r
		k = n
		goto d
	}
	if u(o) < u(q) {
		goto f
	}
	s = -1
g:
	t = s
e:
	return t
b:
	h = 1
	goto c
f:
	s = 1
	goto g
}
func Fn1398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, j, F, k, c, l, n, G, o, q, r, s, t, w i
	var d, e, x, y, z, A, B, C, D, E, f i
	if -1 < l3 {
		goto a
	}
	g = 2
	b = l2<<(uint(g)%32) - l3<<(uint(g)%32) + l1 + -4
	h = l3 + -1
d:
	j = h + 1
	if j == 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F == 0 {
		b = b + -4
		h = j
		goto d
	}
	return -1
a:
	if l3 < 1 {
		goto b
	}
	k = 2
	c = l3<<(uint(k)%32) + l2<<(uint(k)%32) + l0 + -4
	l = l3 + 1
e:
	n = l + -1
	if n < 1 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if G == 0 {
		c = c + -4
		l = n
		goto e
	}
	return 1
b:
	if l2 != 0 {
		goto f
	}
	f = 0
c:
	return f
f:
	o = l2 << 2
	q = o + -4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 4)))
	if r == s {
		goto g
	}
	if u(s) < u(r) {
		goto h
	}
	t = -1
i:
	f = t
	goto c
g:
	w = o + -8
	d = l0 + w
	e = l1 + w
	x = l2 + -1
j:
	y = 0
	z = x + -1
	if z < y {
		E = y
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = -4
	if B == A {
		d = d + C
		e = e + C
		x = z
		goto j
	}
	if u(A) < u(B) {
		goto l
	}
	D = -1
m:
	E = D
k:
	f = E
	goto c
h:
	t = 1
	goto i
l:
	D = 1
	goto m
}
func Fn1566(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, l, n, o, g, q, r, c, s, e, f, t, w, x, d i
	var y, z, h i
	_ = l
	j = m.G0
	b = j - 32
	m.G0 = b
	l = Fn3692(m, 64, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	o = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17636712, 4)))
	if g == o {
		goto c
	}
	Fn4800(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, k[0]))
	c = Fn4789(m, r, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c < 0 {
		goto c
	}
	e = 0
	f = *I(p.Add(a, k[0]))
	if f == e {
		d = e
		goto b
	}
	if c < 0 {
		d = e
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t <= c {
		d = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c<<2)), 0, 4)))
	d = x
b:
	h = d
d:
	m.G0 = b + 32
	return h
a:
	return 0
c:
	y = Fn4146(m, b+12, 9392752, 28, 20, 454)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto d
}
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, j, k, l, n, o, d, q, r i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 532309, 1132, 30400)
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
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn2019(m, b, j, l2, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 532309, 1138, 30400)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 524304, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
d:
	r = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = r + l2
	return b
}
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, f, O, A, C, D, g, b, l, n, E, P, o, Q, R, S i
	var F, G, T, U, V, q, h, c, W, X, Y, r, d, s, t, Z i
	var w, H, aa, e, x, y, z, ab, J, K, ac, j, ad, ae, L, af i
	var ag, ah, N, ai i
	_ = P
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = k + -1
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))))
	if O&4 == 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l3))+8))
	C = 0
	if C < A {
		goto i
	}
	D = C
j:
	g = 0
	b = g
	l = g
	n = g
	E = g
k:
	if D == b {
		goto l
	}
	P = base.B2i32(f == b)
	if f == b {
		goto m
	}
	o = E
n:
	Q = *I(p.Add(a, u(l3)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+l)), 0, 4)))
	S = Fn1357(m, R)
	a = m.M
	if f == b {
		goto o
	}
	F = 0
p:
	b = b + 1
	l = l + 4
	n = (o^-1)&32 + n + F
	E = o
	goto k
q:
	X = Fn1406(m, l3)
	a = m.M
	if X == 0 {
		goto c
	}
	Y = *I(p.Add(a, v(u(l3))+4))
	r = Y
	d = 0
r:
	s = r
	t = r<<5 + -1
s:
	if s < 1 {
		goto d
	}
	Z = *I(p.Add(a, u(l3)))
	w = s + -1
	H = Z + w<<2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aa == 0 {
		s = w
		t = t + -32
		goto s
	}
	e = d
	x = 31
	y = t
	z = -2147483648
t:
	if x < 0 {
		r = w
		d = e
		goto r
	}
	ab = *I(p.Add(a, u(H)))
	if ab&z == 0 {
		J = e
		goto u
	}
	if h <= e {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e<<2)), 0, 4))) = y
v:
	J = e + 1
u:
	K = -1
	e = J
	x = x + K
	y = y + K
	z = i(u(z) >> 1)
	goto t
b:
	h = q + 1
	c = Fn3730(m, h<<2, 525960, 467)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
	return 0
h:
	if k != 0 {
		goto w
	}
	q = 0
	goto b
i:
	D = A
	goto j
l:
	if k != 0 {
		goto x
	}
	G = 0
y:
	q = G
	goto b
m:
	o = -1
	goto n
o:
	F = S
	goto p
x:
	G = n
	goto y
w:
	T = *I(p.Add(a, u(l3)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+f<<2)), 0, 4)))
	V = Fn1357(m, U)
	a = m.M
	q = V + f<<5
	goto b
a:
	return 0
e:
	Fn3734(m, c, 525960, 478)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return N
z:
	ag = Fn1942(m, l0, l1, l2, c, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	N = ag
	goto e
f:
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 525960, 472, 304398)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 3, 106, L, L)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	N = j
	goto e
g:
	if j == 0 {
		goto f
	}
	if j <= h {
		goto z
	}
	goto f
c:
	j = 0
	goto g
d:
	if d < 1 {
		goto A
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 661 < ac {
		goto c
	}
A:
	if h <= d {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+d<<2)), 0, 4))) = -1
B:
	j = d + 1
	goto g
	goto d
}
func Fn2396(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, b, h, j, k, e, l i
	c = Fn3730(m, 8, 520464, 765)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = Fn4025(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	if d != 0 {
		goto c
	}
	e = 772
d:
	Fn3734(m, c, 520464, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
c:
	b = Fn3451(m, 737, 738)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 742
	*I(p.Add(a, v(u(b))+20)) = 741
	*I(p.Add(a, v(u(b))+12)) = 739
	*I(p.Add(a, v(u(b))+16)) = 740
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
	if b != 0 {
		return c
	}
	j = *I(p.Add(a, u(c)))
	Fn4029(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 779
	goto d
}
func Fn2538(m *base.Module) {
	a := m.M
	var d, g, h, j, e, l, b, n, o, q, f, c i
	d = 0
	g = Fn3692(m, 262144, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	j = 0
	e = Fn4025(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17636840, 4))) = e
	if e == 0 {
		c = j
		goto b
	}
	b = Fn3451(m, 778, 779)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 783
	*I(p.Add(a, v(u(b))+20)) = 782
	*I(p.Add(a, v(u(b))+12)) = 780
	*I(p.Add(a, v(u(b))+16)) = 781
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 17636844, 4))) = b
	if b != 0 {
		c = 1
		goto b
	}
	o = *I(p.Add(a, k[1]))
	Fn4029(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, k[1])) = f
	c = f
b:
	*I(p.Add(a, base.MemoryEA(m, 0, 17636852, 4))) = c
	return
a:
	return
}
func Fn3351(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y i
	_ = s
	if l0 == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if c == 0 {
		goto b
	}
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	Fn3353(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3354(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+16))
	Fn2977(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+8))
	Fn3734(m, j, 531420, 404)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn3229(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn3229(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+68))
	s = Fn2430(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Fn1363(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn3734(m, l0, 531420, 411)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn3472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, C, b, r, D, c, j, h, s, q, l, k, d, E, t, n i
	var w, x, F, G, o, y, e, z, H, J, K, L, N, O, A, f i
	g = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	if l3 < 1 {
		f = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3 + -1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = r + 1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if D != 48 {
		f = g
		goto a
	}
	c = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if j != 0 {
		goto e
	}
	z = 0
f:
	if z == 0 {
		f = g
		goto a
	}
	H = Fn3471(m, b, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if H == 0 {
		f = g
		goto a
	}
	K = Fn3471(m, b, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K == 0 {
		f = g
		goto a
	}
	N = *I(p.Add(a, v(u(b))+4))
	if N != 0 {
		f = g
		goto a
	}
	O = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, u(l2))) = A
	f = A - O
a:
	m.G0 = b + 16
	return f
e:
	h = *I(p.Add(a, u(c)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	q = j + -1
	*I(p.Add(a, v(u(c))+4)) = q
	l = h + 1
	*I(p.Add(a, u(c))) = l
	k = s & 255
	d = 0
	if s < d {
		goto g
	}
	if u(q) < u(k) {
		e = d
		goto b
	}
	*I(p.Add(a, u(b))) = l
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(c))) = l + k
	E = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = E - k
d:
	e = 1
b:
	z = e
	goto f
g:
	switch k + -129 {
	case 0:
		goto h
	case 1:
	default:
		e = d
		goto b
	}
	if u(j) < 3 {
		e = d
		goto b
	}
	x = j + -3
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	o = F<<8 | G
	if u(x) < u(o) {
		e = d
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = x - o
	y = h + 3
	*I(p.Add(a, u(c))) = y + o
	*I(p.Add(a, v(u(b))+4)) = o
	*I(p.Add(a, u(b))) = y
	goto d
h:
	if q == 0 {
		e = d
		goto b
	}
	t = j + -2
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if u(t) < u(n) {
		e = d
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = t - n
	w = h + 2
	*I(p.Add(a, u(c))) = w + n
	*I(p.Add(a, v(u(b))+4)) = n
	*I(p.Add(a, u(b))) = w
	goto d
c:
	return 0
}
func Fn4071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.M
	var l, a, d, e, n, f, g, h, j, o, q, k, r, s, t i
	l = m.G0
	a = l - 16
	m.G0 = a
	d = 0
a:
	if l2 == d {
		goto b
	}
	e = i(u(d) >> 3)
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	f = 7
	g = d & f
	h = g ^ f
	j = 1
	o = (0 - i(u(n)>>(uint(h)%32))&j) & 128
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 15, 1))) = b(o)
	Fn4072(m, a+15, a+14, j, l3, l4, l6, l7)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	k = l1 + e
	r = i(*B(p.Add(c, v(u(a))+14)))
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	t = i(u(r&128)>>(uint(g)%32)) | s&base.I32_rotl(i(-2), h)
	*B(p.Add(c, u(k))) = b(t)
	d = d + 1
	goto a
b:
	m.G0 = a + 16
	return
c:
	return
}
func Fn4764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, g, t, w, c, x, Z, y, aa, ab, z, h, e, k, d, A i
	var l, C, D, n, E, F, G, H, K, o, ac, f, ad, q, ae, r i
	var af, L, N, O, P, Q, R, S, T, U, V, W, X, s i
	var ag j
	if l2 == 0 {
		s = 1
	} else {
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 396, 4)))
		if Y&-2 == 2 {
			s = 0
		} else {
			g = l0 + 200
			t = *I(p.Add(a, v(u(l0))+376))
			w = g + t
			c = *I(p.Add(a, v(u(l0))+368))
			x = c - t
			if x == 0 {
			} else {
				base.MemoryFill(m, w, i(0), x)
			}
			Z = i(*B(p.Add(a, v(u(l0))+380)))
			*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(Z)
			y = c + g + -1
			aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
			ab = aa | 128
			*B(p.Add(a, u(y))) = b(ab)
			z = g
			h = c
			for {
				if u(h) < u(c) {
					break
				}
				e = 0
				k = i(u(c) >> 3)
				for {
					d = z + e
					if k == 0 {
						break
					}
					A = l0 + e
					l = 4
					C = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
					D = -1431655766
					n = 3
					E = -858993460
					F = 5
					G = -252645136
					H = C & D * n & E * F & G
					K = 17
					o = 1
					ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 1))))
					f = 8
					ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
					q = 2
					ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 1))))
					r = 16
					af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 1))))
					L = ac<<(uint(f)%32) | ad | ae<<(uint(r)%32) | af<<24
					N = 1431655765
					O = C & N
					P = 858993459
					Q = (i(u(O)>>(uint(o)%32)) | O) & P
					R = 252645135
					S = (i(u(Q)>>(uint(q)%32)) | Q) & R
					T = (i(u(S)>>(uint(l)%32)) | S) & 16711935
					U = L & N
					V = (i(u(U)>>(uint(o)%32)) | U) & P
					W = (i(u(V)>>(uint(q)%32)) | V) & R
					X = i(u(W)>>(uint(l)%32)) | W
					ag = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
					*J(p.Add(a, u(A))) = base.I64_extend_i32_u(H*K&-16777216|i(u(L&D*n&E*F&G*K&-16711936*257)>>(uint(r)%32))|H*4352&16711680)<<32 | base.I64_extend_i32_u((i(u(T)>>(uint(f)%32))|T)<<(uint(r)%32)|(X&255|i(u(X)>>(uint(f)%32))&65280)) ^ ag
					e = e + f
					k = k + -1
					continue
					break
				}
				Fn4756(m, l0)
				a = m.M
				z = d
				h = h - c
				continue
				break
			}
			*I(p.Add(a, v(u(l0))+396)) = 2
			Fn4758(m, l0, l1, l2, c, 0)
			a = m.M
			s = 1
		}
	}
	return s
}
func Fn4766(m *base.Module, l0 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 1230299281376055969
	*J(p.Add(a, v(u(l0))+48)) = 4583966954114332360
	*J(p.Add(a, v(u(l0))+40)) = 8638871050018654530
	*J(p.Add(a, v(u(l0))+32)) = 1111592415079452072
	*J(p.Add(a, v(u(l0))+24)) = 7466358040605728719
	*J(p.Add(a, v(u(l0))+16)) = 2160240930085379202
	*J(p.Add(a, v(u(l0))+8)) = 8350123849800275158
	*J(p.Add(a, u(l0))) = -8341449602262348382
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 120259084288
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	return 1
}
func Fn4767(m *base.Module, l0 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 1060366662362279074
	*J(p.Add(a, v(u(l0))+48)) = 3098927326965381290
	*J(p.Add(a, v(u(l0))+40)) = -4729309413028513390
	*J(p.Add(a, v(u(l0))+32)) = -7626776825740460061
	*J(p.Add(a, v(u(l0))+24)) = -7622211418569250115
	*J(p.Add(a, v(u(l0))+16)) = 2563595384472711505
	*J(p.Add(a, v(u(l0))+8)) = -6965556091613846334
	*J(p.Add(a, u(l0))) = 2463787394917988140
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 137438953472
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	return 1
}
func Fn4768(m *base.Module, l0 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 5167115440072839076
	*J(p.Add(a, v(u(l0))+48)) = -2662702644619276377
	*J(p.Add(a, v(u(l0))+40)) = -8163818279084223215
	*J(p.Add(a, v(u(l0))+32)) = 7436329637833083697
	*J(p.Add(a, v(u(l0))+24)) = 1526699215303891257
	*J(p.Add(a, v(u(l0))+16)) = -7973340178411365097
	*J(p.Add(a, v(u(l0))+8)) = 7105036623409894663
	*J(p.Add(a, u(l0))) = -3766243637369397544
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 206158430208
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	return 1
}
func Fn4859(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, c, o, d, q, r, e, s, b, t, f, w i
	var g, x, y i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = Fn4149(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 21 {
		goto b
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 530528, 78, 537739)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 35, 121, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 530528, 83, 537739)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 35, 101, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
c:
	b = l0 + 24
	if b != 0 {
		goto d
	}
	f = 0
e:
	if b != 0 {
		goto f
	}
	g = 0
g:
	x = Fn1094(m, d, 9582716, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = t
	goto e
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = w
	goto g
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, j, c, k, g, l, n, o, d, q, r, s, t, e i
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	c = Fn5631(m, f, b+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l != 28 {
		d = g
		goto c
	}
	n = Fn3254(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
c:
	Fn3229(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = r
	if l0 == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1721(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = d
d:
	e = d
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, j, c, k, g, l, n, o, d, q, r, s, t, e i
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	c = Fn5631(m, f, b+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l != 920 {
		d = g
		goto c
	}
	n = Fn3254(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
c:
	Fn3229(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = r
	if l0 == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1721(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = d
d:
	e = d
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn5642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, j, c, k, g, l, n, o, d, q, r, s, t, e i
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	c = Fn5631(m, f, b+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l != 1088 {
		d = g
		goto c
	}
	n = Fn3250(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
c:
	Fn3229(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = r
	if l0 == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn2255(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = d
d:
	e = d
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn5643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, j, c, k, g, l, n, o, d, q, r, s, t, e i
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	c = Fn5631(m, f, b+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l != 1034 {
		d = g
		goto c
	}
	n = Fn3245(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
c:
	Fn3229(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = r
	if l0 == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn2255(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = d
d:
	e = d
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn5644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, j, c, k, g, l, n, o, d, q, r, s, t, e i
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	c = Fn5631(m, f, b+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l != 1035 {
		d = g
		goto c
	}
	n = Fn3248(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
c:
	Fn3229(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = r
	if l0 == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn2255(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = d
d:
	e = d
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1473, 429792)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 28, 796240, 2288, 2284, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1473, 429792)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1474, 429753)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 920, 796234, 2288, 2284, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1474, 429753)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1492, 431379)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 28, 796240, 2288, 2299, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1492, 431379)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1493, 431340)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 920, 796234, 2288, 2299, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1493, 431340)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1540, 430081)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 116, 757177, 0, 2300, l5, l6, 2290, 2309)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1540, 430081)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1541, 431668)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 116, 757177, 0, 2301, l5, l6, 2290, 2309)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1541, 431668)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1542, 430467)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 116, 757177, 0, 2302, l5, l6, 2290, 2309)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1542, 430467)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1543, 432054)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 116, 757177, 0, 2303, l5, l6, 2290, 2309)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1543, 432054)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1544, 430838)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 116, 757351, 0, 2304, l5, l6, 2290, 2310)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1544, 430838)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1545, 432425)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 116, 757351, 0, 2305, l5, l6, 2290, 2310)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1545, 432425)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1548, 429998)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2300, l5, l6, 2294, 2311)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1548, 429998)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1549, 431585)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2301, l5, l6, 2294, 2311)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1549, 431585)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1550, 430402)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2302, l5, l6, 2294, 2311)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1550, 430402)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1551, 431989)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2303, l5, l6, 2294, 2311)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1551, 431989)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1552, 430761)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 408, 757322, 0, 2304, l5, l6, 2294, 2312)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1552, 430761)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1553, 432348)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 408, 757322, 0, 2305, l5, l6, 2294, 2312)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520283, 1553, 432348)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1698, 431135)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 28, 796240, 2288, 2284, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1698, 431135)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1699, 432722)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 28, 796240, 2288, 2299, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1699, 432722)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1700, 431113)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 920, 796234, 2288, 2284, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1700, 431113)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1701, 432700)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 920, 796234, 2288, 2299, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1701, 432700)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1722, 431219)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 28, 796240, 2288, 2284, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1722, 431219)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1723, 432806)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 28, 796240, 2288, 2299, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1723, 432806)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1724, 431265)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 920, 796234, 2288, 2284, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1724, 431265)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, a, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1725, 432852)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&132 == 0 {
		goto c
	}
	a = 0
	g = Fn6368(m, l0, l1, l2, 920, 796234, 2288, 2299, a, a, a, 2289)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1725, 432852)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn7097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, b, ai, s, f, aj, P, Q, R, l, c, t, w, S, ak i
	var x, al, am, an, T, U, ao, ap, aq, y, g, z, h, ar, V, W i
	var X, n, d, A, C, Y, as, D, at, au, av, Z, aa, aw, ax, ay i
	var E, j, F, k, az, ab, ac, ad, o, e, G, H, ae, aA, J, aB i
	var aC, aD, af, ag, aE, aF, aG, K, q, r, aH, aI, L, aJ, ah i
	_, _, _ = ak, as, aA
	N = 114
	O = 25
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		q = N
		r = O
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ai == 0 {
		q = N
		r = O
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = s + -1
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if aj&4 == 0 {
		goto g
	}
	P = *I(p.Add(a, v(u(b))+8))
	Q = 0
	if Q < P {
		goto h
	}
	R = Q
i:
	l = 0
	c = l
	t = l
	w = l
	S = l
j:
	if R == c {
		goto k
	}
	ak = base.B2i32(f == c)
	if f == c {
		goto l
	}
	x = S
m:
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+t)), 0, 4)))
	an = Fn1357(m, am)
	a = m.M
	if f == c {
		goto n
	}
	T = 0
o:
	c = c + 1
	t = t + 4
	w = (x^-1)&32 + w + T
	S = x
	goto j
f:
	return ah
a:
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	Fn2573(m, 526790, r, 133645)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	L = 0
	Fn2574(m, 10, q, L, L)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 2048
	ah = L
	goto f
p:
	g = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = z + -1
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if ar&4 == 0 {
		goto q
	}
	V = *I(p.Add(a, v(u(g))+8))
	W = 0
	if W < V {
		goto r
	}
	X = W
s:
	n = 0
	d = n
	A = n
	C = n
	Y = n
t:
	if X == d {
		goto u
	}
	as = base.B2i32(h == d)
	if h == d {
		goto v
	}
	D = Y
w:
	at = *I(p.Add(a, u(g)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+A)), 0, 4)))
	av = Fn1357(m, au)
	a = m.M
	if h == d {
		goto x
	}
	Z = 0
y:
	d = d + 1
	A = A + 4
	C = (D^-1)&32 + C + Z
	Y = D
	goto t
c:
	if y <= 10000 {
		goto p
	}
	q = 103
	r = 31
	goto a
g:
	if s != 0 {
		goto z
	}
	y = 0
	goto c
h:
	R = P
	goto i
k:
	if s != 0 {
		goto A
	}
	U = 0
B:
	y = U
	goto c
l:
	x = -1
	goto m
n:
	T = an
	goto o
A:
	U = w
	goto B
z:
	ao = *I(p.Add(a, u(b)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+f<<2)), 0, 4)))
	aq = Fn1357(m, ap)
	a = m.M
	y = aq + f<<5
	goto c
d:
	j = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = F + -1
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 1))))
	if az&4 == 0 {
		goto C
	}
	ab = *I(p.Add(a, v(u(j))+8))
	ac = 0
	if ac < ab {
		goto D
	}
	ad = ac
E:
	o = 0
	e = o
	G = o
	H = o
	ae = o
F:
	if ad == e {
		goto G
	}
	aA = base.B2i32(k == e)
	if k == e {
		goto H
	}
	J = ae
I:
	aB = *I(p.Add(a, u(j)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+G)), 0, 4)))
	aD = Fn1357(m, aC)
	a = m.M
	if k == e {
		goto J
	}
	af = 0
K:
	e = e + 1
	G = G + 4
	H = (J^-1)&32 + H + af
	ae = J
	goto F
q:
	if z != 0 {
		goto L
	}
	E = 0
	goto d
r:
	X = V
	goto s
u:
	if z != 0 {
		goto M
	}
	aa = 0
N:
	E = aa
	goto d
v:
	D = -1
	goto w
x:
	Z = av
	goto y
M:
	aa = C
	goto N
L:
	aw = *I(p.Add(a, u(g)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+h<<2)), 0, 4)))
	ay = Fn1357(m, ax)
	a = m.M
	E = ay + h<<5
	goto d
e:
	if E < K {
		ah = 1
		goto f
	}
	q = 102
	r = 37
	goto a
C:
	if F != 0 {
		goto O
	}
	K = 0
	goto e
D:
	ad = ab
	goto E
G:
	if F != 0 {
		goto P
	}
	ag = 0
Q:
	K = ag
	goto e
H:
	J = -1
	goto I
J:
	af = aD
	goto K
P:
	ag = H
	goto Q
O:
	aE = *I(p.Add(a, u(j)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+k<<2)), 0, 4)))
	aG = Fn1357(m, aF)
	a = m.M
	K = aG + k<<5
	goto e
b:
	return 0
}
func Fn7476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, n, w, c, o, q, r, x, y, j, d, s, z, e, A i
	var B, k, f, t, C, g, D, E, F, l i
	if l0 == 0 {
		goto b
	}
	h = 0
	if l1 == h {
		c = h
		goto c
	}
	b = l1
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n == 0 {
		c = h
		goto c
	}
	w = Fn9471(m, 459334, n)
	a = m.M
	if w != 0 {
		goto h
	}
	c = b
c:
	if c == 0 {
		goto i
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	if q != 0 {
		goto j
	}
	r = o
k:
	x = Fn3861(m, c, r, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		l = o
		goto d
	}
i:
	j = 0
	if l1 == j {
		e = j
		goto e
	}
	d = l1
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s == 0 {
		e = j
		goto e
	}
	z = Fn9471(m, 66308, s)
	a = m.M
	if z != 0 {
		goto m
	}
	e = d
e:
	if e == 0 {
		goto n
	}
	A = Fn3859(m, e, l0+284)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
n:
	k = 0
	if l1 == k {
		g = k
		goto f
	}
	f = l1
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t == 0 {
		g = k
		goto f
	}
	C = Fn9471(m, 390041, t)
	a = m.M
	if C != 0 {
		goto p
	}
	g = f
f:
	if g == 0 {
		goto q
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	E = Fn3832(m, g, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		l = 0
		goto d
	}
q:
	l = 1
d:
	return l
b:
	return 0
h:
	b = b + 20
	goto g
j:
	r = l0 + 24
	goto k
a:
	return 0
m:
	d = d + 20
	goto l
p:
	f = f + 20
	goto o
}
func Fn7887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, n, o, g, z, q, e, f, A, r, C, b, D, s, h, E i
	var F, t, k, G, H, c, K, w, l i
	var L, d, x j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	n = *I(p.Add(a, u(l0)))
	o = y + n
	if u(l2) < u(o) {
		goto e
	}
	g = o
f:
	if u(g) <= u(l1) {
		goto a
	}
	z = m.G1
	q = g - l1
	if q == 0 {
		goto a
	}
	L = *J(p.Add(a, v(u(l0))+32))
	e = l1
	f = q
	d = L + base.I64_extend_i32_u(l1-n)
g:
	A = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = m.G0
	b = C - 48
	m.G0 = b
	if -1 < d {
		goto h
	}
	D = m.G1
	s = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(D+s)), 0, 4))) = s
	c = -1
b:
	m.G0 = b + 48
	if -1 < c {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z+28)), 0, 4)))
	if K == 27 {
		w = e
		l = f
		x = d
		goto c
	}
	return -1
a:
	return 0
e:
	g = l2
	goto f
c:
	if l != 0 {
		e = w
		f = l
		d = x
		goto g
	}
	goto a
i:
	w = e + c
	l = f - c
	x = d + base.I64_extend_i32_u(c)
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = e
	h = Fn9127(m, r, b+40, 1, d, b+36)
	a = m.M
	if h == 0 {
		goto j
	}
	if h != 76 {
		k = h
		goto d
	}
	E = Fn9120(m, r, b+8)
	a = m.M
	if E != 0 {
		k = 76
		goto d
	}
	F = i(*B(p.Add(a, v(u(b))+16)))
	if F&64 != 0 {
		goto k
	}
	t = 8
l:
	k = t
d:
	G = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = k
	c = -1
	goto b
j:
	H = *I(p.Add(a, v(u(b))+36))
	c = H
	goto b
k:
	t = 70
	goto l
}
func Fn7961(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, f, d, e, q, g, j, k, r, l, h, s, t i
	_ = o
	if l2 == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
		o = base.B2i32(c < 0)
		if c < 0 {
			f = n
		} else {
			f = c
		}
		d = f - l1
		if u(d) < u(l2) {
			e = d
		} else {
			e = l2
		}
		q = *I(p.Add(a, u(l0)))
		if c < 0 {
			g = q
		} else {
			g = l0
		}
		if u(d) <= u(l2) {
			l = c
		} else {
			j = d - e
			if j == 0 {
			} else {
				k = g + l1
				base.MemoryCopy(m, k, k+e, j)
			}
			r = i(*B(p.Add(a, v(u(l0))+11)))
			l = r
		}
		h = f - e
		if -1 < base.I32_extend8_s(l) {
			s = h & 127
			*B(p.Add(a, v(u(l0))+11)) = b(s)
		} else {
			*I(p.Add(a, v(u(l0))+4)) = h
		}
		t = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 1))) = b(t)
	}
	return
}
func Fn8020(m *base.Module, l0 int32) {
	a := m.M
	var e, d, b, c, f, g, h, k, l, n, o, q, r, s i
	var t, w j
	_ = n
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	c = Fn9036(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = base.AtomicLoad32_8u(m, i(0), i(17640044))
	if g&1 != 0 {
		goto b
	}
	h = Fn8947(m, 17640044)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	Fn8949(m, 17640044)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 14761784
	*I(p.Add(a, v(u(b))+8)) = l0
	t = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = t
	n = Fn8015(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	Fn9040(m, c, 9686140, 3557)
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
c:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn8152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, h, g, a, e, j, k, l, f, n, o, q, r, s, t, c i
	_, _ = l, s
	d = 0
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if h != 0 {
		c = d
		goto b
	}
	switch l2&-3 + -1 {
	case 0, 16:
		goto d
	default:
	case 4, 20:
		goto e
	case 7:
		goto f
	case 8, 24:
		goto g
	case 11:
		goto h
	case 12, 28:
		goto i
	case 15, 47:
		g = 42272
		goto j
	case 19, 51:
		goto k
	case 23:
		goto l
	case 27:
		goto m
	case 55:
		goto n
	case 59:
		goto o
	case 79, 111:
		goto p
	case 83, 115:
		goto q
	case 119:
		goto r
	case 123:
		goto s
	}
	g = 0
j:
	a = g
a:
	if a == 0 {
		c = d
		goto b
	}
	e = Fn9385(m, l1, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*I(p.Add(b, v(u(l0))+64)) = e
	if e == 0 {
		c = d
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 88, 4))) = l2
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if k != 34 {
		goto t
	}
	l = Fn9422(m, e, 0, 2, 1024)
	b = m.M
	*I(p.Add(b, v(u(l0))+92)) = 0
t:
	if l2&2 != 0 {
		goto u
	}
	return l0
b:
	return c
s:
	a = 38774
	goto a
q:
	a = 38770
	goto a
r:
	a = 40119
	goto a
p:
	a = 33631
	goto a
i:
	a = 535579
	goto a
o:
	a = 535571
	goto a
m:
	a = 535575
	goto a
h:
	a = 532646
	goto a
e:
	a = 535518
	goto a
k:
	a = 532559
	goto a
g:
	a = 1409949
	goto a
n:
	a = 1409936
	goto a
l:
	a = 1409946
	goto a
f:
	a = 238545
	goto a
d:
	a = 544487
	goto a
c:
	return 0
u:
	f = 0
	*I(p.Add(b, v(u(l0))+92)) = f
	n = *I(p.Add(b, v(u(l0))+64))
	o = Fn9399(m, n, f, 2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o == 0 {
		return l0
	}
	r = *I(p.Add(b, v(u(l0))+64))
	s = Fn9373(m, r)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*I(p.Add(b, v(u(l0))+64)) = 0
	c = f
	goto b
}
func Fn8427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, j, k, d, l, e, f, n i
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if h == -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, l1, b+8, 3642)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = k + -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = *I(p.Add(a, v(u(c))+8))
	if u((l-e)>>2) <= u(d) {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+d<<2)), 0, 4)))
	if f != 0 {
		goto d
	}
c:
	Fn8163(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	m.G0 = b + 16
	return f
}
func Fn8471(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, c, q, h, j, l, e, b, r, f, s, t, n, g i
	_ = t
	o = m.G0
	d = o - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != 0 {
		q = 0
		h = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
		if c == q {
		} else {
			if c == -1 {
				j = 17643464
			} else {
				j = c
			}
			*I(p.Add(a, k[2])) = j
		}
		l = -1
		if h != 0 {
			e = h
		} else {
			e = l
		}
		if e == 17643464 {
			b = l
		} else {
			b = e
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
		r = *I(p.Add(a, k[3]))
		if r != 0 {
			f = 4
		} else {
			f = 1
		}
		if b == 0 {
			g = f
		} else {
			s = 0
			t = *I(p.Add(a, k[2]))
			if b == s {
			} else {
				if b == -1 {
					n = 17643464
				} else {
					n = b
				}
				*I(p.Add(a, k[2])) = n
			}
			g = f
		}
	} else {
		g = 1
	}
	m.G0 = d + 16
	return g
}
func Fn8523(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, k, a, g, h, l, e, j, f, n i
	d = 0
c:
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	if k != 0 {
		d = d + 4
		goto c
	}
	a = (d + 0) >> 2
	if 1073741816 <= u(a) {
		goto d
	}
	if u(a) < 2 {
		goto e
	}
	g = a | 1
	h = Fn9012(m, g<<2+4)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = g + -2147483647
	*I(p.Add(c, u(l0))) = h
	*I(p.Add(c, v(u(l0))+4)) = a
	e = h
f:
	j = a << 2
	if j == 0 {
		f = e
		goto b
	}
	base.MemoryCopy(m, e, l1, j)
	f = e
b:
	*I(p.Add(c, base.MemoryEA(m, v(u(f+a<<2)), 0, 4))) = 0
	return l0
d:
	Fn7970(m)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
		f = l0
		goto b
	}
	e = l0
	goto f
a:
	return 0
}
func Fn8588(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, f, g, l, q, h, r, b, j, n, s, t, a, k, o, c i
	_ = r
	e = 15
	f = 9695792
	for {
		g = i(u(e) >> 1)
		l = f + g<<3
		q = *I(p.Add(d, base.MemoryEA(m, v(u(l)), 0, 4)))
		h = Fn9471(m, q, l0)
		d = m.M
		r = base.B2i32(h < 0)
		if h < 0 {
			b = l + 8
		} else {
			b = f
		}
		if h < 0 {
			j = e + (g ^ -1)
		} else {
			j = g
		}
		if j != 0 {
			e = j
			f = b
			continue
		}
		break
		break
	}
	n = 0
	if b == 9695912 {
		c = n
	} else {
		s = *I(p.Add(d, base.MemoryEA(m, v(u(b)), 0, 4)))
		t = Fn9471(m, l0, s)
		d = m.M
		if t != 0 {
			c = n
		} else {
			a = *I(p.Add(d, base.MemoryEA(m, v(u(b)), 4, 4)))
			if a != 1024 {
				k = a
			} else {
				k = 1144
			}
			if l1 == 0 {
				c = k
			} else {
				if a == 1024 {
					c = k
				} else {
					if a&24 != 0 {
						o = a | 32
					} else {
						o = a
					}
					c = o
				}
			}
		}
	}
	return c
}
func Fn9834(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, k, l, n, o, q, r, d, s, t, w, x, y, z i
	var A, C, D, E, F, G i
	var e, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 140, 4)))
	e = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 140, 4)))
	f = m.T0[t].(func(*base.Module, i) j)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
	if z != 0 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if A != 1 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+16))
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))) = b(D)
c:
	return base.B2i32(f < e) - base.B2i32(e < f)
a:
	return 0
b:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if E != 1 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+16))
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 106, 1))) = b(G)
d:
	return -1
}
func Fn10072(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, k, t, l j
	var d, w, n, x, e, y, o, z, q, A, r, f, C, s i
	c = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	w = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = n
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
		o = e
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	z = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = A
	*I(p.Add(a, v(u(q))+8)) = l0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	r = 1
	*I(p.Add(a, v(u(l0))+136)) = r
	*B(p.Add(a, v(u(l0))+132)) = b(r)
	f = 0
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = f
	C = 8
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	*I(p.Add(a, u(l0))) = 9918340
	*B(p.Add(a, v(u(l0))+104)) = b(f)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	t = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	l = t * 21
	if base.I32_wrap_i64(j(v(l)>>32)) != 0 {
		s = -1
	} else {
		s = base.I32_wrap_i64(l)
	}
	*I(p.Add(a, v(u(l0))+80)) = s
	return l0
}
func Fn10073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, f, e, g, h, j, k, l, n i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 9761244
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, v(u(l0))+12)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 1))) = b(d)
	if l2 == d {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		if f == 3 {
		} else {
			e = *I(p.Add(a, v(u(l1))+12))
			g = *I(p.Add(a, v(u(c))+8))
			if e == g {
			} else {
				*I(p.Add(a, v(u(l0))+16)) = e
				h = *I(p.Add(a, v(u(l1))+8))
				*I(p.Add(a, v(u(l0))+12)) = h
				j = *I(p.Add(a, v(u(l1))+20))
				*I(p.Add(a, v(u(l0))+24)) = j
				*I(p.Add(a, v(u(l0))+4)) = c
				k = *I(p.Add(a, v(u(c))+8))
				*I(p.Add(a, v(u(l1))+12)) = k
				l = *I(p.Add(a, v(u(c))+4))
				*I(p.Add(a, v(u(l1))+8)) = l
				n = *I(p.Add(a, v(u(c))+16))
				*I(p.Add(a, v(u(l1))+20)) = n
			}
		}
	}
	return l0
}
func Fn10619(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, h, e, b, f, j, g, l i
	a = l0 + -14
	if 5 < u(a) {
		goto a
	}
	if i(base.Ui32(i(57))>>(uint(a&255)%32))&1 != 0 {
		goto b
	}
a:
	if l0 < 17 {
		goto c
	}
	d = l0 + -226
d:
	e = d
e:
	b = l1 + -14
	if 5 < u(b) {
		goto f
	}
	if i(base.Ui32(i(57))>>(uint(b&255)%32))&1 != 0 {
		goto g
	}
f:
	if l1 < 17 {
		goto h
	}
	f = l1 + -226
i:
	g = f
j:
	l = *I(p.Add(c, base.MemoryEA(m, v(u(e*120+g<<2+i(k[4]))), 0, 4)))
	return l
b:
	h = *I(p.Add(c, base.MemoryEA(m, v(u(a<<2)), 9781176, 4)))
	e = h
	goto e
c:
	d = l0
	goto d
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b<<2)), 9781176, 4)))
	g = j
	goto j
h:
	f = l1
	goto i
}
func Fn10716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, r, s, t, w, x, y, c i
	var z, A, C, D i
	var d, e j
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
	d = j(*T(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if w != 0 {
		goto e
	}
	e = d
f:
	x = *I(p.Add(a, v(u(l0))+96))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if y != 0 {
		goto g
	}
	c = 0
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, j, i) i)(m, l1, e, c)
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
	e = d & 65535
	goto f
g:
	c = x
	goto h
}
func Fn10727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, r, e, s, t, f, g, h, w, x, j, k i
	var b, c i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if l != 1 {
		e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
		s = i(*B(p.Add(a, u(l2))))
		t = i(*B(p.Add(a, v(u(l2))+1)))
		f = e&255<<16 | s | t<<8
		if e < 0 {
			g = f | -16777216
		} else {
			g = f
		}
		h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
		w = i(*B(p.Add(a, u(l1))))
		x = i(*B(p.Add(a, v(u(l1))+1)))
		j = h&255<<16 | w | x<<8
		if h < 0 {
			k = j | -16777216
		} else {
			k = j
		}
		b = k
		c = g
	} else {
		n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
		d = 16
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
		b = q | r<<(uint(d)%32)
		c = n | o<<(uint(d)%32)
	}
	return base.B2i32(c < b) - base.B2i32(b < c)
}
func Fn10805(m *base.Module, l0 int32) float64 {
	b := m.M
	var g, a, h, j, k, l, n, o, c, q, e, r, s, t, w i
	var f d
	g = m.G0
	a = g - 48
	m.G0 = a
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 412, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return d(0)
	}
	if k != 0 {
		f = d(0)
	} else {
		n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4)))
		o = *I(p.Add(b, v(u(a))+12))
		c = 100
		q = *I(p.Add(b, v(u(a))+8))
		e = 10000
		r = *I(p.Add(b, v(u(a))+16))
		s = *I(p.Add(b, v(u(a))+24))
		t = *I(p.Add(b, v(u(a))+20))
		w = *I(p.Add(b, v(u(a))+28))
		f = base.F64_add(base.F64_div(base.F64_convert_i32_u(n), d(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(o*c+q*e+r)*1000000+base.I64_extend_i32_u(s*c+t*e+w)))
	}
	m.G0 = a + 48
	return f
}
func Fn10847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, h, q, j, c, k, r, l, f, s, g, n, t i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	q = i(*B(p.Add(a, v(u(e))+1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = d
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	*I(p.Add(a, v(u(l1))+24)) = d
	j = o | h&255<<16 | q<<8
	if h < d {
		c = j | -16777216
	} else {
		c = j
	}
	k = 31
	r = i(u(c) >> (uint(k) % 32))
	*B(p.Add(a, v(u(l1))+28)) = b(r)
	l = c >> (uint(k) % 32)
	f = c ^ l - l
	s = base.I32_div_u_s(f, i(10000))
	*I(p.Add(a, v(u(l1))+12)) = s
	g = 100
	n = base.I32_div_u_s(f, g)
	t = base.I32_rem_u_s(n, g)
	*I(p.Add(a, v(u(l1))+16)) = t
	*I(p.Add(a, v(u(l1))+20)) = f - n*g
	return 0
}
func Fn10927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, f, h, j, b, c, d, k, l, n, o, q i
	if l3 == 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		f = g
	} else {
		e = 768
		f = i(u(l3)>>4)&e | l3&255 ^ e
	}
	if u(f) < 256 {
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		b = j
		c = l2 + 1
	} else {
		h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		b = h
		c = l2 + 2
	}
	if b == 0 {
	} else {
		base.MemoryCopy(m, l1, c, b)
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	k = *I(p.Add(a, v(u(l0))+96))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i))(m, d, l1+b, k-b, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	return c + b
}
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, d, f, o, g, q, h, j, k, c, e, r i
	if l3 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if u(l) <= u(l3) {
		goto b
	}
	if u(l3) < 256 {
		goto a
	}
d:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(g)
	q = i(*B(p.Add(a, v(u(l2))+1)))
	h = q
	j = g
	k = l2 + 2
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(h)
	c = j
	e = k
f:
	if c == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	base.MemoryCopy(m, l1+r, e, c)
c:
	return e + c
a:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	f = l2 + 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if o != 2 {
		c = d
		e = f
		goto f
	}
	h = 0
	j = d
	k = f
	goto e
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if n != 1 {
		goto d
	}
	goto a
	goto a
}
func Fn11544(m *base.Module, l0 int32) int64 {
	a := m.M
	var t, c, w, g, x, y, h, z, d, e, A, k, C, f, l, D i
	var E, n, F, o, G, H, J, K i
	var q, r, s j
	t = m.G0
	c = t - 48
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 232, 4)))
	h = m.T0[y].(func(*base.Module, i, i, i) i)(m, g, c+8, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		s = 0
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		if e|d != 0 {
			k = d*365 + e*31 + A + -31
			if 2 < u(e) {
				C = base.I32_div_s(e<<2+23, i(-10))
				f = d
				l = k + C
			} else {
				f = d + -1
				l = k
			}
			D = base.I32_div_s(f, i(4))
			E = base.I32_div_s(f, i(100))
			n = 3
			F = base.I32_div_s(E*n+n, i(-4))
			o = D + l + F
		} else {
			o = 0
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
		H = *I(p.Add(a, v(u(c))+20))
		J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		q = base.I64_extend_i32_u(G*60 + H*3600 + J)
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
		if K != 0 {
			r = 0 - q
		} else {
			r = q
		}
		s = base.I64_extend_i32_s(o)*86400 + r
	}
	m.G0 = c + 48
	return s
}
func Fn11549(m *base.Module, l0 int32) int64 {
	a := m.M
	var t, c, w, g, x, y, h, z, d, e, A, k, C, f, l, D i
	var E, n, F, o, q, G, H, r, J i
	var s j
	t = m.G0
	c = t - 48
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 232, 4)))
	h = m.T0[y].(func(*base.Module, i, i, i) i)(m, g, c+8, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		s = 0
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		if e|d != 0 {
			k = d*365 + e*31 + A + -31
			if 2 < u(e) {
				C = base.I32_div_s(e<<2+23, i(-10))
				f = d
				l = k + C
			} else {
				f = d + -1
				l = k
			}
			D = base.I32_div_s(f, i(4))
			E = base.I32_div_s(f, i(100))
			n = 3
			F = base.I32_div_s(E*n+n, i(-4))
			o = D + l + F
		} else {
			o = 0
		}
		q = d + -1
		G = base.I32_div_s(q, i(4))
		H = base.I32_div_s(q, i(100))
		r = 3
		J = base.I32_div_s(H*r+r, i(-4))
		s = base.I64_extend_i32_s(o) - base.I64_extend_i32_s(d*365+G+J+1) + 1
	}
	m.G0 = c + 48
	return s
}
func Fn11567(m *base.Module, l0 int32) int64 {
	a := m.M
	var aa, e, ab, x, ac, ad, y, ae, f, af, z, ag, ah, ai, A, C i
	var D, l, q, r, g, aj, ak, al, c, am, an, E, ao, n, s, h i
	var t, F, ap, aq, G, H, ar, as, J, K, o, at, L, d, N, k i
	var O, P, Q, R, au, av, S, T, w, U, V, W, aw, X, Y i
	var ax, Z j
	aa = m.G0
	e = aa - 48
	m.G0 = e
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 232, 4)))
	y = m.T0[ad].(func(*base.Module, i, i, i) i)(m, x, e+4, 32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	if y != 0 {
		Z = 0
		goto g
	}
	f = e + 4
	af = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 132, 4)))
	ax = m.T0[ah].(func(*base.Module, i) j)(m, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	A = base.I32_wrap_i64(ax)
	C = 7
	D = 2
	l = 4
	q = A&C ^ A<<(uint(D)%32)&l ^ l
	r = e + 44
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	al = Fn65681(m, g, aj, ak)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = g
	c = g + -1
	am = base.I32_div_s(c, l)
	an = base.I32_div_s(c, i(100))
	E = 3
	ao = base.I32_div_s(an*E+E, i(-4))
	n = 1
	s = g*365 + am + ao + n
	h = base.I32_rem_s(s-q&n+6, C)
	t = q & l
	F = q & D
	ap = *I(p.Add(a, v(u(f))+4))
	if ap != n {
		goto c
	}
	aq = *I(p.Add(a, v(u(f))+8))
	if u(7-h) < u(aq) {
		goto c
	}
	if F != 0 {
		goto h
	}
	G = 0
	if t != 0 {
		goto i
	}
	H = base.B2i32(u(h) < 4)
j:
	if H != 1 {
		X = G
		goto d
	}
h:
	*I(p.Add(a, u(r))) = c
	if c&3 == 0 {
		goto k
	}
	o = 365
e:
	at = base.I32_rem_u_s(h-o+371, i(7))
	L = 1
	d = c
	N = s - o
	k = at
l:
	O = k - N
	if t != 0 {
		goto m
	}
	P = base.B2i32(u(k) < 4)
n:
	if P != 0 {
		goto o
	}
	Q = O + -7
p:
	R = Q + al
	if L == 0 {
		goto a
	}
	if u(R) < 364 {
		goto a
	}
	if d&3 == 0 {
		goto q
	}
	w = 365
f:
	U = base.I32_rem_u_s((w+k)&65535, i(7))
	if t != 0 {
		goto r
	}
	V = base.B2i32(u(U) < 4)
s:
	if V != 1 {
		goto a
	}
	W = 1
	*I(p.Add(a, u(r))) = d + W
	Y = W
t:
	Z = base.I64_extend_i32_u(Y)
g:
	m.G0 = e + 48
	return Z
b:
	return 0
d:
	Y = X
	goto t
c:
	L = i(u(F) >> (uint(n) % 32))
	d = g
	N = s
	k = h
	goto l
i:
	H = base.B2i32(h == G)
	goto j
k:
	ar = base.I32_rem_u_s(c, i(100))
	if ar != 0 {
		o = 366
		goto e
	}
	as = base.I32_rem_u_s(c, i(400))
	if as != 0 {
		goto u
	}
	J = 366
v:
	if c != 0 {
		goto w
	}
	K = 365
x:
	o = K
	goto e
u:
	J = 365
	goto v
w:
	K = J
	goto x
m:
	P = base.B2i32(k == 0)
	goto n
o:
	Q = O
	goto p
a:
	aw = base.I32_div_u_s(R, i(7))
	X = aw + 1
	goto d
q:
	au = base.I32_rem_u_s(d, i(100))
	if au != 0 {
		w = 366
		goto f
	}
	av = base.I32_rem_u_s(d, i(400))
	if av != 0 {
		goto y
	}
	S = 366
z:
	if d != 0 {
		goto A
	}
	T = 365
B:
	w = T
	goto f
y:
	S = 365
	goto z
A:
	T = S
	goto B
r:
	V = base.B2i32(U == 0)
	goto s
}
func Fn11582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, k, l, n, e, o, f, q, r, d i
	var s, t j
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 732, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(e)
	if e != 0 {
		d = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = f
	*B(p.Add(a, v(u(l1))+12)) = b(f)
	*J(p.Add(a, u(l1))) = 1
	d = l1
a:
	m.G0 = c + 32
	return d
c:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = s
	t = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = t * 1000
	q = Fn28817(m, c+16, 0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto a
	}
b:
	return 0
}
func Fn11916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, j, k, l, e, n, o, q, r, s, c, t, w, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = Fn9863(m, h, l1, 12, 0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if k != 1 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 212, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
d:
	*B(p.Add(a, v(u(l0))+104)) = b(c)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	t = 11
	*B(p.Add(a, v(u(l0))+98)) = b(t)
	w = 1
	*B(p.Add(a, v(u(l0))+105)) = b(w)
	f = c & 255
	*I(p.Add(a, v(u(l0))+80)) = f + base.B2i32(f != 0) + 10
b:
	return d
a:
	return 0
c:
	s = i(*B(p.Add(a, v(u(l0))+104)))
	c = s
	goto d
}
func Fn11920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, j, k, l, e, n, o, q, r, s, c, t, w, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = Fn9863(m, h, l1, 12, 0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if k != 1 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 216, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
d:
	*B(p.Add(a, v(u(l0))+104)) = b(c)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	t = 12
	*B(p.Add(a, v(u(l0))+98)) = b(t)
	w = 1
	*B(p.Add(a, v(u(l0))+105)) = b(w)
	f = c & 255
	*I(p.Add(a, v(u(l0))+80)) = f + base.B2i32(f != 0) + 19
b:
	return d
a:
	return 0
c:
	s = i(*B(p.Add(a, v(u(l0))+104)))
	c = s
	goto d
}
func Fn11947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, e, l, d, n, o, q i
	c = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(g)
	h = 31
	*B(p.Add(a, v(u(l0))+104)) = b(h)
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	d = l * 17
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto c
	}
	n = 15
	*B(p.Add(a, v(u(l0))+98)) = b(n)
	return c
a:
	return c
b:
	return 0
c:
	if !(16777215 < u(d)) {
		o = 250
		*B(p.Add(a, v(u(l0))+98)) = b(o)
		return c
	}
	q = 251
	*B(p.Add(a, v(u(l0))+98)) = b(q)
	goto a
}
func Fn11977(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var c, b, e, a, f, g, h d
	if l2&2147483648 != 0 {
		b = base.F64_reinterpret_i64(l1 + 4602678819172646912)
		e = base.F64_mul(b, l0)
		a = base.F64_add(e, b)
		if base.F64_lt(a, d(1)) == 0 {
			h = a
		} else {
			f = d(1)
			g = base.F64_add(a, f)
			h = base.F64_add(base.F64_add(g, base.F64_add(base.F64_add(e, base.F64_sub(b, a)), base.F64_add(a, base.F64_sub(f, g)))), d(-1))
		}
		return base.F64_mul(h, d(2.2250738585072014e-308))
	}
	c = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(c, l0), c), d(5.486124068793689e+303))
}
func Fn12049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, f, c, g, k, l, n, o, q, r, s, t, w, x i
	var y, h, e i
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == d {
		e = d
		goto b
	}
	f = l0
	c = l1
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 84, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 3 {
		goto c
	}
	q = *I(p.Add(a, u(c)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 98, 1))))
	if r != 255 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 664, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = w
	Fn52178(m, 1210, 0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = b + 16
	return e
e:
	e = d
	goto b
c:
	h = f + -1
	if h != 0 {
		f = h
		c = c + 4
		goto d
	}
	goto e
a:
	return 0
}
func Fn12073(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, f, k, l, n, o, q, g, r, s i
	var c, e, h d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	c = m.T0[l].(func(*base.Module, i) d)(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(l0))+98)))
	if r != 4 {
		e = c
		goto c
	}
	if base.F64_gt(base.F64_abs(c), d(3.4028234663852886e+38)) != 0 {
		goto d
	}
	e = base.F64_promote_f32(base.F32_demote_f64(c))
c:
	if base.I64_reinterpret_f64(e)&9223372036854775807 < 9218868437227405312 {
		h = e
		goto e
	}
d:
	Fn13471(m, l0, 936065)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = d(0)
e:
	return h
a:
	return d(0)
}
func Fn12132(m *base.Module, l0 int32) int64 {
	a := m.M
	var aI, l, aJ, aK, aL, aM, aN, aO, F, aP, n, aQ, o, s, aR, ae i
	var q, t, G, w, H, af, c, r, f, b, ag, ah, ai, J, aj, ak i
	var al, aS, K, x, am, L, y, N, z, aT, an, O, P, A, Q, R i
	var C, aU, ao, ap, S, d, e, aq, T, ar, V, W, as, aV, at, g i
	var D, E, X, au, aW, Y, av, Z, aX, aw, aa, aY, ax, k, ay, az i
	var ab, aA i
	var aZ, a0, aB, aC, aD, aE, ac, aF, aG, aH, h, ad j
	aI = m.G0
	l = aI - 16
	m.G0 = l
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if aJ != 2 {
		goto n
	}
	aK = *I(p.Add(a, u(l0)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 736, 4)))
	aZ = m.T0[aL].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	ad = aZ
e:
	m.G0 = l + 16
	return ad
n:
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 740, 4)))
	F = m.T0[aO].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	if F != 0 {
		goto o
	}
	ad = 0
	goto e
d:
	return 0
o:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = n + aQ
	o = l + 8
	s = l + 12
	aR = m.G0
	ae = aR - 16
	if o != 0 {
		goto p
	}
	q = n
q:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t == 9 {
		goto f
	}
	if t == 32 {
		goto f
	}
	if t == 0 {
		goto r
	}
	c = ae + 12
	r = q
	f = t
	b = q + 65535
s:
	if f != 45 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	ag = r + 1
	if ag == b {
		k = c
		goto a
	}
	J = ag
	aj = 8
	ak = 368547758
	al = 92233720
u:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	K = aS
	x = J
	am = aj
	L = ak
	y = al
v:
	if K&255 != 48 {
		goto w
	}
	N = x
x:
	z = N + 1
	if z != b {
		goto y
	}
	ab = 0
	aA = b
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aA
	if f == 45 {
		goto A
	}
	aH = base.I64_extend_i32_u(ab)
B:
	h = aH
b:
	ad = h
	goto e
g:
	ab = ay
	aA = az
	goto z
c:
	*I(p.Add(a, u(s))) = 34
	if f == 45 {
		goto C
	}
	aG = -1
D:
	h = aG
	goto b
h:
	h = aF
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 33
	aF = 0
	goto h
p:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n == G {
		k = o
		goto a
	}
	w = n
E:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if H == 32 {
		goto F
	}
	if H != 9 {
		c = o
		r = w
		f = H
		b = G
		goto s
	}
F:
	af = w + 1
	if af != G {
		w = af
		goto E
	}
	k = o
	goto a
r:
	k = ae + 12
	goto a
f:
	q = q + 1
	goto q
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ah != 43 {
		K = ah
		x = r
		am = 15
		L = 737095516
		y = 184467440
		goto v
	}
	ai = r + 1
	if ai == b {
		k = c
		goto a
	}
	J = ai
	aj = 15
	ak = 737095516
	al = 184467440
	goto u
i:
	if u(b) < u(P) {
		goto G
	}
	Q = P
H:
	if A == Q {
		d = O
		e = A
		goto I
	}
	R = O
	C = A
J:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ao = (aU + -48) & 255
	if 9 < u(ao) {
		ay = R
		az = C
		goto g
	}
	ap = R*10 + ao
	S = C + 1
	if S != Q {
		R = ap
		C = S
		goto J
	}
	d = ap
	e = S
I:
	if e == b {
		ay = d
		az = e
		goto g
	}
	aq = e + 9
	if u(b) < u(aq) {
		goto K
	}
	T = aq
L:
	ar = 0
	V = ar
	W = ar
M:
	as = e + V
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	at = (aV + -48) & 255
	if 9 < u(at) {
		X = as
		au = W
		goto N
	}
	g = W*10 + at
	D = V + 1
	E = e + D
	if E != T {
		V = D
		W = g
		goto M
	}
	if T != b {
		goto O
	}
	if D == 9 {
		goto j
	}
	X = E
	au = g
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = X
	a0 = j(*U(p.Add(a, base.MemoryEA(m, v(u((X-e)<<2)), 14720672, 4))))
	aB = a0*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(au)
	if f == 45 {
		goto P
	}
	aC = aB
Q:
	h = aC
	goto b
w:
	an = K + -48
	if 9 < u(an&255) {
		k = c
		goto a
	}
	O = an & 255
	P = x + 9
	A = x + 1
	goto i
R:
	O = 0
	P = N + 10
	A = z
	goto i
y:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aT == 48 {
		N = z
		goto x
	}
	goto R
G:
	Q = b
	goto H
K:
	T = b
	goto L
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Z
	ac = base.I64_extend_i32_u(g)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(Y)&255
	if f != 45 {
		aF = ac
		goto h
	}
	if 9223372036854775808 < v(ac) {
		goto c
	}
	h = 0 - ac
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = E
	aD = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(g)
	if f == 45 {
		goto S
	}
	aE = aD
T:
	h = aE
	goto b
O:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Y = aW + -48
	if 9 < u(Y&255) {
		goto j
	}
	av = e + D
	Z = av + 1
	if Z == b {
		goto k
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	aw = aX + -48
	if 9 < u(aw&255) {
		goto k
	}
	aa = av + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aa
	if aa == b {
		goto U
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if u((aY+-48)&255) < 10 {
		goto c
	}
	if u(d) <= u(y) {
		goto l
	}
	goto c
P:
	aC = 0 - aB
	goto Q
l:
	ax = aw + Y*10
	if d != y {
		goto m
	}
	if u(L) < u(g) {
		goto c
	}
	if g != L {
		goto m
	}
	if u(am) < u(ax&255) {
		goto c
	}
m:
	h = base.I64_extend_i32_u(g)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(ax)&255
	goto b
U:
	if u(y) < u(d) {
		goto c
	}
	goto l
S:
	aE = 0 - aD
	goto T
C:
	aG = j(-9223372036854775807 - 1)
	goto D
A:
	aH = base.I64_extend_i32_s(0 - ab)
	goto B
}
func Fn12298(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, g, l, b, n, o, q, r, h, j, c, s i
	var k, e, t d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if f != 0 {
		c = f
		goto b
	}
	g = l0 + 164
	l = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	if b == 0 {
		goto d
	}
	k = d(0)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = Fn12296(m, b, o, l0+172, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		e = k
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+164))
	if h == 0 {
		e = k
		goto a
	}
	c = h
b:
	t = Fn12279(m, c, l0+106)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return t
a:
	return e
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if j != 0 {
		c = j
		goto b
	}
	e = d(0)
	goto a
c:
	return d(0)
}
func Fn12863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, k, l, f, n, o, g, h, q, r, j, s, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if l2&1 == 0 {
		goto b
	}
	d = 1
	e = l0 + b>>(uint(d)%32)
	if b&d == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+c)), 0, 4)))
	f = l
d:
	n = m.T0[f].(func(*base.Module, i, i) i)(m, e, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		return 1
	}
b:
	if l2&2 != 0 {
		goto e
	}
	return 0
c:
	f = c
	goto d
a:
	return 0
e:
	g = 1
	h = l0 + b>>(uint(g)%32)
	if b&g == 0 {
		j = c
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 4)))
	j = r
f:
	s = m.T0[j].(func(*base.Module, i, i) i)(m, h, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
}
func Fn13023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, d, j, k, l, n, e, o, b, f, q, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	d = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if j != d {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = Fn16390(m, k, 20000, c+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		g = d
		goto c
	}
	e = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = o
	*I(p.Add(a, v(u(e))+8)) = l0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4)))
	if 17 < u(f) {
		goto a
	}
	if i(1)<<(uint(f)%32)&229384 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 404, 4)))
	*I(p.Add(a, v(u(b))+404)) = q + 1
a:
	g = 0
c:
	m.G0 = c + 16
	return g
b:
	return 0
}
func Fn13298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, c, h, j, l, n, o, b, d, q, r, s, t, w, x i
	var y, z, e i
	_, _, _, _, _ = f, h, n, s, y
	if l3&512 == 0 {
		goto b
	}
	f = Fn28764(m, l2, 1016608, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c != 0 {
		goto c
	}
	h = Fn28764(m, l2, 1494487, 3)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	l = *I(p.Add(a, v(u(l0))+24))
	n = Fn28764(m, l2, 40081, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = l
	d = c
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>4))), 9923932, 1))))
	s = Fn9813(m, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, u(b))))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(w&15+i(k[5]))), 0, 1))))
	y = Fn9813(m, l2, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = d + -1
	if e != 0 {
		b = b + 1
		d = e
		goto d
	}
	return
}
func Fn13767(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, d, k, e, l, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if h == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+172)) = 0
	}
	c = l0 + -112
	j = i(*B(p.Add(a, v(u(l0))+20)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+16)) = d
		*B(p.Add(a, v(u(l0))+20)) = b(d)
		k = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+4)) = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	e = l0 + -72
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if l != 1 {
	} else {
		f = 0
		*B(p.Add(a, u(e))) = b(f)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-76)), 0, 4))) = f
		g = l0 + -88
		n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	}
	return c
}
func Fn13777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, e, d, o, q, r, f, s, t, w, g, x, h i
	var j, y i
	_ = s
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n != e {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 364, 4)))
	q = *I(p.Add(a, v(u(d))+40))
	r = *I(p.Add(a, v(u(d))+36))
	f = (q - r) << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(o+f)), 0, 4))) = e
	s = Fn9897(m, d+32, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(c))+12))
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 109, 1))) = b(g)
	x = *I(p.Add(a, v(u(d))+364))
	h = x + f
	*I(p.Add(a, v(u(l0))+160)) = h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 92, 4)))
	*I(p.Add(a, v(u(j))+92)) = y + g
a:
	m.G0 = c + 16
	return 0
b:
	return 0
}
func Fn14415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, o, g, h, q, r, s, t, e, b, w, x, k, l i
	var n i
	var y j
	_ = x
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = o
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	q = Fn14414(m, l0, d<<(uint(h)%32))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		n = h
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	e = s
	b = t
e:
	w = *I(p.Add(a, v(u(l0))+8))
	x = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	k = l0 + 8
i:
	if b < 0 {
		goto j
	}
	l = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+l<<3)), 0, 8))) = y
	n = 0
g:
	return n
a:
	d = f
	goto b
c:
	g = 8
	goto d
f:
	return 0
h:
	k = w
	goto i
j:
	l = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn14713(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, o, q, r, c, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2496, 4)))
	d = 1
	e = base.I32_rem_u_s(b+d, i(624))
	*I(p.Add(a, v(u(l0))+2496)) = e
	f = 2
	g = l0 + b<<(uint(f)%32)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e<<(uint(f)%32))), 0, 4)))
	if h&d != 0 {
		j = -1727483681
	} else {
		j = 0
	}
	o = base.I32_rem_u_s(b+397, i(624))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+o<<2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c = j ^ q ^ i(u(h&2147483646|r&-2147483648)>>1)
	*I(p.Add(a, u(g))) = c
	k = i(u(c)>>11) ^ c
	l = k<<7&-1658038656 ^ k
	n = l<<15&-272236544 ^ l
	return i(u(n)>>18) ^ n
}
func Fn14728(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) {
	a := m.M
	var f, g, b i
	var c, d, h, e, k j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+8)) = l2
	*J(p.Add(a, u(l0))) = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = g + 1
	c = -1
	if l2 == c {
		goto c
	}
	d = l3*l2 + l1
d:
	*J(p.Add(a, v(u(l0))+16)) = d
	*I(p.Add(a, v(u(l0))+40)) = l0
	*I(p.Add(a, v(u(l0))+36)) = l0
	*I(p.Add(a, v(u(l0))+32)) = l0
	return
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if h != l1 {
		goto a
	}
	if l2 != -1 {
		goto e
	}
	e = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = e
	return
c:
	d = c
	goto d
a:
	return
e:
	*J(p.Add(a, v(u(b))+16)) = l3*l2 + l1
	k = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+8)) = k + l2
	goto a
}
func Fn15067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, J, h, d, K, q, L, j, r, N, s, O, k, t, w, l i
	var b, n, c, x, y, z, A, e, f, C, D, P, E, Q, F, G i
	var R, H, T, U, V, W, X, g i
	o = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if h < o {
		goto c
	}
	d = h
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != K {
		g = o
		goto a
	}
	q = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if j < q {
		goto e
	}
	r = j
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if r != N {
		g = q
		goto a
	}
	s = 0
	O = *I(p.Add(a, u(l0)))
	if h < s {
		goto g
	}
	k = l0
h:
	t = *I(p.Add(a, u(l1)))
	if d != 0 {
		goto i
	}
	E = 0
j:
	if E != 0 {
		g = s
		goto a
	}
	Q = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	G = l0 + 12
	R = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if j < Q {
		goto k
	}
	H = G
l:
	T = *I(p.Add(a, v(u(l1))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 32, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, F, H, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto m
	}
	g = base.B2i32(W == 0)
a:
	return g
c:
	d = J
	goto d
e:
	r = L
	goto f
g:
	k = O
	goto h
i:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if w != 0 {
		goto n
	}
	C = t
	D = 0
o:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	E = D - P
	goto j
n:
	l = k + 1
	b = t
	n = d + -1
	c = w
p:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c&255 != x {
		e = b
		f = c
		goto b
	}
	if x == 0 {
		e = b
		f = c
		goto b
	}
	if n == 0 {
		e = b
		f = c
		goto b
	}
	y = 1
	z = b + y
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A != 0 {
		l = l + y
		b = z
		n = n + -1
		c = A
		goto p
	}
	e = z
	f = 0
b:
	C = e
	D = f & 255
	goto o
k:
	H = R
	goto l
m:
	return 0
}
func Fn15112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, h, l, r, n, e, c, f, s, G, t, H, w, x, k, g i
	var y, d, K, o, z, L, q, N, O, A, P, Q, C, D i
	var R, E j
	F = m.G0
	h = F - 16
	m.G0 = h
	l = l1 + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r != 0 {
		goto c
	}
	k = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = k
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if y != 0 {
		C = y
		D = 0
		goto d
	}
	d = Fn9012(m, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = R
	z = o + 8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = L
	E = 0
	*J(p.Add(a, u(o))) = E
	q = 0
	*I(p.Add(a, u(z))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = q
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = E
	*I(p.Add(a, v(u(d))+8)) = N
	*I(p.Add(a, u(g))) = d
	O = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if A == q {
		goto f
	}
	*I(p.Add(a, u(l1))) = A
f:
	P = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, P, d)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = Q + 1
	C = d
	D = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(D)
	*I(p.Add(a, u(l0))) = C
	m.G0 = h + 16
	return
c:
	e = l
	f = r
	n = e
	c = f
b:
	s = c + 16
	G = Fn15126(m, l2, s)
	a = m.M
	if -1 < base.I32_extend8_s(G) {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t != 0 {
		e = c
		f = t
		n = e
		c = f
		goto b
	}
	k = c
	g = c
	goto a
h:
	k = c
	g = w
	goto a
g:
	H = Fn15126(m, s, l2)
	a = m.M
	if -1 < base.I32_extend8_s(H) {
		k = c
		g = n
		goto a
	}
	w = c + 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if x != 0 {
		e = w
		f = x
		n = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn16608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, o, g, h, q, r, s, t, e, b, w, x, k, l i
	var n i
	var y j
	_ = x
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = o
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	q = Fn14414(m, l0, d<<(uint(h)%32))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		n = h
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	e = s
	b = t
e:
	w = *I(p.Add(a, v(u(l0))+8))
	x = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	k = l0 + 8
i:
	if b < 0 {
		goto j
	}
	l = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+l<<3)), 0, 8))) = y
	n = 0
g:
	return n
a:
	d = f
	goto b
c:
	g = 8
	goto d
f:
	return 0
h:
	k = w
	goto i
j:
	l = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn17286(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, d, l, n, o, q, e, r, b i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 3 < u((c+7)&255) {
		b = c
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+44))
	if f == 15060140 {
		goto c
	}
	b = 15
a:
	return b & 255
c:
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 1 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = o + -9
	if !(u(e) < 3) {
		b = 251
		goto a
	}
	b = i(base.Ui32(i(16448761)) >> (uint(e<<3&16777208) % 32))
	goto a
d:
	r = i(*B(p.Add(a, v(u(l0))+98)))
	b = r
	goto a
b:
	return 0
}
func Fn17364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn17568(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 8
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn17573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn17568(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 8
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn18600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, l, g, n, o, q, r, e, b, s, t, h, j, w i
	var k i
	_ = t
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
	n = Fn18608(m, l0, d<<1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		k = 1
		goto g
	}
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+4))
	e = q
	b = r
e:
	s = *I(p.Add(a, v(u(l0))+8))
	t = base.B2i32(b < 0)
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+j<<2)), 0, 4))) = w
	k = 0
g:
	return k
a:
	d = f
	goto b
c:
	g = 1
	goto d
f:
	return 0
h:
	h = s
	goto i
j:
	j = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn18929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, k, l, g, d, n, h, o i
	var q, r, s j
	e = 0
	f = l1 + 8
	c = Fn18931(m, f, 1, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = c
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = l
	g = c + 36
	d = e
	for {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+20+d)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 4))) = n
		h = d + 4
		if h != 36 {
			d = h
			continue
		}
		break
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(o)
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = s
	return
}
func Fn19067(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, j, k, d, b, l, e, n, o, q, r, s, f, t i
	var w, x, y i
	_ = j
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b != 0 {
		goto d
	}
	*I(p.Add(a, u(l0))) = 0
	return l0
b:
	return l0
a:
	return 0
d:
	*I(p.Add(a, u(l0))) = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = l + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if u(q) <= u(e) {
		goto e
	}
	Fn19066(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	f = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn19068(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, j, d, k, l, n, e, o, q, r, s, t, w i
	var x, y i
	_ = r
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = b
	*I(p.Add(a, v(u(l0))+84)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if c == b {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	m.T0[g].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if d == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	m.T0[l].(func(*base.Module, i))(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+128))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+128)) = 0
c:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 680, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*I(p.Add(a, v(u(l0))+116)) = -2
		y = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 2))) = h(y)
		return
	}
a:
	return
}
func Fn20377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, L, d, s, t, w, x, N, j, f, l, n, g, h, e, y i
	var O, z, A, C, P, D, o, E, q, F, G, c, H, Q, R, J i
	var S, T, U, V, W, K i
	_, _ = Q, V
	r = 0
	L = m.G0
	d = L - 32
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = d + 28
	if u(t+-16) < 4294967287 {
		c = r
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if x == 0 {
		c = r
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	j = 0
	f = x
	l = N
	n = j
	g = 1
	h = j
	e = j
c:
	y = f & 255
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+y)), 1, 1))))
	if O&4 == 0 {
		goto d
	}
	z = 0
	if 2 < h {
		c = z
		goto a
	}
	A = n*10 + base.I32_extend8_s(f) + -48
	if 255 < A {
		c = z
		goto a
	}
	D = l
	o = A
	E = h + 1
	q = e
e:
	if t <= g {
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+g)), 0, 1))))
	if F != 0 {
		f = F
		l = D
		n = o
		g = g + 1
		h = E
		e = q
		goto c
	}
f:
	G = 0
	if f&255 == 46 {
		c = G
		goto a
	}
	if q != 3 {
		c = G
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))) = b(o)
	c = 1
a:
	H = c
g:
	if H == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	Q = Fn28767(m, l2, d+28, 4, 15060140)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
i:
	K = 1
j:
	m.G0 = d + 32
	return K
h:
	J = 0
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, v(u(l1))+4))
	U = Fn20379(m, S, T, d+12)
	a = m.M
	if U == J {
		K = J
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	V = Fn28767(m, l2, d+12, 16, 15060140)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto i
k:
	H = 0
	goto g
d:
	C = 0
	if y != 46 {
		c = C
		goto a
	}
	if h == 0 {
		c = C
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(w+e)), 0, 1))) = b(n)
	if 2 < e {
		goto k
	}
	P = *I(p.Add(a, k[6]))
	D = P
	o = 0
	E = 0
	q = e + 1
	goto e
b:
	return 0
}
func Fn20389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, h, f, j, k, g, l, c, n, o, q, r i
	d = 1
	e = Fn12006(m, l0, l1, 0, d, d, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if e != 0 {
	} else {
		f = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
		j = m.G1
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1752, 4)))
		*I(p.Add(a, v(u(l0))+44)) = g
		l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
		c = l * f
		*I(p.Add(a, v(u(l0))+80)) = c
		if 65535 < u(c) {
			if 16777215 < u(c) {
				q = 251
				*B(p.Add(a, v(u(l0))+98)) = b(q)
			} else {
				o = 250
				*B(p.Add(a, v(u(l0))+98)) = b(o)
			}
		} else {
			n = 15
			*B(p.Add(a, v(u(l0))+98)) = b(n)
		}
		r = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(r)
	}
	return e
}
func Fn20395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, c, n, o, q, r i
	d = 1
	e = Fn12006(m, l0, l1, 0, d, d, 15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if e != 0 {
	} else {
		h = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(h)
		j = m.G1
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1752, 4)))
		*I(p.Add(a, v(u(l0))+44)) = f
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
		c = l * 39
		*I(p.Add(a, v(u(l0))+80)) = c
		if 65535 < u(c) {
			if 16777215 < u(c) {
				q = 251
				*B(p.Add(a, v(u(l0))+98)) = b(q)
			} else {
				o = 250
				*B(p.Add(a, v(u(l0))+98)) = b(o)
			}
		} else {
			n = 15
			*B(p.Add(a, v(u(l0))+98)) = b(n)
		}
		r = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(r)
	}
	return e
}
func Fn20464(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, e, f, c, o, q, j, k, r, s, l, t, w, x i
	var y, n i
	_ = s
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = l0 + 4
	if g == h {
	} else {
		d = g
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			f = *I(p.Add(a, u(d)))
			if f == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = e
			}
			if e == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
			}
			*J(p.Add(a, u(d))) = 0
			c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			if o != 1 {
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
				if q < 1 {
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
					if j == 0 {
					} else {
						Fn9058(m, j)
						a = m.M
						k = 0
						*I(p.Add(a, v(u(c))+100)) = k
						r = *I(p.Add(a, v(u(c))+96))
						Fn9058(m, r)
						a = m.M
						*I(p.Add(a, v(u(c))+96)) = k
					}
					*I(p.Add(a, v(u(c))+64)) = 0
					*I(p.Add(a, v(u(c))+52)) = -1
				}
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
				s = Fn9544(m, c+112)
				a = m.M
				l = 0
				*B(p.Add(a, u(c))) = b(l)
				*B(p.Add(a, v(u(c))+3)) = b(l)
			}
			t = *I(p.Add(a, v(u(d))+20))
			Fn9058(m, t)
			a = m.M
			w = i(*S(p.Add(a, v(u(d))+19)))
			if -1 < w {
			} else {
				x = *I(p.Add(a, v(u(d))+8))
				y = *I(p.Add(a, v(u(d))+16))
				Fn9018(m, x, y&2147483647)
				a = m.M
			}
			Fn9018(m, d, 24)
			a = m.M
			n = *I(p.Add(a, u(l0)))
			if n != h {
				d = n
				continue
			}
			break
			break
		}
	}
	return
}
func Fn20559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn20558(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 60
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn20662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn20681(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 16
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn22291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _, _ = h, l, o, r
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	Fn22278(m, c+8, f+56, l1, c+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = Fn9696(m, d+24, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9696(m, d+36, l1+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = w
	o = Fn9696(m, d+56, l1+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9696(m, d+68, l1+44)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(t)
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn22358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, d, l, n, o, q, r, s, e, f, t, g, w, x, y i
	var z, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	d = Fn24176(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, d, 512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = 254
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(s)
	e = 65535
	if u(l3) < u(e) {
		goto c
	}
	f = e
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(f)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6323, 1))))
	if t != 0 {
		goto e
	}
	g = l2
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(g)
	w = Fn28736(m, l1, c+11, 5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = w
g:
	m.G0 = c + 16
	return j
b:
	y = Fn28736(m, l1, 14776252, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = y
		goto g
	}
a:
	return 0
c:
	f = l3
	goto d
e:
	g = l2 & 65527
	goto f
}
func Fn22370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, j, k, d, l, c, n, o, q, r, e, s, f, t, w i
	g = l2
	j = l3
	k = l4
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 2))) = h(k)
	*B(p.Add(a, v(u(c))+12)) = b(d)
	*H(p.Add(a, v(u(c))+10)) = h(j)
	*H(p.Add(a, v(u(c))+8)) = h(g)
	*I(p.Add(a, v(u(c))+4)) = l1
	*B(p.Add(a, v(u(c))+3)) = b(d)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, 33554432)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q == 0 {
		f = 12
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1708, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
	f = 13
b:
	t = Fn28736(m, e+5216, c+3, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = c + 16
		return t
	}
a:
	return 0
}
func Fn23189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, b, g, h, k, l, n, o, q, r, s, t i
	var w j
	_ = h
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	b = Fn9782(m, c+4, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn23190(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	l = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, o, q&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn23219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn23251(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 4
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn23435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, k, q, r, l, d, s, t, w, x i
	var y, z, n, o i
	b = l0
	e = l3
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	g = -1
	h = *I(p.Add(a, v(u(b))+24))
	c = (h ^ g + f) << 2
	j = f ^ g + h
b:
	k = j + 1
	if k == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+36))
	r = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i, i, i) i)(m, l, l1, l2, s, t, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != 0 {
		c = c + -4
		j = k
		goto b
	}
	o = d
e:
	return o
f:
	o = 0
	goto e
c:
	if e&1 != 0 {
		goto g
	}
	n = *I(p.Add(a, v(u(b))+12))
	if n != 0 {
		b = n
		e = 0
		goto a
	}
g:
	goto f
d:
	return 0
}
func Fn23465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn23480(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 16
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn23499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn23711(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 8
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn23941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, K, o, q, r, s, t, L, w, N, f, g, x, O, y, e i
	var c, d, P, l, Q, n, R, z, A, C, D, E, S i
	var T, U, F, V j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1072, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 479, 1))))
	if K != 0 {
		t = 1
		goto d
	}
	o = 4
	q = *I(p.Add(a, v(u(l2))+332))
	if q == o {
		goto e
	}
	r = o
f:
	if q != 0 {
		goto g
	}
	s = 2
h:
	t = s
d:
	if G != t {
		goto i
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1080, 8)))
	U = Fn28116(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if T == U {
		goto b
	}
i:
	w = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = *I(p.Add(a, v(u(l0))+28))
	if f < w {
		goto j
	}
	g = f
k:
	if g == 0 {
		n = w
		goto c
	}
	x = 0
	O = *I(p.Add(a, v(u(l0))+32))
	if f < x {
		goto l
	}
	y = l0 + 32
m:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y+g<<2+-4)), 0, 4)))
	if e == 0 {
		n = x
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = F
	d = 0
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*H(p.Add(a, v(u(c))+68)) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+600)) = d
	*I(p.Add(a, v(u(c))+588)) = d
	*I(p.Add(a, v(u(c))+72)) = d
	P = *I(p.Add(a, v(u(l0))+v(k[7])))
	Fn25212(m, P, l0, 1615)
	a = m.M
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(l)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = Q + l
	n = l
c:
	if n == 0 {
		goto n
	}
	return 1
e:
	r = 3
	goto f
g:
	s = r
	goto h
b:
	return 0
a:
	return 0
n:
	R = i(*B(p.Add(a, v(u(l2))+479)))
	if R != 0 {
		E = 1
		goto o
	}
	z = 4
	A = *I(p.Add(a, v(u(l2))+332))
	if A == z {
		goto p
	}
	C = z
q:
	if A != 0 {
		goto r
	}
	D = 2
s:
	E = D
o:
	V = Fn28116(m, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1080, 8))) = V
	*I(p.Add(a, v(u(l1))+1072)) = E
	goto b
j:
	g = N
	goto k
l:
	y = O
	goto m
p:
	C = 3
	goto q
r:
	D = C
	goto s
}
func Fn24206(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, l, d, n, o, q i
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	Fn24209(m, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+28))
	m.T0[c].(func(*base.Module, i))(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	l = *I(p.Add(a, v(u(l0))+24))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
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
	k = m.ExcPending
	if k != 0 {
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
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 216, 1))) = b(d)
	*I(p.Add(c, v(u(a))+212)) = d
	e = 15060140
	*I(p.Add(c, v(u(a))+208)) = e
	*I(p.Add(c, v(u(a))+204)) = d
	*I(p.Add(c, v(u(a))+200)) = 9359917
	*B(p.Add(c, v(u(a))+196)) = b(d)
	*I(p.Add(c, v(u(a))+192)) = d
	*I(p.Add(c, v(u(a))+188)) = e
	f = 0
	*J(p.Add(c, v(u(a))+180)) = f
	*B(p.Add(c, v(u(a))+176)) = b(d)
	*I(p.Add(c, v(u(a))+172)) = d
	*I(p.Add(c, v(u(a))+168)) = e
	*J(p.Add(c, v(u(a))+160)) = f
	*I(p.Add(c, u(a))) = 10054720
	return a
}
func Fn25239(m *base.Module, l0 int32) {
	a := m.M
	var d, h, k, e, c, l, n, f, o, q, r i
	var s, t, g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if d+-1 < 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, u(l0)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 240, 8)))
	e = d
	c = d*88 + h + -84
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	if t&s != 0 {
		goto b
	}
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 1))) = b(n)
	f = e + -1
	if 0 < f {
		e = f
		c = c + -88
		goto c
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if o == 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+396)))
	if q&1 == 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+392))
	if r != 2 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+432)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+437)), 0, 8))) = g
a:
	return
}
func Fn25260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn25316(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 4
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn25306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn25318(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 4
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn25317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn25318(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 4
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn25469(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 159, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+148))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+147)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+136))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+123)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+112))
		Fn9058(m, g)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, j)
		a = m.M
	}
	k = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
	}
	n = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < n {
	} else {
		o = *I(p.Add(a, u(l0)))
		Fn9058(m, o)
		a = m.M
	}
	return l0
}
func Fn25572(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d i
	var c j
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+68)) = e
	base.MemoryFill(m, l0, i(0), i(64))
	base.MemoryFill(m, l0+76, i(0), i(92))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if f < 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = 0
	} else {
		*I(p.Add(a, v(u(l0))+180)) = 0
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = c
	d = 0
	*B(p.Add(a, v(u(l0))+196)) = b(d)
	*J(p.Add(a, v(u(l0))+168)) = c
	*B(p.Add(a, v(u(l0))+74)) = b(d)
	*I(p.Add(a, v(u(l0))+64)) = d
	*I(p.Add(a, v(u(l0))+36)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+216)), 0, 8))) = c
	return
}
func Fn25644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn25756(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 4
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn25829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if 1073741824 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = (l1<<2 + 7) & -8
	if u(h-c) < u(d) {
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = c + d
	e = c
d:
	if e != 0 {
		return e
	}
	g = Fn9036(m, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706628
	Fn9040(m, g, 9706744, 3542)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = Fn9036(m, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = Fn52150(m, b, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = j
		goto d
	}
a:
	return 0
}
func Fn26230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, r, f, s, g, t, w, h, j, x, k, d, l, y, n i
	var o, q, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	if e == c {
		b = c
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 320, 4)))
	if f == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	if g == 0 {
		goto b
	}
	t = m.T0[g].(func(*base.Module) i)(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t&2 != 0 {
		b = c
		goto a
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if j == 0 {
		b = c
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = j
	d = h + 4
d:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(l)>>3))), 0, 1))))
	n = i(1) << (uint(l&7) % 32) & y
	o = base.B2i32(n != 0)
	if n != 0 {
		b = o
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		k = q
		d = d + 4
		goto d
	}
	b = o
a:
	return b
c:
	return 0
}
func Fn26310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, e, f, b, t, c, g, h, w, k i
	var x, d, l, n, o, q, r j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 524, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == f {
		goto a
	}
	x = *J(p.Add(a, v(u(l0))+16))
	b = e
	d = x
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1060, 4)))
	if t != 0 {
		goto c
	}
	r = d
d:
	k = *I(p.Add(a, v(u(b))+524))
	if k != f {
		b = k
		d = r
		goto b
	}
a:
	return
c:
	c = *I(p.Add(a, v(u(b))+520))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	n = l | d
	*J(p.Add(a, v(u(l0))+16)) = n
	g = *I(p.Add(a, v(u(c))+60))
	h = g + -1
	*I(p.Add(a, v(u(c))+60)) = h
	w = *I(p.Add(a, v(u(c))+56))
	if h != 0 {
		q = n
		goto e
	}
	o = d & (l ^ -1)
	*J(p.Add(a, v(u(l0))+16)) = o
	q = o
e:
	if w != g {
		goto a
	}
	r = q
	goto d
}
func Fn26474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, l, d, n, o, q, r, b, s, t, w i
	var x, y, z, A i
	c = Fn24176(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4288, 4)))
	d = l0 + 28
	*I(p.Add(a, v(u(l1))+v(k[8]))) = d
	*I(p.Add(a, v(u(l0))+32)) = l
	n = *I(p.Add(a, v(u(l0))+28))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.AtomicStore32_8(m, l1, i(3296), q)
	b = *I(p.Add(a, v(u(l1))+v(k[8])))
	if b == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(w))
b:
	y = Fn22425(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn24177(m, l1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return y
	}
a:
	return 0
}
func Fn26777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn25756(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 4
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn26977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, k, l, n, o, d, q, r i
	var s, t j
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 113, 1))))
	if f&c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1435, 1))))
	if l&64 != 0 {
		goto b
	}
	n = Fn26978(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	t = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = t
	q = Fn26979(m, l0, l1, l2, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 16
	return q
b:
	d = 0
	goto e
c:
	h = Fn26978(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	if s&4096 == 0 {
		goto b
	}
	goto d
a:
	return 0
}
func Fn27306(m *base.Module) {
	a := m.M
	var g, c, f, h, d, k, l, n, o, q, r, s, t, e, w, x i
	var y i
	var z j
	g = m.G0
	c = g - 16
	m.G0 = c
	f = Fn9012(m, 9272)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = Fn24075(m, f, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(d), 3380, 3384))) = c + 12
	*I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16))) = d
	n = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(n+384), 0, 4))) = d
	o = 1
	*B(p.Add(a, base.MemoryEA32(m, u(d), 4404, 4405))) = b(o)
	q = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(q+380), 0, 4))) = d + 12
	r = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(d), 6204, 6208))) = r
	s = *I(p.Add(a, v(u(c))+12))
	Fn27305(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+12))
	if e == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA32(m, u(w), 4, 8)))
	m.T0[x].(func(*base.Module, i))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
b:
	l = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, f, 9272)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn27343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, j, k, d, l, n, o, e, q, r, s, t, w i
	_, _ = r, t
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if l2 != 0 {
		goto d
	}
	if c&1 == 0 {
		goto c
	}
b:
	r = Fn28317(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn28314(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	return
c:
	l = Fn28316(m, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	o = 1
	*B(p.Add(a, v(u(l0))+20)) = b(o)
	goto b
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1032, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1036, 4)))
	h = Fn26993(m, l1, (c^-1)&1, f, g, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+20)))
	d = k | base.B2i32(h != 0)
	*B(p.Add(a, v(u(l0))+20)) = b(d)
	if d&1 != 0 {
		goto b
	}
	goto c
a:
	return
f:
	e = Fn28313(m, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+20)) = b(e)
	if e == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn27391(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, c, o, q, f, g, r, d, s, t, w, x i
	var e, y, z, A, B, C, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 1 {
		e = b
		goto b
	}
	c = b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	f = 2
	g = *I(p.Add(a, v(u(c))+36))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<(uint(f)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r+g&255<<(uint(f)%32))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 1 {
		c = d
		goto c
	}
	e = d
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+12))
	if u(A+-2) < 3 {
		goto d
	}
	h = C + 32
e:
	return h
a:
	return 0
d:
	h = l0 + 64
	goto e
}
func Fn27496(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, k, l, n, o, q, r, c, s, t i
	var w, x i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == f {
		goto d
	}
	Fn25478(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1084, 4)))
	Fn23201(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+1084)) = 0
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4))) = n
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if q != 1 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 172, 4)))
	if c == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 172, 4))) = 0
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = d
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
func Fn27776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, e, c, f, s, t, d i
	var w j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn27638(m, l2, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		d = 1
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = n
d:
	f = 0
	if c == 16005200 {
		d = f
		goto b
	}
	if c == 16044476 {
		d = f
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = s
	Fn52178(m, 3721, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	w = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = base.I32_wrap_i64(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = e
	c = e
	goto d
}
func Fn28079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, k, l, n, d, c, g, o, q, r, h i
	var s, t, w j
	b = 0
	for {
		e = l0 + b
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
		w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(e))) = s - t + w
		f = b + 8
		if f != 392 {
			b = f
			continue
		}
		break
		break
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 392, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	*I(p.Add(a, v(u(l0))+392)) = k - l + n
	d = 396
	c = 0
	for {
		g = l0 + d + c
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d+c)), 0, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+d+c)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		*I(p.Add(a, u(g))) = o - q + r
		h = c + 4
		if h != 640 {
			c = h
			continue
		}
		break
		break
	}
	return
}
func Fn28127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, f, c, l, n, g, o, d, h, q, r, j i
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 312, 4)))
	if e == f {
		goto a
	}
	c = e
b:
	l = *I(p.Add(a, v(u(l1))+304))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 324, 4)))
	g = 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<(uint(g)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+c&255<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4))) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	q = Fn25685(m, h, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	j = c + 1
	if f != j {
		c = j
		goto b
	}
a:
	m.G0 = b + 16
	return 0
c:
	return 0
}
func Fn28375(m *base.Module, l0 int32) {
	a := m.M
	var d, c, b, h, e, f, g i
	d = l0
	c = 0
a:
	b = Fn12388(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 480, 4))) = 5
	*I(p.Add(a, v(u(b))+12)) = 305464
	*J(p.Add(a, v(u(b))+436)) = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 484, 4))) = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+16)) = e
	if c == 24 {
		goto b
	}
	f = b + 1200
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = f
	if c == 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(b))+8)) = b + -1196
c:
	g = c + 8
	if g != 32 {
		d = d + 1200
		c = g
		goto a
	}
	return
}
func Fn28572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, k, l, c, n i
	var o j
	_ = h
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l0
	*I(p.Add(b, v(u(a))+20)) = 10835352
	*I(p.Add(b, v(u(a))+16)) = 15969
	*I(p.Add(b, v(u(a))+12)) = a + 24
	*I(p.Add(b, v(u(a))+8)) = a + 28
	e = Fn28545(m, a+8)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = e
c:
	m.G0 = a + 32
	return c
a:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	if g != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = a
	h = Fn9042(m, i(o))
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9043(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 1
	goto c
d:
	return 0
}
func Fn28606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var f, r, g, e, l, n, o, s, t, w, x, y, z, A, c, q i
	var C, D, E, F, G, d j
	_, _ = t, w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = f - r
	if u(l2) < u(g) {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if e == 253 {
		goto c
	}
	l = 9
d:
	if e == 252 {
		goto e
	}
	n = l
f:
	if u(e) < 252 {
		goto g
	}
	o = n
h:
	if u(o) <= u(l2-g) {
		goto i
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 2027
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14841932, 4)))
	t = Fn9465(m, l0+85, s)
	a = m.M
	w = 0
	x = i(*H(p.Add(a, k[11])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(x)
	y = *I(p.Add(a, k[12]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 597, 4))) = y
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(z)
	return 0
i:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(A)
	c = *I(p.Add(a, u(l1)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 250 < u(q) {
		goto j
	}
	*I(p.Add(a, u(l1))) = c + 1
	C = j(*B(p.Add(a, u(c))))
	d = C
a:
	return d
c:
	l = 4
	goto d
e:
	n = 3
	goto f
g:
	o = 1
	goto h
j:
	switch q + -251 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	*I(p.Add(a, u(l1))) = c + 9
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8)))
	d = G
	goto a
m:
	*I(p.Add(a, u(l1))) = c + 4
	E = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))))
	F = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	d = E | F<<16
	goto a
l:
	*I(p.Add(a, u(l1))) = c + 3
	D = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))))
	d = D
	goto a
k:
	*I(p.Add(a, u(l1))) = c + 1
	d = 4294967295
	goto a
}
func Fn28718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, c, d, e, k, n, o, q, r, f, l, s, g, t, h i
	j = 1
	if 512 < u(l3) {
		h = j
		goto a
	}
	if l3 == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, l2, l3)
b:
	if l3 == 0 {
		goto c
	}
	c = l1
	d = l0 + 1148
	e = 0
	k = l3
d:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	o = base.I32_div_u_s(e, i(20))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+o*-20)), 0, 1))))
	r = n ^ q
	*B(p.Add(a, u(c))) = b(r)
	f = 1
	l = k + -1
	if l != 0 {
		c = c + f
		d = d + f
		e = e + f
		k = l
		goto d
	}
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1144, 4)))
	g = Fn3275(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4))) = g
	if 1024 < g {
		h = j
		goto a
	}
	h = base.B2i32(u(g) <= u(l3+41))
a:
	return h
e:
	return 0
}
func Fn28730(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if b == 0 {
		goto a
	}
	if b+5216 == l0 {
		goto b
	}
a:
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4288, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(3300), 4))), u(g))
		goto a
	}
	return
}
func Fn28792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, o, q, r, g, h, c, j, s, t, w, d, x, k, y i
	var l, z, A, C, D, e i
	_ = x
	f = 3
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	o = Fn9813(m, l2, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if g < 0 {
		goto c
	}
	h = g
d:
	c = h
e:
	if u(c) < 128 {
		goto f
	}
	j = -128
g:
	s = Fn9813(m, l2, c&127|j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		e = f
		goto b
	}
	if 127 < u(c) {
		c = i(u(c) >> 7)
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+12))
	d = i(*S(p.Add(a, v(u(l0))+23)))
	x = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	k = l0 + 12
i:
	y = *I(p.Add(a, v(u(l0))+16))
	if d < 0 {
		goto j
	}
	l = d
k:
	z = Fn28764(m, l2, k, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = f
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	D = 15
	*B(p.Add(a, base.MemoryEA(m, v(u(C+l1)), 0, 1))) = b(D)
	e = 0
b:
	return e
a:
	return 0
c:
	h = r
	goto d
f:
	j = 0
	goto g
h:
	k = w
	goto i
j:
	l = y
	goto k
}
func Fn28907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn17375(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 16
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn28934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn28933(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 16
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn29181(m *base.Module, l0 int32, l1 int32) int32 {
	var w u
	a := m.M
	var b, x, k, l, n, e, g, y, c, o, q, r, z, A, f, d i
	var B, s, h, t, j, C, D i
	_, _ = y, D
	b = l0 + 16
	x = Fn9559(m, b, 0)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		goto c
	}
	f = 0
a:
	if x != 0 {
		goto b
	}
d:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	s = 0
	h = d & 2147483647
	if h == 1 {
		goto e
	}
	t = d + -1
f:
	if h == 2147483647 {
		goto g
	}
	j = t
h:
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(j)))
	if d != C {
		goto d
	}
	if j != 0 {
		goto b
	}
	if B != 0 {
		goto i
	}
	if -1 < d {
		goto b
	}
i:
	D = Fn9368(m, b, h)
	a = m.M
b:
	return f
c:
	l = l0 + 4
	n = l
	e = k
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	y = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto k
	}
	c = e
l:
	if u(g) < u(l1) {
		goto m
	}
	o = 0
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 4)))
	if q != 0 {
		n = c
		e = q
		goto j
	}
	r = 0
	if c == l {
		f = r
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(z) {
		f = r
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	f = A
	goto a
k:
	c = n
	goto l
m:
	o = 4
	goto n
e:
	t = s
	goto f
g:
	j = s
	goto h
}
func Fn29496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn29497(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn29498(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn29503(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn29575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, o, q, r, s, t i
	var w, x, y, z, f, g, c, h, j, e d
	if l5 == 0 {
		if l6 == 0 {
			f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
			g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			if base.F64_lt(f, g) != 0 {
				c = f
			} else {
				c = g
			}
			h = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
			j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			if base.F64_lt(h, j) != 0 {
				e = h
			} else {
				e = j
			}
			if base.F64_ne(c, e) != 0 {
				s = 1
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(s)
				t = base.F64_gt(c, e)
				*B(p.Add(a, u(l0))) = b(t)
				return
			}
			q = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(q)
			r = base.F64_gt(c, d(0))
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(r)
			return
		}
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(n)
		y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		o = base.F64_ge(y, z)
		*B(p.Add(a, u(l0))) = b(o)
		return
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(k)
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	l = base.F64_ge(w, x)
	*B(p.Add(a, u(l0))) = b(l)
	return
}
func Fn29908(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var g, o, a, q, r, s, h, c, t, k, e i
	var f, w j
	var l, n d
	g = 0
	o = m.G0
	a = o - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 4))) = g
	f = 0
	*J(p.Add(b, v(u(a))+32)) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = f
	*J(p.Add(b, v(u(a))+8)) = f
	*I(p.Add(b, u(a))) = g
	Fn29924(m, l0, a+32, a+31, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		w = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		s = m.G0
		h = 16
		c = s - h
		m.G0 = c
		*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 32
		Fn29938(m, c+12)
		b = m.M
		m.G0 = c + h
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(w)
			m.ExcPending = 1
		}
		return d(0)
	}
	l = *D(p.Add(b, v(u(a))+8))
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = l
	n = *D(p.Add(b, v(u(a))+16))
	*D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8))) = n
	t = m.G0
	k = 16
	e = t - k
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 32
	Fn29938(m, e+12)
	b = m.M
	m.G0 = e + k
	m.G0 = a + 48
	return base.F64_sub(n, l)
}
func Fn29979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn29980(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn29981(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn29986(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn30050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var E, b, f, o, c, F, e, q, G, I, K, L, N, r, j, O i
	var k, s, P, g, Q i
	var R, S, T, U, V, W, X, Y, Z, t, aa, w, x, y, z, A d
	var l, B, ab, n, ac, C d
	E = m.G0
	b = E - 48
	m.G0 = b
	f = b + 40
	o = 32
	c = b + o
	F = m.G0
	e = F - o
	m.G0 = e
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
	q = 8
	G = Fn30053(m, l8+q, l7+q)
	a = m.M
	if G != 0 {
		goto c
	}
	T = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_neg(T)
c:
	I = Fn30063(m, c, l3, l5)
	a = m.M
	if I == 0 {
		goto d
	}
	*J(p.Add(a, u(c))) = 0
	j = 1
a:
	m.G0 = e + 32
	if j != 0 {
		goto e
	}
	O = m.G0
	k = O - 48
	m.G0 = k
	s = Fn30059(m, l0)
	a = m.M
	base.MemoryFill(m, k+8, i(0), i(40))
	P = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 2))) = h(P)
	base.MemoryCopy(m, s+154, k+6, i(42))
	m.G0 = k + 48
f:
	m.G0 = b + 48
	return
e:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	x = *D(p.Add(a, v(u(b))+32))
	if l10 == 0 {
		z = x
		goto g
	}
	y = base.F64_sub(w, x)
	*D(p.Add(a, v(u(b))+32)) = y
	z = y
g:
	*D(p.Add(a, v(u(b))+16)) = w
	*D(p.Add(a, v(u(b))+8)) = z
	g = b + 8
	A = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(l, A) == 0 {
		n = l
		goto h
	}
	B = base.F64_neg(l)
	*D(p.Add(a, v(u(g))+8)) = B
	ab = *D(p.Add(a, u(g)))
	*D(p.Add(a, u(g))) = base.F64_neg(ab)
	n = B
h:
	if base.F64_eq(n, d(0)) != 0 {
		C = A
		goto i
	}
	ac = *D(p.Add(a, u(g)))
	C = base.F64_div(base.F64_mul(ac, d(1e+06)), n)
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = C
	Fn30062(m, l0, l1, b+8, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	goto f
d:
	U = *D(p.Add(a, u(f)))
	V = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_sub(U, V)
	K = Fn30063(m, e+8, l4, l5)
	a = m.M
	if K != 0 {
		W = *D(p.Add(a, u(f)))
		*D(p.Add(a, u(c))) = W
		j = 1
		goto a
	}
	if l11 == 0 {
		goto b
	}
	L = Fn29370(m, l9, 10841000)
	a = m.M
	if L == 0 {
		goto k
	}
	*J(p.Add(a, u(c))) = 0
	j = 1
	goto a
b:
	r = Fn29600(m, e+8, c, f)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	j = base.F64_ge(t, d(0)) & base.F64_le(t, aa)
	goto a
k:
	X = *D(p.Add(a, u(f)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*D(p.Add(a, v(u(e))+8)) = base.F64_sub(X, Y)
	N = Fn29370(m, e+8, 10841000)
	a = m.M
	if N == 0 {
		goto b
	}
	Z = *D(p.Add(a, u(f)))
	*D(p.Add(a, u(c))) = Z
	j = 1
	goto a
j:
	return
}
func Fn30086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, e, c, n, o, f i
	var g, q, r, s, h d
	j = m.G0
	b = j - 16
	m.G0 = b
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 117, 1))))
	if k != 0 {
		h = d(0)
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	q = *D(p.Add(a, v(u(l0))+104))
	if base.F64_le(base.F64_abs(base.F64_div(g, q)), d(1)) != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_abs(g)
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	n = Fn29441(m, b+8, l0+104, c+15)
	a = m.M
	m.G0 = c + e
	if n == 0 {
		f = 0
		goto c
	}
b:
	r = Fn30085(m, l0+64, l1, l0+88, l0+104, l0+32)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	o = *I(p.Add(a, v(u(l0))+112))
	h = base.F64_mul(base.F64_sub(r, s), base.F64_convert_i32_s(o))
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = h
	f = 1
c:
	m.G0 = b + 16
	return f
}
func Fn30854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn30855(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn30856(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn30861(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn31307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, e, f, g, h, t, w, j, c, k, x, y, l, n, z i
	var A, o, q, B, C, D, r, d, E, F i
	s = m.G0
	b = s - 16
	m.G0 = b
	e = b + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = f + i(u(g)>>2)&1073741820
	t = *I(p.Add(a, v(u(l0))+8))
	if t != f {
		goto a
	}
	j = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = j
	*I(p.Add(a, u(e))) = h
	c = 0
c:
	k = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = x + y
	n = k + i(u(l)>>2)&1073741820
	z = *I(p.Add(a, v(u(l0))+8))
	if z != k {
		goto d
	}
	o = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	*I(p.Add(a, u(b))) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	B = *I(p.Add(a, v(u(b))+4))
	if q == B {
		goto f
	}
	Fn31454(m, l1, c, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+12))
	r = D + 248
	*I(p.Add(a, v(u(b))+12)) = r
	d = *I(p.Add(a, v(u(b))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r-E != 3968 {
		goto h
	}
	*I(p.Add(a, v(u(b))+8)) = d + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = F
h:
	c = c + 1
	goto c
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = w + g&15*248
	goto b
f:
	m.G0 = b + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = A + l&15*248
	goto e
g:
	return
}
func Fn31329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn31330(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn31331(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn31335(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn31860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn31861(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn31862(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn31867(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn32162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn32163(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn32164(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn32169(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn32214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, k, d, l, n, o i
	var q, r j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = f
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == g {
		goto c
	}
	h = Fn30677(m, c, l1, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	d = 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, l3, b+d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	c = c + 24
	goto b
c:
	m.G0 = b + 32
	return l3
a:
	return 0
}
func Fn32310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn32311(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn32312(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn32317(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn32905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn32906(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn32907(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn32912(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn32980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var E, b, f, o, c, F, e, q, G, I, K, L, N, r, j, O i
	var k, P, s, Q, g, R i
	var S, T, U, V, W, X, Y, Z, aa, t, ab, w, x, y, z, A d
	var l, B, ac, n, ad, C d
	E = m.G0
	b = E - 48
	m.G0 = b
	f = b + 40
	o = 32
	c = b + o
	F = m.G0
	e = F - o
	m.G0 = e
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = T
	q = 8
	G = Fn30053(m, l8+q, l7+q)
	a = m.M
	if G != 0 {
		goto c
	}
	U = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_neg(U)
c:
	I = Fn30063(m, c, l3, l5)
	a = m.M
	if I == 0 {
		goto d
	}
	*J(p.Add(a, u(c))) = 0
	j = 1
a:
	m.G0 = e + 32
	if j != 0 {
		goto e
	}
	O = m.G0
	k = O - 224
	m.G0 = k
	P = Fn32988(m, k+56)
	a = m.M
	base.MemoryFill(m, k+16, i(0), i(40))
	s = Fn32987(m, l0, P)
	a = m.M
	Q = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 168, 2))) = h(Q)
	base.MemoryCopy(m, s+170, k+14, i(42))
	m.G0 = k + 224
f:
	m.G0 = b + 48
	return
e:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	x = *D(p.Add(a, v(u(b))+32))
	if l10 == 0 {
		z = x
		goto g
	}
	y = base.F64_sub(w, x)
	*D(p.Add(a, v(u(b))+32)) = y
	z = y
g:
	*D(p.Add(a, v(u(b))+16)) = w
	*D(p.Add(a, v(u(b))+8)) = z
	g = b + 8
	A = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(l, A) == 0 {
		n = l
		goto h
	}
	B = base.F64_neg(l)
	*D(p.Add(a, v(u(g))+8)) = B
	ac = *D(p.Add(a, u(g)))
	*D(p.Add(a, u(g))) = base.F64_neg(ac)
	n = B
h:
	if base.F64_eq(n, d(0)) != 0 {
		C = A
		goto i
	}
	ad = *D(p.Add(a, u(g)))
	C = base.F64_div(base.F64_mul(ad, d(1e+06)), n)
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = C
	Fn32989(m, l0, l1, b+8, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
	goto f
d:
	V = *D(p.Add(a, u(f)))
	W = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_sub(V, W)
	K = Fn30063(m, e+8, l4, l5)
	a = m.M
	if K != 0 {
		X = *D(p.Add(a, u(f)))
		*D(p.Add(a, u(c))) = X
		j = 1
		goto a
	}
	if l11 == 0 {
		goto b
	}
	L = Fn29370(m, l9, 10841000)
	a = m.M
	if L == 0 {
		goto k
	}
	*J(p.Add(a, u(c))) = 0
	j = 1
	goto a
b:
	r = Fn29600(m, e+8, c, f)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	j = base.F64_ge(t, d(0)) & base.F64_le(t, ab)
	goto a
k:
	Y = *D(p.Add(a, u(f)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*D(p.Add(a, v(u(e))+8)) = base.F64_sub(Y, Z)
	N = Fn29370(m, e+8, 10841000)
	a = m.M
	if N == 0 {
		goto b
	}
	aa = *D(p.Add(a, u(f)))
	*D(p.Add(a, u(c))) = aa
	j = 1
	goto a
j:
	return
}
func Fn33324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, e, f, g, h, t, w, j, c, k, x, y, l, n, z i
	var A, o, q, B, C, D, r, d, E, F i
	s = m.G0
	b = s - 16
	m.G0 = b
	e = b + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = f + i(u(g)>>2)&1073741820
	t = *I(p.Add(a, v(u(l0))+8))
	if t != f {
		goto a
	}
	j = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = j
	*I(p.Add(a, u(e))) = h
	c = 0
c:
	k = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = x + y
	n = k + i(u(l)>>2)&1073741820
	z = *I(p.Add(a, v(u(l0))+8))
	if z != k {
		goto d
	}
	o = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	*I(p.Add(a, u(b))) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	B = *I(p.Add(a, v(u(b))+4))
	if q == B {
		goto f
	}
	Fn33396(m, l1, c, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+12))
	r = D + 248
	*I(p.Add(a, v(u(b))+12)) = r
	d = *I(p.Add(a, v(u(b))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r-E != 3968 {
		goto h
	}
	*I(p.Add(a, v(u(b))+8)) = d + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = F
h:
	c = c + 1
	goto c
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = w + g&15*248
	goto b
f:
	m.G0 = b + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = A + l&15*248
	goto e
g:
	return
}
func Fn33829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn33830(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn33831(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn33836(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn34115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn34116(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn34117(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn34122(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn34173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, k, d, l, n, o i
	var q, r j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = f
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == g {
		goto c
	}
	h = Fn30616(m, c, l1, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	d = 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, l3, b+d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	c = c + 24
	goto b
c:
	m.G0 = b + 32
	return l3
a:
	return 0
}
func Fn34298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, f, w, x, y, g, d i
	var h, j, z, A, B, C, D, E, F, e, G i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn34299(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn34300(m, c+12, o, (r-s)>>2, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = f + 4
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = y - g
	h = x - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, v(u(b))+4)) = j
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, v(u(b))+8)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = D
	*I(p.Add(a, v(u(b))+12)) = C
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = E
	F = *I(p.Add(a, v(u(l0))+4))
	Fn34305(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, G-e)
	a = m.M
c:
	m.G0 = c + 32
	return F
a:
	return 0
}
func Fn35645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, k, l, d, n, o, q, r, f, e, g, s, c, t, w i
	var x, y i
	var z, A j
	_ = x
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = Fn29796(m, b+20, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	Fn29801(m, o, q, e+15)
	a = m.M
	m.G0 = e + f
	z = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = *I(p.Add(a, v(u(l1))+4))
	A = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = A
	c = s
b:
	t = base.B2i32(c == g)
	if c == g {
		goto c
	}
	w = Fn35647(m, b, c)
	a = m.M
	if w == 0 {
		c = c + 24
		goto b
	}
c:
	x = Fn29799(m, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 32
		return t
	}
a:
	return 0
}
func Fn35984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A, B j
	_, _ = t, x
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn30374(m, b+20, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, h, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	z = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	A = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = A
	q = Fn35985(m, o, n, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	x = Fn30377(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = b + 32
	return q
b:
	s = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn30377(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn36991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, c, g, d, o, y, q, h, e, f, j, r, k, z i
	var s, t, w, x i
	_ = z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = l1
	n = l2
	c = (l2 - l1) >> 2
a:
	if c != 0 {
		goto b
	}
	w = b
	x = b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = x
	*I(p.Add(a, u(l0))) = w
	return
d:
	y = Fn36994(m, b, l3, (d-b)>>2, l4, l5)
	a = m.M
	q = d + 4
	h = *I(p.Add(a, u(l3)))
	e = q
	f = (n - q) >> 2
e:
	if f == 0 {
		goto f
	}
	j = i(u(f) >> 1)
	r = e + j<<2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	z = base.B2i32(u(h) < u(k))
	if u(h) < u(k) {
		goto g
	}
	s = f + (j ^ -1)
h:
	if u(h) < u(k) {
		goto i
	}
	t = r + 4
j:
	e = t
	f = s
	goto e
b:
	g = i(u(c) >> 1)
	d = b + g<<2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if !(u(l) <= u(o)) {
		b = d + 4
		c = c + (g ^ -1)
		goto a
	}
	if u(l) < u(o) {
		n = d
		c = g
		goto a
	}
	goto d
f:
	w = y
	x = e
	goto c
g:
	s = j
	goto h
i:
	t = e
	goto j
}
func Fn37072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, A, f, B, n, b, C, D, E, F, g, o, q, h, r, s i
	var t, w, k, c, G, x, y, z, H, K, L, N, O, P, Q, e i
	var R, S, T j
	var U d
	l = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = B
f:
	if b == n {
		goto c
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if 9218868437227405311 < R&9223372036854775807 {
		goto c
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	if S&9223372036854775807 <= 9218868437227405311 {
		b = b + 24
		goto f
	}
c:
	if b != n {
		e = l
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if u(E) < 4 {
		e = l
		goto a
	}
	T = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = T
	g = 0
	o = f + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	h = *I(p.Add(a, u(o)))
	r = base.I32_div_s(q-h, i(24))
	if u(r) < 2 {
		y = r
		goto d
	}
	s = h
	t = h
	w = 0
g:
	k = w + 1
	c = s
h:
	if c != q {
		goto i
	}
	z = k
j:
	if u(z) < 4 {
		e = g
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(l0))+8))
	L = Fn29296(m, H, K+-24)
	a = m.M
	if L == 0 {
		e = g
		goto a
	}
	Fn37371(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn37372(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		e = g
		goto a
	}
	U = Fn33123(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = base.F64_gt(U, d(0))
a:
	m.G0 = f + 16
	return e
b:
	return 0
d:
	z = y
	goto j
k:
	y = x
	goto d
e:
	x = 5
	if k != x {
		s = c
		t = c
		w = k
		goto g
	}
	goto k
i:
	G = Fn29296(m, c, t)
	a = m.M
	if G == 0 {
		goto e
	}
	c = c + 24
	goto h
	goto e
}
func Fn37073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, A, f, B, n, b, C, D, E, F, g, o, q, h, r, s i
	var t, w, k, c, G, x, y, z, H, K, L, N, O, P, Q, e i
	var R, S, T j
	var U d
	l = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = B
f:
	if b == n {
		goto c
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if 9218868437227405311 < R&9223372036854775807 {
		goto c
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	if S&9223372036854775807 <= 9218868437227405311 {
		b = b + 24
		goto f
	}
c:
	if b != n {
		e = l
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if u(E) < 4 {
		e = l
		goto a
	}
	T = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = T
	g = 0
	o = f + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	h = *I(p.Add(a, u(o)))
	r = base.I32_div_s(q-h, i(24))
	if u(r) < 2 {
		y = r
		goto d
	}
	s = h
	t = h
	w = 0
g:
	k = w + 1
	c = s
h:
	if c != q {
		goto i
	}
	z = k
j:
	if u(z) < 4 {
		e = g
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(l0))+8))
	L = Fn29296(m, H, K+-24)
	a = m.M
	if L == 0 {
		e = g
		goto a
	}
	Fn37371(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn37372(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		e = g
		goto a
	}
	U = Fn33123(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = base.F64_lt(U, d(0))
a:
	m.G0 = f + 16
	return e
b:
	return 0
d:
	z = y
	goto j
k:
	y = x
	goto d
e:
	x = 5
	if k != x {
		s = c
		t = c
		w = k
		goto g
	}
	goto k
i:
	G = Fn29296(m, c, t)
	a = m.M
	if G == 0 {
		goto e
	}
	c = c + 24
	goto h
	goto e
}
func Fn38028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, f, g, d, l, h, n, o, q, r, s, e, t, w i
	var x, y, z, A, C i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = j
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == k {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if f == 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	if g != 2 {
		goto f
	}
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if h == 70 {
		goto g
	}
	if h != 48 {
		goto h
	}
g:
	n = 1
	*B(p.Add(a, v(u(d))+9)) = b(n)
a:
	c = c + 160
	goto c
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 9, 1))))
	return C
f:
	switch f + -1 {
	case 0, 2:
		goto b
	default:
	}
	switch g + -1 {
	case 0, 2:
		goto b
	default:
		goto a
	}
h:
	o = i(*B(p.Add(a, u(d))))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, u(d))) = b(q)
i:
	goto a
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4)))
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if w != 70 {
		goto j
	}
	x = 1
	*B(p.Add(a, v(u(e))+9)) = b(x)
k:
	goto a
j:
	y = i(*B(p.Add(a, u(e))))
	if 245 < u((y+-58)&255) {
		goto l
	}
	z = 48
	*B(p.Add(a, u(e))) = b(z)
l:
	goto k
}
func Fn38262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, j, k, c, l, n, d, o, q, r, e, s, t, f, w i
	var x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	*I(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	*B(p.Add(a, v(u(l0))+8)) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = Fn38300(m, h, l1)
	a = m.M
	if j != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = k | 1
	}
	c = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = Fn38228(m, l, c)
	a = m.M
	if n != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+12))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		q = Fn38229(m, o, d)
		a = m.M
		if q != 0 {
		} else {
			r = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = r | 2
		}
	}
	e = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	t = Fn38301(m, s, e)
	a = m.M
	if t != 0 {
	} else {
		f = *I(p.Add(a, v(u(l0))+12))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
		x = Fn37993(m, w, f)
		a = m.M
		if x != 0 {
		} else {
			y = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = y | 4
		}
	}
	return l0
}
func Fn38265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, j, k, c, l, n, d, o, q, r, e, s, t, f, w i
	var x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	*I(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	*B(p.Add(a, v(u(l0))+8)) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = Fn38300(m, h, l1)
	a = m.M
	if j != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = k | 1
	}
	c = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = Fn37993(m, l, c)
	a = m.M
	if n != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+12))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		q = Fn37994(m, o, d)
		a = m.M
		if q != 0 {
		} else {
			r = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = r | 2
		}
	}
	e = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	t = Fn38306(m, s, e)
	a = m.M
	if t != 0 {
	} else {
		f = *I(p.Add(a, v(u(l0))+12))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
		x = Fn38228(m, w, f)
		a = m.M
		if x != 0 {
		} else {
			y = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = y | 4
		}
	}
	return l0
}
func Fn38349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, f, g, d, l, h, n, o, q, r, s, e, t, w i
	var x, y, z, A, C i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = j
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == k {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if f == 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	if g != 2 {
		goto f
	}
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if h == 70 {
		goto g
	}
	if h != 48 {
		goto h
	}
g:
	n = 1
	*B(p.Add(a, v(u(d))+9)) = b(n)
a:
	c = c + 160
	goto c
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 9, 1))))
	return C
f:
	switch f + -1 {
	case 0, 2:
		goto b
	default:
	}
	switch g + -1 {
	case 0, 2:
		goto b
	default:
		goto a
	}
h:
	o = i(*B(p.Add(a, u(d))))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, u(d))) = b(q)
i:
	goto a
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4)))
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if w != 70 {
		goto j
	}
	x = 1
	*B(p.Add(a, v(u(e))+9)) = b(x)
k:
	goto a
j:
	y = i(*B(p.Add(a, u(e))))
	if 245 < u((y+-58)&255) {
		goto l
	}
	z = 48
	*B(p.Add(a, u(e))) = b(z)
l:
	goto k
}
func Fn38576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, j, k, c, l, n, d, o, q, r, e, s, t, f, w i
	var x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	*I(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	*B(p.Add(a, v(u(l0))+8)) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = Fn38300(m, h, l1)
	a = m.M
	if j != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = k | 1
	}
	c = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = Fn38228(m, l, c)
	a = m.M
	if n != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+12))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		q = Fn38229(m, o, d)
		a = m.M
		if q != 0 {
		} else {
			r = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = r | 2
		}
	}
	e = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	t = Fn38301(m, s, e)
	a = m.M
	if t != 0 {
	} else {
		f = *I(p.Add(a, v(u(l0))+12))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
		x = Fn37993(m, w, f)
		a = m.M
		if x != 0 {
		} else {
			y = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = y | 4
		}
	}
	return l0
}
func Fn38579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, j, k, c, l, n, d, o, q, r, e, s, t, f, w i
	var x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	*I(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	*B(p.Add(a, v(u(l0))+8)) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = Fn38300(m, h, l1)
	a = m.M
	if j != 0 {
	} else {
		k = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = k | 1
	}
	c = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = Fn37993(m, l, c)
	a = m.M
	if n != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+12))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		q = Fn37994(m, o, d)
		a = m.M
		if q != 0 {
		} else {
			r = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = r | 2
		}
	}
	e = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	t = Fn38306(m, s, e)
	a = m.M
	if t != 0 {
	} else {
		f = *I(p.Add(a, v(u(l0))+12))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
		x = Fn38228(m, w, f)
		a = m.M
		if x != 0 {
		} else {
			y = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = y | 4
		}
	}
	return l0
}
func Fn38642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, f, g, d, l, h, n, o, q, r, s, e, t, w i
	var x, y, z, A, C i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = j
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == k {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if f == 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	if g != 2 {
		goto f
	}
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if h == 70 {
		goto g
	}
	if h != 48 {
		goto h
	}
g:
	n = 1
	*B(p.Add(a, v(u(d))+9)) = b(n)
a:
	c = c + 160
	goto c
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 9, 1))))
	return C
f:
	switch f + -1 {
	case 0, 2:
		goto b
	default:
	}
	switch g + -1 {
	case 0, 2:
		goto b
	default:
		goto a
	}
h:
	o = i(*B(p.Add(a, u(d))))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, u(d))) = b(q)
i:
	goto a
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4)))
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if w != 70 {
		goto j
	}
	x = 1
	*B(p.Add(a, v(u(e))+9)) = b(x)
k:
	goto a
j:
	y = i(*B(p.Add(a, u(e))))
	if 245 < u((y+-58)&255) {
		goto l
	}
	z = 48
	*B(p.Add(a, u(e))) = b(z)
l:
	goto k
}
func Fn38885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, f, g, d, l, h, n, o, q, r, s, e, t, w i
	var x, y, z, A, C i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = j
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == k {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if f == 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	if g != 2 {
		goto f
	}
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if h == 70 {
		goto g
	}
	if h != 48 {
		goto h
	}
g:
	n = 1
	*B(p.Add(a, v(u(d))+9)) = b(n)
a:
	c = c + 160
	goto c
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 9, 1))))
	return C
f:
	switch f + -1 {
	case 0, 2:
		goto b
	default:
	}
	switch g + -1 {
	case 0, 2:
		goto b
	default:
		goto a
	}
h:
	o = i(*B(p.Add(a, u(d))))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, u(d))) = b(q)
i:
	goto a
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4)))
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if w != 70 {
		goto j
	}
	x = 1
	*B(p.Add(a, v(u(e))+9)) = b(x)
k:
	goto a
j:
	y = i(*B(p.Add(a, u(e))))
	if 245 < u((y+-58)&255) {
		goto l
	}
	z = 48
	*B(p.Add(a, u(e))) = b(z)
l:
	goto k
}
func Fn39833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g j
	var c, h, b i
	var k, l, e, n, o d
	f = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = f
	g = 9218868437227405311
	*J(p.Add(a, v(u(l1))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = f
	*J(p.Add(a, v(u(l1))+16)) = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
	} else {
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, v(u(l1))+8)) = k
		l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, v(u(l1))+16)) = l
		*D(p.Add(a, v(u(l1))+40)) = l
		*D(p.Add(a, v(u(l1))+32)) = k
		b = c + 24
		for {
			if b == h {
				break
			}
			e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			n = *D(p.Add(a, v(u(l1))+8))
			if base.F64_lt(e, n) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+8)) = e
			}
			o = *D(p.Add(a, v(u(l1))+32))
			if base.F64_gt(e, o) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+32)) = e
			}
			Fn30828(m, l1, b)
			a = m.M
			b = b + 24
			continue
			break
		}
	}
	return
}
func Fn40446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, d, h, k, l, n i
	var o j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = -4294967296
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = k
	o = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = o
	Fn40589(m, c, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = d
	c = c + 44
	d = d + 1
	goto a
b:
	Fn40588(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn40767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var Q, c, h, t, e, R, f, w, S, T, U, V, W, x, l, y i
	var z, q, g, A, X, C, k, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, E, ai, F, G, H, K, L d
	var r, N, aj, s, ak, O d
	var n, o, P j
	Q = m.G0
	c = Q - 48
	m.G0 = c
	h = c + 40
	t = 32
	e = c + t
	R = m.G0
	f = R - t
	m.G0 = f
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Z
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	w = 8
	S = Fn40770(m, l7+w, l6+w)
	a = m.M
	if S != 0 {
		goto c
	}
	ab = *D(p.Add(a, u(e)))
	*D(p.Add(a, u(e))) = base.F64_neg(ab)
c:
	T = Fn40772(m, e, l3, l5)
	a = m.M
	if T == 0 {
		goto d
	}
	*J(p.Add(a, u(e))) = 0
	l = 1
a:
	m.G0 = f + 32
	if l != 0 {
		goto e
	}
	y = 0
	n = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = n
	*J(p.Add(a, v(u(l0))+16)) = n
	*I(p.Add(a, u(l0))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = n
	*J(p.Add(a, v(u(l0))+40)) = n
	z = 10841392
	*I(p.Add(a, v(u(l0))+8)) = z
	*I(p.Add(a, v(u(l0))+32)) = z
	q = y
f:
	g = l0 + q
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+72)), 0, 8))) = o
	P = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(g+64)), 0, 8))) = P
	A = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(g+80)), 0, 8))) = o
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 1))) = b(X)
	*J(p.Add(a, base.MemoryEA(m, v(u(g+96)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 8))) = P
	C = q + A
	if C != 112 {
		q = C
		goto f
	}
g:
	m.G0 = c + 48
	return
e:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	G = *D(p.Add(a, v(u(c))+32))
	if l9 == 0 {
		K = G
		goto h
	}
	H = base.F64_sub(F, G)
	*D(p.Add(a, v(u(c))+32)) = H
	K = H
h:
	*D(p.Add(a, v(u(c))+16)) = F
	*D(p.Add(a, v(u(c))+8)) = K
	k = c + 8
	L = d(0)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(r, L) == 0 {
		s = r
		goto i
	}
	N = base.F64_neg(r)
	*D(p.Add(a, v(u(k))+8)) = N
	aj = *D(p.Add(a, u(k)))
	*D(p.Add(a, u(k))) = base.F64_neg(aj)
	s = N
i:
	if base.F64_eq(s, d(0)) != 0 {
		O = L
		goto j
	}
	ak = *D(p.Add(a, u(k)))
	O = base.F64_div(base.F64_mul(ak, d(1e+06)), s)
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = O
	Fn32992(m, l0, l1, c+8, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto k
	}
	goto g
d:
	ac = *D(p.Add(a, u(h)))
	ad = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_sub(ac, ad)
	U = Fn40772(m, f+8, l4, l5)
	a = m.M
	if U != 0 {
		ae = *D(p.Add(a, u(h)))
		*D(p.Add(a, u(e))) = ae
		l = 1
		goto a
	}
	if l10 == 0 {
		goto b
	}
	V = Fn29370(m, l8, 10890976)
	a = m.M
	if V == 0 {
		goto l
	}
	*J(p.Add(a, u(e))) = 0
	l = 1
	goto a
b:
	x = Fn29600(m, f+8, e, h)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	l = base.F64_ge(E, d(0)) & base.F64_le(E, ai)
	goto a
l:
	af = *D(p.Add(a, u(h)))
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*D(p.Add(a, v(u(f))+8)) = base.F64_sub(af, ag)
	W = Fn29370(m, f+8, 10890976)
	a = m.M
	if W == 0 {
		goto b
	}
	ah = *D(p.Add(a, u(h)))
	*D(p.Add(a, u(e))) = ah
	l = 1
	goto a
k:
	return
}
func Fn41796(m *base.Module, l0 float64) float64 {
	var h, a, x, k, l, y, c, o, z, e, A, B, C, g, D, E d
	var q, F, G, H, r, b, L, I, J d
	var s, t j
	var n, K, w, f i
	h = base.F64_copysign(d(0.5), l0)
	a = base.F64_abs(l0)
	s = base.I64_reinterpret_f64(a)
	if 4649454526309335039 < v(s) {
		goto g
	}
	t = base.I64_reinterpret_f64(a)
	n = base.I32_wrap_i64(j(v(t)>>32)) & 2147483647
	if u(n) < 1078159482 {
		goto h
	}
	if base.F64_ne(a, a) != 0 {
		r = a
		goto b
	}
	if 0 <= t {
		goto i
	}
	b = d(-1)
a:
	if 4607182418800017407 < v(s) {
		goto j
	}
	if v(s) < 4490088828488384512 {
		J = l0
		goto d
	}
	return base.F64_mul(h, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, d(1)))))
d:
	return J
g:
	L = Fn11976(m, base.F64_add(a, d(-1416.0996898839683)))
	I = d(2.247116418577895e+307)
	J = base.F64_mul(base.F64_add(h, h), base.F64_mul(base.F64_mul(L, I), I))
	goto d
b:
	b = r
	goto a
e:
	z = base.F64_mul(c, d(0.5))
	e = base.F64_mul(c, z)
	A = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-2.0109921818362437e-07)), d(4.008217827329362e-06))), d(-7.93650757867488e-05))), d(0.0015873015872548146))), d(-0.03333333333333313))), d(1))
	B = base.F64_sub(d(3), base.F64_mul(A, z))
	C = base.F64_mul(e, base.F64_div(base.F64_sub(A, B), base.F64_sub(d(6), base.F64_mul(c, B))))
	if f != 0 {
		goto k
	}
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, C), e))
	goto a
l:
	if u(n) < 1016070144 {
		r = a
		goto b
	}
	c = a
	f = 0
	o = d(0)
	goto e
c:
	y = base.F64_sub(k, l)
	c = y
	f = w
	o = base.F64_sub(base.F64_sub(k, y), l)
	goto e
f:
	K = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, d(1.4426950408889634)), base.F64_copysign(d(0.5), a)))
	x = base.F64_convert_i32_s(K)
	w = K
	k = base.F64_add(a, base.F64_mul(x, d(-0.6931471803691238)))
	l = base.F64_mul(x, d(1.9082149292705877e-10))
	goto c
h:
	if u(n) < 1071001155 {
		goto l
	}
	if 1072734897 < u(n) {
		goto f
	}
	if t < 0 {
		goto m
	}
	w = 1
	k = base.F64_add(a, d(-0.6931471803691238))
	l = d(1.9082149292705877e-10)
	goto c
i:
	if base.F64_gt(a, d(709.782712893384)) == 0 {
		goto f
	}
	b = base.F64_mul(a, d(8.98846567431158e+307))
	goto a
m:
	w = -1
	k = base.F64_add(a, d(0.6931471803691238))
	l = d(-1.9082149292705877e-10)
	goto c
k:
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(C, o)), o), e)
	switch f + 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	E = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if u(f) < 57 {
		goto p
	}
	q = base.F64_add(base.F64_sub(c, g), d(1))
	if f == 1024 {
		goto q
	}
	F = base.F64_mul(q, E)
r:
	b = base.F64_add(F, d(-1))
	goto a
o:
	if base.F64_lt(c, d(-0.25)) == 0 {
		goto s
	}
	b = base.F64_mul(base.F64_sub(g, base.F64_add(c, d(0.5))), d(-2))
	goto a
n:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, g), d(0.5)), d(-0.5))
	goto a
s:
	D = base.F64_sub(c, g)
	b = base.F64_add(base.F64_add(D, D), d(1))
	goto a
p:
	G = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if 19 < u(f) {
		goto t
	}
	H = base.F64_add(base.F64_sub(d(1), G), base.F64_sub(c, g))
u:
	r = base.F64_mul(H, E)
	goto b
q:
	F = base.F64_mul(base.F64_add(q, q), d(8.98846567431158e+307))
	goto r
t:
	H = base.F64_add(base.F64_sub(c, base.F64_add(g, G)), d(1))
	goto u
j:
	return base.F64_mul(h, base.F64_add(b, base.F64_div(b, base.F64_add(b, d(1)))))
}
func Fn41968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 602166
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn41993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 600296
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 587196
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 585791
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 585340
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 604032
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 618056
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 607776
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 614783
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 617124
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 614316
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 623191
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 611512
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 595614
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 619924
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 590465
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 608714
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 601234
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 626448
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 624588
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 615250
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 604497
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 622728
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 599364
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 597017
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 593275
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 611979
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 591397
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 611047
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 627376
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 606840
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 589062
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 607311
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 628308
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 610109
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 615725
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 620391
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 621325
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 613380
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 588589
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 606369
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 588114
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 605896
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 594207
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 618525
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 592806
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 625055
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 596083
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 601699
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 626911
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 618988
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 612448
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 617591
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 599831
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 602631
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 616190
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 589529
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 598897
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 622263
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 591864
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 592335
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 603098
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 593740
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 603565
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 616657
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 612913
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 609179
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 594678
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 586252
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 586721
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 625983
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 625520
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 598428
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 596552
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 587647
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 605431
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 589996
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 604964
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 613849
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 633445
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 632044
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 630641
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 623656
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 608245
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 632511
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 597957
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 595145
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 619457
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 590932
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 609646
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 600763
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 624125
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 597488
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 621796
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 620858
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 628773
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 610578
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 631575
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 629707
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 629238
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 630176
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 627843
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 632978
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn42975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w j
	_, _ = l, n
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn29655(m, b+20, l0+284)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn41969(m, b+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 343597383806
	*I(p.Add(a, v(u(b))+8)) = 631108
	*I(p.Add(a, v(u(b))+4)) = 246849
	Fn41970(m, d, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10891920
	l = Fn8971(m, d+8)
	a = m.M
	n = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn43637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, c, d, n, o, e, q, r, s, f, g, t, w i
	var h, x, y, z i
	b = 0
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if j == b {
		e = b
	} else {
		k = 0
		l = j
		c = l0
		for {
			if l&255 == 47 {
				d = c
			} else {
				d = k
			}
			n = c + 1
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			if o != 0 {
				k = d
				l = o
				c = n
				continue
			}
			break
			break
		}
		e = d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if q == 0 {
		h = b
	} else {
		r = 0
		s = q
		f = l1
		for {
			if s&255 == 47 {
				g = f
			} else {
				g = r
			}
			t = f + 1
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
			if w != 0 {
				r = g
				s = w
				f = t
				continue
			}
			break
			break
		}
		h = g
	}
	if e != 0 {
		x = e - l0 + 1
	} else {
		x = 0
	}
	if h != 0 {
		y = h - l1 + 1
	} else {
		y = 0
	}
	z = Fn9471(m, l0+x, l1+y)
	a = m.M
	return z
}
func Fn43697(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, k, l, n, o, q, r, d i
	var c, s j
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 2))) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = g
	Fn44030(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn24164(m, l0, b+8, 5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = 1
		goto b
	}
	s = *J(p.Add(a, base.MemoryEA(m, 0, 9958144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = s
	Fn14770(m, l0, b+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn43686(m, l0, 18376512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	m.G0 = b + 48
	return d
a:
	return 0
}
func Fn43824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, b, c, d, k, l, e, n, o, f, q, r i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		e = b
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	*I(p.Add(a, v(u(l0))+4)) = j
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if f == 0 {
		goto c
	}
	m.T0[f].(func(*base.Module, i))(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	return l0
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = g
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
func Fn43880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, y, e, z, g, A, C, D, d, h, E, l, n, j, o i
	var f, k, F, q, G, H, J, r, s, K, t, w, L, N i
	_, _, _ = z, A, L
	x = m.G0
	c = x - 80
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	z = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	g = e
d:
	if g != 0 {
		goto e
	}
	A = Fn9646(m, l0, 9359917)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
f:
	m.G0 = c + 80
	return
e:
	base.MemoryFill(m, c, i(0), i(65))
	D = *I(p.Add(a, u(l1)))
	if e < 0 {
		goto g
	}
	d = l1
h:
	h = d + g
	if (h-d)&1 == 0 {
		j = d
		o = c
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E<<2)), 11141584, 4)))
	if 255 < l {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(l)
	n = 1
	j = d + n
	o = c + n
i:
	if j != h {
		goto j
	}
k:
	K = *I(p.Add(a, v(u(l1))+4))
	t = i(*S(p.Add(a, v(u(l1))+11)))
	if t < 0 {
		goto l
	}
	w = t
m:
	L = Fn9782(m, l0, c, i(u(w)>>1))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto f
c:
	g = y
	goto d
b:
	return
g:
	d = D
	goto h
a:
	goto k
j:
	f = j
	k = o
n:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	q = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F<<(uint(q)%32))), 11141584, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H<<(uint(q)%32))), 11142608, 4)))
	r = G | J
	if 255 < r {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(r)
	s = f + 2
	if s != h {
		f = s
		k = k + 1
		goto n
	}
	goto a
l:
	w = K
	goto m
}
func Fn44271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, k, c, l, n, g, d, o, e, q, f, r, s, t i
	var w j
	h = m.G0
	b = Fn52676(m, l0+352, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn44198(m, l0, 11002456, l0, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11005324
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = 11005304
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 434, 1))))
	if s != 1 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	*I(p.Add(a, v(u(c))+408)) = t
c:
	*I(p.Add(a, u(b))) = 11002444
	*I(p.Add(a, u(c))) = 11002300
	*I(p.Add(a, v(u(c))+344)) = 11002424
	return c
a:
	return 0
b:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
		goto d
	}
	Fn9058(m, g)
	a = m.M
	*I(p.Add(a, v(u(b))+164)) = 0
d:
	d = *I(p.Add(a, v(u(b))+144))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+148)) = d
	o = *I(p.Add(a, v(u(b))+152))
	Fn9018(m, d, o-d)
	a = m.M
e:
	e = *I(p.Add(a, v(u(b))+132))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+136)) = e
	q = *I(p.Add(a, v(u(b))+140))
	Fn9018(m, e, q-e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(b))+120))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+124)) = f
	r = *I(p.Add(a, v(u(b))+128))
	Fn9018(m, f, r-f)
	a = m.M
g:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn44279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, k, c, l, n, g, d, o, e, q, f, r, s, t i
	var w j
	h = m.G0
	b = Fn52676(m, l0+352, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn44198(m, l0, 11002648, l0, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11005564
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = 11005544
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 434, 1))))
	if s != 1 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	*I(p.Add(a, v(u(c))+408)) = t
c:
	*I(p.Add(a, u(b))) = 11002636
	*I(p.Add(a, u(c))) = 11002492
	*I(p.Add(a, v(u(c))+344)) = 11002616
	return c
a:
	return 0
b:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
		goto d
	}
	Fn9058(m, g)
	a = m.M
	*I(p.Add(a, v(u(b))+164)) = 0
d:
	d = *I(p.Add(a, v(u(b))+144))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+148)) = d
	o = *I(p.Add(a, v(u(b))+152))
	Fn9018(m, d, o-d)
	a = m.M
e:
	e = *I(p.Add(a, v(u(b))+132))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+136)) = e
	q = *I(p.Add(a, v(u(b))+140))
	Fn9018(m, e, q-e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(b))+120))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+124)) = f
	r = *I(p.Add(a, v(u(b))+128))
	Fn9018(m, f, r-f)
	a = m.M
g:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn44708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, b, c, d, k, l, e, n, o, f, q, r i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		e = b
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	*I(p.Add(a, v(u(l0))+4)) = j
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if f == 0 {
		goto c
	}
	m.T0[f].(func(*base.Module, i))(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	return l0
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = g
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
func Fn44780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn44829(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 16
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn44832(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, c, l, n, g, o, q, e, r, h, s, d i
	var t j
	_ = q
	f = 0
	k = m.G0
	c = k - 64
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1792, 4)))
	switch l + -2 {
	case 0:
		goto c
	default:
		d = f
	case 2:
		goto b
	}
a:
	m.G0 = c + 64
	return d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 2
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(g)
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	q = Fn9559(m, o+4, g)
	a = m.M
	e = Fn44831(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if e != 0 {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if h == 64 {
		goto e
	}
	if h != 2 {
		d = e
		goto a
	}
e:
	s = *I(p.Add(a, v(u(l0))+1184))
	t = *J(p.Add(a, v(u(l0))+1896))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8248, 8))) = t
	d = e
	goto a
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6544, 4)))
	if n != 0 {
		d = f
		goto a
	}
	goto b
d:
	return 0
}
func Fn44834(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, d, a, h, e, n, f, j, c, k, o, q, l i
	g = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	a = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 4, 4)))
	if a != 0 {
		c = g
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 8, 4)))
	if h != 0 {
		goto c
	}
	c = 1
a:
	if a == 35 {
		goto b
	}
	if a == 79 {
		goto b
	}
	k = 2
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(a<<(uint(k)%32))), 17905328, 1))))
	if (base.B2i32(a == 77)|(base.B2i32(a == 31)|base.B2i32(a == 144)|c)|base.B2i32(a != 117)&i(u(o&4)>>(uint(k)%32)))&1 == 0 {
		l = g
		goto d
	}
b:
	q = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 4)))
	l = base.B2i32(q == 0)
d:
	return l
c:
	e = h
e:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 436, 4)))
	f = base.B2i32(n < 6)
	if f == 0 {
		c = f
		goto a
	}
	j = *I(p.Add(b, v(u(e))+4))
	if j != 0 {
		e = j
		goto e
	}
	c = f
	goto a
}
func Fn44857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn44858(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 8
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn44863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn44875(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 8
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn44911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn44938(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 8
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn44912(m *base.Module, l0 int32) {
	a := m.M
	var c, r, d, s, g, j, h, e, t, k, l, n, f, o, q i
	_ = s
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = c
	*B(p.Add(a, v(u(l0))+84)) = b(c)
	r = *I(p.Add(a, v(u(l0))+48))
	d = *I(p.Add(a, v(u(l0))+40))
	s = base.B2i32(d < c)
	if d < c {
		g = r
	} else {
		g = d
	}
	if g < 1 {
	} else {
		j = l0 + 44
		h = l0 + 76
		e = 1
		for {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			if d < c {
				k = t
			} else {
				k = j
			}
			l = k + e<<2 + -4
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			if n == 0 {
				q = h
			} else {
				f = h
				for {
					o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if o != 0 {
						f = o + 16
						continue
					}
					break
					break
				}
				*I(p.Add(a, u(f))) = n
				*I(p.Add(a, u(l))) = 0
				q = f
			}
			if e != g {
				h = q
				e = e + 1
				continue
			}
			break
			break
		}
	}
	return
}
func Fn44987(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, e, o, f, q, g, r, h, s, j, t, k, w i
	var x, y, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	n = *I(p.Add(a, v(u(d))+4))
	b = (l - n) >> 2
	if !(1 <= b) {
		return 0
	}
	e = Fn44908(m, l0+168, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	f = Fn44908(m, l0+264, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	g = Fn44908(m, l0+360, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	h = Fn44908(m, l0+72, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	j = Fn44861(m, l0+456, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto b
	}
	k = Fn44856(m, l0+28, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto b
	}
	x = Fn44988(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	return c
a:
	return 0
}
func Fn45066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn45082(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 32
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn45639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f, g i
	_ = f
	d = m.G0
	a = d - 560
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 556, 4))) = 0
	*J(p.Add(b, v(u(a))+548)) = 0
	base.MemoryFill(m, a+8, i(0), i(537))
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	c = Fn43631(m, l0+1856, a+8, l0+5284, 1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*I(p.Add(b, u(a))) = l0 + 3120
	f = Fn9424(m, 18382912, 273229, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, u(l1))) = 18382912
b:
	m.G0 = a + 560
	return base.B2i32(c != 0)
a:
	return 0
}
func Fn45707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn45631(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 4
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn45732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, o, q, r, s, e, b, t, w, h, k, l i
	var x j
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	o = Fn45731(m, l0, d<<1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = 1
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	h = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+k<<3)), 0, 8))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 1
	goto d
f:
	return 0
h:
	h = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn46402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, q, r, s, t, w, d, x, f, y, e, z, h, A, C i
	var D, E, k, F, G, H, l, g, K, L, N, n, O, P i
	var Q, R j
	_, _ = y, Q
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, l1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s != 0 {
		n = 1
		goto e
	}
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *I(p.Add(a, u(c)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	y = base.B2i32(f < 0)
	if f < 0 {
		goto f
	}
	e = c
g:
	z = *I(p.Add(a, v(u(c))+4))
	if f < 0 {
		goto h
	}
	h = f
i:
	switch h + -1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	case 4:
		goto l
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	k = 0
	Q = Fn65659(m, e, k, d+12)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if F == k {
		goto m
	}
	G = Fn46404(m, c, d)
	a = m.M
	if G != 0 {
		g = 1
		goto b
	}
m:
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(H)
n:
	g = 0
b:
	m.G0 = d + 16
	n = g
e:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < O {
		goto o
	}
	P = *I(p.Add(a, u(c)))
	Fn9058(m, P)
	a = m.M
o:
	m.G0 = c + 16
	return n
d:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, u(c)))
	Fn9058(m, N)
	a = m.M
p:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return 0
f:
	e = x
	goto g
c:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(l)
	g = l
	goto b
l:
	E = Fn9463(m, e, 383293, 5)
	a = m.M
	if E == 0 {
		goto c
	}
	goto a
j:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if D != 48 {
		goto a
	}
	goto c
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if A != 1702195828 {
		goto a
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(C)
	goto n
h:
	h = z
	goto i
}
func Fn46405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, q, r, c, s, t, d, e, w, f, x, y i
	var z, g, A, B i
	var h, C j
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		x = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
		if -1 < y {
		} else {
			z = *I(p.Add(a, u(b)))
			Fn9058(m, z)
			a = m.M
		}
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	if o != 0 {
		g = 1
	} else {
		r = m.G0
		c = r - 16
		m.G0 = c
		s = *I(p.Add(a, u(b)))
		t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
		if t < 0 {
			d = s
		} else {
			d = b
		}
		e = 0
		h = Fn65659(m, d, e, c+12)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		f = base.B2i32(4294967295 < v(h)) | base.B2i32(w != e)
		if f != 0 {
		} else {
			*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = u(h)
		}
		m.G0 = c + 16
		g = f
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
	} else {
		B = *I(p.Add(a, u(b)))
		Fn9058(m, B)
		a = m.M
	}
	m.G0 = b + 16
	return g
}
func Fn46407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, c, q, r, d, e, s, t, w, f i
	var x, y i
	var z, A j
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		s = i(m.ExcTag)
		A = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
		if -1 < t {
		} else {
			w = *I(p.Add(a, u(b)))
			Fn9058(m, w)
			a = m.M
		}
		{
			m.ExcTag = u(s)
			m.ExcVals[0] = v(A)
			m.ExcPending = 1
		}
		return 0
	}
	if l != 0 {
		f = 1
	} else {
		o = m.G0
		c = o - 16
		m.G0 = c
		q = *I(p.Add(a, u(b)))
		r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
		if r < 0 {
			d = q
		} else {
			d = b
		}
		z = Fn65659(m, d, 0, c+12)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if e != 0 {
		} else {
			*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = z
		}
		m.G0 = c + 16
		f = base.B2i32(e != 0)
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
	} else {
		y = *I(p.Add(a, u(b)))
		Fn9058(m, y)
		a = m.M
	}
	m.G0 = b + 16
	return f
}
func Fn46411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, c, t, w, g, e, h, d, x, y i
	var z, k, A, B i
	var f, C j
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		x = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
		if -1 < y {
		} else {
			z = *I(p.Add(a, u(b)))
			Fn9058(m, z)
			a = m.M
		}
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	if q != 0 {
		k = 1
	} else {
		s = m.G0
		c = s - 16
		m.G0 = c
		t = *I(p.Add(a, u(b)))
		w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
		if w < 0 {
			g = t
		} else {
			g = b
		}
		f = Fn65659(m, g, 0, c+12)
		a = m.M
		e = 1
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if u(h+-1) < 4294967294 {
			d = e
		} else {
			if v(f+-2147483648) < 18446744069414584320 {
				d = e
			} else {
				if base.B2i32(f < 0)&base.B2i32(h == 0) != 0 {
					d = e
				} else {
					*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = u(f)
					d = 0
				}
			}
		}
		m.G0 = c + 16
		k = d
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
	} else {
		B = *I(p.Add(a, u(b)))
		Fn9058(m, B)
		a = m.M
	}
	m.G0 = b + 16
	return k
}
func Fn46523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, k, l, n, o, q, r, s, t, w i
	var x j
	_ = l
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
	g = Fn48400(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = Fn11138(m, c, 855122)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn48412(m, g, l1, d, l2, c+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(d)))
	Fn9058(m, t)
	a = m.M
c:
	w = i(*B(p.Add(a, v(u(c))+15)))
	m.G0 = c + 16
	return w
b:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(d)))
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn46693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, d, D, E, F, G, J, K, ad, l, ae, n, af, o, ag i
	var L, N, O, q, r, P, j, ah, Q, ai, R, aj, s, ak, t, al i
	var f, am, an, ao, S, w, x, ap, aq, e, ar, k, as, T, U, y i
	var z, at, au, V, W, av, aw, g, X, A, ax, ay, az, C, aA, Y i
	var Z, aa, ab i
	ac = m.G0
	c = ac - 16
	m.G0 = c
	d = c + 6
	if 9999 < u(l1) {
		goto b
	}
	D = 65535
	E = 100
	F = base.I32_div_u_s(l1&D, E)
	G = 1
	J = F << (uint(G) % 32)
	K = (l1 - F*E) & D << (uint(G) % 32)
	if u(l1) < 1000 {
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ad)
	l = c + 7
d:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ae)
	n = l + 1
e:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(af)
	o = n + 1
f:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ag)
	g = o + 1
a:
	X = g - (c + 6)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ay = *I(p.Add(a, v(u(A))+12))
	if X <= ax-ay {
		goto g
	}
	Fn17613(m, A, X)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto h
	}
g:
	if c+6 == g {
		goto i
	}
	C = c + 6
j:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = 1
	*I(p.Add(a, v(u(Y))+12)) = Z + aa
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aA)
	ab = C + aa
	if ab != g {
		C = ab
		goto j
	}
i:
	m.G0 = c + 16
	return 1
b:
	if 99999999 < u(l1) {
		goto k
	}
	L = 10000
	N = base.I32_div_u_s(l1, L)
	O = l1 - N*L
	q = 65535
	r = 100
	P = base.I32_div_u_s(O&q, r)
	j = 1
	ah = base.I32_div_u_s(l1, i(1000000))
	Q = ah << (uint(j) % 32)
	ai = base.I32_rem_u_s(N&q, r)
	R = ai << (uint(j) % 32)
	if u(l1) < 10000000 {
		goto l
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aj)
	s = c + 7
m:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ak)
	t = s + 1
n:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(al)
	f = t + 1
o:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u((O-P*r)&q<<(uint(j)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 2))) = h(am)
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(P<<(uint(j)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(f))+1)) = h(an)
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 10039569, 1))))
	*B(p.Add(a, u(f))) = b(ao)
	g = f + 5
	goto a
p:
	if u(l1) < 10 {
		o = d
		goto f
	}
	n = d
	goto e
c:
	if u(l1) < 100 {
		goto p
	}
	l = d
	goto d
k:
	S = 100000000
	w = base.I32_div_u_s(l1, S)
	x = l1 - w*S
	if u(l1) < 1000000000 {
		goto q
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(w<<1)), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(ap)
	e = c + 8
r:
	ar = base.I32_div_u_s(x, i(1000000))
	k = 1
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar<<(uint(k)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(as)
	T = 10000
	U = base.I32_div_u_s(x, T)
	y = 65535
	z = 100
	at = base.I32_rem_u_s(U&y, z)
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(at<<(uint(k)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))) = h(au)
	V = x - U*T
	W = base.I32_div_u_s(V&y, z)
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(W<<(uint(k)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(av)
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u((V-W*z)&y<<(uint(k)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 2))) = h(aw)
	g = e + 8
	goto a
s:
	if u(l1) < 100000 {
		f = d
		goto o
	}
	t = d
	goto n
l:
	if u(l1) < 1000000 {
		goto s
	}
	s = d
	goto m
q:
	aq = w | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aq)
	e = c + 7
	goto r
h:
	return 0
}
func Fn46710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn46709(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 16
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn46712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn46711(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 16
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn46855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn46849(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn46875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn46871(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn46893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn46889(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn46907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn46879(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn46926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn46921(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn46947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn46940(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn46983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn46973(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn47011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn47007(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn47037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn47029(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn47065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, j, g, k, l, n, o, f, h, t, c, q, r, w, x i
	var d, y, s i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	j = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if g == j {
		d = j
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == k {
		d = k
		goto a
	}
	n = g + 4
	o = n
	f = l
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = base.B2i32(u(h) < u(e))
	if u(h) < u(e) {
		goto d
	}
	c = f
e:
	if u(h) < u(e) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		o = c
		f = r
		goto c
	}
	if c == n {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(w) {
		d = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = x
a:
	if d != l1 {
		goto h
	}
	Fn47060(m, b+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	return b
j:
	return 0
d:
	c = o
	goto e
f:
	q = 4
	goto g
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if s != 0 {
		b = s
		goto b
	}
	goto j
i:
	return 0
}
func Fn47142(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, c, d, q, r, s, n, e, o, f, g, t, h, b i
	var w, x, y, z i
	j = l0 + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = l0 + 16
	if k == l {
		goto a
	}
	c = k
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if d == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
c:
	n = *I(p.Add(a, v(u(c))+4))
	if n == 0 {
		goto e
	}
	e = n
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o != 0 {
		e = o
		goto f
	}
	h = e
g:
	if h != l {
		c = h
		goto b
	}
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn47143(m, j, w)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn47143(m, j, x)
	a = m.M
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < y {
		goto i
	}
	z = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, z)
	a = m.M
i:
	Fn9018(m, b, 32)
	a = m.M
h:
	return l0
d:
	return 0
e:
	f = c
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != t {
		f = g
		goto j
	}
	h = g
	goto g
}
func Fn47175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, o, q, e i
	var r, s, t j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = t
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = q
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
func Fn47213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, o, q, e i
	var r, s, t j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = t
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = q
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
func Fn47225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, o, q, e i
	var r, s, t j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = t
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = q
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
func Fn47261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, o, q, e i
	var r, s, t j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = t
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = q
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
func Fn47273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, k, l, n, o, q, e i
	var r, s, t j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027476
	b = 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
	c = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	d = l0 + 24
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if g < 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = t
	e = 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = h
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = q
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
func Fn48909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o i
	var q j
	_, _ = d, n
	c = m.G0
	b = c - 16
	m.G0 = b
	d = Fn46689(m, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn48764(m, l2, l0+16, 406314, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	Fn48766(m, l2, b+8, 375309, 5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn48910(m, l1, l2, l0+40, 380867, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn48764(m, l2, l0+52, 1031909, 17)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = l + -8
	n = Fn48911(m, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn49205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, d, K, j, L, n, o, N, q, r, O, P, Q, R, T, U i
	var V, s, W, X, t, e, l, w, Y, f, c, x, y, Z, z, A i
	var aa, k, g, C, D, ab, ac, ad, E, F, G, ae i
	_, _ = L, Q
	J = m.G0
	d = J - 208
	m.G0 = d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	L = base.B2i32(j < 0)
	if j < 0 {
		goto a
	}
	n = j
b:
	o = n + 1
	if o == 0 {
		goto c
	}
	N = *I(p.Add(a, u(l2)))
	if j < 0 {
		goto d
	}
	q = l2
e:
	base.MemoryCopy(m, d, q, o)
c:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, r, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	T = 14
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if V < 0 {
		goto g
	}
	s = l0
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if X < 0 {
		goto i
	}
	t = l1
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 6, 1))) = b(T)
	e = 0
k:
	l = l3 + e
	if e == 192 {
		goto l
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+7)), 0, 1))) = b(w)
	if w != 0 {
		e = e + 1
		goto k
	}
m:
	*H(p.Add(a, v(u(l3))+2)) = h(e)
	f = l + 8
	c = 0
n:
	if c == 192 {
		goto o
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(x)
	y = 1
	if x != 0 {
		f = f + y
		c = c + y
		goto n
	}
p:
	*H(p.Add(a, v(u(l3))+4)) = h(c)
	z = i(*H(p.Add(a, v(u(l3))+2)))
	A = 384 - (z + c)
	aa = Fn9478(m, d)
	a = m.M
	if u(aa+1) <= u(A) {
		goto q
	}
	E = c
	F = z
	G = 3
r:
	ae = F + E + G
	*H(p.Add(a, u(l3))) = h(ae)
	m.G0 = d + 208
	return
a:
	n = K
	goto b
d:
	q = N
	goto e
f:
	return
g:
	s = U
	goto h
i:
	t = W
	goto j
l:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+7)), 0, 1))) = b(Y)
	goto m
o:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(Z)
	goto p
q:
	k = f + 1
	g = 0
s:
	if A == g {
		goto t
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(C)
	D = 1
	if C != 0 {
		k = k + D
		g = g + D
		goto s
	}
u:
	ac = i(*H(p.Add(a, v(u(l3))+4)))
	ad = i(*H(p.Add(a, v(u(l3))+2)))
	E = ac
	F = ad
	G = g + 4
	goto r
t:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(ab)
	goto u
}
func Fn50141(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, c, k, l, n, o, q, r i
	var s j
	e = m.G0
	b = e - 16
	m.G0 = b
	d = Fn52206(m, 256, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = Fn50114(m, d, h, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 236, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, c, l0+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46090(m, l0+220, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 16
	return c + 32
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
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn50234(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, k, d, e, l, n, o, c, q, r, s, f, t, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if j != 0 {
		goto b
	}
	d = 1125054
c:
	e = Fn48450(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if s < 0 {
		goto d
	}
	f = c
e:
	*I(p.Add(a, u(b))) = f
	Fn52178(m, 3506, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
f:
	m.G0 = b + 16
	return g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if k != 0 {
		g = 0
		goto f
	}
	d = 1125008
	goto c
a:
	return 0
d:
	f = r
	goto e
}
func Fn50759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A, B, C d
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
	if j != 9812 {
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
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	if base.F64_ne(x, y) != 0 {
		b = c
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	if base.F64_ne(z, A) != 0 {
		b = c
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	b = base.F64_eq(B, C)
a:
	return b
b:
	return 0
}
func Fn50765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A, B, C d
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
	if j != 9815 {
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
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	if base.F64_ne(x, y) != 0 {
		b = c
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	if base.F64_ne(z, A) != 0 {
		b = c
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	b = base.F64_eq(B, C)
a:
	return b
b:
	return 0
}
func Fn50776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A, B, C d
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
	if j != 9819 {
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
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	if base.F64_ne(x, y) != 0 {
		b = c
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	if base.F64_ne(z, A) != 0 {
		b = c
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	b = base.F64_eq(B, C)
a:
	return b
b:
	return 0
}
func Fn51985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, e, j, f, l, n, o, q, g, r, s, d, t, w, x i
	var y, b i
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17821152, 4)))
	e = Fn14662(m, l0, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if f == 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 256, 4)))
	n = m.T0[l].(func(*base.Module) i)(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1884, 4)))
	if q == 0 {
		b = c
		goto a
	}
	g = 0
	r = i(*B(p.Add(a, v(u(l0))+1716)))
	if r != 0 {
		b = g
		goto a
	}
	s = i(*B(p.Add(a, k[13])))
	if s&1 != 0 {
		b = g
		goto a
	}
	d = 0
	if l2 != 0 {
		b = d
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if t != 0 {
		b = d
		goto a
	}
	w = i(*B(p.Add(a, k[14])))
	if w&1 != 0 {
		b = d
		goto a
	}
	x = i(*B(p.Add(a, v(u(l0))+1442)))
	if x&24 != 0 {
		b = d
		goto a
	}
	y = Fn9471(m, l1, 542566)
	a = m.M
	b = base.B2i32(y != 0)
a:
	return b
b:
	return 0
}
func Fn51991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, z, k, A, e, c, C, d, l, D, n, E, o, f, g i
	var h, q, r, s, t, w, j, x, F i
	y = m.G0
	b = y - 16
	m.G0 = b
	Fn51993(m, b+4, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if e < k {
		goto c
	}
	c = e
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if d < 0 {
		goto e
	}
	l = d
f:
	if c != l {
		x = k
		goto g
	}
	D = *I(p.Add(a, u(l0)))
	if e < 0 {
		goto h
	}
	n = l0
i:
	E = *I(p.Add(a, v(u(b))+4))
	if d < 0 {
		goto j
	}
	o = b + 4
k:
	f = 0
	if c == f {
		j = f
		goto a
	}
	g = n
	h = o
	q = c
l:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != s {
		goto m
	}
	t = 1
	w = q + -1
	if w != 0 {
		g = g + t
		h = h + t
		q = w
		goto l
	}
	j = f
a:
	x = base.B2i32(j == 0)
g:
	if -1 < d {
		goto n
	}
	F = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, F)
	a = m.M
n:
	m.G0 = b + 16
	return x
b:
	return 0
c:
	c = A
	goto d
e:
	l = C
	goto f
h:
	n = D
	goto i
j:
	o = E
	goto k
m:
	j = r - s
	goto a
}
func Fn52308(m *base.Module, l0 int32) int32 {
	var h u
	a := m.M
	var j, k, l, n, f, o, q, r, g, s, c, t, w, x, d, e i
	var y, z, A i
	_, _, _, _ = q, w, z, A
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if j != 1 {
		goto c
	}
	k = 0
	*B(p.Add(a, v(u(l0))+80)) = b(k)
	l = *I(p.Add(a, v(u(l0))+76))
	if l != 0 {
		goto b
	}
a:
	A = Fn9550(m, l0)
	a = m.M
	return 0
b:
	c = l0 + 24
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t != 0 {
		goto d
	}
	w = Fn9521(m, c, 1)
	a = m.M
e:
	goto a
c:
	n = i(*B(p.Add(a, u(l0))))
	if n&15 != 0 {
		goto f
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto g
	}
f:
	q = Fn9547(m, l0, 0)
	a = m.M
g:
	r = *I(p.Add(a, v(u(l0))+72))
	g = r + -1
	*I(p.Add(a, v(u(l0))+72)) = g
	if g != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+76))
	if s == 0 {
		goto a
	}
	goto b
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x == 0 {
		goto h
	}
	d = l0 + 32
i:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(e), base.Ui32(e+1)))
	if e != y {
		goto i
	}
	z = Fn9368(m, d, 1)
	a = m.M
h:
	goto e
}
func Fn52502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, e, k, l, n, c, o, f, q i
	var r j
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*J(p.Add(a, u(l0))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if k == d {
		goto a
	}
b:
	Fn52503(m, l0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = f + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if q != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, c, o-c)
	a = m.M
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return
}
func Fn52507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, e, k, l, n, c, o, f, q i
	var r j
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*J(p.Add(a, u(l0))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k == d {
		goto a
	}
b:
	Fn52508(m, l0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = f + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if q != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, c, o-c)
	a = m.M
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return
}
func Fn52650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, b, c, d, k, l, e, n, o, f, q, r i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		e = b
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	*I(p.Add(a, v(u(l0))+4)) = j
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if f == 0 {
		goto c
	}
	m.T0[f].(func(*base.Module, i))(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	return l0
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = g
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
func Fn52772(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, j, k, l, n, e, o, q, r i
	_ = f
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11148884
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = Fn65975(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if d == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+40))
	m.T0[d].(func(*base.Module, i))(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	n = *I(p.Add(a, v(u(l0))+36))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if e == 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+24))
	m.T0[e].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
e:
	return l0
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
}
func Fn52847(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = 0
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == 0 {
		goto b
	}
	Fn9058(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+16)) = 0
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == 0 {
		goto c
	}
	Fn9058(m, d)
	a = m.M
	*I(p.Add(a, v(u(l0))+20)) = 0
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		goto d
	}
	Fn9058(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+24)) = 0
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f == 0 {
		goto e
	}
	g = Fn52850(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	Fn9058(m, g)
	a = m.M
	*I(p.Add(a, v(u(l0))+28)) = 0
e:
	return l0
f:
	return 0
}
func Fn52874(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, c, l, b, n, o, q, r, s, t, w i
	var d, e, x, y j
	_, _, _ = l, t, y
	Fn52872(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if h&16 == g {
		goto b
	}
	c = 0
	l = 18427480
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(18427480), 8)))))
	e = d + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c, i(18427480), 8))), v(e))
	x = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if d < x {
		goto b
	}
	*J(p.Add(a, k[15])) = e
b:
	y = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(336), 8))), base.Ui64(j(1))))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(n))
	o = base.AtomicLoad32_8u(m, b, i(28))
	if o != 1 {
		goto c
	}
	q = 0
	base.AtomicStore32_8(m, b, i(28), q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = w + 1
c:
	return
a:
	return
}
func Fn53192(m *base.Module, l0 int32) {
	a := m.M
	var b, e, k, c, f, l, d, n, g, o, q i
	var h j
	_ = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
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
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	h = 0
	*J(p.Add(a, u(l0))) = h
	n = 12
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(d))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4))) = d
	*J(p.Add(a, v(u(l0))+532)) = h
	g = l0 + 20
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = g
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
	q = o + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(q))
e:
	*I(p.Add(a, v(u(l0))+16)) = 0
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4))) = 0
	goto e
a:
	return
}
func Fn53451(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_ = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	c = *I(p.Add(a, v(u(l0))+76))
	if b-c != 96 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if d != 0 {
		goto c
	}
	e = i(*B(p.Add(a, v(u(l0))+72)))
	if e == 0 {
		goto d
	}
	f = base.AtomicLoad32_8u(m, l0, i(32))
	if f != 1 {
		g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), base.Ui32(i(1))))
		return
	}
	Fn58989(m, 467621, 512239, 11871)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 123668, 512239, 11870)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1085059, 512239, 11866)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1076819, 512239, 11865)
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
func Fn53466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, o, b, q, d, e, g, h, r, j, k, l, n, f, s, t i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		b = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
		if b != 0 {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			e = *I(p.Add(a, u(b)))
			if d != e {
				g = Fn9494(m, e, l0, (d-e)>>2)
				a = m.M
				if g != 0 {
					h = g
				} else {
					h = d
				}
				r = *I(p.Add(a, v(u(b))+4))
				j = base.B2i32(h != r)
			} else {
				j = 0
			}
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			l = 2
			if j != 0 {
				n = k + l0&3<<(uint(l)%32) + 256
			} else {
				n = k + l0&63<<(uint(l)%32)
			}
			f = n
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			f = q + l0&63<<2
		}
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		f = o + l0&3<<2 + 256
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = Fn53464(m, s, l0, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return t
}
func Fn53477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, o, b, q, d, e, g, h, r, j, k, l, n, f, s, t i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		b = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
		if b != 0 {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			e = *I(p.Add(a, u(b)))
			if d != e {
				g = Fn9494(m, e, l0, (d-e)>>2)
				a = m.M
				if g != 0 {
					h = g
				} else {
					h = d
				}
				r = *I(p.Add(a, v(u(b))+4))
				j = base.B2i32(h != r)
			} else {
				j = 0
			}
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			l = 2
			if j != 0 {
				n = k + l0&3<<(uint(l)%32) + 256
			} else {
				n = k + l0&63<<(uint(l)%32)
			}
			f = n
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			f = q + l0&63<<2
		}
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		f = o + l0&3<<2 + 256
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = Fn53476(m, s, l0, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return t
}
func Fn53584(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, b, j, k, l, g, n, e, h, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			h = d
		} else {
			b = f + -12
			for {
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					l = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, k, l&2147483647)
					a = m.M
				}
				if b+-4 != c {
					b = b + -16
					continue
				}
				break
				break
			}
			g = *I(p.Add(a, u(l0)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			e = n
			h = g
		}
		*I(p.Add(a, v(u(d))+4)) = c
		o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
		Fn9018(m, e, o-e)
		a = m.M
	}
	return
}
func Fn53697(m *base.Module, l0 int32) {
	var g u
	a := m.M
	var d, h, b, e, j, l, n, c, o, q, r, s, t, w, f, x i
	_ = l
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = d
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if h == d {
	} else {
		b = 9036
		e = 0
		for {
			g++
			if g&8191 == 0 {
				base.SpinRelax()
			}
			j = *I(p.Add(a, u(l0)))
			l = 0
			n = *I(p.Add(a, k[17]))
			c = n + b
			o = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 4)))
			*I(p.Add(a, u(l0))) = j + o
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[19]))), 0, 4)))
			*I(p.Add(a, v(u(l0))+8)) = r + s
			t = *I(p.Add(a, v(u(l0))+4))
			w = *I(p.Add(a, k[20]))
			*I(p.Add(a, v(u(l0))+4)) = t + q*w
			f = e + 1
			x = *I(p.Add(a, k[21]))
			if u(f) < u(x) {
				b = b + 9120
				e = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn53712(m *base.Module) {
	a := m.M
	var g, h, e, c, j, l, n, o, q, b, d, r, s, f, t i
	_ = n
	Fn53816(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18406536, 4)))
	if e == h {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
c:
	Fn9058(m, e)
	a = m.M
b:
	q = 0
	b = *I(p.Add(a, k[22]))
	if b == q {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if d == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn53720(m, b, r)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn53720(m, b, s)
	a = m.M
	Fn9058(m, d)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	f = 0
	*I(p.Add(a, k[22])) = f
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	Fn9058(m, t)
	a = m.M
	*I(p.Add(a, k[17])) = f
	return
a:
	return
}
func Fn53913(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, d, b, c, h, j, l, n, o, q i
	_ = j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 62, 1))))
	if e&16 == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn53910(m, f+88, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = d
	b = *I(p.Add(a, k[23]))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	*I(p.Add(a, v(u(l0))+112)) = c
	if c == d {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = l0
c:
	*I(p.Add(a, v(u(b))+104)) = l0
	h = *I(p.Add(a, v(u(b))+100))
	if h != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+100)) = l0
d:
	j = 108
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(108), 4)))))
	n = l + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(108), 4))), u(n))
	o = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+60)) = o & -1048577
	return
b:
	Fn58989(m, 468022, 505635, 1382)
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
func Fn53923(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, d, b, c, h, j, l, n, o, q i
	_ = j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 62, 1))))
	if e&16 != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn53910(m, f+100, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = d
	b = *I(p.Add(a, k[23]))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	*I(p.Add(a, v(u(l0))+112)) = c
	if c == d {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = l0
c:
	*I(p.Add(a, v(u(b))+92)) = l0
	h = *I(p.Add(a, v(u(b))+88))
	if h != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+88)) = l0
d:
	j = 96
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(96), 4)))))
	n = l + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(96), 4))), u(n))
	o = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+60)) = o | 1048576
	return
b:
	Fn58989(m, 468021, 505635, 1398)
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
func Fn54291(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, c, h, e, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z j
	_, _, _, _, _ = k, n, q, t, x
	f = m.G0
	b = f - 160
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 128 < g {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	c = Fn52838(m, b+8, 1, 13636)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	e = c + 4
	k = Fn9639(m, e, 1521373, 13)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn8117(m, e, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = Fn9639(m, e, 1389866, 38)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	x = Fn59015(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	m.G0 = b + 160
	return
c:
	d = 28
	goto d
a:
	return
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn59015(m, c)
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
}
func Fn54608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, k, l, c, n, d, o, f, g, q, r, s, t, w, x i
	var y, z i
	var e, A j
	_, _, _ = n, w, y
	h = m.G0
	b = Fn17736(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = e
	*I(p.Add(a, v(u(b))+12)) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	d = l1
d:
	o = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto e
	}
	f = c
f:
	g = d + f
	q = Fn54612(m, b, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == g {
		goto g
	}
	Fn17739(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	return b
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	w = Fn17566(m, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn8423(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
c:
	d = l
	goto d
e:
	f = o
	goto f
}
func Fn55024(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, j, c, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
	} else {
		b = d
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if f == 0 {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			*I(p.Add(a, u(b))) = 0
			g = b + 4
			if g != e {
				b = g
				continue
			}
			break
			break
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
	} else {
		Fn9058(m, h)
		a = m.M
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j == 0 {
	} else {
		Fn9058(m, j)
		a = m.M
		*I(p.Add(a, v(u(l0))+16)) = 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
		Fn9058(m, c-k)
		a = m.M
	}
	return
}
func Fn55135(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, b, h, d, k, l, n i
	var e, f, c j
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	if b == g {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = -3
	if u(h+d) <= u(d) {
		goto c
	}
	e = 9223372036854775807
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, b, i(40), 8)))))
	if f == e {
		goto d
	}
	c = f & -512
e:
	if base.B2i32(c&511 == 0) != 0 {
		return c
	}
	Fn58989(m, 1086410, 513371, 964)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1469450, 513371, 961)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 205302, 513371, 960)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = e
	goto e
a:
	return 0
}
func Fn55295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l i
	var b j
	_ = e
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	*J(p.Add(a, v(u(l0))+4)) = 42949672960
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	*I(p.Add(a, u(l0))) = 11160600
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	e = Fn55296(m, l0+24, l2, d, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = b
	*I(p.Add(a, v(u(l0))+120)) = l5
	*J(p.Add(a, v(u(l0))+112)) = b
	g = *I(p.Add(a, v(u(l0))+44))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h != -1 {
		goto b
	}
	Fn58989(m, 1467624, 509275, 257)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	return l0
c:
	m.ExcPending = 0
	m.G0 = c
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
func Fn55469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, b, g, h, k, l, n, o, q, r, s i
	var t j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = Fn55488(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn9646(m, c+4, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn55445(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto b
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
b:
	m.G0 = c + 16
	return
a:
	return
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn55517(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, q, c, r, a, h, f, j, k, d, l, n, o, e i
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		goto d
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = q
a:
	return e + 1
d:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(b, u(l0)))
	a = 0
	h = g
	f = r
e:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if j != -1 {
		goto b
	}
	if u(c) <= u(a) {
		goto b
	}
	k = h + -1
	if k != 0 {
		a = a + 32
		h = k
		f = f + 4
		goto e
	}
	e = c
	goto a
b:
	if u(c) <= u(a) {
		e = c
		goto a
	}
	d = 0
f:
	if i(u(j)>>(uint(d)%32))&1 != 0 {
		goto g
	}
	o = d
h:
	e = o + a
	goto a
c:
	o = l
	goto h
g:
	l = 32
	n = d + 1
	if n != l {
		d = n
		goto f
	}
	goto c
	goto c
}
func Fn56005(m *base.Module, l0 int32) {
	a := m.M
	var n, f, g, c, o, h, b, j, q, d, k, r, s, e, l, t i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	if n == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+572))
	if f == 0 {
		goto c
	}
	g = f
	c = 0
d:
	o = *I(p.Add(a, v(u(l0))+692))
	h = o + c<<5
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if b == 0 {
		e = g
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	d = j
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = 0
	s = *I(p.Add(a, v(u(l0))+572))
	e = s
e:
	l = c + 1
	if u(l) < u(e) {
		g = e
		c = l
		goto d
	}
c:
	t = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4))) = 0
b:
	return
a:
	return
}
func Fn56315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, d, j, k, l, n, o, q, r, s, c, e, f, t i
	g = m.G0
	b = g - 1024
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if h != 1 {
		c = 0
		goto b
	}
	d = 207
	j = Fn56225(m, l0, l4, 1, b+512)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	l = Fn56225(m, l0, l4, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 264, 4)))
	r = Fn52973(m, q, b+512, b, l4, l4, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	e = *I(p.Add(a, v(u(l0))+24))
	if e == 0 {
		goto c
	}
	f = 0
	Fn53890(m, e, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
c:
	m.G0 = b + 1024
	return c
a:
	return 0
}
func Fn56767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, k, c, e, f, g, d, l, n, o, q, r, s, t, w i
	var x i
	var y j
	_ = l
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	e = 24
	f = 65280
	g = 8
	d = c<<(uint(e)%32) | c&f<<(uint(g)%32) | (i(u(c)>>(uint(g)%32))&f | i(u(c)>>(uint(e)%32)))
	if d == l1 {
		goto b
	}
	if d == -1 {
		goto b
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = y
	l = Fn56757(m, b+4, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+12))
	q = *I(p.Add(a, v(u(b))+4))
	r = *I(p.Add(a, v(u(b))+8))
	Fn54452(m, o, q, -1, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, t+48, -1, 4, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn56927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, l, e, n, o, q, c, f, g, h i
	var r j
	_ = n
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	d = Fn53860(m, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	n = Fn56933(m, l0+4, (i(u(e)>>15)+base.B2i32(e&32767 != 0))<<9, b+8, b+7)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.G0 = b + 16
	return l0
a:
	return 0
c:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if c == f {
		goto b
	}
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	h = 0
	*I(p.Add(a, v(u(c))+40)) = h
	if g == h {
		goto d
	}
	Fn9058(m, g+-16)
	a = m.M
d:
	Fn9058(m, c)
	a = m.M
b:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn57644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, j, k, d, e, l, n, f, b, o, q, r, s, t, g i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	h = *I(p.Add(a, v(u(l0))+44))
	j = *I(p.Add(a, v(u(l0))+48))
	Fn53125(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = base.I32_div_s(j-h, i(112))
	e = base.I32_div_u_s(d, c)
	l = Fn57626(m, l0, e*l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if u(d) < u(c) {
		goto b
	}
	f = 0
	b = l + 2
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if o != 1 {
		goto d
	}
	Fn53127(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18424764, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+l1<<2)), 0, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
b:
	Fn53127(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	g = f + 1
	if u(g) < u(e) {
		f = g
		b = b + 112
		goto c
	}
	goto b
	goto b
}
func Fn57893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, d, q, e, r, f, s, g, h, t, c, j, w, x, y i
	var k, l, z, A, C i
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if n == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+44))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	q = *I(p.Add(a, v(u(l0))+48))
	if q != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+44))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if r != 2 {
		goto e
	}
	c = 5
a:
	*I(p.Add(a, v(u(l0))+48)) = c
	j = 1
f:
	if j != 0 {
		goto b
	}
	if l1 == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w == 0 {
		*I(p.Add(a, u(l1))) = l0
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 296, 4))) = 10
		return
	}
g:
	Fn58989(m, 203921, 513991, 648)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 368106, 513991, 643)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = 0
	*B(p.Add(a, v(u(l0))+52)) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	k = -1
	*I(p.Add(a, v(u(d))+96)) = y + k
	l = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	*I(p.Add(a, v(u(l))+44)) = z + k
	return
e:
	f = *I(p.Add(a, v(u(e))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	if s == 1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 4))) = l0
		c = 4
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 296, 4)))
	if g == 16 {
		goto h
	}
	if g != 10 {
		c = 2
		goto a
	}
h:
	h = 5
	t = *I(p.Add(a, v(u(e))+40))
	if t != h {
		j = 0
		goto f
	}
	c = h
	goto a
c:
	return
}
func Fn57904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, f, d, b, g, l, e, h, n, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l1) <= u(k) {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	f = 32
	if u(f) < u(l1) {
		goto c
	}
	d = f
d:
	b = d << 3
	g = Fn9055(m, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = b
	e = g + 16
	if b == 0 {
		goto b
	}
	h = (b+-1)&-8 + 8
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, e, i(0), h)
b:
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, u(l0))) = e
	if c == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	j = n << 3
	if j == 0 {
		goto f
	}
	base.MemoryCopy(m, e, c, j)
f:
	Fn9058(m, c+-16)
	a = m.M
a:
	return
c:
	d = l1
	goto d
e:
	return
}
func Fn57957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, q, g, r, b, s, c, h, j, t, w, k, l, n, o i
	var d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = e + l1*12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 2))))
	if r&4095 != 0 {
		b = i(u(g) >> 16)
	} else {
		b = g & 32767
	}
	if l2 != 255 {
		if b != 0 {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
			c = s
			h = b
			j = b
			for {
				t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(e+t*12)), 0, 4)))
				k = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 21, 1))))
				l = -1
				n = j - base.B2i32(u(k) <= u(l2))&base.B2i32(u((k+l)&255) < 254)
				o = h + l
				if o != 0 {
					c = c + 2
					h = o
					j = n
					continue
				}
				break
				break
			}
			d = n
		} else {
			d = 0
		}
	} else {
		d = b
	}
	return d & 65535
}
func Fn58273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, b, c, d, k, l, e, n, o, f, q, r i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		e = b
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	*I(p.Add(a, v(u(l0))+4)) = j
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if f == 0 {
		goto c
	}
	m.T0[f].(func(*base.Module, i))(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	return l0
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = g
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
func Fn58274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, b, c, d, k, l, e, n, o, f, q, r i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		e = b
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	*I(p.Add(a, v(u(l0))+4)) = j
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if f == 0 {
		goto c
	}
	m.T0[f].(func(*base.Module, i))(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	return l0
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = g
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
func Fn58275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, b, c, d, k, l, e, n, o, f, q, r i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		e = b
		goto b
	}
	k = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	*I(p.Add(a, v(u(l0))+4)) = j
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if f == 0 {
		goto c
	}
	m.T0[f].(func(*base.Module, i))(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	return l0
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = g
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
func Fn58544(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, d, s, t i
	var w, x j
	_ = k
	b = m.G0
	c = Fn9055(m, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = Fn58545(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return f
b:
	d = Fn9036(m, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if h != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	k = Fn9042(m, i(w))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	Fn9045(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(x)
			m.ExcPending = 1
		}
		goto a
	}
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
func Fn58585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, j, d, k, l, n, o, e, c, q, r, s, t, w i
	var f, x, y i
	_ = x
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if j < 0 {
		goto c
	}
	d = l1
d:
	k = Fn57587(m, d, b+11, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if n == 6 {
		goto b
	}
e:
	o = *I(p.Add(a, v(u(l1))+4))
	e = i(*S(p.Add(a, v(u(l1))+11)))
	if e < 0 {
		goto f
	}
	c = e
g:
	if u(c) < 4 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14853728, 4)))
	r = Fn7963(m, l1, c+-4, 4, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	t = *I(p.Add(a, u(l1)))
	w = i(*S(p.Add(a, v(u(l1))+11)))
	if w < 0 {
		goto h
	}
	f = l1
i:
	x = Fn57601(m, f, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = h
	goto d
a:
	return
f:
	c = o
	goto g
h:
	f = t
	goto i
}
func Fn58734(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, d, s, t i
	var w, x j
	_ = k
	b = m.G0
	c = Fn9055(m, 20)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = Fn58735(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return f
b:
	d = Fn9036(m, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if h != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	k = Fn9042(m, i(w))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	Fn9045(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(x)
			m.ExcPending = 1
		}
		goto a
	}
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
func Fn59298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, k, c, l, h, n, o, q, r, s, d, t, e, b, w i
	var f i
	g = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g < j {
		f = g
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	c = k + 1
	if c != 0 {
		goto b
	}
	e = 0
	b = 11206224
c:
	if e == 0 {
		f = b
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, b, w, e)
	f = b
a:
	return f
d:
	*I(p.Add(a, u(l1))) = 7
	return 0
b:
	l = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if h == l {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	o = m.T0[h].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	d = o
g:
	if d == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+52))
	e = t + 1
	b = d
	goto c
e:
	r = Fn9055(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto g
	}
f:
	return 0
}
func Fn59364(m *base.Module) int32 {
	a := m.M
	var j, c, e, f, d, l, n, g, o, b, h, q, r, s i
	_ = l
	j = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525584, 4)))
	if c == j {
		goto b
	}
	e = c + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto c
	}
	d = f * 204
d:
	l = Fn59370(m, c+-204+d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = d + -204
	if g != 0 {
		d = g
		goto d
	}
c:
	Fn60395(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	b = 0
	*I(p.Add(a, k[24])) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18525644), 4))), u(b))
	h = *I(p.Add(a, k[25]))
	if h == b {
		goto e
	}
	Fn60054(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, k[25])) = r
e:
	s = 0
	*I(p.Add(a, k[26])) = s
	return 1
a:
	return 0
}
func Fn59873(m *base.Module, l0 int32) {
	a := m.M
	var h, k, c, d, e, b, f, l, n, o, q, r, s, t, w, x i
	var g, y, z i
	var A j
	h = m.G0
	Fn60173(m, 18525976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d < 1 {
		goto b
	}
	e = 0
	b = e
	f = e
c:
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 4)))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l0, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = f + 1
	if d != g {
		b = b + 4
		f = g
		goto c
	}
b:
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526000), 4)))))
	Fn8040(m, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
d:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526000), 4)))))
	Fn8040(m, w)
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
func Fn60262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, C, D, E, f, t, l, c, n, F, g, d, G, h, w i
	var x, o, H, j, k, y, b, J, K, z, A, q, L, B, N, O i
	var e i
	_ = H
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = 2
	C = base.I32_div_s(r, s)
	if r < s {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, v(u(l1))+8))
	f = E
	t = C
d:
	l = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if c < F {
		b = l
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = g + -1
	if g < 2 {
		b = d
		goto b
	}
	if g == 2 {
		b = d
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n+g<<2+-8)), 0, 4)))
	if G <= c {
		b = d
		goto b
	}
	h = i(u(d) >> 1)
	w = d
	x = 0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+h<<2)), 0, 4)))
	H = base.B2i32(c < o)
	if c < o {
		goto f
	}
	j = h
g:
	if c < o {
		goto h
	}
	k = w
i:
	y = i(u(j+k) >> 1)
	if j != y {
		h = y
		w = k
		x = j
		goto e
	}
	b = k
b:
	if b&1 == 0 {
		e = l
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(D+b<<2)), 0, 4)))
	if K < J {
		e = l
		goto a
	}
	z = t + -1
	if z != 0 {
		f = f + 8
		t = z
		goto d
	}
c:
	A = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if q == 0 {
		e = A
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if L == 0 {
		e = A
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if B != 0 {
		goto j
	}
	return 0
a:
	return e
f:
	j = x
	goto g
h:
	k = h
	goto i
j:
	N = Fn60635(m, B, q)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		e = N
		goto a
	}
	return 0
}
func Fn60515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, k, f, l, n, o, g, q, e, h, r, j, b i
	c = -1
	if l2 < 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch i(u(l1)>>28) + -8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		b = c
	}
a:
	return b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = o + d<<1
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if u(q) <= u(l2) {
		b = c
		goto a
	}
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+l2<<1)), 2, 2))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if e < h {
		j = e
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+28))
	j = e - h + r
d:
	b = j | 1610612736
	goto a
b:
	if d == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = k + d<<2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l <= l2 {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+l2<<2)), 4, 4)))
	return n
}
func Fn60530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var h, b, d, e, k, l, f, g i
	var c j
	h = m.G0
	b = h - 32
	m.G0 = b
	d = b + 16
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*I(p.Add(a, u(d))) = l6
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	*I(p.Add(a, v(u(b))+4)) = l5
	e = Fn60529(m, l0, l1, l3, l4, l5, b+4, 0, l6, l7, l8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if 0 < l {
		goto a
	}
	if l4 < e {
		g = 15
		goto c
	}
	if l7 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 20, 4)))
	if f < 1 {
		goto a
	}
	g = f
c:
	*I(p.Add(a, u(l8))) = g
a:
	m.G0 = b + 32
	return e
b:
	return 0
}
func Fn60586(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, g, l, d, c, n, h, o, q, k, r, s, b i
	var e, t, w j
	f = -1
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if l1 < e {
		c = f
		goto b
	}
	t = j(*I(p.Add(a, v(u(l0))+28)))
	if e+t <= l1 {
		c = f
		goto b
	}
	g = base.I32_wrap_i64(l1 - e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+g<<1)), 0, 2))))
	if d&63488 != 55296 {
		b = d
		goto a
	}
	c = d
b:
	Fn60583(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	w = *J(p.Add(a, v(u(l0))+32))
	if l1 < w {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if o <= h {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+h<<1)), 0, 2))))
	if k&63488 != 55296 {
		b = k
		goto a
	}
	r = Fn60585(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	b = r
a:
	return b
c:
	return 0
}
func Fn60627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, c, h, b, e, j, B, k, C, l, n, f, D, o, q i
	var E, r, F, s, t, d, w, G, g, x, H, y i
	z = Fn60626(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c < l1 {
		goto f
	}
	if c <= l1 {
		goto a
	}
	h = c
g:
	b = h + -1
	e = 0
	if b < e {
		d = e
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+4))
	if j <= b {
		d = e
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = b << 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+k)), 0, 4)))
	l = j + -1
	if u(l) <= u(b) {
		t = l
		goto h
	}
	n = b
	f = k
i:
	D = *I(p.Add(a, v(u(l0))+12))
	o = D + f
	q = 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = E
	r = n + 1
	F = *I(p.Add(a, v(u(l0))+4))
	s = F + -1
	if r < s {
		n = r
		f = f + q
		goto i
	}
	t = s
h:
	*I(p.Add(a, v(u(l0))+4)) = t
	d = C
c:
	if d == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if w == 0 {
		goto d
	}
	m.T0[w].(func(*base.Module, i))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	if l1 < b {
		h = b
		goto g
	}
a:
	*I(p.Add(a, v(u(l0))+4)) = l1
e:
	return
b:
	return
f:
	g = c << 2
	x = l1 - c
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+g)), 0, 4))) = 0
	y = x + -1
	if y != 0 {
		g = g + 4
		x = y
		goto j
	}
	goto a
	goto a
}
func Fn60703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, b, s, e, t, w, x, y, f, g, c, l, h, z, n i
	var A, o, q, B, j i
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	if l2 == d {
		j = d
		goto a
	}
	s = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if w != 1 {
		j = d
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1756, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	f = 1726
	g = 0
	c = -40
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[27]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[28]))), 0, 4)))
	if f < h {
		goto b
	}
	if l+h <= f {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	n = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+(f-h)<<(uint(n)%32)+g<<(uint(n)%32))), 0, 4)))
	q = A
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, u(b))) = 765173
	Fn25222(m, e, 1, 1726, q, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	j = 1
a:
	m.G0 = b + 16
	return j
f:
	q = 433701
	goto d
b:
	o = c + 4
	if o != 0 {
		g = l + g
		c = o
		goto c
	}
	goto f
e:
	return 0
}
func Fn61059(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, k, l, n, o, q, r i
	var d j
	_ = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if b&18 != 0 {
		goto a
	}
	c = 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 312, 4)))
	if k == 0 {
		goto c
	}
	l = Fn61095(m, l0, -1, l0+184)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))) = 0
	o = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 562, 2))) = h(o)
	d = -1
	*J(p.Add(a, v(u(l0))+264)) = d
	*J(p.Add(a, v(u(l0))+224)) = d
	q = *I(p.Add(a, v(u(l0))+296))
	*I(p.Add(a, v(u(l0))+296)) = q & -73
	r = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = r&1 | 48
	return c
a:
	*I(p.Add(a, v(u(l0))+296)) = b & -19
	f = Fn52094(m, l0+368)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
d:
	return 0
}
func Fn61490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, r, K, D, A, c, L, e, N, au, av, O, P, s, Q, aw i
	var ax, ay, l, az, g, aA, R, S, aB, aC, T, V, aD, W, X, aE i
	var Y, aF, aG, aH, aI, aJ, aK, Z, aL, aM, aa, aN, ab, aO, aP, aQ i
	var z, aR, ac, t, ad, E, C, d, ae, f, af, aS, aT, ag, ah, w i
	var ai, aU, aV, aW, n, aX, h, aY, aj, ak, aZ, a0, al, am, a1, an i
	var ao, a2, ap, a3, a4, a5, a6, a7, a8, aq, a9, ba, ar, bb, bc, bd i
	var be, bf, bg i
	var bh, bi, as, bj, x, bk, bl, o, bm, F, bn, bo, bp, bq, br, bs j
	var bt, bu, at, bv, y, bw, bx, q, by, G, bz, bA, bB, bC, bD, bE j
	_ = bf
	if -1 < l1 {
		ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		aP = *I(p.Add(a, v(u(l0))+16))
		aQ = Fn9478(m, ab)
		a = m.M
		z = Fn61837(m, aO, aP, ab, aQ, 1)
		a = m.M
		aR = m.ExcPending
		if aR != 0 {
			return
		}
		*I(p.Add(a, v(u(l0))+8)) = z
		ac = *I(p.Add(a, v(u(l0))+16))
		t = *I(p.Add(a, v(u(l0))+8))
		ad = *I(p.Add(a, u(l0)))
		E = *I(p.Add(a, v(u(l0))+4))
		if 16 < u(E) {
			d = 0
		} else {
			if t != 0 {
				C = t + 544
			} else {
				C = ac + 176
			}
			if i(1)<<(uint(E)%32)&130879 != 0 {
				d = C + 88
			} else {
				if E != 6 {
					d = C + 48
				} else {
					d = C + 8
				}
			}
		}
		ae = 0
		f = *I(p.Add(a, v(u(l0))+20))
		af = ad & 1
		if af == 0 {
			bx = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, u(d))) = bx + 1
			q = 0
		} else {
			bt = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, u(d))) = bt + 1
			bu = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
			at = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
			*J(p.Add(a, v(u(d))+8)) = bu - at
			bv = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
			y = 0 - at
			if v(bv) <= v(y) {
			} else {
				*J(p.Add(a, v(u(d))+16)) = y
			}
			bw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
			if v(y) <= v(bw) {
				q = y
			} else {
				*J(p.Add(a, v(u(d))+24)) = y
				q = y
			}
		}
		by = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
		*J(p.Add(a, v(u(d))+32)) = by + base.I64_extend_i32_u(ae)
		if ad&2 == 0 {
		} else {
			aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
			if aS != 0 {
			} else {
				aT = 0
				ag = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
				if ag == aT {
				} else {
					ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
					w = ah
					for {
						G = 0
						*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = G
						*J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8))) = G
						*J(p.Add(a, base.MemoryEA(m, v(u(w+24)), 0, 8))) = G
						*J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8))) = -1
						ai = w + 32
						if u(ai) < u(ah+ag<<5) {
							w = ai
							continue
						}
						break
						break
					}
				}
				aU = 1
				*B(p.Add(a, v(u(f))+1)) = b(aU)
			}
			aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			aW = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
			n = aV + aW<<5
			bz = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			*J(p.Add(a, u(n))) = bz + 1
			if af == 0 {
			} else {
				bA = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
				*J(p.Add(a, v(u(n))+8)) = bA + q
				bB = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
				if v(bB) <= v(q) {
				} else {
					*J(p.Add(a, v(u(n))+16)) = q
				}
				bC = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
				if v(q) <= v(bC) {
				} else {
					*J(p.Add(a, v(u(n))+24)) = q
				}
			}
			aX = i(*B(p.Add(a, u(l0))))
			if aX&4 == 0 {
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(h)), 124, 4))) = ae
				*J(p.Add(a, v(u(h))+64)) = 0
				bD = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 456, 8)))
				*J(p.Add(a, v(u(h))+16)) = bD
				if t == 0 {
					aj = 0
					*I(p.Add(a, v(u(h))+92)) = aj
					*J(p.Add(a, v(u(h))+112)) = 0
					ak = aj
				} else {
					*I(p.Add(a, v(u(h))+92)) = t
					bE = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
					*J(p.Add(a, v(u(h))+112)) = bE
					aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4)))))
					ak = aY & -4
				}
				*I(p.Add(a, v(u(h))+104)) = ak
				aZ = i(*B(p.Add(a, v(u(f))+438)))
				if aZ != 1 {
				} else {
					a0 = 0
					al = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
					if al == a0 {
					} else {
						am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1364, 4)))
						a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1368, 4)))
						an = 136
						base.MemoryCopy(m, a1+am*an, h, an)
						ao = am + 1
						if u(ao) < u(al) {
							ap = ao
						} else {
							a2 = 1
							*B(p.Add(a, v(u(f))+1360)) = b(a2)
							ap = 0
						}
						*I(p.Add(a, v(u(f))+1364)) = ap
					}
				}
				a3 = i(*B(p.Add(a, v(u(f))+439)))
				if a3 != 1 {
				} else {
					a4 = 0
					a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
					if a5 == a4 {
					} else {
						a6 = 0
						a7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, a6, i(18691008), 4))), base.Ui32(i(1))))
						a8 = *I(p.Add(a, k[29]))
						aq = base.I32_rem_u_s(a7, a8)
						if aq != 0 {
						} else {
							a9 = 1
							*B(p.Add(a, k[30])) = b(a9)
						}
						ba = *I(p.Add(a, k[31]))
						ar = 136
						base.MemoryCopy(m, ba+aq*ar, h, ar)
					}
				}
				bb = *I(p.Add(a, v(u(f))+448))
				*I(p.Add(a, v(u(f))+448)) = bb + -136
			}
		}
		bc = *I(p.Add(a, base.MemoryEA(m, 0, 18695392, 4)))
		if bc <= l1 {
			if z == 0 {
			} else {
				be = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 544, 4)))
				*I(p.Add(a, v(u(z))+544)) = be + -1
			}
			bf = 0
			bg = *I(p.Add(a, base.MemoryEA(m, 0, 18695396, 4)))
			*I(p.Add(a, k[32])) = bg + 1
			return
		}
		bd = *I(p.Add(a, base.MemoryEA(m, 0, 18695400, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(bd+l1<<2)), 0, 4))) = z
		return
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+4))
	if 16 < u(D) {
		c = 0
	} else {
		if r != 0 {
			A = r + 544
		} else {
			A = H + 176
		}
		if i(1)<<(uint(D)%32)&130879 != 0 {
			c = A + 88
		} else {
			if D != 6 {
				c = A + 48
			} else {
				c = A + 8
			}
		}
	}
	L = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	N = K & 1
	if N == 0 {
		bl = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, u(c))) = bl + 1
		o = 0
	} else {
		bh = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, u(c))) = bh + 1
		bi = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		as = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		*J(p.Add(a, v(u(c))+8)) = bi - as
		bj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		x = 0 - as
		if v(bj) <= v(x) {
		} else {
			*J(p.Add(a, v(u(c))+16)) = x
		}
		bk = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
		if v(x) <= v(bk) {
			o = x
		} else {
			*J(p.Add(a, v(u(c))+24)) = x
			o = x
		}
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = bm + base.I64_extend_i32_u(L)
	if K&2 == 0 {
	} else {
		au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		if au != 0 {
		} else {
			av = 0
			O = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if O == av {
			} else {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				s = P
				for {
					F = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = F
					*J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8))) = F
					*J(p.Add(a, base.MemoryEA(m, v(u(s+24)), 0, 8))) = F
					*J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8))) = -1
					Q = s + 32
					if u(Q) < u(P+O<<5) {
						s = Q
						continue
					}
					break
					break
				}
			}
			aw = 1
			*B(p.Add(a, v(u(e))+1)) = b(aw)
		}
		ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
		l = ax + ay<<5
		bn = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
		*J(p.Add(a, u(l))) = bn + 1
		if N == 0 {
		} else {
			bo = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			*J(p.Add(a, v(u(l))+8)) = bo + o
			bp = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
			if v(bp) <= v(o) {
			} else {
				*J(p.Add(a, v(u(l))+16)) = o
			}
			bq = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
			if v(o) <= v(bq) {
			} else {
				*J(p.Add(a, v(u(l))+24)) = o
			}
		}
		az = i(*B(p.Add(a, u(l0))))
		if az&4 == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 124, 4))) = L
			*J(p.Add(a, v(u(g))+64)) = 0
			br = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 456, 8)))
			*J(p.Add(a, v(u(g))+16)) = br
			if r == 0 {
				R = 0
				*I(p.Add(a, v(u(g))+92)) = R
				*J(p.Add(a, v(u(g))+112)) = 0
				S = R
			} else {
				*I(p.Add(a, v(u(g))+92)) = r
				bs = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
				*J(p.Add(a, v(u(g))+112)) = bs
				aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4)))))
				S = aA & -4
			}
			*I(p.Add(a, v(u(g))+104)) = S
			aB = i(*B(p.Add(a, v(u(e))+438)))
			if aB != 1 {
			} else {
				aC = 0
				T = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if T == aC {
				} else {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1364, 4)))
					aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1368, 4)))
					W = 136
					base.MemoryCopy(m, aD+V*W, g, W)
					X = V + 1
					if u(X) < u(T) {
						Y = X
					} else {
						aE = 1
						*B(p.Add(a, v(u(e))+1360)) = b(aE)
						Y = 0
					}
					*I(p.Add(a, v(u(e))+1364)) = Y
				}
			}
			aF = i(*B(p.Add(a, v(u(e))+439)))
			if aF != 1 {
			} else {
				aG = 0
				aH = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if aH == aG {
				} else {
					aI = 0
					aJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aI, i(18691008), 4))), base.Ui32(i(1))))
					aK = *I(p.Add(a, k[29]))
					Z = base.I32_rem_u_s(aJ, aK)
					if Z != 0 {
					} else {
						aL = 1
						*B(p.Add(a, k[30])) = b(aL)
					}
					aM = *I(p.Add(a, k[31]))
					aa = 136
					base.MemoryCopy(m, aM+Z*aa, g, aa)
				}
			}
			aN = *I(p.Add(a, v(u(e))+448))
			*I(p.Add(a, v(u(e))+448)) = aN + -136
		}
	}
	return
}
func Fn61922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, f, a, l, n, c, g, h, o, q, r, j, s, k, d i
	e = l0 + l2<<2
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, e, i(420), 4)))))
	if f != 0 {
		d = f
		goto a
	}
	a = Fn61923(m, l1, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if a != 0 {
		goto c
	}
	return 0
a:
	return d
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 336, 4))) = l0
	n = 0
	c = i(base.AtomicRmwCmpxchgU32(U(p.Add(b, base.AtomicEA(m, e+420, i(0), 4))), base.Ui32(n), base.Ui32(a)))
	if c != 0 {
		goto d
	}
	return a
b:
	return 0
d:
	g = 0
	*I(p.Add(b, v(u(a))+336)) = g
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 340, 4)))
	o = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, a, i(0), 4)))))
	q = o & -4
	atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(0), 4))), u(q))
	r = base.AtomicLoad32_8u(m, h, g)
	if r != 1 {
		goto e
	}
	j = 0
	base.AtomicStore32_8(m, h, j, j)
e:
	s = base.AtomicLoad32_8u(m, i(0), i(18609177))
	if s != 1 {
		d = c
		goto a
	}
	k = 0
	base.AtomicStore32_8(m, k, i(18609177), k)
	d = c
	goto a
}
func Fn62087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn62093(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 10
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn62092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, n, g, h, o, q, r, s, e, b, t, w, j, k i
	var x, l i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = n
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	o = Fn62094(m, l0, d<<(uint(h)%32))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o != 0 {
		l = h
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+4))
	e = r
	b = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	j = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4))) = x
	l = 0
g:
	return l
a:
	d = f
	goto b
c:
	g = 10
	goto d
f:
	return 0
h:
	j = t
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn62782(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, j, k, l, d, f, n, o, q, r, s, t, w i
	var e i
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	if h == g {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+72)) = b
	if b == 0 {
		goto a
	}
	c = b
c:
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(j) < u(c) {
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	d = l + c<<8 + -256
	if d == k {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, f, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto d
	}
	Fn62779(m, l0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+76)) = t + 1
	return 0
a:
	return 137
d:
	w = *I(p.Add(a, v(u(l0))+72))
	e = w + 1
	*I(p.Add(a, v(u(l0))+72)) = e
	if e != 0 {
		c = e
		goto c
	}
	goto a
b:
	return 0
}
func Fn63028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, l, d, n, o, q, r, s, t, w, e, f, x, y i
	var g, z, A, C, b i
	h = 0
	c = 134
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18689856, 4)))
	if j == h {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if d == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, d)
b:
	o = i(*B(p.Add(a, k[33])))
	if o != 1 {
		goto c
	}
	q = *I(p.Add(a, k[34]))
	e = q
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if u(e) < u(f) {
		b = c
		goto a
	}
	x = 0
	y = *I(p.Add(a, k[35]))
	g = y + f*96
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if z == x {
		b = c
		goto a
	}
	A = Fn63011(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	b = A
a:
	return b
c:
	r = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(18689600), 4)))))
	t = *I(p.Add(a, k[34]))
	w = base.I32_rem_u_s(s, t)
	e = w
	goto d
e:
	return 0
}
func Fn63065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, l, d, n, o, q, r, s, t, w, e, f, x, y i
	var g, z, A, C, b i
	h = 0
	c = 134
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18690432, 4)))
	if j == h {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if d == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, d)
b:
	o = i(*B(p.Add(a, k[36])))
	if o != 1 {
		goto c
	}
	q = *I(p.Add(a, k[37]))
	e = q
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050360, 4)))
	if u(e) <= u(f) {
		b = c
		goto a
	}
	x = 0
	y = *I(p.Add(a, k[38]))
	g = y + f*1456
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if z == x {
		b = c
		goto a
	}
	A = Fn63064(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	b = A
a:
	return b
c:
	r = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(18690112), 4)))))
	t = *I(p.Add(a, k[37]))
	w = base.I32_rem_u_s(s, t)
	e = w
	goto d
e:
	return 0
}
func Fn63100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, l, d, n, o, q, r, s, t, w, e, f, x, y i
	var g, z, A, C, b i
	h = 0
	c = 134
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18690880, 4)))
	if j == h {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if d == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, d)
b:
	o = i(*B(p.Add(a, k[39])))
	if o != 1 {
		goto c
	}
	q = *I(p.Add(a, k[40]))
	e = q
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	if u(e) <= u(f) {
		b = c
		goto a
	}
	x = 0
	y = *I(p.Add(a, k[41]))
	g = y + f*400
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if z == x {
		b = c
		goto a
	}
	A = Fn63082(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	b = A
a:
	return b
c:
	r = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(18690624), 4)))))
	t = *I(p.Add(a, k[40]))
	w = base.I32_rem_u_s(s, t)
	e = w
	goto d
e:
	return 0
}
func Fn63129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, l, d, n, o, q, r, s, t, w, e, f, x, y i
	var g, z, A, C, b i
	h = 0
	c = 134
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
	if j == h {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if d == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, d)
b:
	o = i(*B(p.Add(a, k[30])))
	if o != 1 {
		goto c
	}
	q = *I(p.Add(a, k[29]))
	e = q
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	if u(e) <= u(f) {
		b = c
		goto a
	}
	x = 0
	y = *I(p.Add(a, k[31]))
	g = y + f*136
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	if z == x {
		b = c
		goto a
	}
	A = Fn63115(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	b = A
a:
	return b
c:
	r = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(18691008), 4)))))
	t = *I(p.Add(a, k[29]))
	w = base.I32_rem_u_s(s, t)
	e = w
	goto d
e:
	return 0
}
func Fn63614(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, d, h, k, l, n, o, q i
	var e, r j
	f = m.G0
	c = Fn9012(m, 52)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	e = 0
	*J(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	*I(p.Add(a, u(c))) = 11564860
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = e
	*B(p.Add(a, v(u(c))+36)) = b(d)
	*I(p.Add(a, v(u(c))+24)) = l0 + 36
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(c))+32)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c+40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = l
	q = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+8)) = q
	return c
a:
	return 0
b:
	o = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, c, 52)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn63931(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, e, w, d, b, x, k, f, y, z, A, l, n, C, D i
	var E, F, o, G, q, g, H, r, h, J, s, j i
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if t != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1128, 4)))
	*I(p.Add(a, v(u(l0))+1124)) = c
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18699156, 4)))
	if u(e) < u(c) {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18699184, 4)))
	d = c
	b = c*1344 + w + -1344
c:
	if u(e) <= u(d+-1) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+1280)), 0, 4)))
	if x == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+1128)) = d + 1
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4)))))
	*I(p.Add(a, v(u(l0))+20)) = b
	f = b + 24
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	A = Fn27273(m)
	a = m.M
	if u(A+-1) < u(z) {
		l = 136
		goto e
	}
d:
	l = 128
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+l)), 0, 4)))
	*I(p.Add(a, v(u(l0))+88)) = n
	C = *I(p.Add(a, v(u(b))+156))
	if C == 0 {
		q = f
		g = n
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	E = Fn27273(m)
	a = m.M
	F = *I(p.Add(a, v(u(b))+156))
	if u(E+-1) < u(D) {
		goto g
	}
	o = f
h:
	G = *I(p.Add(a, v(u(l0))+88))
	q = o
	g = G
f:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+24, q, g)
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1272, 4)))
	*I(p.Add(a, v(u(l0))+92)) = H
	r = b + 244
	h = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, v(u(l0))+1120)) = h
	if h == 0 {
		goto j
	}
	base.MemoryCopy(m, l0+96, r, h)
j:
	if k&3 != 2 {
		s = 1
		goto k
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4)))))
	s = base.B2i32(k != J)
k:
	return s
a:
	return 137
b:
	j = d + 1
	*I(p.Add(a, v(u(l0))+1124)) = j
	if u(j) <= u(e) {
		d = j
		b = b + 1344
		goto c
	}
	goto a
g:
	o = F
	goto h
}
func Fn63990(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, d, t, w, x, n, b, e, y, f, g, o, z, A, C i
	var q, h, D, E, r, j, k, F, G, H, J, K, L, N, l i
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if s != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+24)) = c
	if c == 0 {
		goto a
	}
	d = c
c:
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701376), 4)))))
	if u(t) < u(d) {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4)))
	n = x + d<<8
	b = n + -256
	if b == w {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if y == 0 {
		goto d
	}
	f = e + 36
	g = n + -232
	o = 128
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if z != 0 {
		goto e
	}
	j = o
	k = g
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 656, 4)))
	H = i(*B(p.Add(a, v(u(f))+12)))
	J = *I(p.Add(a, v(u(f))+8))
	K = Fn63386(m, 0, k, F, e+49, G, H, J)
	a = m.M
	if K == 0 {
		goto f
	}
d:
	*I(p.Add(a, v(u(l0))+20)) = b
	L = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+28)) = L + 1
	return 0
a:
	return 137
f:
	N = *I(p.Add(a, v(u(l0))+24))
	l = N + 1
	*I(p.Add(a, v(u(l0))+24)) = l
	if l != 0 {
		d = l
		goto c
	}
	goto a
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	C = Fn27273(m)
	a = m.M
	q = *I(p.Add(a, v(u(b))+156))
	if u(C+-1) < u(A) {
		goto g
	}
	h = g
h:
	if q == 0 {
		j = o
		k = h
		goto b
	}
	D = *I(p.Add(a, v(u(b))+164))
	E = Fn27273(m)
	a = m.M
	if u(E+-1) < u(D) {
		goto i
	}
	r = 128
j:
	j = r
	k = h
	goto b
g:
	h = q
	goto h
i:
	r = 136
	goto j
}
func Fn64670(m *base.Module) int32 {
	a := m.M
	var b, n, o, q, c, f, g, h, d, l i
	var e, r, s, t, w j
	b = Fn52206(m, 5242880, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if b == 0 {
		l = -1
	} else {
		o = 0
		*I(p.Add(a, base.MemoryEA(m, 0, 23987924, 4))) = o
		q = m.G0
		c = q - 32
		f = c + 8
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = e
		g = c + 16
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = e
		h = c + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
		r = *J(p.Add(a, u(c)))
		*J(p.Add(a, base.MemoryEA(m, 23987892, 0, 8))) = r
		s = *J(p.Add(a, u(f)))
		*J(p.Add(a, base.MemoryEA(m, 23987900, 0, 8))) = s
		t = *J(p.Add(a, u(g)))
		*J(p.Add(a, base.MemoryEA(m, 23987908, 0, 8))) = t
		w = *J(p.Add(a, u(h)))
		*J(p.Add(a, base.MemoryEA(m, 23987916, 0, 8))) = w
		d = 0
		*I(p.Add(a, base.MemoryEA(m, 0, 23987936, 4))) = b
		*I(p.Add(a, k[42])) = b
		*I(p.Add(a, k[43])) = b
		*I(p.Add(a, base.MemoryEA(m, 0, 23987940, 4))) = b + 5242880
		*I(p.Add(a, base.MemoryEA(m, 0, 23987952, 4))) = d
		*I(p.Add(a, k[44])) = d
		*I(p.Add(a, k[45])) = d
		l = d
	}
	return l
}
func Fn64720(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, s, t, w, d, e i
	var x j
	_ = q
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = Fn65624(m, l1, base.I32_wrap_i64(l2)+-1, l3, g, h, k, c+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 1))) = b(d)
	e = d
c:
	m.G0 = c + 16
	return e
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if o != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	q = Fn9042(m, i(x))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn52473(m, 1062104)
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
	e = 1
	goto c
d:
	return 0
}
func Fn64762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, l, n, o, q, r, s, d, e, f, t, w, x, g i
	var y j
	_ = q
	h = m.G0
	c = h - 16
	m.G0 = c
	base.MemoryFill(m, l0, i(0), i(48))
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = l0
	Fn64764(m, c+4, 0, 46)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn64764(m, c+4, 1, 46)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn64764(m, c+4, 2, 45)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9696(m, l0+36, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = c + 16
		return
	}
a:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = 48
b:
	e = l0 + d
	f = -1
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))))
	if f < t {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9018(m, w, x&2147483647)
	a = m.M
c:
	g = d + -12
	if g != 0 {
		d = g
		goto b
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return
}
func Fn64888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, g, h, j, k, l, n, o, q, c i
	e = m.G0
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = 0
	case 3:
		goto e
	case 7:
		goto f
	}
a:
	return c
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = Fn29153(m, l0, 8, 917783, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
	goto a
e:
	k = Fn29153(m, l0, 4, 827755, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
	goto a
d:
	h = Fn29153(m, l0, 2, 786938, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = h
	goto a
c:
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6533, 1))) = b(d)
	f = Fn29153(m, l0, d, 786904, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = f
	goto a
g:
	return 0
}
func Fn64898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, x, f, y, z, g, b, A, h, c i
	var j, d, B, C, e i
	_ = C
	n = m.G0
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 23988112, 4)))
	r = Fn64897(m, q, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = 1
		goto b
	}
	t = Fn9559(m, 23988144, 0)
	a = m.M
	w = *I(p.Add(a, k[46]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	f = m.T0[x].(func(*base.Module, i, i, i, i, i, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if t != 0 {
		e = f
		goto b
	}
	g = 23988144
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != B {
		goto d
	}
	if d != 0 {
		goto c
	}
	if A != 0 {
		goto i
	}
	if -1 < b {
		goto c
	}
i:
	C = Fn9368(m, g, c)
	a = m.M
c:
	e = f
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn64899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, x, f, y, z, g, b, A, h, c i
	var j, d, B, C, e i
	_ = C
	n = m.G0
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 23988112, 4)))
	r = Fn64897(m, q, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = 1
		goto b
	}
	t = Fn9559(m, 23988144, 0)
	a = m.M
	w = *I(p.Add(a, k[46]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	f = m.T0[x].(func(*base.Module, i, i, i, i, i, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if t != 0 {
		e = f
		goto b
	}
	g = 23988144
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != B {
		goto d
	}
	if d != 0 {
		goto c
	}
	if A != 0 {
		goto i
	}
	if -1 < b {
		goto c
	}
i:
	C = Fn9368(m, g, c)
	a = m.M
c:
	e = f
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn65351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, f, c, g, n, d, h i
	var o, q, k, e, r, s, l j
	b = l2
a:
	if b < 8 {
		goto b
	}
	f = b + -8
	o = *J(p.Add(a, base.MemoryEA(m, v(u(f+l1)), 0, 8)))
	if o == 2314885530818453536 {
		b = f
		goto a
	}
b:
	c = l1 + b
c:
	if u(c) <= u(l1) {
		goto d
	}
	g = c + -1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if n == 32 {
		c = g
		goto c
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	d = l1
	k = q
e:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	r = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*J(p.Add(a, u(l3))) = (e&63+k)*r + e<<8 ^ e
	s = *J(p.Add(a, u(l4)))
	l = s + 3
	*J(p.Add(a, u(l4))) = l
	h = d + 1
	if u(h) < u(c+0) {
		d = h
		k = l
		goto e
	}
d:
	return
}
func Fn65492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, f, e, g, j, k i
	a = l1
	if 65535 < u(a) {
		goto b
	}
	if u(l2+2) <= u(l3) {
		goto c
	}
	return -102
a:
	return 0
b:
	if 1114111 < u(a) {
		goto a
	}
	if u(l2+4) <= u(l3) {
		goto d
	}
	return -104
c:
	if a&63488 == 55296 {
		goto a
	}
	d = 8
	f = a<<(uint(d)%32) | i(u(a&65280)>>(uint(d)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(f)
	return 2
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(a)
	e = a + -65536
	g = i(u(e) >> 10)
	*B(p.Add(c, v(u(l2))+1)) = b(g)
	j = i(u(a)>>8)&3 | 220
	*B(p.Add(c, v(u(l2))+2)) = b(j)
	k = i(u(e)>>18) | 216
	*B(p.Add(c, u(l2))) = b(k)
	return 4
}
func Fn65931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, h, b, e, f, c, d, g, r, j, s, t, k, l, n, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = q + l1
	if h == 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) < u(b) {
		goto b
	}
	f = e
c:
	c = b
	d = h
	g = b*12 + 8
d:
	if f != c {
		goto e
	}
	l = f
f:
	if l != e {
		goto g
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
g:
	return
b:
	f = b
	goto c
h:
	n = c + 1
	*I(p.Add(a, v(u(l0))+4)) = n
	o = d - k
	if o != 0 {
		c = n
		d = o
		g = g + 12
		goto d
	}
	goto a
e:
	r = *I(p.Add(a, u(l0)))
	j = r + g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	k = s + t
	if u(k) <= u(d) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = d
	l = c
	goto f
}
func Fn65953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, h, b, e, f, c, d, g, r, j, s, t, k, l, n, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = q + l1
	if h == 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) < u(b) {
		goto b
	}
	f = e
c:
	c = b
	d = h
	g = b*12 + 8
d:
	if f != c {
		goto e
	}
	l = f
f:
	if l != e {
		goto g
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
g:
	return
b:
	f = b
	goto c
h:
	n = c + 1
	*I(p.Add(a, v(u(l0))+4)) = n
	o = d - k
	if o != 0 {
		c = n
		d = o
		g = g + 12
		goto d
	}
	goto a
e:
	r = *I(p.Add(a, u(l0)))
	j = r + g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	k = s + t
	if u(k) <= u(d) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = d
	l = c
	goto f
}
func Fn66017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, l, e, f, a, g, h, c i
	var n, k j
	d = 0
	l = m.G0
	e = l - 16
	if l1 == d {
		c = d
		goto a
	}
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	a = base.I32_ctz(f ^ -1)
	if u(l1) <= u(a) {
		c = d
		goto a
	}
	g = a + 1
	h = i(u(f) >> (uint(g) % 32))
	if a != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	return 1
a:
	return c
b:
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	if a == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, l0+1, a)
c:
	n = *J(p.Add(b, v(u(e))+8))
	k = n << (uint(base.I64_extend_i32_u(i(u(a+8)>>4)-a+7)) % 64)
	if 4294967295 < v(k) {
		c = 0
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = h | base.I32_wrap_i64(k)
	c = g
	goto a
}
