package p276

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p275"
	"sync/atomic"
	p "unsafe"
)

func Fn188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, d, b, l, g, e, n, o, q, c, h, r, s, t, j i
	var w, x, y i
	if l0 != 0 {
		goto c
	}
	f = l1 + 216
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if d == 0 {
		return 0
	}
	b = 0
e:
	if l2 != 0 {
		goto f
	}
	g = -1
g:
	if g <= b {
		goto h
	}
	e = 0
	if l2 == e {
		c = e
		goto b
	}
	if b < 0 {
		c = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if n <= b {
		c = 0
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b<<2)), 0, 4)))
	c = q
b:
	h = Fn564(m, l0, l1, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 1 {
		b = b + 1
		goto e
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 522226, 311, 290641)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 20, h, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
c:
	f = l0 + 1768
	goto d
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn4942(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = l2
	return 1
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = l
	goto g
a:
	return 0
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, e, h, f, o, s, t, g, j, q, w, l, x, y, z i
	var A, n, C, c i
	r = m.G0
	d = r - 80
	m.G0 = d
	e = 1
	if 79 < l1 {
		c = e
		goto a
	}
	if l0 == 0 {
		c = e
		goto a
	}
	if l1 == 0 {
		c = e
		goto a
	}
	if l1 == 0 {
		goto d
	}
	base.MemoryCopy(m, d, l0, l1)
d:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+l1)), 0, 1))) = b(h)
	f = h
e:
	if f == 3 {
		l = h
		goto f
	}
	o = f << 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 9361636, 4)))
	t = *I(p.Add(a, v(u(o))+v(k[0])))
	g = t
	j = s
g:
	if j == 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	if q == 0 {
		goto c
	}
	w = Fn9471(m, d, q)
	a = m.M
	if w != 0 {
		goto c
	}
	l = g
f:
	if l == 0 {
		c = e
		goto a
	}
	x = Fn4792(m, l2, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = e
		goto a
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn2573(m, 527806, 1285, 535352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = 0
	Fn2574(m, 20, 786691, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = n
a:
	m.G0 = d + 80
	return c
h:
	f = f + 1
	goto e
c:
	g = g + 64
	j = j + -1
	goto g
b:
	return 0
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, q, c, r, s, e, f, t, w, x, d, y, g, h i
	var j, k, z, l, A i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 18, 1))))
	if q&3 == 0 {
		h = *I(p.Add(a, v(u(l0))+4))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
		if j != 0 {
			k = l0 + 2156
		} else {
			k = h + 408
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = z
		if j != 0 {
			l = l0 + 2152
		} else {
			l = h + 404
		}
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = A
	} else {
		c = b + 12
		r = *I(p.Add(a, v(u(l0))+1768))
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 18, 2))))
		switch s & 3 {
		default:
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
			if e != 0 {
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
				x = *I(p.Add(a, v(u(l0))+2128))
				d = x
			} else {
				f = *I(p.Add(a, v(u(l0))+4))
				t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 392, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
				w = *I(p.Add(a, v(u(f))+388))
				d = w
			}
		case 1:
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370444
			d = 1
		case 2:
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370446
			d = 1
		case 3:
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370444
			d = 2
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 1
		y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if y == 2 {
			g = 9370448
		} else {
			g = 9370452
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	}
	m.G0 = b + 16
	return
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, j, e, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 18, 2))))
	switch f & 3 {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+60))
	if g != l1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if c == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	return h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 9370524
	return 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 9370522
	return 1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 9370522
	return 2
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if d != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
		return j
	}
	e = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	l = *I(p.Add(a, v(u(e))+832))
	return l
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, g, h, e, j, k, f, l, n, o, q, r, s, d, t, b i
	c = 2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2260, 4)))
	if g != 1 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+936))
	if h == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+12))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 1))))
	if k&8 != 0 {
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
c:
	l = Fn3788(m, l1, 0, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto d
	}
	o = Fn3788(m, l1, 0, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		b = 1
		goto a
	}
d:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn2573(m, 523925, 1634, 403520)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = 0
	Fn863(m, l0, 80, 786691, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, k, l, c, n, o, q, r, s, t, d i
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	g = Fn949(m, l0, l1, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	j = *I(p.Add(a, v(u(b))+12))
	if j != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 522379, 1916, 315995)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 50, 348, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 660, 4)))
	Fn3229(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+1880))
	t = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 660, 4))) = t
	d = 2
	goto b
}
func Fn935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, x, y, z, e, f, g, h, k, l, n, A, C, d, D i
	var E, F, o, q, r, s, t, w, G, H, K i
	var L, N j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1996, 4)))
	if c == 0 {
		goto e
	}
	if b == c {
		k = 0
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 1))))
	if z&8 != 0 {
		goto f
	}
	if b < c {
		goto g
	}
	e = 1
h:
	l = e
i:
	if l < 0 {
		goto b
	}
e:
	n = 0
	A = Fn218(m, l0, 9, n, b, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	if A == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2000, 4)))
	if d == 0 {
		goto c
	}
	if b == d {
		t = 0
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 1))))
	if F&8 != 0 {
		goto k
	}
	if b < d {
		goto l
	}
	o = 1
m:
	w = o
n:
	if w <= 0 {
		goto c
	}
	return 166
b:
	return 396
a:
	l = k
	goto i
f:
	if b == 256 {
		goto o
	}
	f = b
p:
	if c == 256 {
		goto q
	}
	g = c
r:
	if g < f {
		goto s
	}
	h = 1
t:
	k = h
	goto a
g:
	e = -1
	goto h
o:
	f = 65280
	goto p
q:
	g = 65280
	goto r
s:
	h = -1
	goto t
j:
	return 0
c:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	N = *J(p.Add(a, v(u(l0))+1984))
	if L&N == 0 {
		goto u
	}
	return 258
d:
	w = t
	goto n
k:
	if b == 256 {
		goto v
	}
	q = b
w:
	if d == 256 {
		goto x
	}
	r = d
y:
	if r < q {
		goto z
	}
	s = 1
A:
	t = s
	goto d
l:
	o = -1
	goto m
v:
	q = 65280
	goto w
x:
	r = 65280
	goto y
z:
	s = -1
	goto A
u:
	G = i(*B(p.Add(a, v(u(l1))+4)))
	if G&2 == 0 {
		goto B
	}
	H = *I(p.Add(a, v(u(l0))+1768))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 18, 1))))
	if K&3 != 0 {
		return 158
	}
B:
	return 0
}
func Fn959(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, j, k, l, n, d, b, e, f, o, q, r, s, t i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g == c {
		return 1
	}
	j = *I(p.Add(a, base.MemoryEA(m, 9359976, 0, 4)))
	if c != j {
		goto d
	}
	d = 9375136
e:
	b = d
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if f == 0 {
		goto b
	}
	o = m.T0[f].(func(*base.Module) i)(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = Fn935(m, l0, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+36))
	return base.B2i32(t == e)
a:
	return 0
d:
	k = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 9361472, 0, 4)))
	if l != n {
		goto a
	}
	d = 9375216
	goto e
b:
	b = b + 12
	goto f
c:
	return 0
}
func Fn1043(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var F, d, l, G, b, H, K, e, L, f, N, c, O, P, n, o i
	var q, r, Q, s, t, w, R, x, y, z, A, g, S, B, C, D i
	var h, E, T, U, j, V, W, k i
	F = m.G0
	d = F - 64
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = l1
	l = d + 8
	G = Fn9579(m, d+56, l)
	a = m.M
	if G != 0 {
		goto e
	}
	b = 0
f:
	if b != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 529570, 336, 322846)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 173, e, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = e
b:
	m.G0 = d + 64
	return k
g:
	if l3|l2 == 0 {
		goto c
	}
	f = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	O = Fn3768(m, b, l2, l3, c+8, c+12)
	a = m.M
	if O == f {
		j = f
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	n = P + 68569
	o = 146097
	q = base.I32_div_s(n<<2, o)
	r = -4
	Q = base.I32_div_s(q*o+3, r)
	s = Q + n
	t = 4000
	w = base.I32_div_s(s*t+t, i(1461001))
	R = base.I32_div_s(w*1461, r)
	x = s + R + 31
	y = x * 80
	z = base.I32_div_s(y, i(26917))
	A = q*100 + w + z
	if u(A+-14900) < 4294959196 {
		j = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = A + -6800
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	S = base.I32_div_s(g, i(3600))
	*I(p.Add(a, v(u(b))+8)) = S
	B = 1
	C = 2447
	D = base.I32_div_s(y, C)
	*I(p.Add(a, v(u(b))+16)) = D + z*-12 + B
	h = 60
	E = base.I32_div_s(g, h)
	T = base.I32_rem_s(E, h)
	*I(p.Add(a, v(u(b))+4)) = T
	U = base.I32_div_s(D*C, i(-80))
	*I(p.Add(a, v(u(b))+12)) = U + x
	*I(p.Add(a, u(b))) = g - E*h
	j = B
d:
	m.G0 = c + 16
	if j != 0 {
		goto c
	}
	k = 0
	goto b
e:
	b = l
	goto f
a:
	return 0
c:
	V = Fn1042(m, l0, b, -1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = V
	goto b
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, r, s, c, t, w, x, g, y, h, j, k, l, n i
	var d, e, z, A, B, C, D, E, F, G, f i
	_, _ = y, B
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = Fn4792(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn3455(m, s, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 4)))
	if x == 0 {
		goto d
	}
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
		goto c
	}
	y = Fn4787(m, b, g+-1)
	a = m.M
c:
	return 0
b:
	return f
a:
	return 0
d:
	h = 1
	if c == 0 {
		f = h
		goto b
	}
	if b != 0 {
		goto e
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn3734(m, C, 526937, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn3734(m, E, 526937, 65)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn3734(m, c, 526937, 66)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = h
	goto b
e:
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j < k {
		goto g
	}
	l = j
h:
	n = 0
	d = n
	e = n
i:
	if l == d {
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4)))
	if A != c {
		goto k
	}
	B = Fn4787(m, b, d)
	a = m.M
j:
	goto f
g:
	l = k
	goto h
k:
	d = d + 1
	e = e + 4
	goto i
}
func Fn1509(m *base.Module, l0 int32) {
	a := m.M
	var h, b, j, g, e, d, f, k, l, n, c, o, q, r, s, t i
	var w, x, y, z i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto d
	}
	g = -1
e:
	e = g
f:
	if e < 1 {
		goto g
	}
	d = e + -1
	f = 0
	if b == f {
		c = f
		goto b
	}
	if d < 0 {
		c = f
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if k <= d {
		c = 0
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+d<<2)), 0, 4)))
	c = n
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn3734(m, o, 526937, 181)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+4))
	Fn3734(m, r, 526937, 182)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn3734(m, c, 526937, 183)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d
	goto f
c:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = j
	goto e
g:
	Fn4778(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	Fn3734(m, x, 526937, 186)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3734(m, l0, 526937, 187)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto c
	}
a:
	return
}
func Fn1859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, j, k, l, c, n, o, q, r, s, d, t, w i
	var x, y, z, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	g = *I(p.Add(a, v(u(l1))+4))
	h = *I(p.Add(a, v(u(l1))+8))
	b = Fn1986(m, g, h)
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
	Fn2573(m, 527305, 615, 299298)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 524304, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = Fn1910(m, b, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = Fn1911(m, b, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	d = 1
	t = Fn1909(m, b, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	x = Fn3238(m, f, 408, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = d
		goto d
	}
b:
	Fn1987(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
d:
	return e
a:
	return 0
}
func Fn2061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, q, r, e, s, t, w, f, g, h, b, x, y, j, k i
	var l, c, z, A, n, B, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if d != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531602, 1027, 249751)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 786689, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return -1
d:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t != w {
		b = 0
		goto b
	}
	f = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		b = f
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 0 {
		b = f
		goto b
	}
	b = base.B2i32(g == h)
b:
	if b == 0 {
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if x != y {
		c = 0
		goto c
	}
	j = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k == 0 {
		c = j
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l == 0 {
		c = j
		goto c
	}
	c = base.B2i32(k == l)
c:
	if c != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 531602, 1031, 249751)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 16, 101, n, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return -1
	}
a:
	return 0
f:
	C = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
}
func Fn2071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, q, r, e, s, t, w, f, g, h, b, x, y, j, k i
	var l, c, z, A, n, B, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 88, 4)))
	if d != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531602, 966, 311940)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 786689, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
d:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t != w {
		b = 0
		goto b
	}
	f = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		b = f
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 0 {
		b = f
		goto b
	}
	b = base.B2i32(g == h)
b:
	if b == 0 {
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if x != y {
		c = 0
		goto c
	}
	j = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k == 0 {
		c = j
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l == 0 {
		c = j
		goto c
	}
	c = base.B2i32(k == l)
c:
	if c != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 531602, 970, 311940)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 16, 101, n, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
f:
	C = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
}
func Fn2432(m *base.Module) int32 {
	a := m.M
	var d, e, f, g, h, c, j, b, k, l, n, o, q i
	d = Fn4030(m, 17636756, 755)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17636760, 4)))
	if f != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531486, 33, 41939)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 524303, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
d:
	b = Fn3731(m, 116, 531486, 36)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	l = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(80), 4))), u(l))
	n = Fn3573(m, 10, b, b+88)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	return b
a:
	return 0
b:
	return 0
e:
	Fn3734(m, b, 531486, 45)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2483(m *base.Module, l0 int32) {
	a := m.M
	var k, b, e, f, g, l, h, j, c, d, n, o, q, r, s, t i
	var w i
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if e == 0 {
		goto b
	}
	f = 0
	g = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, l0, f, b+8, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	if h < g {
		goto c
	}
	j = h
d:
	c = j
	d = 0
e:
	if c == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+d)), 0, 4)))
	q = *I(p.Add(a, v(u(l0))+40))
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, 0, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn1060(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	c = c + -1
	d = d + 4
	goto e
b:
	m.G0 = b + 16
	return
a:
	return
c:
	j = g
	goto d
}
func Fn2520(m *base.Module, l0 int32) {
	a := m.M
	var k, b, e, f, g, l, h, j, c, d, n, o, q, r, s, t i
	var w i
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e == 0 {
		goto b
	}
	f = 0
	g = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, l0, f, b+8, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	if h < g {
		goto c
	}
	j = h
d:
	c = j
	d = 0
e:
	if c == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+d)), 0, 4)))
	q = *I(p.Add(a, v(u(l0))+36))
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, 0, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn3355(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	c = c + -1
	d = d + 4
	goto e
b:
	m.G0 = b + 16
	return
a:
	return
c:
	j = g
	goto d
}
func Fn2720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, l, c, n, g, h, o, q, j, k, r, s, b i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == d {
		b = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	if f == 0 {
		b = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	c = m.T0[f].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c < 1 {
		b = c
		goto a
	}
	g = Fn3819(m, l1, 293991)
	a = m.M
	if g == 0 {
		goto c
	}
	h = l0 + 88
	o = Fn3822(m, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = -1
d:
	b = 0
a:
	return b
b:
	return 0
c:
	j = Fn3819(m, l1, 294005)
	a = m.M
	if j == 0 {
		b = c
		goto a
	}
	k = l0 + 92
	r = Fn3822(m, j, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		b = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = -1
	goto d
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, e, a, f, g, d, h, j, k, l, n, o i
	_ = f
	c = 0
	e = m.G0
	a = e - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+24)) = l0
	f = Fn2753(m, a+24, c, l1, c, c, l4, l5, l6)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	d = *I(p.Add(b, v(u(a))+44))
	if d == 0 {
		goto b
	}
	Fn4391(m, d, 825, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = Fn2755(m, l0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn4391(m, j, 825, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+44))
	Fn2754(m, n)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, e, g, b, h, j, k, l, n, o, q, c i
	_ = j
	d = 1
	if l2 == 0 {
		c = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if f != 0 {
		goto d
	}
	e = Fn4780(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+68)) = e
	if e == 0 {
		goto c
	}
d:
	b = Fn3730(m, 12, 531098, 268)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l3
	*I(p.Add(a, u(b))) = l1
	*I(p.Add(a, v(u(b))+4)) = l2
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(i(1))))
	k = *I(p.Add(a, v(u(l0))+68))
	l = Fn4792(m, k, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	Fn2977(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn3734(m, b, 531098, 282)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
b:
	return c
a:
	return 0
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, h, j, k, f, l, n, o, c, q, r, s, t, d i
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e != 0 {
		goto c
	}
	d = -1
b:
	m.G0 = b + 16
	return d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+8))
	f = Fn3228(m, h, j, b+12, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 526690, 40, 321017)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 134, c, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = c
	goto b
d:
	r = *I(p.Add(a, v(u(b))+12))
	s = Fn3000(m, r, f, l1, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = s
		goto b
	}
a:
	return 0
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, l, B, C, n, b, D, E, o, c, F, G, H, J, K i
	var f, q, L, N, O, P, g, Q, d, r, R, s, S, h, t, w i
	var x, j, k, T, U, y, V, e i
	z = Fn3408(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		return 0
	}
	l = 1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if B != 0 {
		e = l
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if C == 0 {
		e = l
		goto b
	}
	n = 0
	b = Fn1416(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		e = n
		goto b
	}
	Fn1421(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	c = Fn1423(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		d = o
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, u(l0)))
	J = Fn1665(m, c, l1, G, H, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = o
		goto c
	}
	f = 1
	q = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if L != f {
		g = q
		goto d
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O != 1 {
		g = q
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = base.B2i32(P == 0)
d:
	if g != 0 {
		d = f
		goto c
	}
	Q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = Q | 4
	d = f
c:
	if b == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if r == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+36)) = r + -1
h:
	Fn1420(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = d
b:
	return e
a:
	return 0
e:
	goto h
g:
	R = *I(p.Add(a, v(u(b))+24))
	s = R + -1
	*I(p.Add(a, v(u(b))+24)) = s
	S = *I(p.Add(a, v(u(b))+20))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(S+s<<2)), 0, 4)))
	t = *I(p.Add(a, v(u(b))+32))
	if u(t) <= u(h) {
		goto f
	}
	w = *I(p.Add(a, v(u(b))+12))
	x = h - t
	*I(p.Add(a, v(u(b))+12)) = w + x
	j = x
	k = (w + -1) & 15
i:
	if j == 0 {
		goto f
	}
	if k != 0 {
		goto j
	}
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = U
	y = 15
k:
	j = j + 1
	k = y
	goto i
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = h
	goto e
j:
	y = k + -1
	goto k
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, h, j, k, l, n, o, e, q, r, s, t, g, w, b i
	var c i
	f = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		b = l2
		c = f
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	switch h + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 523578, 226, 77250)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 124, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = l2
	c = e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	return c
c:
	if g != 0 {
		goto f
	}
	b = l2
	c = 0
	goto b
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = Fn3838(m, d, r, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto c
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = Fn3840(m, d, j, l1, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		g = k
		goto c
	}
a:
	return 0
f:
	w = *I(p.Add(a, v(u(l0))+12))
	b = w
	c = f
	goto b
}
func Fn3834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, h, j, k, l, n, o, e, q, r, s, t, g, w, b i
	var c i
	f = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		b = l2
		c = f
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	switch h + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 523578, 261, 75813)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 124, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = l2
	c = e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	return c
c:
	if g != 0 {
		goto f
	}
	b = l2
	c = 0
	goto b
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = Fn3839(m, d, r, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto c
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = Fn3841(m, d, j, l1, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		g = k
		goto c
	}
a:
	return 0
f:
	w = *I(p.Add(a, v(u(l0))+12))
	b = w
	c = f
	goto b
}
func Fn4015(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, q, e, b, c, r, d, f, s, g, h, t, k, w i
	var x j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = Fn3502(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = Fn9536(m, q)
	a = m.M
	b = 0
c:
	c = b + 12
	if c == 132 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+b+8)), 0, 4)))
	if r != l0 {
		b = c
		goto c
	}
	d = e + c
	f = d + -8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = s + -1
	*I(p.Add(a, u(f))) = g
	if g != 0 {
		goto b
	}
	h = d + -12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, t, i(0), 8))), base.Ui64(j(1))))
	if x == 0 {
		goto d
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))) = k
	*I(p.Add(a, u(h))) = k
b:
	return
a:
	return
d:
	Fn3552(m, 763907, 530620, 364)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, j, k, f, l, n, o, c i
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 16
	d = -1
	if l1 == 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if 30 < u(e) {
		c = d
		goto a
	}
	if i(1)<<(uint(e)%32)&706998271 != 0 {
		c = d
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 9583456, 1))))
	*I(p.Add(a, v(u(b))+16)) = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = *I(p.Add(a, u(l1)))
	f = Fn1546(m, b+12, j, k, h|4096, 8192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f < 0 {
		c = f
		goto a
	}
	n = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = n
	o = *I(p.Add(a, v(u(b))+16))
	c = o
a:
	m.G0 = b + 32
	return c
b:
	return 0
}
func Fn4326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, l, n, o, c, q, f, r, s, g, h, j, t, w, d i
	var x, k i
	_ = n
	e = l1
b:
	b = Fn1286(m, e, 520)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	h = 108
	j = 730
d:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 522849, j, 65908)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 33, h, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = d
e:
	return k
c:
	n = Fn1277(m, b, 120, 0, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		goto f
	}
	h = 786691
	j = 735
	goto d
a:
	return 0
f:
	if c != 0 {
		goto g
	}
	f = 0
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == l2 {
		k = b
		goto e
	}
	if b != 0 {
		goto i
	}
	g = 0
j:
	e = g
	goto b
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = q
	goto h
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = s
	goto j
}
func Fn4473(m *base.Module) {
	a := m.M
	var e, l, f, n, g, o, h, c, q, r, s, t, w, j, d i
	e = Fn4025(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638464, 4))) = e
	f = 0
	if e == f {
		d = f
		goto b
	}
	n = 0
	g = Fn4025(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638468, 4))) = g
	h = 0
	if g == h {
		goto d
	}
	c = -160
e:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4))) = -1
	c = c + 40
	goto e
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, 0, 17638476, 4))) = d
	return
c:
	j = 1
	*B(p.Add(a, k[2])) = b(j)
	d = j
	goto b
d:
	Fn4029(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, k[3])) = r
	s = *I(p.Add(a, k[4]))
	Fn4029(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, k[4])) = w
	d = n
	goto b
	goto c
}
func Fn4769(m *base.Module, l0 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 6620516959819538809
	*J(p.Add(a, v(u(l0))+48)) = 2270897969802886507
	*J(p.Add(a, v(u(l0))+40)) = -7276294671716946913
	*J(p.Add(a, v(u(l0))+32)) = 5840696475078001361
	*J(p.Add(a, v(u(l0))+24)) = -6534734903238641935
	*J(p.Add(a, v(u(l0))+16)) = 4354685564936845355
	*J(p.Add(a, v(u(l0))+8)) = -4942790177534073029
	*J(p.Add(a, u(l0))) = 7640891576956012808
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 274877906944
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	return 1
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, k, d, l, n, h, b, o, g, q, j, c i
	e = 0
	f = Fn5051(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == 0 {
		c = e
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == 0 {
		c = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch l {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	b = Fn4780(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b == 0 {
		c = 0
		goto a
	}
	switch l1 + -1 {
	case 0:
		g = 1481
		goto d
	case 1:
		goto g
	default:
	}
h:
	j = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = b
	*I(p.Add(a, u(j))) = 1
	c = b
a:
	return c
b:
	return 0
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if h != 0 {
		c = h
		goto a
	}
	goto c
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if n == 0 {
		goto c
	}
	c = e
	goto a
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if q == g {
		goto i
	}
	*I(p.Add(a, v(u(b))+8)) = 0
i:
	*I(p.Add(a, v(u(b))+16)) = g
	goto h
g:
	g = 1482
	goto d
}
func Fn5154(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, j, d, k, f, g, l, n, o, q, r, s, t, e i
	h = m.G0
	b = h - 16
	m.G0 = b
	c = Fn5153(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	e = 0
b:
	m.G0 = b + 16
	return e
c:
	if l0 != 0 {
		goto d
	}
	d = 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	f = *I(p.Add(a, u(d)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if g == 0 {
		goto f
	}
	l = m.T0[g].(func(*base.Module) i)(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn1116(m, 0, b+12, f, l)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto b
	}
a:
	return 0
d:
	d = l0 + 8
	goto e
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, 0, b+12, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto b
}
func Fn5693(m *base.Module) int32 {
	b := m.M
	var a, d, e, c i
	a = Fn1291(m, 1049, 227222)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 1704
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = 1705
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 1706
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 1707
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))) = 1708
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 4))) = 1709
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 4))) = 1710
	c = a
c:
	return c
b:
	Fn1292(m, a)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		c = 0
		goto c
	}
a:
	return 0
}
func Fn5966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, f, j, k, l, n, d, o, q, r, b i
	g = m.G0
	c = g - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h == 0 {
		b = e
		goto a
	}
	f = Fn3819(m, l1, 293991)
	a = m.M
	if f == 0 {
		goto c
	}
	j = Fn3847(m, f, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn2573(m, 523201, 268, 132328)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 0
	Fn2574(m, 57, 103, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = d
a:
	m.G0 = c + 16
	return b
c:
	b = 1
	goto a
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if q != r {
		b = 0
		goto a
	}
	goto c
b:
	return 0
}
func Fn6421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1513, 430039)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2300, l5, l6, 2285, 2286)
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
	Fn2573(m, 520283, 1513, 430039)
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
func Fn6426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1514, 431626)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2301, l5, l6, 2285, 2286)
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
	Fn2573(m, 520283, 1514, 431626)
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
func Fn6431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1515, 430434)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2302, l5, l6, 2285, 2286)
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
	Fn2573(m, 520283, 1515, 430434)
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
func Fn6436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1516, 432021)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2303, l5, l6, 2285, 2286)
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
	Fn2573(m, 520283, 1516, 432021)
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
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1517, 430799)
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
	f = Fn6368(m, l0, l1, l2, 6, 757336, 2283, 2304, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1517, 430799)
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
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1518, 432386)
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
	f = Fn6368(m, l0, l1, l2, 6, 757336, 2283, 2305, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1518, 432386)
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
func Fn6451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1519, 429912)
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
	f = Fn6368(m, l0, l1, l2, 912, 757083, 2283, 2300, l5, l6, 2285, 2286)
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
	Fn2573(m, 520283, 1519, 429912)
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
func Fn6455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1520, 431499)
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
	f = Fn6368(m, l0, l1, l2, 912, 757083, 2283, 2301, l5, l6, 2285, 2286)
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
	Fn2573(m, 520283, 1520, 431499)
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
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1521, 430334)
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
	f = Fn6368(m, l0, l1, l2, 912, 757083, 2283, 2302, l5, l6, 2285, 2286)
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
	Fn2573(m, 520283, 1521, 430334)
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
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1522, 431921)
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
	f = Fn6368(m, l0, l1, l2, 912, 757083, 2283, 2303, l5, l6, 2285, 2286)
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
	Fn2573(m, 520283, 1522, 431921)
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
func Fn6467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1523, 430681)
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
	f = Fn6368(m, l0, l1, l2, 912, 757283, 2283, 2304, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1523, 430681)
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
func Fn6471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1524, 432268)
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
	f = Fn6368(m, l0, l1, l2, 912, 757283, 2283, 2305, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1524, 432268)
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
func Fn6475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1526, 429957)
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
	f = Fn6368(m, l0, l1, l2, 28, 757109, 2288, 2300, l5, l6, 2306, 2307)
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
	Fn2573(m, 520283, 1526, 429957)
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
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1527, 431544)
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
	f = Fn6368(m, l0, l1, l2, 28, 757109, 2288, 2301, l5, l6, 2306, 2307)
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
	Fn2573(m, 520283, 1527, 431544)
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
func Fn6485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1528, 430370)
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
	f = Fn6368(m, l0, l1, l2, 28, 757109, 2288, 2302, l5, l6, 2306, 2307)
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
	Fn2573(m, 520283, 1528, 430370)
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
func Fn6489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1529, 431957)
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
	f = Fn6368(m, l0, l1, l2, 28, 757109, 2288, 2303, l5, l6, 2306, 2307)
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
	Fn2573(m, 520283, 1529, 431957)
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
func Fn6493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1530, 430723)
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
	f = Fn6368(m, l0, l1, l2, 28, 757308, 2288, 2304, l5, l6, 2306, 2308)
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
	Fn2573(m, 520283, 1530, 430723)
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
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1531, 432310)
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
	f = Fn6368(m, l0, l1, l2, 28, 757308, 2288, 2305, l5, l6, 2306, 2308)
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
	Fn2573(m, 520283, 1531, 432310)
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
func Fn6502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1532, 429870)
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
	f = Fn6368(m, l0, l1, l2, 920, 757103, 2288, 2300, l5, l6, 2306, 2307)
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
	Fn2573(m, 520283, 1532, 429870)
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
func Fn6506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1533, 431457)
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
	f = Fn6368(m, l0, l1, l2, 920, 757103, 2288, 2301, l5, l6, 2306, 2307)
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
	Fn2573(m, 520283, 1533, 431457)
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
func Fn6510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1534, 430301)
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
	f = Fn6368(m, l0, l1, l2, 920, 757103, 2288, 2302, l5, l6, 2306, 2307)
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
	Fn2573(m, 520283, 1534, 430301)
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
func Fn6514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1535, 431888)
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
	f = Fn6368(m, l0, l1, l2, 920, 757103, 2288, 2303, l5, l6, 2306, 2307)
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
	Fn2573(m, 520283, 1535, 431888)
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
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1536, 430642)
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
	f = Fn6368(m, l0, l1, l2, 920, 757302, 2288, 2304, l5, l6, 2306, 2308)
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
	Fn2573(m, 520283, 1536, 430642)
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
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, b, k i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1537, 432229)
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
	f = Fn6368(m, l0, l1, l2, 920, 757302, 2288, 2305, l5, l6, 2306, 2308)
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
	Fn2573(m, 520283, 1537, 432229)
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
func Fn6970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, f, d, j, r, e, s, k, t, w, g, x, l, y, n i
	var o, h, z, A, b i
	c = 1
	if l1 == 0 {
		b = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q == 0 {
		b = c
		goto b
	}
	f = 0
	if l1 == f {
		e = f
		goto c
	}
	d = l1
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j == 0 {
		e = f
		goto c
	}
	r = Fn9471(m, 366773, j)
	a = m.M
	if r != 0 {
		goto f
	}
	e = d
c:
	if e == 0 {
		b = c
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if s != 0 {
		h = -1
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	if k != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 528754, 388, 362237)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 129, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = g
d:
	z = Fn3848(m, e, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		b = c
		goto b
	}
	b = 0
b:
	return b
f:
	d = d + 20
	goto e
g:
	l = Fn2821(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	if n < l {
		goto h
	}
	o = n
i:
	h = o
	goto d
a:
	return 0
h:
	o = l
	goto i
}
func Fn6977(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, j, e, f, k, l, n, o, q, r, s, t i
	var w, x i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn6976(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto d
	}
	d = Fn3068(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if d == 0 {
		goto b
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto e
	}
	f = Fn3068(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	if f == 0 {
		goto b
	}
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = Fn5724(m, l, n, b+12, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = Fn5724(m, r, s, b+20, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	Fn6978(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, j, k, d, c, l, n, o, q, e i
	f = 0
	g = m.G0
	b = g - 64
	m.G0 = b
	base.MemoryFill(m, b+16, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = Fn2730(m, h, l1, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		e = f
		goto b
	}
	d = 16
	*I(p.Add(a, v(u(b))+12)) = d
	c = b + d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = 356095
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn2742(m, l, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		e = f
		goto b
	}
	q = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	e = 1
b:
	m.G0 = b + 64
	return e
a:
	return 0
}
func Fn7653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, j, k, l, n, o, q, r, s, t, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e&32 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528226, 1192, 26442)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 239, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	j = *I(p.Add(a, v(u(l0))+12))
	if j != 32768 {
		goto d
	}
	k = Fn7654(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = b
		goto b
	}
	n = Fn7650(m, l0, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = b
		goto b
	}
	q = Fn7655(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
d:
	s = Fn7656(m, l0, l1, l2, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
}
func Fn7809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var f, g, h, j, b, c, a, e, n, k, o, l i
	f = l0 + 384
	g = l0 + 256
	h = l0 + 32
	j = l0 + 128
	b = l1
	c = l2
	a = l3
	for {
		if u(a) < 1073741824 {
			break
		}
		e = 1073741824
		n = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 80, 1))))
		k = 1
		Fn3655(m, c, b, e, j, h, g, f, i(u(n)>>(uint(k)%32))&k)
		d = m.M
		b = b + e
		c = c + e
		a = a + -1073741824
		continue
		break
	}
	if a == 0 {
	} else {
		o = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 80, 1))))
		l = 1
		Fn3655(m, c, b, a, j, h, g, f, i(u(o)>>(uint(l)%32))&l)
		d = m.M
	}
	return 1
}
func Fn8019(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s i
	var t j
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	c = l0 + 12
	Fn8039(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	if f&1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = *I(p.Add(a, v(u(l0))+8))
	h = Fn8010(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
b:
	Fn8020(m, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, v(u(l0))+84)) = q | 5
	Fn8006(m, l0+36)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn8040(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return
d:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8040(m, c)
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
}
func Fn8760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, j, k, l, c, d, r, s, n, o, q, t i
	var w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if f != 0 {
		goto b
	}
	b = 5
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = b + g
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(h) <= u(j) {
		n = e
		o = g
		goto d
	}
	k = j << 1
	l = h + 992
	if u(l) < u(k) {
		goto e
	}
	c = l
f:
	*I(p.Add(a, v(u(l1))+8)) = c
	d = Fn9061(m, e, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = d
	if d == 0 {
		goto g
	}
	s = *I(p.Add(a, v(u(l1))+4))
	n = d
	o = s
d:
	if b == 0 {
		goto h
	}
	if f != 0 {
		goto i
	}
	q = 383293
j:
	base.MemoryCopy(m, n+o, q, b)
h:
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = t + b
	return
g:
	Fn9185(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = 4
	goto c
e:
	c = k
	goto f
a:
	return
i:
	q = 369366
	goto j
}
func Fn9325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn9326(m, l0, 0, l1, l2, l3, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn9390(m *base.Module, l0 int32, l1 int32) int32 {
	var C u
	a := m.M
	var l, n, D, E, F, G, f, d, o, H, q, r, s, c, t, J i
	var w, K, x, g, L, h, N, O, P, y, j, k, Q, R, S, T i
	var e, z, V, A i
	l = l0
	n = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4))), base.Ui32(n), base.Ui32(i(1073741823))))
	if D == n {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if E&-1073741825 != f {
		goto f
	}
b:
	g = l & 255
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if g == L {
		goto c
	}
	h = *I(p.Add(a, v(u(l1))+20))
	N = *I(p.Add(a, v(u(l1))+16))
	if h == N {
		goto c
	}
	*I(p.Add(a, v(u(l1))+20)) = h + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(l)
	y = g
g:
	j = l1 + 72
h:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Q = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(k), base.Ui32(Q)))
	if k != R {
		goto h
	}
	if k&1073741824 == 0 {
		goto d
	}
	S = 0
	T = m.G0
	e = T - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(S)
	z = 1
i:
	V = Fn9158(m, j, e+15)
	a = m.M
	if V != 0 {
		goto a
	}
	A = z + -1
	if A == 0 {
		goto a
	}
	z = A
	goto i
f:
	d = l1 + 72
	o = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(o), base.Ui32(f)))
	if H == o {
		goto e
	}
	q = 0
	r = f | 1073741824
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(q), base.Ui32(r)))
	if s == q {
		goto e
	}
	c = s
j:
	if c&1073741824 == 0 {
		goto k
	}
	w = c
l:
	Fn9503(m, d, 0, w, 1)
	a = m.M
m:
	K = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(K), base.Ui32(r)))
	if x != 0 {
		c = x
		goto j
	}
e:
	goto b
k:
	t = c | 1073741824
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(t)))
	if J != c {
		goto m
	}
	w = t
	goto l
c:
	O = Fn9388(m, l1, g)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		y = O
		goto g
	}
	return 0
d:
	return y
a:
	m.G0 = e + 16
	goto d
	goto a
}
func Fn9416(m *base.Module, l0 int32, l1 int32) int32 {
	var C u
	a := m.M
	var l, n, D, E, F, G, f, d, o, H, q, r, s, c, t, J i
	var w, K, x, g, L, h, N, O, P, y, j, k, Q, R, S, T i
	var e, z, V, A i
	l = l0
	n = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4))), base.Ui32(n), base.Ui32(i(1073741823))))
	if D == n {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if E&-1073741825 != f {
		goto f
	}
b:
	g = l & 255
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if g == L {
		goto c
	}
	h = *I(p.Add(a, v(u(l1))+20))
	N = *I(p.Add(a, v(u(l1))+16))
	if h == N {
		goto c
	}
	*I(p.Add(a, v(u(l1))+20)) = h + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(l)
	y = g
g:
	j = l1 + 72
h:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Q = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(k), base.Ui32(Q)))
	if k != R {
		goto h
	}
	if k&1073741824 == 0 {
		goto d
	}
	S = 0
	T = m.G0
	e = T - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(S)
	z = 1
i:
	V = Fn9158(m, j, e+15)
	a = m.M
	if V != 0 {
		goto a
	}
	A = z + -1
	if A == 0 {
		goto a
	}
	z = A
	goto i
f:
	d = l1 + 72
	o = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(o), base.Ui32(f)))
	if H == o {
		goto e
	}
	q = 0
	r = f | 1073741824
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(q), base.Ui32(r)))
	if s == q {
		goto e
	}
	c = s
j:
	if c&1073741824 == 0 {
		goto k
	}
	w = c
l:
	Fn9503(m, d, 0, w, 1)
	a = m.M
m:
	K = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(K), base.Ui32(r)))
	if x != 0 {
		c = x
		goto j
	}
e:
	goto b
k:
	t = c | 1073741824
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(t)))
	if J != c {
		goto m
	}
	w = t
	goto l
c:
	O = Fn9388(m, l1, g)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		y = O
		goto g
	}
	return 0
d:
	return y
a:
	m.G0 = e + 16
	goto d
	goto a
}
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var j, b, a, c, k, e, g, l, n, o, f, h, q, r, s i
	_, _, _ = k, n, r
	j = m.G0
	b = j - 256
	m.G0 = b
	if l2 <= l3 {
		goto a
	}
	if l4&73728 != 0 {
		goto a
	}
	a = l2 - l3
	c = 256
	k = base.B2i32(u(a) < u(c))
	if u(a) < u(c) {
		goto c
	}
	e = c
d:
	if e == 0 {
		goto e
	}
	base.MemoryFill(m, b, l1, e)
e:
	if u(a) < u(c) {
		h = a
		goto f
	}
	g = a
g:
	l = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if l&32 != 0 {
		goto h
	}
	n = Fn9404(m, b, 256, l0)
	d = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
h:
	f = g + -256
	if 255 < u(f) {
		g = f
		goto g
	}
	h = f
f:
	q = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q&32 != 0 {
		goto a
	}
	r = Fn9404(m, b, h, l0)
	d = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = b + 256
	return
c:
	e = a
	goto d
b:
	return
}
func Fn9515(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var q, r, c, g, s, h, j, t, w, x, e, y, k, d, l, z i
	var A, C, D, n, E, F, G, o i
	_, _, _ = A, D, F
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r == 0 {
		goto a
	}
	c = l0 + 12
c:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(g), base.Ui32(g|-2147483648)))
	if g != s {
		goto c
	}
	h = l0 + 8
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(j), base.Ui32(j+1)))
	if j != t {
		goto d
	}
	w = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(w)
	y = Fn9159(m, h, e+15)
	a = m.M
	if y != 0 {
	}
e:
	m.G0 = e + 16
	k = *I(p.Add(a, u(c)))
	if k&2147483647 == 0 {
		goto a
	}
	d = k
f:
	l = -100
g:
	z = *I(p.Add(a, u(c)))
	if z != d {
		goto b
	}
	A = base.AtomicFence(m)
	C = *I(p.Add(a, u(c)))
	if C != d {
		goto b
	}
	D = base.AtomicFence(m)
	n = l + 2
	if n != 0 {
		l = n
		goto g
	}
	E = *I(p.Add(a, u(c)))
	if E != d {
		goto b
	}
h:
	F = Fn9367(m, c, 0, d, -1)
	a = m.M
	G = *I(p.Add(a, u(c)))
	if G == d {
		goto h
	}
b:
	o = *I(p.Add(a, u(c)))
	if o&2147483647 != 0 {
		d = o
		goto f
	}
a:
	return 0
	goto e
}
func Fn10039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, ai, c, aj, ak, s, al, R, am, an, ao, ap, k, t, aq, w i
	var ar, as, at, S, T, U, l, n, V, W, F, au, f, av, x, d i
	var G, H, aw, g, ax, y, K, e, L, h, X, ay, N, j, Y, az i
	var z, O, aA, Z, aa, o, ab, q, ac, A, C, D, r, aB, ad, ae i
	var aC, P, af, aD, ag, ah, E i
	Q = 0
	ai = m.G0
	c = ai - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = Q
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(Q)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 152, 4)))
	s = m.T0[ak].(func(*base.Module, i, i) i)(m, l1, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	R = -1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if am != 0 {
		E = R
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if an != 0 {
		E = R
		goto a
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 1))))
	if ao != ap {
		E = 1
		goto a
	}
	k = 8
	t = l0 + k
	aq = *I(p.Add(a, v(u(s))+4))
	w = 9
	ar = base.I32_div_s(aq+k, w)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	at = base.I32_div_s(as+k, w)
	S = *I(p.Add(a, u(s)))
	T = base.I32_div_s(S+k, w)
	U = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	V = *I(p.Add(a, u(t)))
	W = base.I32_div_s(V+k, w)
	F = n + W<<(uint(U)%32)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if au != 0 {
		d = n
		G = W
		goto h
	}
	if V < 1 {
		x = n
		goto c
	}
	f = n + 4
i:
	if u(F) <= u(f) {
		x = f
		goto c
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if av == 0 {
		f = f + 4
		goto i
	}
	x = f
c:
	d = x
	G = (F - x) >> 2
h:
	H = l + T<<(uint(U)%32)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aw != 0 {
		K = T
		e = l
		goto j
	}
	if S < 1 {
		y = l
		goto d
	}
	g = l + 4
k:
	if u(H) <= u(g) {
		y = g
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ax == 0 {
		g = g + 4
		goto k
	}
	y = g
d:
	K = (H - y) >> 2
	e = y
j:
	if K <= G {
		goto l
	}
	P = 1
e:
	af = P
m:
	aD = i(*B(p.Add(a, v(u(t))+12)))
	if aD == af {
		goto n
	}
	ag = -1
o:
	ah = ag
p:
	E = base.B2i32(ah != 0)
a:
	m.G0 = c + 64
	return E
g:
	return 0
l:
	if K != G {
		goto f
	}
	L = at<<2 + -4
q:
	h = F + L
	X = base.B2i32(u(h) < u(d))
	if u(h) < u(d) {
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ay == 0 {
		L = L + -4
		goto q
	}
r:
	N = ar<<2 + -4
s:
	j = H + N
	Y = base.B2i32(u(j) < u(e))
	if u(j) < u(e) {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if az == 0 {
		N = N + -4
		goto s
	}
t:
	if u(d) <= u(h) {
		goto u
	}
	A = d
	C = e
	D = X
	r = Y
b:
	if D != 0 {
		goto v
	}
	if r != 0 {
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ad = A
	ae = aB
w:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	P = base.B2i32(aC < ae)
	goto e
f:
	af = 0
	goto m
v:
	if r != 0 {
		goto x
	}
	P = 1
	goto e
u:
	if u(j) < u(e) {
		A = d
		C = e
		D = X
		r = Y
		goto b
	}
	z = d
	O = e
y:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aA != Z {
		ad = z
		ae = Z
		goto w
	}
	aa = 4
	o = O + aa
	ab = base.B2i32(u(j) < u(o))
	q = z + aa
	ac = base.B2i32(u(h) < u(q))
	if u(h) < u(q) {
		A = q
		C = o
		D = ac
		r = ab
		goto b
	}
	if u(o) <= u(j) {
		z = q
		O = o
		goto y
	}
	A = q
	C = o
	D = ac
	r = ab
	goto b
x:
	ah = 0
	goto p
n:
	ag = 1
	goto o
}
func Fn10055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, q, e, b, r, f, g, h, s, t, w, c, x, k, l i
	var n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == d {
		goto a
	}
	if u(l1) <= u(d) {
		goto c
	}
	o = Fn10591(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if l1 == e {
		goto a
	}
	b = e
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != r {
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
	s = Fn10591(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+8))
	c = w
e:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	x = *I(p.Add(a, v(u(l0))+4))
	k = x + c<<4
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = n
h:
	l = *I(p.Add(a, v(u(l0))+8))
	if l1 != l {
		b = l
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
func Fn10157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, g, b, c, n, o, q, r, s, t, w, d, e, f, x i
	var y, z, A, h, B, C, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1708, 4)))
	if g == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if c == -2 {
		goto a
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	if u(t) < 4 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = l0 + 164
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f != 0 {
		goto d
	}
	return 0
c:
	return j
a:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	j = C
	goto c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1708, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if h < c {
		d = e
		goto b
	}
	if w < h {
		d = e
		goto b
	}
	j = f
	goto c
}
func Fn10592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, e, f, r, s, c, j, t, g, h, k, l, n i
	var w d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(o) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 3
	if u(q-e) < u(f) {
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
	r = Fn52150(m, b, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto c
	}
	return 0
d:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+4))
	g = t
	h = c
	k = j
f:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = w
	l = 8
	n = k + -1
	if n != 0 {
		g = g + l
		h = h + l
		k = n
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn10765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, j, d, k, l, n, o, q, r i
	_ = f
	e = m.G0
	b = e - 16
	m.G0 = b
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	if c != 31 {
		goto b
	}
	f = Fn28761(m, l1, 99090, 5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	Fn10668(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	n = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = n
	o = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, d, j, h, 1441858, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, v(u(l1))+4)) = o
		goto c
	}
a:
	return
}
func Fn10782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, j, d, k, l, n, o, q, r i
	_ = f
	e = m.G0
	b = e - 16
	m.G0 = b
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	if c != 31 {
		goto b
	}
	f = Fn28761(m, l1, 412659, 6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	Fn10668(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	n = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = n
	o = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, d, j, h, 1441886, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, v(u(l1))+4)) = o
		goto c
	}
a:
	return
}
func Fn11087(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, q, r, s, t, d, e, h, k, w, x, y, l, n i
	var o, z, A, C i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if f == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+144))
		g = *I(p.Add(a, v(u(l0))+24))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
		t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+(r-s))), 0, 2))))
		d = i(*B(p.Add(a, v(u(l0))+148)))
		e = -1
		h = i(j(e<<(uint(f)%32)) ^ j(e))
		k = i(u(t)>>(uint(d)%32)) & h
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		x = i(j(k<<(uint(d)%32)) | j(w&i(j(h<<(uint(d)%32))^j(e))))
		*B(p.Add(a, u(c))) = b(x)
		y = *I(p.Add(a, v(u(l0))+152))
		l = i(*B(p.Add(a, v(u(l0))+148)))
		n = y + l
		if u(n) < 9 {
		} else {
			o = *I(p.Add(a, v(u(l0))+144))
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
			A = i(-1)<<(uint(n+-8)%32)&z | i(u(k&255)>>(uint(8-l)%32))
			*B(p.Add(a, v(u(o))+1)) = b(A)
		}
	}
	Fn11088(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		return
	}
	return
}
func Fn11555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, d, n, o, q, r, e, f, g, s, t, w, h, x i
	var y, z, A, j i
	_ = z
	k = m.G0
	c = k - 48
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 232, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, d, c+4, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = 0
	g = q | base.B2i32(e == f)
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		j = f
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w+e<<2+-4)), 0, 4)))
	x = Fn9478(m, h)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+44))
	z = Fn28755(m, l1, h, x, 16044116, y, c+44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = l1
b:
	m.G0 = c + 48
	return j
a:
	return 0
}
func Fn12057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, b, r, s, t, w i
	var x j
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	switch c + -7 {
	case 0, 3, 5:
		goto b
	default:
	case 4:
		goto c
	case 6:
		goto d
	}
	t = Fn13072(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
d:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	x = m.T0[n].(func(*base.Module, i) j)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if q != 1 {
		goto e
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
c:
	h = Fn13070(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return h
b:
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 752, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
e:
	r = Fn27284(m, x, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
}
func Fn12160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 2
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn12242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn12251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn12253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn12255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn12257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn12264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn12344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, d i
	var x, y, z, A, B, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 2 {
		b = c
		goto a
	}
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 672, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 8 {
		b = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if (o^q)&-3 != 0 {
		b = c
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+164))
	s = *I(p.Add(a, v(u(l1))+164))
	if r != s {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if t != w {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+160))
	x = *I(p.Add(a, v(u(l1))+160))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 80, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, d, x, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		b = 1
		goto a
	}
c:
	b = 0
a:
	return b
b:
	return 0
}
func Fn12361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, l, n, e, o, q, r, s, c, t, w, x, f, y i
	var g, z, h, A, C, D i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 168, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+98)) = b(l)
	e = *I(p.Add(a, v(u(l0))+172))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 208, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+104)) = b(r)
	c = *I(p.Add(a, v(u(l0))+172))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	*I(p.Add(a, v(u(l0))+80)) = t
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 308, 4)))
	f = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = f
	g = 1
	*B(p.Add(a, v(u(l0))+105)) = b(g)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if z&4096 != 0 {
		goto b
	}
	h = 3
c:
	*I(p.Add(a, v(u(l0))+52)) = h
	A = *I(p.Add(a, v(u(l0))+172))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 100, 1))))
	D = i(u(C)>>5) & 1
	*B(p.Add(a, v(u(l0))+107)) = b(D)
	return 0
a:
	return 0
b:
	h = g
	goto c
}
func Fn12396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, k, A, e, c, C, d, l, D, n, E, o, f, g i
	var h, q, r, s, t, w, j, x, F i
	y = m.G0
	b = y - 16
	m.G0 = b
	Fn12401(m, b+4, l0, l1, l2, l3)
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
func Fn13029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	_, _ = b, q
	if l3&512 == 0 {
		goto c
	}
	b = Fn28764(m, l2, 1016608, 1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	return
c:
	if l4 == 0 {
		goto d
	}
	d = Fn9478(m, l4)
	a = m.M
	Fn26873(m, l1, l2, l4, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 6 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 196, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = Fn28764(m, l2, 1494757, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 220, 4)))
	m.T0[t].(func(*base.Module, i, i, i, i))(m, l0, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
}
func Fn13069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, c, h, j, k, l, n, e, o, q, f i
	d = 0
	g = m.G0
	c = g - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(d)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 152, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if n != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = e
	f = e
c:
	m.G0 = c + 64
	return f
a:
	return 0
b:
	o = Fn27281(m, k, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto c
}
func Fn13074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g, h, j, k, l, n, o, e i
	d = 0
	f = m.G0
	c = f - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(d)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 152, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if l != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	e = 1
c:
	m.G0 = c + 64
	return e
a:
	return 0
b:
	n = Fn27287(m, j, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto c
}
func Fn13136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, k, l, f, n, g, o, h, q, r, s, t, w, j i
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
	q = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = q
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 76, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, c, l1, l0+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	j = t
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
func Fn13398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, o, C, D, E, F, G, H, K, L, q, r, c, d, e, N i
	var k, s, t, w, O, P, f i
	var g, x, Q, y, h, l, R, n, z, S j
	_ = O
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if A != 0 {
		goto d
	}
	o = 0
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 672, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		f = o
		goto a
	}
	G = i(*B(p.Add(a, v(u(l0))+106)))
	if G&1 == 0 {
		goto c
	}
	f = o
a:
	return f
c:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	K = i(*B(p.Add(a, v(u(l0))+107)))
	if K != 1 {
		goto e
	}
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(L)
	h = g
f:
	if base.B2i32(h == 0) == 0 {
		goto g
	}
	c = 1
h:
	*I(p.Add(a, v(u(l1))+4)) = 0
	d = *I(p.Add(a, v(u(l1))+8))
	if c < d {
		goto i
	}
	e = d
j:
	*I(p.Add(a, u(l1))) = e * 9
	if d == 0 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	n = h
	k = e<<2 + N + -4
	s = e
l:
	z = base.I64_div_u_s(n, j(1000000000))
	S = z*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = u(S)
	t = s + -1
	if t != 0 {
		n = z
		k = k + -4
		s = t
		goto l
	}
k:
	if d < c {
		goto m
	}
	w = 0
n:
	O = Fn28811(m, l1, 30, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	f = l1
	goto a
d:
	H = i(*B(p.Add(a, v(u(l0))+106)))
	if H != 0 {
		f = 0
		goto a
	}
	goto c
b:
	return 0
e:
	x = 63
	Q = j(v(g) >> (uint(x) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(Q)
	y = g >> (uint(x) % 64)
	h = g ^ y - y
	goto f
g:
	q = 0
	l = h
o:
	r = q + 1
	R = base.I64_div_u_s(l, j(1000000000))
	if 999999999 < v(l) {
		q = r
		l = R
		goto o
	}
	c = r
	goto h
i:
	e = c
	goto j
m:
	w = 2
	goto n
}
func Fn13806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, g, h, j, k, l, n, o, q, r, c, s, d, e, t i
	var w, x, y i
	_ = t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if b == 0 {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if f&g != 0 {
		goto a
	}
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[x].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 136, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 6 {
		goto e
	}
	c = 0
	Fn52178(m, 1138, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if h != 1 {
		goto f
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	if j == 0 {
		goto c
	}
	goto a
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))))
	if l != 1 {
		goto c
	}
	goto a
e:
	d = 1
	e = 0
	t = Fn10626(m, l2, d, 1265, d, e, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
b:
	return
}
func Fn13848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, q, f, g, r, h, s, j, k, t, l, n, o i
	if l1 == 0 {
		o = l0
	} else {
		c = l0
		d = l1
		for {
			e = c + 104
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if q != 1 {
			} else {
				f = 0
				*I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4))) = f
				*B(p.Add(a, u(e))) = b(f)
				g = c + 88
				r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				Fn9058(m, r)
				a = m.M
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
			}
			h = c + 84
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
			if s != 1 {
			} else {
				j = 0
				*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = j
				*B(p.Add(a, u(h))) = b(j)
				k = c + 68
				t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				Fn9058(m, t)
				a = m.M
				*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 0
			}
			l = c + 120
			n = d + -1
			if n != 0 {
				c = l
				d = n
				continue
			}
			break
			break
		}
		o = l
	}
	return o
}
func Fn14709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o d
	var q, r, s, t, f, w, g, x, y, h, z, j, k, c, e, l i
	var A, n i
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
	if base.F64_eq(o, d(0)) != 0 {
		n = 137
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(r != 0))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 544, 4)))
	f = m.T0[t].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		c = f
		e = 2
		goto b
	}
	g = 0
	x = i(*B(p.Add(a, v(u(l0))+464)))
	if x != 1 {
		c = g
		e = g
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+8))
	h = Fn28181(m, l2, y, 64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	*B(p.Add(a, v(u(l0))+464)) = b(j)
	if h != 0 {
		goto d
	}
	k = j
e:
	c = h
	e = k
b:
	l = *I(p.Add(a, v(u(l0))+8))
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))) = b(A)
	*B(p.Add(a, v(u(l))+1689)) = b(e)
	n = c
c:
	return n
a:
	return 0
d:
	k = 2
	goto e
}
func Fn14770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, b, e, l, n, f, g, c, h, o, q, r, s, t, j i
	_, _ = l, s
	d = 0
	k = m.G0
	b = k - 272
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 268, 4))) = d
	*I(p.Add(a, v(u(b))+264)) = 8482
	e = 8
	l = Fn26360(m, l0, b+264, 1, e, b+e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+260))
	if f == 0 {
		goto b
	}
	g = f
	c = b + 8
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 196, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, h, l0, o, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = g + -1
	if j != 0 {
		g = j
		c = c + 4
		goto c
	}
b:
	m.G0 = b + 272
	return
a:
	return
}
func Fn14776(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, b, e d
	var h, f, g j
	var k, l, n i
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	if base.F64_ne(c, d(-1)) != 0 {
		e = c
		goto a
	}
	h = *J(p.Add(a, v(u(l0))+48))
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	f = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f < 1 {
		goto c
	}
	g = f
d:
	b = base.F64_div(base.F64_convert_i64_u(h), base.F64_convert_i64_u(g))
	if base.F64_lt(b, d(0.2)) == 0 {
		goto e
	}
	return d(1)
a:
	return e
e:
	if base.F64_gt(b, d(1)) == 0 {
		goto f
	}
	return d(0)
b:
	return d(0)
c:
	g = 104857600
	goto d
f:
	e = base.F64_add(base.F64_div(base.F64_add(b, d(-0.2)), d(-0.8)), d(1))
	goto a
}
func Fn14968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 26843546 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = l1 * 160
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
func Fn15139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, w, c, x, ai, k, aj, l, ak, O, al, d, am, P, Q, y i
	var z, R, T, A, C, U, D, E, F, V, W, f, e, n, X, G i
	var Y, Z, aa, ab, J, o, ac, g, K, q, L, ad, ae, N, af, r i
	var s, an, t, ag, ah, ao i
	_ = ak
	if l2 == 0 {
		ah = l0
		goto f
	}
	j = l2
	w = 0
	c = l0
g:
	if j&1 == 0 {
		t = c
		goto c
	}
	x = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	k = ai + w
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(k+11)), 0, 1))))
	ak = base.B2i32(l < x)
	if l < x {
		goto h
	}
	O = l
i:
	if u(l1+-1) <= u(c-l0+O) {
		t = c
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l < x {
		goto j
	}
	d = k
k:
	if (d^c)&3 == 0 {
		goto l
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = c
	K = d
	q = am
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	if q&255 != 0 {
		goto m
	}
	s = g
e:
	an = 8236
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(an)
	t = s + 2
c:
	ag = 1
	if u(ag) < u(j) {
		j = i(u(j) >> (uint(ag) % 32))
		w = w + 12
		c = t
		goto g
	}
	ah = t + -2
f:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(ao)
	return
h:
	O = aj
	goto i
j:
	d = al
	goto k
b:
	s = r
	goto e
l:
	if d&3 == 0 {
		f = c
		e = d
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(P)
	if P != 0 {
		goto n
	}
	s = c
	goto e
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = -2139062144
	if (16843008-n|n)&X != X {
		g = f
		K = e
		q = n
		goto d
	}
	G = f
	Y = e
	Z = n
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = Z
	aa = 4
	ab = G + aa
	J = Y + aa
	o = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ac = -2139062144
	if (16843008-o|o)&ac == ac {
		G = ab
		Y = J
		Z = o
		goto o
	}
	g = ab
	K = J
	q = o
	goto d
n:
	Q = 1
	y = c + Q
	z = d + Q
	if z&3 == 0 {
		f = y
		e = z
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(R)
	if R == 0 {
		r = y
		goto b
	}
	T = 2
	A = c + T
	C = d + T
	if C&3 == 0 {
		f = A
		e = C
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(U)
	if U == 0 {
		r = A
		goto b
	}
	D = 3
	E = c + D
	F = d + D
	if F&D == 0 {
		f = E
		e = F
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(V)
	if V == 0 {
		r = E
		goto b
	}
	W = 4
	f = c + W
	e = d + W
	goto a
m:
	L = K + 1
	ad = g
p:
	ae = 1
	N = ad + ae
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(af)
	if af != 0 {
		L = L + ae
		ad = N
		goto p
	}
	r = N
	goto b
}
func Fn15244(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, f, j, l, n, d, o, q, r, s, t, e i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if h != 0 {
		e = 1
		goto a
	}
	c = 1
	f = 0
	j = Fn15060(m, l0, 4, 9968156, f, f, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if j == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+v(k[5])))
	d = Fn9646(m, b+4, 9968156)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 827, 1))))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
c:
	e = i(u(q&2) >> 1)
a:
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn15316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, j, J, K, k, l, c, n, o, q, r, L, N, s, t i
	var d, w, O, x, y, z, P, Q, A, C, e, R, S, T, D, E i
	var F, G, U, V, H, I, f, W, b i
	g = 24
	h = l1 + g
	j = l0 + g
	J = Fn15126(m, h, j)
	a = m.M
	if 0 <= base.I32_extend8_s(J) {
		goto g
	}
	c = 255
c:
	n = 0
	o = 24
	q = l2 + o
	r = l1 + o
	L = Fn15126(m, q, r)
	a = m.M
	if n <= base.I32_extend8_s(L) {
		goto h
	}
	d = 255
d:
	w = base.I32_extend8_s(d)
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	if -1 < w {
		b = n
		goto a
	}
	Fn15315(m, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	x = 24
	y = l1 + x
	z = l0 + x
	P = Fn15126(m, y, z)
	a = m.M
	if 0 <= base.I32_extend8_s(P) {
		goto j
	}
	e = 255
e:
	if -1 < base.I32_extend8_s(e) {
		b = 1
		goto a
	}
	Fn15315(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	return 1
g:
	K = Fn15126(m, j, h)
	a = m.M
	if !(0 <= base.I32_extend8_s(K)) {
		c = 1
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	c = base.B2i32(u(l) < u(k)) - base.B2i32(u(k) < u(l))
	goto c
h:
	N = Fn15126(m, r, q)
	a = m.M
	if !(0 <= base.I32_extend8_s(N)) {
		d = 1
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	d = base.B2i32(u(t) < u(s)) - base.B2i32(u(s) < u(t))
	goto d
a:
	return b
i:
	if -1 < w {
		goto k
	}
	Fn15315(m, l0, l2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return 1
	}
b:
	return 0
j:
	Q = Fn15126(m, z, y)
	a = m.M
	if !(0 <= base.I32_extend8_s(Q)) {
		e = 1
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	e = base.B2i32(u(C) < u(A)) - base.B2i32(u(A) < u(C))
	goto e
k:
	Fn15315(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	D = 1
	E = 24
	F = l2 + E
	G = l1 + E
	U = Fn15126(m, F, G)
	a = m.M
	if 0 <= base.I32_extend8_s(U) {
		goto l
	}
	f = 255
f:
	if -1 < base.I32_extend8_s(f) {
		b = D
		goto a
	}
	Fn15315(m, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	b = D
	goto a
l:
	V = Fn15126(m, G, F)
	a = m.M
	if !(0 <= base.I32_extend8_s(V)) {
		f = 1
		goto f
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))))
	I = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	f = base.B2i32(u(I) < u(H)) - base.B2i32(u(H) < u(I))
	goto f
}
func Fn15751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, t, e, N, b, l, O, P, f, n, Q, R, S, g, o, T i
	var U, V, w, q, x, W, X, c, y, h, z, A, C, D, Y, d i
	var E, Z, r, F, j, G, aa, k, H, K, ab, ac, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	if l1 == 0 {
		*I(p.Add(a, v(u(l0))+4)) = 0
		return
	}
	L = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = L
	t = l0 + 8
	e = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	l = Fn52295(m, l1, 10, e, 255, b+12)
	a = m.M
	if l == e {
		c = e
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if O != 46 {
		c = e
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = P << 24
	f = 0
	n = Fn52295(m, l+1, 10, f, 255, b+8)
	a = m.M
	if n == f {
		c = f
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if Q != 46 {
		c = f
		goto a
	}
	R = *I(p.Add(a, v(u(b))+12))
	S = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+12)) = R + S<<16
	g = 0
	o = Fn52295(m, n+1, 10, g, 255, b+8)
	a = m.M
	if o == g {
		c = g
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if T != 46 {
		c = g
		goto a
	}
	U = *I(p.Add(a, v(u(b))+12))
	V = *I(p.Add(a, v(u(b))+8))
	w = 8
	*I(p.Add(a, v(u(b))+12)) = U + V<<(uint(w)%32)
	q = 0
	x = Fn52295(m, o+1, 10, q, 255, b+w)
	a = m.M
	if x == q {
		c = q
		goto a
	}
	W = *I(p.Add(a, v(u(b))+8))
	X = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = W + X
	c = x
a:
	m.G0 = b + 16
	if c == 0 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if y == 47 {
		goto e
	}
	if y == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 4294967295
		return
	}
c:
	return
e:
	h = 1
	z = c + h
	A = 12
	C = l0 + A
	D = 0
	Y = m.G0
	d = Y - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = D
	E = Fn15750(m, z, d+A)
	a = m.M
	if E == D {
		j = h
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if Z != 0 {
		j = h
		goto b
	}
	r = *I(p.Add(a, v(u(d))+12))
	F = -1
	if r+F|r != F {
		j = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = r
	j = 0
b:
	m.G0 = d + 16
	if j == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
		return
	}
	G = 0
	aa = m.G0
	k = aa - 16
	m.G0 = k
	H = 1
	K = Fn52295(m, z, 10, G, 32, k+12)
	a = m.M
	if K == G {
		s = H
		goto d
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ab != 0 {
		s = H
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = i(-1) << (uint(32-ac) % 32)
	s = 0
d:
	m.G0 = k + 16
	if s == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 1
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 0
	goto c
}
func Fn15791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var h, a, d, k, l, e, n, o, q, r, s, t, w, f, x, y i
	var g i
	var z j
	_, _ = t, x
	h = m.G0
	a = h - 16
	m.G0 = a
	d = 1
	k = i(*B(p.Add(c, base.MemoryEA(m, 0, 17822428, 1))))
	if k != d {
		g = d
		goto c
	}
	l = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(l)
	e = 1
	*I(p.Add(c, v(u(a))+8)) = e
	*I(p.Add(c, v(u(a))+4)) = l0
	n = Fn15792(m, a+4, 0)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		f = e
		goto d
	}
	q = Fn15790(m, l1, l2, 1)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = base.B2i32(q != 0)
d:
	x = Fn15793(m, a+4)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = f
c:
	m.G0 = a + 16
	return g
a:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	t = Fn15793(m, a+4)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn15799(m *base.Module) {
	a := m.M
	var l, d, n, o, e, c, f, b, g, q, r, s, h, j, t, w i
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17822312, 4)))
	if d == l {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if -1 < n {
		} else {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, d, 208)
		a = m.M
	}
	e = 0
	*I(p.Add(a, k[6])) = e
	c = *I(p.Add(a, k[7]))
	if c == e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if f == 0 {
		} else {
			b = f
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
				if -1 < q {
				} else {
					r = *I(p.Add(a, v(u(b))+8))
					s = *I(p.Add(a, v(u(b))+16))
					Fn9018(m, r, s&2147483647)
					a = m.M
				}
				Fn9058(m, b)
				a = m.M
				if g != 0 {
					b = g
					continue
				}
				break
				break
			}
		}
		h = *I(p.Add(a, u(c)))
		j = 0
		*I(p.Add(a, u(c))) = j
		if h == j {
		} else {
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, c, 44)
		a = m.M
	}
	t = 0
	*I(p.Add(a, k[7])) = t
	Fn15801(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return
	}
	return
}
func Fn15849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var D, h, E, F, G, H, n, o, J, j, g, K, k, q, r, a i
	var L, s, c, e, N, d, t, w, x, y, l, z, O, A, B, P i
	var f, Q, R, C i
	_, _ = G, K
	D = m.G0
	h = D - 16
	m.G0 = h
	E = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(b, v(u(l0))+4))
	G = Fn15829(m, l0, l2)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		return 0
	}
	n = 8
	o = h + n
	J = *I(p.Add(b, v(u(l0))+8))
	j = l0 + n
	g = *I(p.Add(b, v(u(l0))+4))
	K = base.B2i32(g < 0)
	if g < 0 {
		k = J
	} else {
		k = j
	}
	if F < 0 {
		q = E
	} else {
		q = j
	}
	r = l1 - q
	a = k + r
	L = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g < 0 {
		s = L
	} else {
		s = g
	}
	c = k + s*60
	e = c + -60
	N = m.G0
	d = N - 64
	m.G0 = d
	if a == e {
		f = c
	} else {
		if e != c {
			t = a + 60
			if t != e {
				if c+0 != c {
					P = Fn15934(m, a, e, c)
					b = m.M
					f = P
				} else {
					l = c + -60
					base.MemoryCopy(m, d+4, l, i(60))
					z = l - a
					O = base.I32_div_s(z, i(-60))
					A = c + O*60
					if l == a {
					} else {
						B = z + -3
						if B == 0 {
						} else {
							base.MemoryCopy(m, A, a, B)
						}
					}
					base.MemoryCopy(m, a, d+4, i(57))
					f = A
				}
			} else {
				base.MemoryCopy(m, d+4, a, i(60))
				w = c - e
				x = w + -3
				if x == 0 {
				} else {
					base.MemoryCopy(m, a, t, x)
				}
				y = a + w
				base.MemoryCopy(m, y, d+4, i(57))
				f = y
			}
		} else {
			f = a
		}
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4))) = c
	*I(p.Add(b, u(o))) = f
	m.G0 = d + 64
	Q = *I(p.Add(b, v(u(l0))+4))
	R = *I(p.Add(b, v(u(l0))+8))
	m.G0 = h + 16
	if Q < 0 {
		C = R
	} else {
		C = j
	}
	return C + r
}
func Fn15872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var B, h, C, D, E, F, q, r, G, j, g, H, k, s, t, a i
	var J, w, c, e, K, d, x, l, y, n, o, L, z, N, f, O i
	var P, A i
	_, _ = E, H
	B = m.G0
	h = B - 16
	m.G0 = h
	C = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(b, v(u(l0))+4))
	E = Fn15833(m, l0, l2)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		return 0
	}
	q = 8
	r = h + q
	G = *I(p.Add(b, v(u(l0))+8))
	j = l0 + q
	g = *I(p.Add(b, v(u(l0))+4))
	H = base.B2i32(g < 0)
	if g < 0 {
		k = G
	} else {
		k = j
	}
	if D < 0 {
		s = C
	} else {
		s = j
	}
	t = l1 - s
	a = k + t
	J = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g < 0 {
		w = J
	} else {
		w = g
	}
	c = k + w*36
	e = c + -36
	K = m.G0
	d = K - 48
	m.G0 = d
	if a == e {
		f = c
	} else {
		if e != c {
			x = a + 36
			if x != e {
				if c+0 != c {
					N = Fn15937(m, a, e, c)
					b = m.M
					f = N
				} else {
					n = c + -36
					base.MemoryCopy(m, d+12, n, i(36))
					o = n - a
					L = base.I32_div_s(o, i(-36))
					z = c + L*36
					if n == a {
					} else {
						if o == 0 {
						} else {
							base.MemoryCopy(m, z, a, o)
						}
					}
					base.MemoryCopy(m, a, d+12, i(36))
					f = z
				}
			} else {
				base.MemoryCopy(m, d+12, a, i(36))
				l = c - e
				if l == 0 {
				} else {
					base.MemoryCopy(m, a, x, l)
				}
				y = a + l
				base.MemoryCopy(m, y, d+12, i(36))
				f = y
			}
		} else {
			f = a
		}
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4))) = c
	*I(p.Add(b, u(r))) = f
	m.G0 = d + 48
	O = *I(p.Add(b, v(u(l0))+4))
	P = *I(p.Add(b, v(u(l0))+8))
	m.G0 = h + 16
	if O < 0 {
		A = P
	} else {
		A = j
	}
	return A + t
}
func Fn16603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, j, f, k, l, n, o, q, c, g, r, d, s, t i
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	if e != (j-f)<<7 {
		c = e
		g = f
		goto b
	}
	k = Fn9012(m, 4096)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	Fn16588(m, l0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+12))
	c = q
	g = o
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(c)>>7)&33554428)), 0, 4)))
	d = r + c&511<<3
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	*I(p.Add(a, v(u(l0))+12)) = c + 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = t
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn17282(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, e, x, j, f, k, g, y, z, A, l, B, n, c i
	var d, o, q, r, C, h, s i
	_ = w
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	w = base.B2i32(b < 0)
	if b < 0 {
		e = t
	} else {
		e = b
	}
	if e == 0 {
		n = b
	} else {
		x = *I(p.Add(a, v(u(l0))+8))
		if b < 0 {
			j = x
		} else {
			j = l0 + 8
		}
		f = j
		k = e << 2
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 31, 1))))
			if -1 < y {
			} else {
				z = *I(p.Add(a, v(u(g))+20))
				A = *I(p.Add(a, v(u(g))+28))
				Fn9018(m, z, A&2147483647)
				a = m.M
			}
			l = k + -4
			if l != 0 {
				f = f + 4
				k = l
				continue
			}
			break
			break
		}
		B = *I(p.Add(a, v(u(l0))+4))
		n = B
	}
	if n < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
	} else {
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	c = l0 + 40
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
	} else {
		o = d + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		r = 0
		*I(p.Add(a, u(d))) = r
		C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = C - o
		if q == r {
		} else {
			h = q
			for {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				Fn9058(m, h)
				a = m.M
				if s != 0 {
					h = s
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn17620(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var k, d, l, n, b, o, e, f, g i
	var c j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = *I(p.Add(a, v(u(l0))+44))
	if 23 < k-d {
		b = d
		goto a
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+44))
	b = n
a:
	*I(p.Add(a, v(u(l0))+44)) = b + 24
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	*J(p.Add(a, u(b))) = l1
	o = 150
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(o)
	if l1 < c {
		goto c
	}
	if v(l1) < 4294967296 {
		goto d
	}
	e = 406
e:
	if v(l1) < 2147483648 {
		goto f
	}
	f = e
g:
	g = f
h:
	*H(p.Add(a, v(u(b))+22)) = h(g)
i:
	return 1
b:
	return 0
c:
	if v(l1) < 18446744071562067968 {
		goto i
	}
	g = 182
	goto h
d:
	e = 470
	goto e
f:
	f = 502
	goto g
}
func Fn17725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, k, e, l, n, o, q, f, r, g, s, t, w, b i
	var c, x, y, z j
	h = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	d = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = Fn17730(m, l0, l1, d, k+d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		x = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = h
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if o == 0 {
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			Fn9058(m, q)
			a = m.M
		}
		f = *I(p.Add(a, v(u(l0))+4))
		if f == 0 {
		} else {
			Fn9018(m, f, 1)
			a = m.M
		}
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(x)
			m.ExcPending = 1
		}
		return
	}
	r = *I(p.Add(a, v(u(l2))+8))
	g = r + 1
	if g == 0 {
	} else {
		s = *I(p.Add(a, u(l2)))
		base.MemoryCopy(m, e, s, g)
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	b = t + w*24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = z
	return
}
func Fn17826(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, c, h, e, j, k, l, n, o, f, q, r, s i
	d = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(d)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))))
	if h != 1 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+12))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, e, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+14)) = b(l)
	Fn17851(m, l0+20, c+14)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	f = l0 + 20
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 90, 1))))
	if q != 1 {
		goto d
	}
	*B(p.Add(a, v(u(c))+13)) = b(d)
	Fn17851(m, f, c+13)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
d:
	Fn17852(m, f, c+15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, c, h, f, k, l, n, o, q, r, s, d, t, w, x i
	var y, z j
	_, _ = h, r
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038384
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	e = l0 + 8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	if c == 17640232 {
		goto b
	}
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
b:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = y
	f = *I(p.Add(a, v(u(l1))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, f, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(n)
		return l0
	}
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	r = Fn8423(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10037968
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn17872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, c, h, e, j, k, l, n, o, f, q, r, s i
	d = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(d)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))))
	if h != 1 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+12))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, e, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+14)) = b(l)
	Fn17851(m, l0+32, c+14)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	f = l0 + 32
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 90, 1))))
	if q != 1 {
		goto d
	}
	*B(p.Add(a, v(u(c))+13)) = b(d)
	Fn17851(m, f, c+13)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
d:
	Fn17852(m, f, c+15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17915(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w, x, y, z, A, B, C, D, E i
	switch l0 + -1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	default:
	}
	D = Fn17934(m)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
n:
	B = Fn17933(m)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B
m:
	z = Fn17932(m)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
l:
	x = Fn17931(m)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
k:
	v = Fn17930(m)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return v
j:
	t = Fn17929(m)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return t
i:
	r = Fn17928(m)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
h:
	o = Fn17927(m)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
g:
	l = Fn17926(m)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
f:
	j = Fn17925(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
e:
	g = Fn17924(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
d:
	e = Fn17923(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
c:
	c = Fn17922(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return c
b:
	a = Fn17921(m)
	b = m.ExcPending
	if b == 0 {
		return a
	}
a:
	return 0
}
func Fn18146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn18156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn18159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 2
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn18245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, f, j, k, l, n, d, o, q, r, s, e i
	c = 1
	g = Fn12006(m, l0, l1, c, 2, c, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = c
		goto b
	}
	f = 1
	j = Fn12006(m, l0, l1, 0, -1, f, 15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	l = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, 88, 15060140, 4)))
	d = n << 4
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto d
	}
	o = 15
	*B(p.Add(a, v(u(l0))+98)) = b(o)
c:
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(s)
	e = 0
b:
	return e
a:
	return 0
d:
	if !(16777215 < u(d)) {
		q = 250
		*B(p.Add(a, v(u(l0))+98)) = b(q)
		goto c
	}
	r = 251
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	goto c
}
func Fn18285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn18299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, d, w, x, h, j, k, f, g, y, l, z i
	var A, C, n, o, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		e = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = w | 32
	x = *I(p.Add(a, v(u(d))+76))
	if x == c {
		e = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(d))+64))
	if j == k {
		e = c
		goto a
	}
	f = j
	g = h
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 2
	z = y | l
	*B(p.Add(a, v(u(g))+488)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	C = A | l
	*B(p.Add(a, v(u(f))+56)) = b(C)
	n = *I(p.Add(a, v(u(f))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		f = o
		g = n
		goto c
	}
	e = c
a:
	return e
b:
	return 0
}
func Fn18578(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, o, b, q, c, r, f, d, g, s, h, j, t, w, x i
	var y, k, z, l, A i
	_ = q
	n = m.G0
	e = l0 + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = *I(p.Add(a, v(u(l0))+8))
	q = base.B2i32(b < 0)
	if b < 0 {
		goto a
	}
	c = b
b:
	if c == 0 {
		l = b
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+12))
	if b < 0 {
		goto d
	}
	f = e
e:
	d = f
	g = c << 2
f:
	s = *I(p.Add(a, u(l0)))
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	Fn23896(m, s, h, t, w, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	k = g + -4
	if k != 0 {
		d = d + 4
		g = k
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+8))
	l = z
c:
	if -1 < l {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, A)
	a = m.M
h:
	return l0
a:
	c = o
	goto b
d:
	f = r
	goto e
g:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	return 0
}
func Fn18710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, h, l, o, n, e, c, f, q, G, r, H, s, t, k, g i
	var w, x, d, K, y, L, z, N, O, P, A, Q, R, C, D i
	var S, E j
	F = m.G0
	h = F - 16
	m.G0 = h
	l = l1 + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto c
	}
	k = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		C = w
		D = 0
		goto d
	}
	x = 1
	d = Fn18759(m, l1, x, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	y = l3 + 8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = L
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = S
	E = 0
	*J(p.Add(a, u(l3))) = E
	z = 0
	*I(p.Add(a, u(y))) = z
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = E
	*I(p.Add(a, v(u(d))+8)) = O
	*I(p.Add(a, u(g))) = d
	P = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if A == z {
		goto f
	}
	*I(p.Add(a, u(l1))) = A
f:
	Q = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, Q, d)
	a = m.M
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = R + 1
	C = d
	D = x
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(D)
	*I(p.Add(a, u(l0))) = C
	m.G0 = h + 16
	return
c:
	e = l
	f = o
	n = e
	c = f
b:
	q = c + 16
	G = Fn15126(m, l2, q)
	a = m.M
	if -1 < base.I32_extend8_s(G) {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r != 0 {
		e = c
		f = r
		n = e
		c = f
		goto b
	}
	k = c
	g = c
	goto a
h:
	k = c
	g = s
	goto a
g:
	H = Fn15126(m, q, l2)
	a = m.M
	if -1 < base.I32_extend8_s(H) {
		k = c
		g = n
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if t != 0 {
		e = s
		f = t
		n = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn18713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, h, l, o, n, e, c, f, q, G, r, H, s, t, k, g i
	var w, x, d, K, y, L, z, N, O, P, A, Q, R, C, D i
	var S, E j
	F = m.G0
	h = F - 16
	m.G0 = h
	l = l1 + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto c
	}
	k = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		C = w
		D = 0
		goto d
	}
	x = 1
	d = Fn18759(m, l1, x, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	y = l3 + 8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = L
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = S
	E = 0
	*J(p.Add(a, u(l3))) = E
	z = 0
	*I(p.Add(a, u(y))) = z
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = E
	*I(p.Add(a, v(u(d))+8)) = O
	*I(p.Add(a, u(g))) = d
	P = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if A == z {
		goto f
	}
	*I(p.Add(a, u(l1))) = A
f:
	Q = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, Q, d)
	a = m.M
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = R + 1
	C = d
	D = x
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(D)
	*I(p.Add(a, u(l0))) = C
	m.G0 = h + 16
	return
c:
	e = l
	f = o
	n = e
	c = f
b:
	q = c + 16
	G = Fn15126(m, l2, q)
	a = m.M
	if -1 < base.I32_extend8_s(G) {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r != 0 {
		e = c
		f = r
		n = e
		c = f
		goto b
	}
	k = c
	g = c
	goto a
h:
	k = c
	g = s
	goto a
g:
	H = Fn15126(m, q, l2)
	a = m.M
	if -1 < base.I32_extend8_s(H) {
		k = c
		g = n
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if t != 0 {
		e = s
		f = t
		n = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn18750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, d, A, C, o, k, q, l, f, c, g, r, D, s, E, t i
	var w, j, h, e, x, F, G, y, H, K, L, N, n, O, P, Q i
	var R i
	z = m.G0
	d = z - 16
	m.G0 = d
	Fn18795(m, d+4, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	o = C + 16
	k = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto f
	}
	j = k
	h = k
a:
	*I(p.Add(a, u(d))) = j
	e = *I(p.Add(a, v(u(d))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if x != 0 {
		goto g
	}
	F = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = F
	*I(p.Add(a, u(h))) = e
	G = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if y == 0 {
		goto h
	}
	*I(p.Add(a, u(l1))) = y
h:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, e)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(L)
	N = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, u(l0))) = N
c:
	m.G0 = d + 16
	return
e:
	return
f:
	f = k
	g = q
	l = f
	c = g
d:
	r = c + 16
	D = Fn15126(m, o, r)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s != 0 {
		f = c
		g = s
		l = f
		c = g
		goto d
	}
	j = c
	h = c
	goto a
j:
	j = c
	h = t
	goto a
i:
	E = Fn15126(m, r, o)
	a = m.M
	if -1 < base.I32_extend8_s(E) {
		j = c
		h = l
		goto a
	}
	t = c + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if w != 0 {
		f = t
		g = w
		l = f
		c = g
		goto d
	}
	goto j
g:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(n)
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, v(u(d))+4)) = n
	if e == n {
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if O != 1 {
		goto k
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < P {
		goto b
	}
	Q = *I(p.Add(a, v(u(e))+16))
	R = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, Q, R&2147483647)
	a = m.M
b:
	Fn9058(m, e)
	a = m.M
l:
	goto c
k:
	if e == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn18802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18815(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18831(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18845(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18859(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18874(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18889(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 134217728 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = l1 << 5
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
func Fn18921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 134217728 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = l1 << 5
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
func Fn18923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 134217728 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = l1 << 5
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
func Fn18926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 67108864 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = l1 << 6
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
func Fn18931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 53687092 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = l1 * 80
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
func Fn18932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18945(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18961(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18975(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn18989(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn18990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn19004(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn19005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, k, e, l, n, o, d, q, r, s, f, g i
	_ = q
	h = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(k-e) < 88 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 88
	d = e
c:
	if d != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	l = Fn52150(m, l0, 88)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
d:
	q = Fn19019(m, d, l0, l1, l2, l3, l4, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		goto f
	}
	f = d
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn19078(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, o, g j
	var a, h, e, q, k, r, d, l, n i
	f = 0
	a = Fn12990(m, l0)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = f
	h = 1
	*I(p.Add(c, v(u(a))+136)) = h
	*B(p.Add(c, v(u(a))+132)) = b(h)
	e = 0
	*I(p.Add(c, v(u(a))+128)) = e
	*I(p.Add(c, v(u(a))+112)) = e
	q = 8
	*B(p.Add(c, v(u(a))+98)) = b(q)
	*I(p.Add(c, u(a))) = 9918340
	*B(p.Add(c, v(u(a))+104)) = b(e)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = f
	o = j(*U(p.Add(c, base.MemoryEA(m, 88, 15078284, 4))))
	g = o * 21
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		k = -1
	} else {
		k = base.I32_wrap_i64(g)
	}
	*I(p.Add(c, v(u(a))+80)) = k
	r = 8
	*B(p.Add(c, v(u(a))+98)) = b(r)
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 1))) = b(d)
	*B(p.Add(c, v(u(a))+104)) = b(d)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 172, 4))) = d
	l = 1
	*I(p.Add(c, v(u(a))+80)) = l
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 176, 1))) = b(l)
	n = 14814388
	*I(p.Add(c, v(u(a))+164)) = n
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 196, 4))) = d
	*I(p.Add(c, u(a))) = 9761284
	*I(p.Add(c, v(u(a))+188)) = n
	*I(p.Add(c, v(u(a))+184)) = d
	*I(p.Add(c, v(u(a))+168)) = a + 164
	*I(p.Add(c, v(u(a))+192)) = a + 188
	return a
}
func Fn19445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, t, g, k, w, l j
	var x, n, d, y, z, e, A, o, q, f, C, r i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	x = 12
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(y)
	z = 256
	*H(p.Add(a, v(u(l0))+96)) = h(z)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		o = e
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	q = 1
	*I(p.Add(a, v(u(l0))+136)) = q
	*B(p.Add(a, v(u(l0))+132)) = b(q)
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
	w = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	l = w * 21
	if base.I32_wrap_i64(j(v(l)>>32)) != 0 {
		r = -1
	} else {
		r = base.I32_wrap_i64(l)
	}
	*I(p.Add(a, v(u(l0))+80)) = r
	return l0
}
func Fn19477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, n, o, c, q, r, s, d i
	var f j
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if 1 < u(k-l) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	e = 0
	Fn52178(m, 1582, e, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 32
	return d
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, o, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		d = c
		goto b
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	r = Fn11999(m, c, b+16, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10066336
		d = c
		goto b
	}
a:
	return 0
}
func Fn19688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn9693(m, 168, x, 9685386)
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
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = 0
	*I(p.Add(a, u(c))) = 10199784
	h = e
	goto c
b:
	return 0
d:
	n = -1
	goto e
}
func Fn20149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, h, k, l, n, o, q, r, s, t, w, d, e i
	var x j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if u(f) < 5 {
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	x = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l1))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	if q != 0 {
		goto d
	}
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto e
	}
d:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(d)
	e = d
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(e)
	return
a:
	e = 1
	goto f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	goto a
c:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = base.I32_wrap_i64(x)
	goto a
}
func Fn20294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, k, e, t, l, w, g, x, n, y, o, z, f, A i
	var d, q, r j
	c = Fn9798(m, 168)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		e = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
		t = 12
		*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
		l = 15060140
		*I(p.Add(a, v(u(c))+44)) = l
		*B(p.Add(a, v(u(c))+40)) = b(e)
		*I(p.Add(a, v(u(c))+36)) = e
		*I(p.Add(a, v(u(c))+32)) = l
		*I(p.Add(a, v(u(c))+28)) = e
		*J(p.Add(a, v(u(c))+20)) = d
		*I(p.Add(a, u(c))) = 9948048
		w = 243
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(w)
		*H(p.Add(a, v(u(c))+96)) = h(e)
		*J(p.Add(a, v(u(c))+88)) = 4294967295
		*J(p.Add(a, v(u(c))+80)) = d
		g = 1
		*B(p.Add(a, v(u(c))+76)) = b(g)
		*J(p.Add(a, v(u(c))+68)) = d
		*B(p.Add(a, v(u(c))+64)) = b(g)
		*J(p.Add(a, v(u(c))+56)) = d
		x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
		if x&4096 != 0 {
			n = g
		} else {
			n = 3
		}
		*I(p.Add(a, v(u(c))+52)) = n
		q = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = q
		y = m.G1
		o = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
		*I(p.Add(a, v(u(c))+20)) = z
		*I(p.Add(a, v(u(o))+8)) = c
		r = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = r
		f = 1
		*I(p.Add(a, v(u(c))+136)) = f
		*B(p.Add(a, v(u(c))+132)) = b(f)
		*I(p.Add(a, v(u(c))+128)) = f
		*I(p.Add(a, v(u(c))+112)) = 0
		*I(p.Add(a, v(u(c))+120)) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = f
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*I(p.Add(a, u(c))) = 9854052
		*I(p.Add(a, v(u(c))+116)) = c + 120
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
		*B(p.Add(a, v(u(c))+111)) = b(A)
	}
	return c
}
func Fn20302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, k, e, t, l, w, g, x, n, y, o, z, f, A i
	var d, q, r j
	c = Fn9798(m, 168)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		e = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
		t = 12
		*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
		l = 15060140
		*I(p.Add(a, v(u(c))+44)) = l
		*B(p.Add(a, v(u(c))+40)) = b(e)
		*I(p.Add(a, v(u(c))+36)) = e
		*I(p.Add(a, v(u(c))+32)) = l
		*I(p.Add(a, v(u(c))+28)) = e
		*J(p.Add(a, v(u(c))+20)) = d
		*I(p.Add(a, u(c))) = 9948048
		w = 243
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(w)
		*H(p.Add(a, v(u(c))+96)) = h(e)
		*J(p.Add(a, v(u(c))+88)) = 4294967295
		*J(p.Add(a, v(u(c))+80)) = d
		g = 1
		*B(p.Add(a, v(u(c))+76)) = b(g)
		*J(p.Add(a, v(u(c))+68)) = d
		*B(p.Add(a, v(u(c))+64)) = b(g)
		*J(p.Add(a, v(u(c))+56)) = d
		x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
		if x&4096 != 0 {
			n = g
		} else {
			n = 3
		}
		*I(p.Add(a, v(u(c))+52)) = n
		q = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = q
		y = m.G1
		o = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
		*I(p.Add(a, v(u(c))+20)) = z
		*I(p.Add(a, v(u(o))+8)) = c
		r = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = r
		f = 1
		*I(p.Add(a, v(u(c))+136)) = f
		*B(p.Add(a, v(u(c))+132)) = b(f)
		*I(p.Add(a, v(u(c))+128)) = f
		*I(p.Add(a, v(u(c))+112)) = 0
		*I(p.Add(a, v(u(c))+120)) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = f
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*I(p.Add(a, u(c))) = 9853252
		*I(p.Add(a, v(u(c))+116)) = c + 120
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
		*B(p.Add(a, v(u(c))+111)) = b(A)
	}
	return c
}
func Fn20547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, n, aa, ab, ac, ad, E, F, ae, o, h, af, q, G, H, b i
	var ag, J, c, d, K, ah, r, L, s, t, N, ai, w, O, j, P i
	var Q, R, x, k, y, S, T, e, aj, f, z, U, A, ak, V, W i
	var B, l, C, al, D, am, X, g, an, ao, Y i
	_, _ = ac, af
	Z = m.G0
	n = Z - 16
	m.G0 = n
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = Fn20559(m, l0, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	E = 8
	F = n + E
	ae = *I(p.Add(a, v(u(l0))+8))
	o = l0 + E
	h = *I(p.Add(a, v(u(l0))+4))
	af = base.B2i32(h < 0)
	if h < 0 {
		goto d
	}
	q = o
e:
	if ab < 0 {
		goto f
	}
	G = o
g:
	H = l1 - G
	b = q + H
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h < 0 {
		goto h
	}
	J = h
i:
	c = q + J<<2
	d = c + -4
	if b == d {
		g = c
		goto a
	}
	if d != c {
		goto j
	}
	g = b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = c
	*I(p.Add(a, u(F))) = g
	an = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, v(u(l0))+8))
	m.G0 = n + 16
	if an < 0 {
		goto k
	}
	Y = o
l:
	return Y + H
c:
	return 0
d:
	q = ae
	goto e
f:
	G = aa
	goto g
h:
	J = ag
	goto i
j:
	K = b + 4
	if K != d {
		goto m
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = c - d
	if r == 0 {
		goto n
	}
	base.MemoryCopy(m, b, K, r)
n:
	L = b + r
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ah
	g = L
	goto a
m:
	if c+0 != c {
		goto o
	}
	s = c + -4
	t = s - b
	N = c - t
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if s == b {
		goto b
	}
	if t == 0 {
		goto b
	}
	base.MemoryCopy(m, N, b, t)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = ai
	g = N
	goto a
o:
	w = d - b
	O = 2
	j = w >> (uint(O) % 32)
	P = c - d
	Q = P >> (uint(O) % 32)
	if j == Q {
		goto p
	}
	x = j
	y = Q
	R = x
	k = y
q:
	S = base.I32_rem_s(R, k)
	if S != 0 {
		x = k
		y = S
		R = x
		k = y
		goto q
	}
	T = b + k<<2
r:
	e = T + -4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = e + w
	A = e
	f = z
	U = A
s:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = ak
	V = 2
	W = (c - f) >> (uint(V) % 32)
	if j < W {
		goto t
	}
	B = b + (j-W)<<(uint(V)%32)
u:
	if B != e {
		z = B
		A = f
		f = z
		U = A
		goto s
	}
	*I(p.Add(a, u(f))) = aj
	if e != b {
		T = e
		goto r
	}
	g = b + P
	goto a
p:
	l = 0
v:
	C = b + l
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = d + l
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(C))) = am
	*I(p.Add(a, u(D))) = al
	if C+4 == d {
		goto w
	}
	X = 4
	if D+X != c {
		l = l + X
		goto v
	}
w:
	g = d
	goto a
t:
	B = f + w
	goto u
k:
	Y = ao
	goto l
}
func Fn20553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, n, aa, ab, ac, ad, E, F, ae, o, h, af, q, G, H, b i
	var ag, J, c, d, K, ah, r, L, s, t, N, ai, w, O, j, P i
	var Q, R, x, k, y, S, T, e, aj, f, z, U, A, ak, V, W i
	var B, l, C, al, D, am, X, g, an, ao, Y i
	_, _ = ac, af
	Z = m.G0
	n = Z - 16
	m.G0 = n
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = Fn20537(m, l0, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	E = 8
	F = n + E
	ae = *I(p.Add(a, v(u(l0))+8))
	o = l0 + E
	h = *I(p.Add(a, v(u(l0))+4))
	af = base.B2i32(h < 0)
	if h < 0 {
		goto d
	}
	q = o
e:
	if ab < 0 {
		goto f
	}
	G = o
g:
	H = l1 - G
	b = q + H
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h < 0 {
		goto h
	}
	J = h
i:
	c = q + J<<2
	d = c + -4
	if b == d {
		g = c
		goto a
	}
	if d != c {
		goto j
	}
	g = b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = c
	*I(p.Add(a, u(F))) = g
	an = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, v(u(l0))+8))
	m.G0 = n + 16
	if an < 0 {
		goto k
	}
	Y = o
l:
	return Y + H
c:
	return 0
d:
	q = ae
	goto e
f:
	G = aa
	goto g
h:
	J = ag
	goto i
j:
	K = b + 4
	if K != d {
		goto m
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = c - d
	if r == 0 {
		goto n
	}
	base.MemoryCopy(m, b, K, r)
n:
	L = b + r
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ah
	g = L
	goto a
m:
	if c+0 != c {
		goto o
	}
	s = c + -4
	t = s - b
	N = c - t
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if s == b {
		goto b
	}
	if t == 0 {
		goto b
	}
	base.MemoryCopy(m, N, b, t)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = ai
	g = N
	goto a
o:
	w = d - b
	O = 2
	j = w >> (uint(O) % 32)
	P = c - d
	Q = P >> (uint(O) % 32)
	if j == Q {
		goto p
	}
	x = j
	y = Q
	R = x
	k = y
q:
	S = base.I32_rem_s(R, k)
	if S != 0 {
		x = k
		y = S
		R = x
		k = y
		goto q
	}
	T = b + k<<2
r:
	e = T + -4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = e + w
	A = e
	f = z
	U = A
s:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = ak
	V = 2
	W = (c - f) >> (uint(V) % 32)
	if j < W {
		goto t
	}
	B = b + (j-W)<<(uint(V)%32)
u:
	if B != e {
		z = B
		A = f
		f = z
		U = A
		goto s
	}
	*I(p.Add(a, u(f))) = aj
	if e != b {
		T = e
		goto r
	}
	g = b + P
	goto a
p:
	l = 0
v:
	C = b + l
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = d + l
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(C))) = am
	*I(p.Add(a, u(D))) = al
	if C+4 == d {
		goto w
	}
	X = 4
	if D+X != c {
		l = l + X
		goto v
	}
w:
	g = d
	goto a
t:
	B = f + w
	goto u
k:
	Y = ao
	goto l
}
func Fn20583(m *base.Module, l0 int32) {
	a := m.M
	var r, c, s, h, f, t, j, k, d, g, w, x, y, z, b, e i
	var l, A, B, n, C, o, q i
	_, _ = s, B
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	s = base.B2i32(c < 0)
	if c < 0 {
		goto a
	}
	h = c
b:
	if h == 0 {
		q = c
		goto c
	}
	f = l0 + 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < 0 {
		goto d
	}
	j = f
e:
	k = c
	d = j
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		b = k
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	z = *I(p.Add(a, v(u(l0))+4))
	b = z
g:
	e = 0
	*I(p.Add(a, u(d))) = e
	l = d + 4
	A = *I(p.Add(a, v(u(l0))+8))
	B = base.B2i32(b < e)
	if b < e {
		goto i
	}
	n = f
j:
	C = *I(p.Add(a, v(u(l0))+12))
	if b < e {
		goto k
	}
	o = b
l:
	if l != n+o<<2 {
		k = b
		d = l
		goto f
	}
	q = b
c:
	if q < 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
a:
	h = r
	goto b
d:
	j = t
	goto e
h:
	return
i:
	n = A
	goto j
k:
	o = C
	goto l
m:
	*I(p.Add(a, v(u(l0))+12)) = 0
	return
}
func Fn20679(m *base.Module, l0 int32) {
	a := m.M
	var o, q, S, c, T, d, U, r, s, t, g, V, w, x, b, W i
	var h, e, y, X, z, j, A, B, C, Y, Z, D, E, k, aa, l i
	var f, ab, F, n, G, H, J, ac, ad, K, L, N, O, P, ae, af i
	var Q, R, ag i
	_ = U
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		goto a
	}
	Fn20671(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, v(u(c))+8))
	U = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	r = c + 12
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if d < 0 {
		goto e
	}
	t = d
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r+t<<2+-4)), 0, 4)))
	if d < 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+8)) = d + -1
	w = c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = g
	if g == 0 {
		goto i
	}
	x = 0
	b = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	h = *I(p.Add(a, v(u(b))+80))
	if h < x {
		goto j
	}
	e = h
k:
	if e+-1 < 0 {
		k = x
		goto l
	}
	y = 0
	X = *I(p.Add(a, v(u(b))+84))
	if h < y {
		goto m
	}
	z = b + 84
n:
	j = e<<2 + z + -4
	A = y
	B = e
o:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 140, 4)))
	D = Y + A + Z
	E = B + -1
	if E != 0 {
		j = j + -4
		A = D
		B = E
		goto o
	}
	k = D
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	l = *I(p.Add(a, v(u(b))+152))
	if l < 0 {
		goto p
	}
	f = l
q:
	if f+-1 < 0 {
		N = k
		goto r
	}
	ab = *I(p.Add(a, v(u(b))+156))
	if l < 0 {
		goto s
	}
	F = b + 156
t:
	n = f<<2 + F + -4
	G = k
	H = f
u:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 112, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 140, 4)))
	K = ac + G + ad
	L = H + -1
	if L != 0 {
		n = n + -4
		G = K
		H = L
		goto u
	}
	N = K
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4)))
	P = *I(p.Add(a, u(b)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 140, 4)))
	Q = O + (ae + af - N)
	if u(O) < u(Q) {
		goto v
	}
	R = Q
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 92, 4))) = R
i:
	Fn20674(m, l0, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	return
b:
	return
c:
	r = T
	goto d
e:
	t = s
	goto f
g:
	*I(p.Add(a, v(u(c))+16)) = s + -1
	V = *I(p.Add(a, u(l0)))
	w = V
	goto h
j:
	e = W
	goto k
m:
	z = X
	goto n
p:
	f = aa
	goto q
s:
	F = ab
	goto t
v:
	R = 0
	goto w
}
func Fn20687(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var l, c, n, d, o, f, e, g, b, q, r, s, t, h, w, x i
	var y, z, k i
	var A j
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+8))
	if c < 0 {
		goto e
	}
	f = l0 + 8
f:
	e = f
	g = d * 80
g:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	if A&l1 == 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1695, 1))))
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(b))+1688)))
	if s != 1 {
		goto h
	}
	t = i(*B(p.Add(a, v(u(b))+1690)))
	if t != 0 {
		goto a
	}
h:
	h = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, v(u(b))+56))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 248, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, h, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
a:
	k = g + -80
	if k != 0 {
		e = e + 80
		g = k
		goto g
	}
d:
	return
b:
	d = l
	goto c
e:
	f = o
	goto f
i:
	return
}
func Fn20840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, k, l, n, o, q, r, s, t, w, x, y, e, f i
	var g j
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = k
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1028, 1))) = b(l)
	n = *I(p.Add(a, v(u(d))+68))
	o = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 228, 4))) = o
	q = *I(p.Add(a, v(u(l0))+28))
	if q == 0 {
		goto b
	}
	g = *J(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g
	*J(p.Add(a, u(c))) = g
	r = Fn25571(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = 0
		goto c
	}
b:
	t = *I(p.Add(a, v(u(d))+128))
	w = *I(p.Add(a, v(u(l0))+36))
	x = Fn51965(m, l0+4, l1, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	e = 0
e:
	f = e
c:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	e = l0 + 40
	goto e
}
func Fn20910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, j, k, l, c, d, e, f, n, o, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn16390(m, j, 20000, b+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		g = 1
		goto c
	}
	c = *I(p.Add(a, v(u(l1))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1044, 1))))
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(d))+4))
	if f == 102 {
		goto d
	}
	if f != 24 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 837884
	Fn52178(m, 1350, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = e ^ 1
c:
	m.G0 = b + 16
	return g
a:
	return 0
e:
	Fn24163(m, c, l0+4, 1149, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, j, r, s, k, t, w, l, x, n i
	var o, q, y, z, A, B i
	b = l0
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	if d != 0 {
		b = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	if e != 0 {
		b = e
		goto a
	}
	f = *I(p.Add(a, v(u(b))+112))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		goto b
	}
	c = g
	h = f
	j = 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	k = c + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	l = m.T0[w].(func(*base.Module, i, i, i) i)(m, k, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if l <= 0 {
		goto e
	}
	return 1
b:
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, b, 5, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	return A
f:
	if n&1 == 0 {
		goto b
	}
	return 0
e:
	n = j | base.B2i32(l == 0)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q != 0 {
		c = q
		h = o
		j = n
		goto d
	}
	goto f
c:
	return 0
}
func Fn21575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, h, j, k, f, l, n, g, o, q, r, s, t i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	e = -12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = j
	k = *I(p.Add(a, u(l0)))
	f = -16
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = n
	g = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = g
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 4))) = q
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, v(u(l0))+12)) = l0 + 8
	*I(p.Add(a, v(u(l0))+8)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = t
	return l0
}
func Fn21980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, w, c, f, g, x, h, y, j, k, l, d, e, z, n i
	var A, C, D, o, q, r i
	s = Fn12001(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		r = 1
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1024, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1043, 1))))
	if f != 0 {
		goto d
	}
	g = 0
	Fn52178(m, 1351, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	r = f ^ 1
c:
	return r
b:
	return 0
d:
	h = 0
	*B(p.Add(a, v(u(c))+1040)) = b(h)
	y = *I(p.Add(a, v(u(c))+76))
	if y == h {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 524, 4)))
	l = *I(p.Add(a, v(u(c))+64))
	if k == l {
		goto a
	}
	d = k
	e = j
e:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 488, 1))))
	n = 2
	A = z | n
	*B(p.Add(a, v(u(e))+488)) = b(A)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	D = C | n
	*B(p.Add(a, v(u(d))+56)) = b(D)
	o = *I(p.Add(a, v(u(d))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4)))
	if q != l {
		d = q
		e = o
		goto e
	}
	goto a
	goto a
}
func Fn22120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, k, l, g, n, h, o, q, r, s, t, w, j, x i
	var c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == f {
		d = 0
		goto a
	}
	b = e
b:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	g = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(g)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<(uint(g)%32))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 556, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(j)>>3))), 0, 1))))
	c = i(u(x) >> (uint(j&7) % 32))
	if c&1 != 0 {
		d = c
		goto a
	}
	if f+-1 != b {
		b = b + 1
		goto b
	}
	d = c
a:
	return d & 1
c:
	return 0
}
func Fn22283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h, k, l, n, o, q, r, s i
	var t j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn22312(m, e, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
c:
	m.G0 = c + 16
	return base.B2i32(g != 0)
b:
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
a:
	return 0
	goto a
}
func Fn22301(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn22348(m, l0, d<<(uint(h)%32))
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
	g = 100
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
func Fn22386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, e, g, n, o, s, t, w, x, q, y, c, z, A, C, f i
	var k, D, r i
	var d, E, F j
	l = l2 - l1
	if u(l2) < u(l) {
		goto c
	}
	e = l
d:
	g = e + l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	o = g + n + 9
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if u(o) <= u(s) {
		q = n
		goto e
	}
	t = Fn28751(m, l3, o, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if t != 0 {
		r = 1
		goto g
	}
	x = *I(p.Add(a, v(u(l3))+4))
	q = x
e:
	y = *I(p.Add(a, u(l3)))
	c = y + q
	d = base.I64_extend_i32_u(g)
	if 250 < v(d) {
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	f = 1
a:
	k = c + f
	if e == 0 {
		goto i
	}
	base.MemoryFill(m, k, i(48), e)
i:
	if l1 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	base.MemoryCopy(m, k+e, l0, l1)
b:
	D = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(l3))+4)) = k + g - D
	r = 0
g:
	return r
c:
	e = 0
	goto d
f:
	return 0
h:
	if !(65535 < v(d)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
		z = 252
		*B(p.Add(a, u(c))) = b(z)
		f = 3
		goto a
	}
	if !(16777215 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		A = 253
		*B(p.Add(a, u(c))) = b(A)
		E = j(v(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(E)
		F = j(v(d) >> 8)
		*B(p.Add(a, v(u(c))+2)) = b(F)
		f = 4
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = d
	C = 254
	*B(p.Add(a, u(c))) = b(C)
	f = 9
	goto a
}
func Fn22550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var b, c, g, j, k, e, l, f, n, d i
	b = l3
	c = l6
	g = l8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l7
	*I(p.Add(a, v(u(l0))+20)) = l4
	*I(p.Add(a, v(u(l0))+16)) = l9
	*H(p.Add(a, v(u(l0))+12)) = h(g)
	*H(p.Add(a, v(u(l0))+10)) = h(c)
	*H(p.Add(a, v(u(l0))+8)) = h(b)
	*J(p.Add(a, u(l0))) = 0
	j = Fn11118(m, l1, b+1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = j
	e = Fn11118(m, l1, c+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e
	if b == 0 {
		d = e
		goto c
	}
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
		d = e
		goto c
	}
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l2, b)
d:
	n = *I(p.Add(a, v(u(l0))+4))
	d = n
c:
	if c == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l5, c)
a:
	return l0
b:
	return 0
}
func Fn22598(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, j, k, l, n, d, o, q i
	_ = k
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10270920
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	if g == 0 {
		goto b
	}
	c = 0
	*I(p.Add(a, v(u(b))+260)) = c
	*I(p.Add(a, v(u(b))+288)) = c
	*I(p.Add(a, v(u(b))+220)) = c
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 480, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	Fn9058(m, d)
	a = m.M
d:
	o = *I(p.Add(a, v(u(l0))+20))
	if o == 0 {
		goto e
	}
	Fn22475(m, l0+12, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	return l0
c:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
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
}
func Fn22672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, b, q, d, e, r, g, h, s, t, c, w, j, x, k i
	var l, y, z, n i
	_ = w
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if d < f {
		goto a
	}
	e = d
b:
	if e == 0 {
		n = f
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+24))
	if d < 0 {
		goto d
	}
	g = l0 + 24
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + h<<1
	*I(p.Add(a, v(u(b))+8)) = e - h
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	w = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	j = l1
g:
	x = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto h
	}
	k = c
i:
	l = 8
	y = Fn59111(m, s, j, k, b+12, b+l, l0+l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto j
	}
	n = y
c:
	m.G0 = b + 16
	return n
a:
	e = q
	goto b
d:
	g = r
	goto e
f:
	j = t
	goto g
h:
	k = x
	goto i
j:
	return 0
}
func Fn22828(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var o, f, q, r, s, h, t, j, c, w, x, y, z, A, d, C i
	var g, k, D, l, e, n, E, F i
	o = m.G0
	f = o - 16
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = l1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 46, 1))))
	if q != 0 {
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379760), 4)))))
	s = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, v(u(l0))+4))
	if u((s-h)>>3) < u(r) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = h
	t = 1
	*B(p.Add(a, v(u(l0))+46)) = b(t)
	j = l0 + 20
	c = *I(p.Add(a, v(u(l0))+24))
	if c == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn22824(m, j, w)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn22824(m, j, x)
	a = m.M
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < y {
		goto d
	}
	z = *I(p.Add(a, v(u(c))+16))
	A = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, z, A&2147483647)
	a = m.M
d:
	Fn9018(m, c, 32)
	a = m.M
c:
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*J(p.Add(a, v(u(l0))+24)) = 0
	d = l0 + 32
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if C == 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = 0
	g = *I(p.Add(a, v(u(d))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, u(d)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = k
	if g == d {
		goto a
	}
	e = g
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn22824(m, e+8, E)
	a = m.M
	Fn9018(m, e, 20)
	a = m.M
	if n != d {
		e = n
		goto e
	}
a:
	m.G0 = f + 16
	return 0
b:
	Fn22829(m, l0+4, f+8)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto a
	}
	return 0
}
func Fn22886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, h, e, k, l, n, o, q, r i
	var f j
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1880, 4)))
	if d == 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	e = 1
	*B(p.Add(a, v(u(l0))+4)) = b(e)
	k = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = k | e
b:
	if d != 2 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = l | 2
c:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	*J(p.Add(a, u(c))) = f
	m.T0[o].(func(*base.Module, i, i, i))(m, l0, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	return 0
a:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	goto e
d:
	return 0
}
func Fn23003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, j, b, k, l, n, o, q, r, s, t i
	var w, x i
	_, _, _, _ = f, h, n, t
	c = Fn22967(m, l0+24)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9478(m, c)
	a = m.M
	f = Fn28764(m, l2, c, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn28764(m, l2, 1021240, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if k == 0 {
		goto c
	}
	l = i(*B(p.Add(a, v(u(l0))+32)))
	if l != 1 {
		goto d
	}
	n = Fn28764(m, l2, 1018174, 10)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
c:
	Fn52199(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = Fn28764(m, l2, 780750, 7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, b, l1, l2, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
}
func Fn23166(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_, _ = g, j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	e = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, f)
	a = m.M
a:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	g = Fn8423(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = Fn8075(m, b+64)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		Fn9018(m, b, 148)
		a = m.M
		return
	}
b:
	return
}
func Fn23497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, k, l, n, o i
	var d, q j
	_ = h
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = e
	d = 0
	*J(p.Add(a, v(u(l0))+44)) = d
	*I(p.Add(a, u(l0))) = 10279292
	*J(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = l2
	g = 1
	*B(p.Add(a, v(u(l0))+56)) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	h = Fn23499(m, l0+4, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		q = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if -1 < n {
		} else {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			Fn9058(m, o)
			a = m.M
		}
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(q)
			m.ExcPending = 1
		}
		return 0
	}
	m.G0 = c + 16
	return l0
}
func Fn23818(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n i
	var o j
	_ = f
	d = m.G0
	b = d - 32
	m.G0 = b
	c = Fn9646(m, l0, 9359917)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 14022
	*I(p.Add(a, v(u(b))+24)) = 14023
	*I(p.Add(a, v(u(b))+20)) = 14024
	*I(p.Add(a, v(u(b))+16)) = 14025
	*I(p.Add(a, v(u(b))+12)) = c
	f = Fn23814(m, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.G0 = b + 32
	return
a:
	return
b:
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < k {
		goto c
	}
	l = *I(p.Add(a, u(c)))
	n = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn24107(m *base.Module, l0 int32) {
	a := m.M
	var c, d, g, h, j, k, l, e, n, o, q, r, f, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 4)))
	if d == 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	m.T0[d].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+4)) = 0
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < j {
		goto d
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	k = *I(p.Add(a, v(u(l0))+8))
	e = k
e:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(n)
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < o {
		goto f
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
	q = *I(p.Add(a, v(u(l0))+20))
	f = q
g:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(s)
a:
	return
c:
	return
d:
	l = 0
	*B(p.Add(a, v(u(l0))+19)) = b(l)
	e = l0 + 8
	goto e
f:
	r = 0
	*B(p.Add(a, v(u(l0))+31)) = b(r)
	f = l0 + 20
	goto g
}
func Fn24733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, k, d, l, e, b, n, f, o, g i
	var q, r j
	h = m.G0
	c = h - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16390(m, k, 20000, c+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, v(u(e))+136)) = q | 128
	b = *I(p.Add(a, v(u(l1))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	f = n & -12289
	*I(p.Add(a, v(u(b))+104)) = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	switch o + -1 {
	case 0:
		g = 4096
		goto a
	case 1:
		goto d
	default:
	}
e:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, v(u(b))+112)) = r | 4194304
c:
	m.G0 = c + 16
	return d
b:
	return 0
a:
	*I(p.Add(a, v(u(b))+104)) = g | f
	goto e
d:
	g = 8192
	goto a
}
func Fn25608(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, d, q, c, e, r, s, t, f, w, g, x, h i
	var l, y j
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	l = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17904648, 8))) = l
	*J(p.Add(a, k[8])) = l
	*I(p.Add(a, base.MemoryEA(m, 0, 17904656, 4))) = 1065353216
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == n {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	c = q
	e = d * 12
b:
	Fn20455(m, b+8, 17904640, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	h = e + -12
	if h != 0 {
		c = c + 12
		e = h
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = 17904640
	f = 0
	w = *I(p.Add(a, base.MemoryEA(m, 17904640, 8, 4)))
	Fn15409(m, t, w)
	a = m.M
	g = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = f
	if g == f {
		goto d
	}
	x = *I(p.Add(a, k[9]))
	Fn9018(m, g, x<<2)
	a = m.M
d:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return
}
func Fn25912(m *base.Module, l0 int32) {
	a := m.M
	var e, n, o, f, b, q, g, h, j, r, s, k, c, l, t, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 64 {
		goto a
	}
	if 63 < u(e) {
		goto c
	}
	n = Fn25935(m, l0, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+8))
	if f == 64 {
		goto a
	}
	b = f
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != q {
		c = b
		goto e
	}
	g = b << 1
	h = 20
	if u(h) < u(g) {
		goto f
	}
	j = h
g:
	r = Fn25935(m, l0, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if r != 0 {
		d = k
		goto h
	}
	c = k
e:
	l = c + 1
	*I(p.Add(a, v(u(l0))+8)) = l
	t = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+c<<2)), 0, 4))) = 0
	d = l
h:
	if d != 64 {
		b = d
		goto d
	}
a:
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = 64
	goto a
b:
	return
f:
	j = g
	goto g
}
func Fn25981(m *base.Module, l0 int32) {
	a := m.M
	var h, x, k, l, b, c, d, n, o, q, y, e, z, r, A, B i
	var f, g, s, t, w i
	var C j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto a
	}
	w = 0
b:
	*I(p.Add(a, v(u(l0))+4)) = w
	return
a:
	x = *I(p.Add(a, u(l0)))
	k = 0
	l = h
	b = k
	c = x
	d = k
c:
	n = 3
	o = b << (uint(n) % 32)
	q = c + d<<(uint(n)%32)
	if b == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	e = 0
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4)))
	if y == z {
		f = l
		g = b
		s = c
		goto f
	}
	r = e + 8
	if o != r {
		e = r
		goto e
	}
d:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = C
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, v(u(l0))+4))
	f = B
	g = b + 1
	s = A
f:
	t = d + 1
	if u(t) < u(f) {
		l = f
		b = g
		c = s
		d = t
		goto c
	}
	w = g
	goto b
}
func Fn26023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, e, f, o, q, c, r, g, d, h, s, k, t i
	var w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(l) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 3
	if u(n-e) < u(f) {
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
	o = Fn52150(m, b, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto c
	}
	return 0
d:
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	s = *I(p.Add(a, v(u(l0))+4))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = w
	k = h + 1
	t = *I(p.Add(a, v(u(l0))+8))
	if u(k) < u(t) {
		d = d + 8
		h = k
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn26071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 268435456 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = l1 << 4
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
func Fn26085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 268435456 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = l1 << 4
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
func Fn26233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bD, c, aC, bE, d, j, bF, t, bG, w, x, bH, aD, l, aE, bI i
	var bJ, y, bK, aF, z, A, aG, C, aH, D, aI, aJ, aK, n, E, aL i
	var F, G, aM, H, aN, J, aO, aP, bL, bM, K, L, aQ, N, aR, O i
	var aS, aT, P, Q, aU, R, aV, S, aW, aX, g, aY, bN, o, aZ, T i
	var a0, U, V, a1, W, X, a2, Y, a3, Z, a4, a5, a6, a7, a8, bO i
	var bP, a9, aa, ab, ba, ac, bb, ad, bc, bd, ae, q, be, h, af, bf i
	var ag, bQ, e, k, bR, ah, bS, ai, aj, bT, bg, r, bh, bU, bV, ak i
	var bW, bi, al, am, bj, an, bk, ao, bl, bm, bn, s, ap, bo, aq, ar i
	var bp, as, bq, at, br, bs, bX, bY, au, av, bt, aw, bu, ax, bv, bw i
	var ay, az, bx, aA, by, aB, bz, bA, f, bB, bC i
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	c = bD + 132
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if aC == 0 {
		goto j
	}
	bE = m.G0
	d = bE - 16
	j = aC + 0
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(bF) <= u(j) {
		g = -1
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bG = *I(p.Add(a, u(c)))
	w = i(u(j) >> 5)
	x = bG + w<<2
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = bH
	aD = 3
	l = i(u(j)>>(uint(aD)%32)) & aD
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryFill(m, d+8, i(0), l)
e:
	aE = d + 8 | l
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	bJ = bI & (i(255) << (uint(j&7) % 32))
	*B(p.Add(a, u(aE))) = b(bJ)
	y = *I(p.Add(a, v(u(d))+8))
	if x != t {
		goto k
	}
	bK = *I(p.Add(a, v(u(c))+8))
	aF = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = y & (bK ^ aF)
	z = 0
	A = j&-32 + aF
l:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+z)), 0, 1))))
	if aG == 0 {
		goto m
	}
	C = 0
	aH = A
n:
	D = 1
	aI = aH + D
	if i(u(aG)>>(uint(C)%32))&D == 0 {
		C = C + D
		aH = aI
		goto n
	}
	g = aI
a:
	q = g
o:
	*I(p.Add(a, u(l1))) = q
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(be) < u(q) {
		bC = be
		goto p
	}
	af = q
	ag = -1
	h = af
	bf = ag
q:
	if bf != -1 {
		goto r
	}
	*I(p.Add(a, u(l1))) = h
r:
	bQ = m.G0
	e = bQ - 16
	k = h + 1
	bR = *I(p.Add(a, v(u(c))+4))
	if u(bR) <= u(k) {
		f = -1
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bS = *I(p.Add(a, u(c)))
	ai = i(u(k) >> 5)
	aj = bS + ai<<2
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = bT
	bg = 3
	r = i(u(k)>>(uint(bg)%32)) & bg
	if r == 0 {
		goto f
	}
	if r == 0 {
		goto f
	}
	base.MemoryFill(m, e+8, i(0), r)
f:
	bh = e + 8 | r
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	bV = bU & (i(255) << (uint(k&7) % 32))
	*B(p.Add(a, u(bh))) = b(bV)
	ak = *I(p.Add(a, v(u(e))+8))
	if aj != ah {
		goto s
	}
	bW = *I(p.Add(a, v(u(c))+8))
	bi = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = ak & (bW ^ bi)
	al = 0
	am = k&-32 + bi
t:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+al)), 0, 1))))
	if bj == 0 {
		goto u
	}
	an = 0
	bk = am
v:
	ao = 1
	bl = bk + ao
	if i(u(bj)>>(uint(an)%32))&ao == 0 {
		an = an + ao
		bk = bl
		goto v
	}
	f = bl
b:
	bB = *I(p.Add(a, v(u(l1))+4))
	if u(f) <= u(bB) {
		af = f
		ag = h
		h = af
		bf = ag
		goto q
	}
	if h != -1 {
		goto w
	}
	bC = bB
p:
	*I(p.Add(a, u(l1))) = bC + 1
	return
j:
	aY = 0
	bN = m.G0
	o = bN - 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(T) <= u(aZ) {
		a8 = aY
		goto g
	}
	a0 = 0
	U = aZ
	V = -1
x:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if a1 == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = a1
	W = 0
	X = o + 8
z:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if a2 == 0 {
		goto A
	}
	Y = 0
	a3 = V - W
B:
	Z = 1
	a4 = a3 + Z
	if i(u(a2)>>(uint(Y)%32))&Z == 0 {
		Y = Y + Z
		a3 = a4
		goto B
	}
	ae = a4
h:
	q = ae
	goto o
d:
	g = -1
	goto a
k:
	if y != 0 {
		goto C
	}
	aK = x
	n = w<<5 | 31
D:
	E = aK + 4
	if u(t) <= u(E) {
		goto E
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aL == 0 {
		aK = E
		n = n + 32
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aL
	F = 0
	G = n
F:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+F)), 0, 1))))
	if aM == 0 {
		goto G
	}
	H = 0
	aN = G
H:
	J = 1
	aO = aN + J
	if i(u(aM)>>(uint(H)%32))&J == 0 {
		H = H + J
		aN = aO
		goto H
	}
	g = aO
	goto a
m:
	aJ = z + 1
	if aJ != 4 {
		z = aJ
		A = A + 8
		goto l
	}
	goto d
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = y
	P = 0
	Q = w<<5 + -1
I:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+P)), 0, 1))))
	if aU == 0 {
		goto J
	}
	R = 0
	aV = Q
K:
	S = 1
	aW = aV + S
	if i(u(aU)>>(uint(R)%32))&S == 0 {
		R = R + S
		aV = aW
		goto K
	}
	g = aW
	goto a
E:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bM = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = bL & (bM ^ -1)
	K = 0
	L = d + 12
L:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aQ == 0 {
		goto M
	}
	N = 0
	aR = n - K
N:
	O = 1
	aS = aR + O
	if i(u(aQ)>>(uint(N)%32))&O == 0 {
		N = N + O
		aR = aS
		goto N
	}
	g = aS
	goto a
G:
	aP = F + 1
	if aP != 4 {
		F = aP
		G = G + 8
		goto F
	}
	goto d
M:
	aT = K + -8
	if aT != -32 {
		K = aT
		L = L + 1
		goto L
	}
	goto d
J:
	aX = P + 1
	if aX != 4 {
		P = aX
		Q = Q + 8
		goto I
	}
	goto d
i:
	ae = -1
	goto h
g:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bP = *I(p.Add(a, v(u(c))+8))
	a9 = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = bO & (bP ^ a9)
	aa = aY
	ab = a8 + a9
O:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+12+aa)), 0, 1))))
	if ba == 0 {
		goto P
	}
	ac = 0
	bb = ab
Q:
	ad = 1
	bc = bb + ad
	if i(u(ba)>>(uint(ac)%32))&ad == 0 {
		ac = ac + ad
		bb = bc
		goto Q
	}
	ae = bc
	goto h
R:
	a8 = a6 << 5
	goto g
y:
	a6 = a0 + 1
	a7 = U + 4
	if u(a7) < u(T) {
		a0 = a6
		U = a7
		V = V + 32
		goto x
	}
	goto R
A:
	a5 = W + -8
	if a5 != -32 {
		W = a5
		X = X + 1
		goto z
	}
	goto i
P:
	bd = aa + 1
	if bd != 4 {
		aa = bd
		ab = ab + 8
		goto O
	}
	goto i
w:
	*I(p.Add(a, v(u(l1))+4)) = h
	return
c:
	f = -1
	goto b
s:
	if ak != 0 {
		goto S
	}
	bn = aj
	s = ai<<5 | 31
T:
	ap = bn + 4
	if u(ah) <= u(ap) {
		goto U
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if bo == 0 {
		bn = ap
		s = s + 32
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bo
	aq = 0
	ar = s
V:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+aq)), 0, 1))))
	if bp == 0 {
		goto W
	}
	as = 0
	bq = ar
X:
	at = 1
	br = bq + at
	if i(u(bp)>>(uint(as)%32))&at == 0 {
		as = as + at
		bq = br
		goto X
	}
	f = br
	goto b
u:
	bm = al + 1
	if bm != 4 {
		al = bm
		am = am + 8
		goto t
	}
	goto c
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = ak
	ay = 0
	az = ai<<5 + -1
Y:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+ay)), 0, 1))))
	if bx == 0 {
		goto Z
	}
	aA = 0
	by = az
aa:
	aB = 1
	bz = by + aB
	if i(u(bx)>>(uint(aA)%32))&aB == 0 {
		aA = aA + aB
		by = bz
		goto aa
	}
	f = bz
	goto b
U:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bY = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bX & (bY ^ -1)
	au = 0
	av = e + 12
ab:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if bt == 0 {
		goto ac
	}
	aw = 0
	bu = s - au
ad:
	ax = 1
	bv = bu + ax
	if i(u(bt)>>(uint(aw)%32))&ax == 0 {
		aw = aw + ax
		bu = bv
		goto ad
	}
	f = bv
	goto b
W:
	bs = aq + 1
	if bs != 4 {
		aq = bs
		ar = ar + 8
		goto V
	}
	goto c
ac:
	bw = au + -8
	if bw != -32 {
		au = bw
		av = av + 1
		goto ab
	}
	goto c
Z:
	bA = ay + 1
	if bA != 4 {
		ay = bA
		az = az + 8
		goto Y
	}
	goto c
	goto c
}
func Fn26319(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn26385(m, l0, d<<(uint(h)%32))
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
func Fn26870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, e, f, b, g, h, c, j, k, d, o, q, r, s, t, w i
	var x, l, y, z, A, C i
	_, _, _, _, _ = o, s, w, y, A
	if l3 == 0 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 1))))
	if n&128 != 0 {
		goto b
	}
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if f == e {
		d = e
		goto c
	}
	b = l3
	g = 0
	h = f
d:
	if h&255 == 47 {
		goto e
	}
	c = g
f:
	j = b + 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if k != 0 {
		b = j
		g = c
		h = k
		goto d
	}
	d = c
c:
	o = Fn9813(m, l1, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9478(m, l2)
	a = m.M
	s = Fn28764(m, l1, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn28764(m, l1, 1493926, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	l = 0
h:
	y = Fn28764(m, l1, l3, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9813(m, l1, 39)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	return
e:
	c = b
	goto f
a:
	return
g:
	l = d - l3 + 1
	goto h
}
func Fn26893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, d, g, e, h, k, l, b, n, o, c, q, r i
	var s, t j
	_ = n
	f = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(g-e) < 24 {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = e + 24
	b = e
c:
	if b == 0 {
		goto d
	}
	n = Fn24176(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	*J(p.Add(a, v(u(b))+8)) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(b))) = t
d:
	c = 0
	q = Fn26118(m, l1, l0, b, c, c, 2, 3, c, c, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return base.B2i32(q == 0)
b:
	h = Fn52150(m, d, 24)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = h
		goto c
	}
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
func Fn27259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, d, y, P, e, Q, R, c, z, A, S, T, C, U, f, l i
	var D, n, o, q, g, E, F, V, G, r, H, s, t, w, h, J i
	var K, W, L, X, x, Y, N, Z, aa, ab i
	var ac j
	O = m.G0
	d = O - 16
	m.G0 = d
	y = Fn9012(m, 9272)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = Fn24075(m, y, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	if l1 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6224, 4))) = 256
	c = *I(p.Add(a, v(u(e))+v(k[5])))
	z = 228328
	A = 61366
	S = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if T != 1 {
		goto f
	}
	C = 0
	*I(p.Add(a, v(u(c))+72)) = C
	*B(p.Add(a, v(u(c))+76)) = b(C)
	U = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, U)
	a = m.M
f:
	f = 0
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = f
	*I(p.Add(a, v(u(c))+64)) = f
	*I(p.Add(a, v(u(c))+60)) = 9359917
	*I(p.Add(a, v(u(c))+68)) = S
	l = Fn9478(m, z)
	a = m.M
	if l == f {
		goto g
	}
	D = 95
	if u(l) < u(D) {
		goto h
	}
	n = D
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = n
	o = z
	q = n
	g = c + 100
j:
	if q == 0 {
		goto k
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(E)
	F = 1
	if E != 0 {
		o = o + F
		q = q + -1
		g = g + F
		goto j
	}
c:
	r = Fn9478(m, A)
	a = m.M
	if r == 0 {
		goto l
	}
	H = 255
	if u(r) < u(H) {
		goto m
	}
	s = H
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = s
	t = s
	w = A
	h = c + 564
o:
	if t == 0 {
		goto p
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(J)
	K = 1
	if J != 0 {
		t = t + -1
		w = w + K
		h = h + K
		goto o
	}
d:
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 853, 1))) = b(X)
	*I(p.Add(a, v(u(c))+824)) = 2147483647
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if x == 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4260, 4)))
	if Y != c {
		goto a
	}
	N = 1
	base.AtomicStore32_8(m, x, i(9081), N)
	Z = *I(p.Add(a, v(u(c))+872))
	base.AtomicStore32_8(m, Z, i(9082), N)
a:
	Fn27258(m, e, d+12, l2, l3, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(d))+12))
	m.G0 = d + 16
	return ab
e:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, y, 9272)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
b:
	return 0
g:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = G
	*B(p.Add(a, v(u(c))+100)) = b(G)
	goto c
h:
	n = l
	goto i
k:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(V)
	goto c
l:
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = L
	*B(p.Add(a, v(u(c))+564)) = b(L)
	goto d
m:
	s = r
	goto n
p:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(W)
	goto d
}
func Fn27297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, g, h, t, e, k, l, w, x, y, d, z, n, A, C i
	var D, o, q, E, r i
	var f, F, G, H j
	_ = E
	if l1 != 0 {
		d = l1
		goto b
	}
	c = Fn52206(m, 44, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = g
	*I(p.Add(a, u(c))) = g
	h = c + 12
	t = m.G0
	e = t - 32
	k = e + 16
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = f
	l = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = f
	F = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = F
	G = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = G
	H = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = H
	*I(p.Add(a, v(u(c))+8)) = 15265
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(w)
	x = Fn52408(m, c+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		o = c
		q = h
		goto d
	}
	d = c
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	n = d + 4
	A = Fn52409(m, n, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		r = d
		goto e
	}
	Fn52411(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = d
	q = d + 12
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, o)
	a = m.M
c:
	r = 0
e:
	return r
a:
	return 0
}
func Fn27620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, c, k, l, n, o, q, r, d i
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	h = Fn27629(m, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		d = e
		goto b
	}
	c = Fn9646(m, b+4, 9359917)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 824, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, o, q&2147483647)
	a = m.M
c:
	if l&32768 != 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 859035
	Fn52178(m, 1227, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn27694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, d, c, o, q, h, j, r, s, t, l, w, n i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if e != 0 {
		goto a
	}
	h = 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if j&2048 == 0 {
		l = j
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[10]))), 0, 4)))
	Fn9058(m, s)
	a = m.M
	t = *I(p.Add(a, v(u(l0))+28))
	l = t
c:
	*I(p.Add(a, v(u(l0))+28)) = l | 2048
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[10]))), 0, 4))) = h
	n = 0
d:
	return n
a:
	f = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	d = g + f
	c = Fn52206(m, d, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if c == 0 {
		n = f
		goto d
	}
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, c, e, d)
f:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(q)
	h = c
	goto b
e:
	return 0
}
func Fn28183(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, d, e, l, n, o, q, h, r, j, f, s, t, g, w i
	var x, b i
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4)))
	if k != 2 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+100))
	if d == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+144))
	if l != 0 {
		b = c
		goto a
	}
	n = i(*B(p.Add(a, v(u(l0))+1070)))
	if n&1 != 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+120))
	q = *I(p.Add(a, v(u(l0))+156))
	if o|q != 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, u(d)))
	if h == 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 584, 1))))
	if r != 1 {
		f = e
		goto c
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if j == 0 {
		b = c
		goto a
	}
	f = j
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 194, 1))))
	if t&32 == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, v(u(f))+4))
	if g == 0 {
		b = c
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 584, 1))))
	x = *I(p.Add(a, v(u(g))+156))
	b = (w ^ -1) & base.B2i32(x != 0)
a:
	return b
}
func Fn28671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, c, g, h, k, d i
	var l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch f + -1 {
	case 0:
		*I(p.Add(a, u(l1))) = 1
		l = *J(p.Add(a, u(l0)))
		*U(p.Add(a, v(u(l1))+4)) = u(l)
	case 1:
		*I(p.Add(a, u(l1))) = 2
		n = *J(p.Add(a, u(l0)))
		*U(p.Add(a, v(u(l1))+4)) = u(n)
	default:
	case 3:
		c = 16
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
		g = *I(p.Add(a, u(l0)))
		h = Fn9081(m, g, b+c, b+12)
		a = m.M
		if h != 0 {
		} else {
			k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 2))))
			if k == 3 {
				d = 2
			} else {
				d = 1
			}
			*I(p.Add(a, u(l1))) = d
			o = *J(p.Add(a, u(l0)))
			*U(p.Add(a, v(u(l1))+4)) = u(o)
		}
	}
	m.G0 = b + 32
	return
}
func Fn28761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, d, j, k, f, l, e, n, o, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if j != 1 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if k != 1 {
		goto b
	}
	f = 0
	*I(p.Add(a, v(u(l0))+12)) = f
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	l = *I(p.Add(a, u(l0)))
	Fn9058(m, l)
	a = m.M
b:
	e = 0
	*B(p.Add(a, v(u(l0))+16)) = b(e)
	*I(p.Add(a, v(u(l0))+12)) = e
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	g = e
c:
	m.G0 = c + 16
	return g
a:
	n = Fn28755(m, l0, l1, l2, 15078284, d, c+12)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = n
		goto c
	}
	return 0
}
func Fn28776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, d, b, k, l, n i
	_ = f
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if e != 1 {
		goto e
	}
	c = *I(p.Add(a, v(u(l1))+12))
	if u(l2) <= u(c) {
		goto b
	}
	if l1 == l0 {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	if c != 0 {
		goto a
	}
f:
	h = Fn28751(m, l0, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l1))+4))
	if u(l2) < u(d) {
		goto g
	}
	b = d
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	if b == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, k, l, b)
d:
	n = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = n
	return l0
b:
	return l1
a:
	f = Fn28751(m, l1, l2, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	goto b
e:
	if l0 == 0 {
		goto a
	}
	if l1 != l0 {
		goto f
	}
	goto a
c:
	return 0
g:
	b = l2
	goto h
}
func Fn28845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, d, g, h, k, l, n, e, c, o, q, r i
	var s j
	f = m.G0
	b = f - 16
	m.G0 = b
	if l2 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	d = 8
	Fn28856(m, b+d, l0+d, l1, l1, b+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	*I(p.Add(a, v(u(e))+28)) = l2
	if c == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	m.T0[q].(func(*base.Module, i))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return base.B2i32(l2 == 0)
c:
	h = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn28901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, e, f, k, c, l, n, d, o, g, x, h, y, z, A, q i
	var r, j, C, s, D, E, F, t, G, H, J i
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if w != 1 {
		goto b
	}
	e = *I(p.Add(a, u(l1)))
	f = e + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 4, 4)))
	if k == 0 {
		goto a
	}
	c = k
	l = f
c:
	n = Fn28865(m, c, c+16, l2)
	a = m.M
	if n != 0 {
		goto d
	}
	d = c
e:
	if n != 0 {
		goto f
	}
	o = 0
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 4)))
	if g != 0 {
		c = g
		l = d
		goto c
	}
	if d == f {
		goto a
	}
	x = Fn28864(m, g, l2, d+16)
	a = m.M
	if x == 0 {
		h = d
		goto h
	}
a:
	h = f
h:
	if h != e+12 {
		goto i
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(y)
	*I(p.Add(a, u(l0))) = 0
	j = l0 + 4
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(C)
	s = j
k:
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(D)
	return
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = Fn28801(m, l1, E, F)
	a = m.M
	G = *I(p.Add(a, v(u(l1))+8))
	if t != G {
		goto l
	}
	H = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(H)
	*I(p.Add(a, u(l0))) = 0
m:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(J)
	return
i:
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(z)
	A = 0
	*B(p.Add(a, v(u(l0))+4)) = b(A)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	*I(p.Add(a, u(l0))) = q
	r = l0 + 4
	if q != 0 {
		s = r
		goto k
	}
	j = r
	goto j
d:
	d = l
	goto e
f:
	o = 4
	goto g
l:
	Fn28794(m, l0, l1, t)
	a = m.M
	goto m
}
func Fn29049(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, k, c, l, d, n, o, q, r, s, t, w, x i
	var y, e i
	var z j
	_ = x
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		e = 0
		goto b
	}
	c = Fn9013(m, 9272, 9685386)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = Fn24075(m, c, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	s = Fn24124(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	x = Fn28729(m, w+5216, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = d
b:
	return e
a:
	return 0
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	m.T0[q].(func(*base.Module, i))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	o = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9016(m, c)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn29143(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn29142(m, l0, d<<(uint(h)%32))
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
	g = 11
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
func Fn29165(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn29138(m, l0, d<<(uint(h)%32))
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
	g = 2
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
func Fn29206(m *base.Module, l0 int32, l1 int32) int32 {
	var A u
	a := m.M
	var c, B, n, o, e, q, f, C, b, r, s, D, t, g, h, E i
	var j, w, x, F, G, H, d, J, y, k, z, l, K, L i
	_, _ = C, L
	c = l0 + 16
	B = Fn9563(m, c, 0)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto a
	}
	o = l0 + 4
	e = n
	q = o
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	C = base.B2i32(u(f) < u(l1))
	if u(f) < u(l1) {
		goto d
	}
	b = e
e:
	if u(f) < u(l1) {
		goto f
	}
	r = 0
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 4)))
	if s != 0 {
		e = s
		q = b
		goto c
	}
	if b == o {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(l1) < u(D) {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+4))
	if t != 0 {
		goto h
	}
	g = b
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != E {
		g = h
		goto i
	}
	x = h
j:
	F = *I(p.Add(a, u(l0)))
	if F != b {
		goto k
	}
	*I(p.Add(a, u(l0))) = x
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = G + -1
	H = *I(p.Add(a, v(u(l0))+4))
	Fn15374(m, H, b)
	a = m.M
	Fn9018(m, b, 28)
	a = m.M
a:
	if B != 0 {
		goto b
	}
l:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	y = 0
	k = d & 2147483647
	if k == 1 {
		goto m
	}
	z = d + -1
n:
	if k == 2147483647 {
		goto o
	}
	l = z
p:
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d), base.Ui32(l)))
	if d != K {
		goto l
	}
	if l != 0 {
		goto b
	}
	if J != 0 {
		goto q
	}
	if -1 < d {
		goto b
	}
q:
	L = Fn9368(m, c, k)
	a = m.M
b:
	return 0
d:
	b = q
	goto e
f:
	r = 4
	goto g
h:
	j = t
r:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if w != 0 {
		j = w
		goto r
	}
	x = j
	goto j
m:
	z = y
	goto n
o:
	l = y
	goto p
}
func Fn29703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, w, x, y, z, f, d i
	var g, h, A, B, C, D, E, F, G, e, H i
	var K j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn29704(m, l0, (l-n)>>3+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn29705(m, c+12, o, (r-s)>>3, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = K
	x = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = x + 8
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	d = z - f
	g = y - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, g, f, d)
b:
	*I(p.Add(a, v(u(b))+4)) = g
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = h
	A = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+4)) = h
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, v(u(b))+8)) = B
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = E
	*I(p.Add(a, v(u(b))+12)) = D
	F = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = F
	G = *I(p.Add(a, v(u(l0))+4))
	Fn29710(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, H-e)
	a = m.M
c:
	m.G0 = c + 32
	return G
a:
	return 0
}
func Fn29750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, n, g, k, b, y, c, z, A, o, B, e, C, E, q, F i
	var r, h, j, l, s, t, w, x i
	var G, H, J, K, L, N, O, P d
	f = l1
	n = l2
	g = (l2 - l1) >> 4
a:
	if g == 0 {
		goto b
	}
	k = i(u(g) >> 1)
	b = f + k<<4
	y = m.G0
	c = y - 16
	m.G0 = c
	G = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = G
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, u(c))) = H
	z = Fn29370(m, c+8, c)
	a = m.M
	if z == 0 {
		goto c
	}
	A = Fn29770(m, b, l3)
	a = m.M
	o = A
d:
	m.G0 = c + 16
	if o == 0 {
		goto e
	}
	f = b + 16
	g = g + (k ^ -1)
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = f
	return
f:
	F = Fn29779(m, f, l3, (b-f)>>4, l4, l5)
	a = m.M
	r = b + 16
	h = r
	j = (n - r) >> 4
g:
	if j == 0 {
		goto h
	}
	l = i(u(j) >> 1)
	s = h + l<<4
	t = Fn29759(m, l3, s)
	a = m.M
	if t != 0 {
		goto i
	}
	w = j + (l ^ -1)
j:
	if t != 0 {
		goto k
	}
	x = s + 16
l:
	h = x
	j = w
	goto g
e:
	B = m.G0
	e = B - 16
	m.G0 = e
	L = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = L
	N = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(e))) = N
	C = Fn29370(m, e+8, e)
	a = m.M
	if C == 0 {
		goto m
	}
	E = Fn29770(m, l3, b)
	a = m.M
	q = E
n:
	m.G0 = e + 16
	if q != 0 {
		n = b
		g = k
		goto a
	}
	goto f
c:
	J = *D(p.Add(a, v(u(c))+8))
	K = *D(p.Add(a, u(c)))
	o = base.F64_lt(J, K)
	goto d
m:
	O = *D(p.Add(a, v(u(e))+8))
	P = *D(p.Add(a, u(e)))
	q = base.F64_lt(O, P)
	goto n
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	*I(p.Add(a, u(l0))) = F
	return
i:
	w = l
	goto j
k:
	x = h
	goto l
}
func Fn29953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, w, x, y, z, f, d i
	var g, h, A, B, C, D, E, F, G, e, H i
	var K j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn29954(m, l0, (l-n)>>3+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn29955(m, c+12, o, (r-s)>>3, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = K
	x = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = x + 8
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	d = z - f
	g = y - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, g, f, d)
b:
	*I(p.Add(a, v(u(b))+4)) = g
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = h
	A = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+4)) = h
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, v(u(b))+8)) = B
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = E
	*I(p.Add(a, v(u(b))+12)) = D
	F = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = F
	G = *I(p.Add(a, v(u(l0))+4))
	Fn29958(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, H-e)
	a = m.M
c:
	m.G0 = c + 32
	return G
a:
	return 0
}
func Fn30141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, w, x, y, z, f, d i
	var g, h, A, B, C, D, E, F, G, e, H i
	var K j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn30142(m, l0, (l-n)>>3+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn30143(m, c+12, o, (r-s)>>3, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = K
	x = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = x + 8
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	d = z - f
	g = y - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, g, f, d)
b:
	*I(p.Add(a, v(u(b))+4)) = g
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = h
	A = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+4)) = h
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, v(u(b))+8)) = B
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = E
	*I(p.Add(a, v(u(b))+12)) = D
	F = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = F
	G = *I(p.Add(a, v(u(l0))+4))
	Fn30148(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, H-e)
	a = m.M
c:
	m.G0 = c + 32
	return G
a:
	return 0
}
func Fn30188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, f, d, e, b, g, h, j, k, l, n, o, q i
	c = l1
	f = l2
	d = (l2 - l1) >> 4
b:
	if d == 0 {
		goto c
	}
	e = i(u(d) >> 1)
	b = c + e<<4
	g = Fn30197(m, b, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	c = b + 16
	d = d + (e ^ -1)
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = c
	return
e:
	l = Fn30219(m, c, b, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn30220(m, b+16, f, l3, l4, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = o
	*I(p.Add(a, u(l0))) = l
	return
d:
	j = Fn30197(m, l3, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		f = b
		d = e
		goto b
	}
	goto e
a:
	return
}
func Fn30939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, e, f, g i
	var k, l, n, o j
	b = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = k
	c = 24
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
	d = 10841320
	*I(p.Add(a, v(u(l0))+8)) = d
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = n
	e = 48
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = o
	*I(p.Add(a, v(u(l0))+32)) = d
	f = 56
	base.MemoryCopy(m, l0+f, l1+f, i(49))
	g = 112
	base.MemoryCopy(m, l0+g, l1+g, i(49))
	return l0
}
func Fn31311(m *base.Module, l0 int32) {
	a := m.M
	var s, z, d, c, j, A, t, C, k, D, l, E, F, w, x, e i
	var f, n, o, G, g, J, y, K, L, q, r, N, O, P i
	s = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(s)
	c = s
	j = 56
	for {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		t = *I(p.Add(a, u(l0)))
		C = base.I32_div_s(A-t, i(80))
		if u(C) <= u(c) {
			break
		}
		k = t + j
		D = *I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4)))
		if D != 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			if 1 < u(l) {
			} else {
				E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14+l)), 0, 1))))
				if E != 0 {
				} else {
					F = *I(p.Add(a, u(l0)))
					w = *I(p.Add(a, base.MemoryEA(m, v(u(F+c*80)), 24, 4)))
					x = c
					e = w
					f = w
					n = 1
					for {
						o = Fn31548(m, l0, l, x)
						a = m.M
						G = *I(p.Add(a, u(l0)))
						g = G + o*80
						J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
						if J == f {
						} else {
							if n&1 != 0 {
							} else {
								y = 1
								Fn31549(m, l0, e, f+-1, y)
								a = m.M
								Fn31549(m, l0, e+y, f, 2)
								a = m.M
							}
						}
						if o == c {
							break
						}
						K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
						switch K {
						case 0:
							L = *I(p.Add(a, v(u(g))+24))
							q = L
							r = 1
						case 1:
							q = e
							r = 0
						default:
							q = e
							r = n
						}
						N = *I(p.Add(a, v(u(g))+24))
						x = o
						e = q
						f = N
						n = r
						continue
						break
					}
					O = *I(p.Add(a, u(k)))
					P = 1
					*B(p.Add(a, base.MemoryEA(m, v(u(d+14+O)), 0, 1))) = b(P)
				}
			}
		}
		c = c + 1
		j = j + 80
		continue
		break
	}
	m.G0 = d + 16
	return
}
func Fn31389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, f, h, k, l, e, n, o, q, r, s, g, b, x, t i
	var y, z d
	var A, B j
	w = base.I32_div_s(l2+-2, i(2))
	c = l0
	f = 0
	for {
		h = 1
		k = f << (uint(h) % 32)
		l = k | h
		e = c + f<<5
		n = e + 32
		o = k + 2
		if o < l2 {
			y = *D(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
			q = base.F64_gt(y, z)
			if q != 0 {
				r = o
			} else {
				r = l
			}
			if q != 0 {
				s = e + 64
			} else {
				s = n
			}
			g = r
			b = s
		} else {
			g = l
			b = n
		}
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
		A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = A
		t = 24
		B = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = B
		if g <= w {
			c = b
			f = g
			continue
		}
		break
		break
	}
	return b
}
func Fn31392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, k, l, n, o, q, r, s, t, b, w, x, d, g, y i
	var z, A, e, B, C, f, D i
	var E, F, G j
	h = m.G0
	c = h - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(k-l, i(40))
	o = Fn31394(m, l0, n+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	t = base.I32_div_s(r-s, i(40))
	b = Fn31395(m, c+12, o, t, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = Fn31398(m, x, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 10842776
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = E
	g = 32
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = F
	*I(p.Add(a, v(u(d))+16)) = 10841320
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = y + 40
	Fn31396(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+4))
	Fn31403(m, b)
	a = m.M
	f = *I(p.Add(a, u(b)))
	if f == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, f, D-f)
	a = m.M
c:
	m.G0 = c + 32
	return C
a:
	return 0
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn31403(m, b)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, e, B-e)
	a = m.M
d:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn31658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, q, r, h, s, t, c, d, w, j, x, b, y, z i
	var k, l, A, C, D, n, E, F, e, G, H, J, K, L i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>2)&1073741820)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	c = 0
	d = 24
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	x = base.I32_div_s(w-j, i(80))
	if !(u(c) < u(x)) {
		return -1
	}
	b = j + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z == 0 {
		goto a
	}
	k = b + -24
	l = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(n)>>2)&1073741820)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	e = E + n&15*248 + F*104 + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch G + -2 {
	case 0, 2:
		goto c
	default:
	}
a:
	c = c + 1
	d = d + 80
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+h&15*248+t*104+40)), 88, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if H == J {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if K != 0 {
		goto a
	}
d:
	L = *I(p.Add(a, u(b)))
	return L
}
func Fn32082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, q, r, h, s, t, c, d, w, j, x, b, y, z i
	var k, l, A, C, D, n, E, F, e, G, H, J, K, L i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>2)&1073741820)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	c = 0
	d = 24
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	x = base.I32_div_s(w-j, i(80))
	if !(u(c) < u(x)) {
		return -1
	}
	b = j + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z == 0 {
		goto a
	}
	k = b + -24
	l = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(n)>>2)&1073741820)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	e = E + n&15*248 + F*104 + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch G + -2 {
	case 0, 2:
		goto c
	default:
	}
a:
	c = c + 1
	d = d + 80
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+h&15*248+t*104+40)), 88, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if H == J {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if K != 0 {
		goto a
	}
d:
	L = *I(p.Add(a, u(b)))
	return L
}
func Fn32174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, w, x, y, z, f, d i
	var g, h, A, B, C, D, E, F, G, e, H i
	var K j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn32175(m, l0, (l-n)>>3+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn32176(m, c+12, o, (r-s)>>3, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = K
	x = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = x + 8
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	d = z - f
	g = y - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, g, f, d)
b:
	*I(p.Add(a, v(u(b))+4)) = g
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = h
	A = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+4)) = h
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, v(u(b))+8)) = B
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = E
	*I(p.Add(a, v(u(b))+12)) = D
	F = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = F
	G = *I(p.Add(a, v(u(l0))+4))
	Fn32181(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, H-e)
	a = m.M
c:
	m.G0 = c + 32
	return G
a:
	return 0
}
func Fn32572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, q, r, h, s, t, c, d, w, j, x, b, y, z i
	var k, l, A, C, D, n, E, F, e, G, H, J, K, L i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>2)&1073741820)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	c = 0
	d = 24
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	x = base.I32_div_s(w-j, i(80))
	if !(u(c) < u(x)) {
		return -1
	}
	b = j + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z == 0 {
		goto a
	}
	k = b + -24
	l = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(n)>>2)&1073741820)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	e = E + n&15*248 + F*104 + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch G + -2 {
	case 0, 2:
		goto c
	default:
	}
a:
	c = c + 1
	d = d + 80
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+h&15*248+t*104+40)), 88, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if H == J {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if K != 0 {
		goto a
	}
d:
	L = *I(p.Add(a, u(b)))
	return L
}
func Fn32717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, q, r, h, s, t, c, d, w, j, x, b, y, z i
	var k, l, A, C, D, n, E, F, e, G, H, J, K, L i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>2)&1073741820)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	c = 0
	d = 24
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	x = base.I32_div_s(w-j, i(80))
	if !(u(c) < u(x)) {
		return -1
	}
	b = j + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z == 0 {
		goto a
	}
	k = b + -24
	l = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(n)>>2)&1073741820)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	e = E + n&15*248 + F*104 + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch G + -2 {
	case 0, 2:
		goto c
	default:
	}
a:
	c = c + 1
	d = d + 80
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+h&15*248+t*104+40)), 88, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if H == J {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if K != 0 {
		goto a
	}
d:
	L = *I(p.Add(a, u(b)))
	return L
}
func Fn32873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, q, b, c, r i
	var f, g, h, j, s, t, w, x, y, z, A, B, k, l, n, o d
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	h = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(b))+8)) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	s = *D(p.Add(a, v(u(l0))+8))
	if base.F64_ne(s, d(1.7976931348623157e+308)) != 0 {
		c = e
		goto a
	}
	t = *D(p.Add(a, v(u(l0))+16))
	if base.F64_ne(t, d(1.7976931348623157e+308)) != 0 {
		c = e
		goto a
	}
	w = *D(p.Add(a, v(u(l0))+32))
	if base.F64_ne(w, d(-1.7976931348623157e+308)) != 0 {
		c = e
		goto a
	}
	x = *D(p.Add(a, v(u(l0))+40))
	c = base.F64_eq(x, d(-1.7976931348623157e+308))
a:
	if c != 0 {
		k = f
		l = g
		n = h
		o = j
		goto b
	}
	Fn32876(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	y = *D(p.Add(a, v(u(b))+24))
	z = *D(p.Add(a, v(u(b))+16))
	A = *D(p.Add(a, v(u(b))+8))
	B = *D(p.Add(a, u(b)))
	k = B
	l = z
	n = A
	o = y
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = o
	*D(p.Add(a, v(u(l1))+32)) = l
	*D(p.Add(a, v(u(l1))+16)) = n
	*D(p.Add(a, v(u(l1))+8)) = k
	m.G0 = b + 32
	return
c:
	return
}
func Fn32987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, e, f, g i
	var k, l, n, o j
	b = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = k
	c = 24
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
	d = 10841392
	*I(p.Add(a, v(u(l0))+8)) = d
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = n
	e = 48
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = o
	*I(p.Add(a, v(u(l0))+32)) = d
	f = 56
	base.MemoryCopy(m, l0+f, l1+f, i(49))
	g = 112
	base.MemoryCopy(m, l0+g, l1+g, i(49))
	return l0
}
func Fn33328(m *base.Module, l0 int32) {
	a := m.M
	var s, z, d, c, j, A, t, C, k, D, l, E, F, w, x, e i
	var f, n, o, G, g, J, y, K, L, q, r, N, O, P i
	s = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(s)
	c = s
	j = 56
	for {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		t = *I(p.Add(a, u(l0)))
		C = base.I32_div_s(A-t, i(80))
		if u(C) <= u(c) {
			break
		}
		k = t + j
		D = *I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4)))
		if D != 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			if 1 < u(l) {
			} else {
				E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14+l)), 0, 1))))
				if E != 0 {
				} else {
					F = *I(p.Add(a, u(l0)))
					w = *I(p.Add(a, base.MemoryEA(m, v(u(F+c*80)), 24, 4)))
					x = c
					e = w
					f = w
					n = 1
					for {
						o = Fn33488(m, l0, l, x)
						a = m.M
						G = *I(p.Add(a, u(l0)))
						g = G + o*80
						J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
						if J == f {
						} else {
							if n&1 != 0 {
							} else {
								y = 1
								Fn33489(m, l0, e, f+-1, y)
								a = m.M
								Fn33489(m, l0, e+y, f, 2)
								a = m.M
							}
						}
						if o == c {
							break
						}
						K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
						switch K {
						case 0:
							L = *I(p.Add(a, v(u(g))+24))
							q = L
							r = 1
						case 1:
							q = e
							r = 0
						default:
							q = e
							r = n
						}
						N = *I(p.Add(a, v(u(g))+24))
						x = o
						e = q
						f = N
						n = r
						continue
						break
					}
					O = *I(p.Add(a, u(k)))
					P = 1
					*B(p.Add(a, base.MemoryEA(m, v(u(d+14+O)), 0, 1))) = b(P)
				}
			}
		}
		c = c + 1
		j = j + 80
		continue
		break
	}
	m.G0 = d + 16
	return
}
func Fn33374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, f, h, k, l, e, n, o, q, r, s, g, b, x, t i
	var y, z d
	var A, B j
	w = base.I32_div_s(l2+-2, i(2))
	c = l0
	f = 0
	for {
		h = 1
		k = f << (uint(h) % 32)
		l = k | h
		e = c + f<<5
		n = e + 32
		o = k + 2
		if o < l2 {
			y = *D(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
			q = base.F64_gt(y, z)
			if q != 0 {
				r = o
			} else {
				r = l
			}
			if q != 0 {
				s = e + 64
			} else {
				s = n
			}
			g = r
			b = s
		} else {
			g = l
			b = n
		}
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
		A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = A
		t = 24
		B = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = B
		if g <= w {
			c = b
			f = g
			continue
		}
		break
		break
	}
	return b
}
func Fn33377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, k, l, n, o, q, r, s, t, b, w, x, d, g, y i
	var z, A, e, B, C, f, D i
	var E, F, G j
	h = m.G0
	c = h - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(k-l, i(40))
	o = Fn33379(m, l0, n+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	t = base.I32_div_s(r-s, i(40))
	b = Fn33380(m, c+12, o, t, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = Fn31398(m, x, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 10842776
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = E
	g = 32
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = F
	*I(p.Add(a, v(u(d))+16)) = 10841392
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = y + 40
	Fn33381(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+4))
	Fn33386(m, b)
	a = m.M
	f = *I(p.Add(a, u(b)))
	if f == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, f, D-f)
	a = m.M
c:
	m.G0 = c + 32
	return C
a:
	return 0
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn33386(m, b)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, e, B-e)
	a = m.M
d:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn33593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, q, r, h, s, t, c, d, w, j, x, b, y, z i
	var k, l, A, C, D, n, E, F, e, G, H, J, K, L i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>2)&1073741820)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	c = 0
	d = 24
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	x = base.I32_div_s(w-j, i(80))
	if !(u(c) < u(x)) {
		return -1
	}
	b = j + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z == 0 {
		goto a
	}
	k = b + -24
	l = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(n)>>2)&1073741820)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	e = E + n&15*248 + F*104 + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch G + -2 {
	case 0, 2:
		goto c
	default:
	}
a:
	c = c + 1
	d = d + 80
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+h&15*248+t*104+40)), 88, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if H == J {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if K != 0 {
		goto a
	}
d:
	L = *I(p.Add(a, u(b)))
	return L
}
func Fn33729(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var G, b, H, h, z, I, r, A, B, C, l, s, K i
	var t, e, w, x, L, N, n, o, q, O, P, f, D, E, c, k j
	var g, y, F j
	var Q d
	G = m.G0
	b = G - 48
	m.G0 = b
	H = m.G0
	h = H - 16
	m.G0 = h
	t = base.I64_reinterpret_f64(l0)
	e = t & 4503599627370495
	w = j(v(t)>>52) & 2047
	if w == 0 {
		goto e
	}
	if w == 2047 {
		goto f
	}
	n = e << 60
	o = w + 15360
	q = j(v(e) >> 4)
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o<<48 | t&j(-9223372036854775807-1) | q
	m.G0 = h + 16
	O = *J(p.Add(a, u(b)))
	P = *J(p.Add(a, v(u(b))+8))
	Fn33730(m, b+16, O, P, b+47)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	E = 9223372036854775807
	c = D & E
	k = -1152921504606846976
	g = 4899634919602388991
	r = -1
	y = c & E
	F = 9223090561878065152
	if y == F {
		goto g
	}
	A = base.B2i32(v(F) < v(y))
h:
	if A != 0 {
		l = r
		goto a
	}
	if base.B2i32(k|f|(4899634919602388991|y) == 0) == 0 {
		goto i
	}
	s = 0
d:
	if s < 1 {
		goto j
	}
	Fn33731(m, 1475484, 41316)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
j:
	Q = Fn9604(m, f, D)
	a = m.M
	m.G0 = b + 48
	return Q
e:
	if base.B2i32(e == 0) == 0 {
		goto k
	}
	x = 0
	n = x
	o = x
	q = x
	goto b
f:
	n = e << 60
	o = 32767
	q = j(v(e) >> 4)
	goto b
k:
	z = base.I32_wrap_i64(base.I64_clz(e))
	Fn9606(m, h, e, 0, z+49)
	a = m.M
	L = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = *J(p.Add(a, u(h)))
	n = N
	o = base.I64_extend_i32_u(15372 - z)
	q = L ^ 281474976710656
	goto b
c:
	return d(0)
a:
	s = l
	goto d
g:
	A = base.B2i32(f != 0)
	goto h
i:
	if g&c < 0 {
		goto l
	}
	if c == g {
		goto m
	}
	B = base.B2i32(c < g)
n:
	if B != 0 {
		l = r
		goto a
	}
	s = base.B2i32(f^k|(c^g) != 0)
	goto d
l:
	if c == g {
		goto o
	}
	C = base.B2i32(g < c)
p:
	if C != 0 {
		l = r
		goto a
	}
	l = base.B2i32(f^k|(c^g) != 0)
	goto a
m:
	B = base.B2i32(v(f) < v(k))
	goto n
o:
	C = base.B2i32(v(k) < v(f))
	goto p
}
func Fn34032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, q, r, h, s, t, c, d, w, j, x, b, y, z i
	var k, l, A, C, D, n, E, F, e, G, H, J, K, L i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>2)&1073741820)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	c = 0
	d = 24
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	x = base.I32_div_s(w-j, i(80))
	if !(u(c) < u(x)) {
		return -1
	}
	b = j + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z == 0 {
		goto a
	}
	k = b + -24
	l = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(n)>>2)&1073741820)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	e = E + n&15*248 + F*104 + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch G + -2 {
	case 0, 2:
		goto c
	default:
	}
a:
	c = c + 1
	d = d + 80
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+h&15*248+t*104+40)), 88, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if H == J {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if K != 0 {
		goto a
	}
d:
	L = *I(p.Add(a, u(b)))
	return L
}
func Fn34127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, b, t, w, x, y, z, f, d i
	var g, h, A, B, C, D, E, F, G, e, H i
	var K j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn34128(m, l0, (l-n)>>3+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn34129(m, c+12, o, (r-s)>>3, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = K
	x = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = x + 8
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	d = z - f
	g = y - d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, g, f, d)
b:
	*I(p.Add(a, v(u(b))+4)) = g
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = h
	A = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+4)) = h
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, v(u(b))+8)) = B
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = E
	*I(p.Add(a, v(u(b))+12)) = D
	F = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = F
	G = *I(p.Add(a, v(u(l0))+4))
	Fn34134(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, H-e)
	a = m.M
c:
	m.G0 = c + 32
	return G
a:
	return 0
}
func Fn34556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, q, r, h, s, t, c, d, w, j, x, b, y, z i
	var k, l, A, C, D, n, E, F, e, G, H, J, K, L i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>2)&1073741820)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	c = 0
	d = 24
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	x = base.I32_div_s(w-j, i(80))
	if !(u(c) < u(x)) {
		return -1
	}
	b = j + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z == 0 {
		goto a
	}
	k = b + -24
	l = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(n)>>2)&1073741820)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	e = E + n&15*248 + F*104 + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch G + -2 {
	case 0, 2:
		goto c
	default:
	}
a:
	c = c + 1
	d = d + 80
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+h&15*248+t*104+40)), 88, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if H == J {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if K != 0 {
		goto a
	}
d:
	L = *I(p.Add(a, u(b)))
	return L
}
func Fn34701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, q, r, h, s, t, c, d, w, j, x, b, y, z i
	var k, l, A, C, D, n, E, F, e, G, H, J, K, L i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>2)&1073741820)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	c = 0
	d = 24
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	x = base.I32_div_s(w-j, i(80))
	if !(u(c) < u(x)) {
		return -1
	}
	b = j + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if z == 0 {
		goto a
	}
	k = b + -24
	l = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(n)>>2)&1073741820)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	e = E + n&15*248 + F*104 + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch G + -2 {
	case 0, 2:
		goto c
	default:
	}
a:
	c = c + 1
	d = d + 80
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s+h&15*248+t*104+40)), 88, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if H == J {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if K != 0 {
		goto a
	}
d:
	L = *I(p.Add(a, u(b)))
	return L
}
func Fn35098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, n, o, q, r, s, b, t, g, w, x, e, h, f i
	var c, j, y, z, A, B, C, D, E, F, G i
	k = m.G0
	d = k - 32
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = Fn35099(m, l0, (l-n)>>2+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	b = Fn35100(m, d+12, o, (r-s)>>2, l0+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = g + 4
	x = *I(p.Add(a, v(u(b))+4))
	e = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	f = x + (e - h)
	c = 0
b:
	j = e + c
	if j == h {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 4))) = y
	c = c + 4
	goto b
a:
	return 0
d:
	F = *I(p.Add(a, v(u(l0))+4))
	Fn35105(m, b)
	a = m.M
	G = *I(p.Add(a, u(b)))
	Fn9058(m, G)
	a = m.M
	m.G0 = d + 32
	return F
c:
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, v(u(l0))+4)) = e
	z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(b))+4)) = z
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
	goto d
}
func Fn36078(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, h, j, b, k, l, n, o, q, r, e, s, t, w i
	var x, y, c, z, A, B i
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h&-4 != 4 {
		goto c
	}
	b = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		goto c
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	e = m.T0[r].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = x
	if c == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	m.T0[A].(func(*base.Module, i))(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
c:
	return
a:
	return
}
func Fn36094(m *base.Module, l0 int32) {
	a := m.M
	var s, z, d, c, j, A, t, C, k, D, l, E, F, w, x, e i
	var f, n, o, G, g, J, y, K, L, q, r, N, O, P i
	s = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(s)
	c = s
	j = 56
	for {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		t = *I(p.Add(a, u(l0)))
		C = base.I32_div_s(A-t, i(80))
		if u(C) <= u(c) {
			break
		}
		k = t + j
		D = *I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4)))
		if D != 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			if 1 < u(l) {
			} else {
				E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14+l)), 0, 1))))
				if E != 0 {
				} else {
					F = *I(p.Add(a, u(l0)))
					w = *I(p.Add(a, base.MemoryEA(m, v(u(F+c*80)), 24, 4)))
					x = c
					e = w
					f = w
					n = 1
					for {
						o = Fn36398(m, l0, l, x)
						a = m.M
						G = *I(p.Add(a, u(l0)))
						g = G + o*80
						J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
						if J == f {
						} else {
							if n&1 != 0 {
							} else {
								y = 1
								Fn36399(m, l0, e, f+-1, y)
								a = m.M
								Fn36399(m, l0, e+y, f, 2)
								a = m.M
							}
						}
						if o == c {
							break
						}
						K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
						switch K {
						case 0:
							L = *I(p.Add(a, v(u(g))+24))
							q = L
							r = 1
						case 1:
							q = e
							r = 0
						default:
							q = e
							r = n
						}
						N = *I(p.Add(a, v(u(g))+24))
						x = o
						e = q
						f = N
						n = r
						continue
						break
					}
					O = *I(p.Add(a, u(k)))
					P = 1
					*B(p.Add(a, base.MemoryEA(m, v(u(d+14+O)), 0, 1))) = b(P)
				}
			}
		}
		c = c + 1
		j = j + 80
		continue
		break
	}
	m.G0 = d + 16
	return
}
func Fn36141(m *base.Module, l0 int32) {
	a := m.M
	var s, z, d, c, j, A, t, C, k, D, l, E, F, w, x, e i
	var f, n, o, G, g, J, y, K, L, q, r, N, O, P i
	s = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(s)
	c = s
	j = 56
	for {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		t = *I(p.Add(a, u(l0)))
		C = base.I32_div_s(A-t, i(80))
		if u(C) <= u(c) {
			break
		}
		k = t + j
		D = *I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4)))
		if D != 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			if 1 < u(l) {
			} else {
				E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14+l)), 0, 1))))
				if E != 0 {
				} else {
					F = *I(p.Add(a, u(l0)))
					w = *I(p.Add(a, base.MemoryEA(m, v(u(F+c*80)), 24, 4)))
					x = c
					e = w
					f = w
					n = 1
					for {
						o = Fn36224(m, l0, l, x)
						a = m.M
						G = *I(p.Add(a, u(l0)))
						g = G + o*80
						J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
						if J == f {
						} else {
							if n&1 != 0 {
							} else {
								y = 1
								Fn36225(m, l0, e, f+-1, y)
								a = m.M
								Fn36225(m, l0, e+y, f, 2)
								a = m.M
							}
						}
						if o == c {
							break
						}
						K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
						switch K {
						case 0:
							L = *I(p.Add(a, v(u(g))+24))
							q = L
							r = 1
						case 1:
							q = e
							r = 0
						default:
							q = e
							r = n
						}
						N = *I(p.Add(a, v(u(g))+24))
						x = o
						e = q
						f = N
						n = r
						continue
						break
					}
					O = *I(p.Add(a, u(k)))
					P = 1
					*B(p.Add(a, base.MemoryEA(m, v(u(d+14+O)), 0, 1))) = b(P)
				}
			}
		}
		c = c + 1
		j = j + 80
		continue
		break
	}
	m.G0 = d + 16
	return
}
func Fn36215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn36207(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn36306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn36298(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn36602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, h, j, k, l, d, n, o, e, q, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if b == 0 {
		goto b
	}
	f = Fn16390(m, b, 20000, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
b:
	c = Fn36535(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn36536(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 1 {
		goto d
	}
	Fn36537(m, l0, l1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	e = Fn9036(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = Fn9036(m, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706668
	Fn9040(m, d, 9706680, 3542)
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
func Fn36603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, h, j, k, l, d, n, o, e, q, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if b == 0 {
		goto b
	}
	f = Fn16390(m, b, 20000, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
b:
	c = Fn36535(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn36536(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 3 {
		goto d
	}
	Fn36539(m, l0, l1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	e = Fn9036(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = Fn9036(m, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706668
	Fn9040(m, d, 9706680, 3542)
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
func Fn36609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, h, j, k, l, d, n, o, e, q, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if b == 0 {
		goto b
	}
	f = Fn16390(m, b, 20000, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
b:
	c = Fn36544(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn36545(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 1 {
		goto d
	}
	Fn36546(m, l0, l1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	e = Fn9036(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = Fn9036(m, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706668
	Fn9040(m, d, 9706680, 3542)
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
func Fn36610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, h, j, k, l, d, n, o, e, q, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if b == 0 {
		goto b
	}
	f = Fn16390(m, b, 20000, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
b:
	c = Fn36544(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn36545(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 3 {
		goto d
	}
	Fn36548(m, l0, l1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	e = Fn9036(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = Fn9036(m, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706668
	Fn9040(m, d, 9706680, 3542)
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
func Fn36764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, j, k, c, l, n, d, e, o, q, r i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	b = g
b:
	if b == f {
		goto c
	}
	Fn23634(m, l2, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = b + 32
	goto b
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	c = j + -64
d:
	if c+32 == k {
		goto e
	}
	Fn23634(m, l2, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = c + -32
		goto d
	}
a:
	return
e:
	n = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, u(l0)))
	e = 5
	o = *I(p.Add(a, v(u(l1))+4))
	q = *I(p.Add(a, u(l1)))
	if 3 < u((n-d)>>(uint(e)%32)+(o-q)>>(uint(e)%32)+-1) {
		goto f
	}
	Fn23634(m, l2, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	return
}
func Fn38086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, g, s, t, d, w, h, x, y, z i
	var e, A, j, C, D, E, F, G, f, H, J, K, L, N, O, P i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = k
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == l {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch n + -1 {
	case 0, 2:
		goto d
	case 1:
		goto e
	case 3:
		goto f
	default:
	}
a:
	c = c + 168
	goto b
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 9, 1))))
	return P
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1, 1))))
	if J != 70 {
		goto g
	}
	K = 1
	*B(p.Add(a, v(u(f))+9)) = b(K)
h:
	goto a
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	if j == 70 {
		goto i
	}
	if j != 48 {
		goto j
	}
i:
	C = 1
	*B(p.Add(a, v(u(e))+9)) = b(C)
k:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(F)
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	g = q + r*44
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	t = *I(p.Add(a, v(u(g))+28))
	if s != t {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if h == 70 {
		goto l
	}
	if h != 48 {
		goto m
	}
l:
	x = 1
	*B(p.Add(a, v(u(d))+9)) = b(x)
n:
	goto a
m:
	y = i(*B(p.Add(a, u(d))))
	if 246 < u((y+-58)&255) {
		goto o
	}
	z = 49
	*B(p.Add(a, u(d))) = b(z)
o:
	goto n
j:
	D = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((D+-58)&255) {
		goto p
	}
	E = 49
	*B(p.Add(a, v(u(e))+1)) = b(E)
p:
	goto k
g:
	L = i(*B(p.Add(a, v(u(f))+1)))
	if 245 < u((L+-58)&255) {
		goto q
	}
	N = 48
	*B(p.Add(a, v(u(f))+1)) = b(N)
q:
	goto h
}
func Fn38395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, g, s, t, d, w, h, x, y, z i
	var e, A, j, C, D, E, F, G, f, H, J, K, L, N, O, P i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = k
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == l {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch n + -1 {
	case 0, 2:
		goto d
	case 1:
		goto e
	case 3:
		goto f
	default:
	}
a:
	c = c + 168
	goto b
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 9, 1))))
	return P
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1, 1))))
	if J != 70 {
		goto g
	}
	K = 1
	*B(p.Add(a, v(u(f))+9)) = b(K)
h:
	goto a
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	if j == 70 {
		goto i
	}
	if j != 48 {
		goto j
	}
i:
	C = 1
	*B(p.Add(a, v(u(e))+9)) = b(C)
k:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(F)
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	g = q + r*44
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	t = *I(p.Add(a, v(u(g))+28))
	if s != t {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if h == 70 {
		goto l
	}
	if h != 48 {
		goto m
	}
l:
	x = 1
	*B(p.Add(a, v(u(d))+9)) = b(x)
n:
	goto a
m:
	y = i(*B(p.Add(a, u(d))))
	if 246 < u((y+-58)&255) {
		goto o
	}
	z = 49
	*B(p.Add(a, u(d))) = b(z)
o:
	goto n
j:
	D = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((D+-58)&255) {
		goto p
	}
	E = 49
	*B(p.Add(a, v(u(e))+1)) = b(E)
p:
	goto k
g:
	L = i(*B(p.Add(a, v(u(f))+1)))
	if 245 < u((L+-58)&255) {
		goto q
	}
	N = 48
	*B(p.Add(a, v(u(f))+1)) = b(N)
q:
	goto h
}
func Fn38683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, g, s, t, d, w, h, x, y, z i
	var e, A, j, C, D, E, F, G, f, H, J, K, L, N, O, P i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = k
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == l {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch n + -1 {
	case 0, 2:
		goto d
	case 1:
		goto e
	case 3:
		goto f
	default:
	}
a:
	c = c + 168
	goto b
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 9, 1))))
	return P
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1, 1))))
	if J != 70 {
		goto g
	}
	K = 1
	*B(p.Add(a, v(u(f))+9)) = b(K)
h:
	goto a
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	if j == 70 {
		goto i
	}
	if j != 48 {
		goto j
	}
i:
	C = 1
	*B(p.Add(a, v(u(e))+9)) = b(C)
k:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(F)
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	g = q + r*44
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	t = *I(p.Add(a, v(u(g))+28))
	if s != t {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if h == 70 {
		goto l
	}
	if h != 48 {
		goto m
	}
l:
	x = 1
	*B(p.Add(a, v(u(d))+9)) = b(x)
n:
	goto a
m:
	y = i(*B(p.Add(a, u(d))))
	if 246 < u((y+-58)&255) {
		goto o
	}
	z = 49
	*B(p.Add(a, u(d))) = b(z)
o:
	goto n
j:
	D = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((D+-58)&255) {
		goto p
	}
	E = 49
	*B(p.Add(a, v(u(e))+1)) = b(E)
p:
	goto k
g:
	L = i(*B(p.Add(a, v(u(f))+1)))
	if 245 < u((L+-58)&255) {
		goto q
	}
	N = 48
	*B(p.Add(a, v(u(f))+1)) = b(N)
q:
	goto h
}
func Fn38926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, g, s, t, d, w, h, x, y, z i
	var e, A, j, C, D, E, F, G, f, H, J, K, L, N, O, P i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = k
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == l {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch n + -1 {
	case 0, 2:
		goto d
	case 1:
		goto e
	case 3:
		goto f
	default:
	}
a:
	c = c + 168
	goto b
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 9, 1))))
	return P
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1, 1))))
	if J != 70 {
		goto g
	}
	K = 1
	*B(p.Add(a, v(u(f))+9)) = b(K)
h:
	goto a
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	if j == 70 {
		goto i
	}
	if j != 48 {
		goto j
	}
i:
	C = 1
	*B(p.Add(a, v(u(e))+9)) = b(C)
k:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(F)
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	g = q + r*44
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	t = *I(p.Add(a, v(u(g))+28))
	if s != t {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if h == 70 {
		goto l
	}
	if h != 48 {
		goto m
	}
l:
	x = 1
	*B(p.Add(a, v(u(d))+9)) = b(x)
n:
	goto a
m:
	y = i(*B(p.Add(a, u(d))))
	if 246 < u((y+-58)&255) {
		goto o
	}
	z = 49
	*B(p.Add(a, u(d))) = b(z)
o:
	goto n
j:
	D = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((D+-58)&255) {
		goto p
	}
	E = 49
	*B(p.Add(a, v(u(e))+1)) = b(E)
p:
	goto k
g:
	L = i(*B(p.Add(a, v(u(f))+1)))
	if 245 < u((L+-58)&255) {
		goto q
	}
	N = 48
	*B(p.Add(a, v(u(f))+1)) = b(N)
q:
	goto h
}
func Fn39873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, h, d, b, c, f, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(g-e, i(80))
	d = h
	b = e + 48
c:
	if d == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	if l2 < l1 {
		goto e
	}
	if c < l1 {
		goto a
	}
	if c <= l2 {
		goto b
	}
a:
	d = d + -1
	b = b + 80
	goto c
d:
	return
b:
	if l3 != 1 {
		goto f
	}
	f = b + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = j + 1
	goto a
e:
	if l1 <= c {
		goto b
	}
	if l2 < c {
		goto a
	}
	goto b
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k + 1
	goto a
}
func Fn39908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, r, c, s, d, t, w i
	var x, y, z, A, B, C i
	var D, E j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = e + -28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-212)), 0, 4)))
	if l != o {
		goto b
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	c = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+92)) = t + 1
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return B
	}
a:
	return 0
}
func Fn39927(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, g, l, n, y, o, c, f, h, z, q, A, e, C, E i
	var r, j, k, F, s, t, G i
	var H, J d
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if w == 1 {
		x = *I(p.Add(a, v(u(l0))+12))
		return x
	}
	g = *I(p.Add(a, v(u(l0))+8))
	l = g + 24
	n = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if l != y {
		goto b
	}
	o = 0
c:
	c = l
	f = n
	h = o
a:
	switch h {
	case 0:
		goto d
	default:
	}
	q = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	H = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = H
	J = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(e))) = J
	C = Fn29370(m, e+8, e)
	a = m.M
	if C == q {
		r = q
		goto e
	}
	E = Fn29440(m, g, c)
	a = m.M
	r = E
e:
	m.G0 = e + 16
	if r == 0 {
		goto f
	}
	j = c + 24
	k = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if j == F {
		goto g
	}
	s = j
	t = k
h:
	c = s
	f = t
	h = 1
	goto a
b:
	o = 1
	goto c
g:
	c = j
	f = k
	h = 0
	goto a
f:
	G = 1
	*B(p.Add(a, v(u(l0))+16)) = b(G)
	*I(p.Add(a, v(u(l0))+12)) = c
	return c
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	s = z + 24
	t = f
	goto h
}
func Fn40091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, r, c, s, d, t, w i
	var x, y, z, A, B, C i
	var D, E j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = e + -28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-212)), 0, 4)))
	if l != o {
		goto b
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	c = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+92)) = t + 1
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return B
	}
a:
	return 0
}
func Fn40115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, h, d, b, c, f, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(g-e, i(80))
	d = h
	b = e + 48
c:
	if d == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	if l2 < l1 {
		goto e
	}
	if c < l1 {
		goto a
	}
	if c <= l2 {
		goto b
	}
a:
	d = d + -1
	b = b + 80
	goto c
d:
	return
b:
	if l3 != 1 {
		goto f
	}
	f = b + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = j + 1
	goto a
e:
	if l1 <= c {
		goto b
	}
	if l2 < c {
		goto a
	}
	goto b
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k + 1
	goto a
}
func Fn40138(m *base.Module, l0 float64, l1 float64, l2 float64) int32 {
	b := m.M
	var l, a, n, j, c, o, e, q, f, r, s, k, g, t, h i
	var w d
	l = m.G0
	a = l - 48
	m.G0 = a
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l1
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = l0
	*D(p.Add(b, v(u(a))+24)) = l2
	*J(p.Add(b, v(u(a))+16)) = 4609753056924675352
	*J(p.Add(b, v(u(a))+8)) = 0
	n = m.G0
	j = 16
	c = n - j
	m.G0 = c
	o = Fn29441(m, a+24, a+8, c+15)
	b = m.M
	m.G0 = c + j
	if o == 0 {
		e = 16
		q = m.G0
		f = q - e
		m.G0 = f
		r = Fn29441(m, a+32, a+e, f+15)
		b = m.M
		m.G0 = f + e
		if r != 0 {
			w = *D(p.Add(b, v(u(a))+16))
			*D(p.Add(b, u(a))) = base.F64_neg(w)
			s = m.G0
			k = 16
			g = s - k
			m.G0 = g
			t = Fn29441(m, a+40, a, g+15)
			b = m.M
			m.G0 = g + k
			h = t
		} else {
			h = 0
		}
	} else {
		h = 1
	}
	m.G0 = a + 48
	return h
}
func Fn40181(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, j, k, l, x, n, c, e, f, y, z, o, d, q, A i
	var g, h, C, r, s, D i
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if t == 1 {
		w = *I(p.Add(a, v(u(l0))+12))
		return w
	}
	j = *I(p.Add(a, v(u(l0))+8))
	k = j + 24
	l = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if k != x {
		goto b
	}
	n = 0
c:
	c = k
	e = l
	f = n
a:
	switch f {
	case 0:
		goto d
	default:
	}
	z = m.G0
	o = 32
	d = z - o
	m.G0 = d
	q = d + 16
	Fn29839(m, j, q)
	a = m.M
	Fn29839(m, c, d)
	a = m.M
	A = Fn29840(m, q, d)
	a = m.M
	m.G0 = d + o
	if A == 0 {
		goto e
	}
	g = c + 24
	h = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if g == C {
		goto f
	}
	r = g
	s = h
g:
	c = r
	e = s
	f = 1
	goto a
b:
	n = 1
	goto c
f:
	c = g
	e = h
	f = 0
	goto a
e:
	D = 1
	*B(p.Add(a, v(u(l0))+16)) = b(D)
	*I(p.Add(a, v(u(l0))+12)) = c
	return c
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = y + 24
	s = e
	goto g
}
func Fn40402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, c, d, h, k, l, n i
	var o j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l3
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
	Fn40836(m, c, l1, l2, b)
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
	Fn40835(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn40632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, j, k, l, n, c, o, q, g, r, s, e i
	var t, w d
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	j = Fn40633(m, l1+4, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		e = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	n = *I(p.Add(a, v(u(l1))+28))
	c = n
c:
	if c == l {
		goto d
	}
	o = Fn40633(m, c, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = c + 24
		goto c
	}
	e = f
b:
	m.G0 = b + 32
	return e
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = w
	r = Fn40634(m, b+8, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r ^ 1
	goto b
}
func Fn40783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, h, c, e, f, j, k, g, l, n, q i
	var r, s, t, w d
	o = m.G0
	b = o - 16
	m.G0 = b
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 8)))
	s = *D(p.Add(a, v(u(l3))+16))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	w = *D(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	h = 24
	c = l2 + h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, u(b))) = l3
	e = l3 + h
	*I(p.Add(a, v(u(b))+4)) = e
	f = base.F64_gt(w, t)
	if f != 0 {
		j = c
	} else {
		j = l2
	}
	if f != 0 {
		k = l2
	} else {
		k = c
	}
	g = base.F64_gt(s, r)
	if g != 0 {
		l = e
	} else {
		l = l3
	}
	if g != 0 {
		n = l3
	} else {
		n = e
	}
	Fn40766(m, l0, l1, b+8, b, j, k, l, n, f, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn41237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, h, d, b, c, f, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(g-e, i(80))
	d = h
	b = e + 48
c:
	if d == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	if l2 < l1 {
		goto e
	}
	if c < l1 {
		goto a
	}
	if c <= l2 {
		goto b
	}
a:
	d = d + -1
	b = b + 80
	goto c
d:
	return
b:
	if l3 != 1 {
		goto f
	}
	f = b + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = j + 1
	goto a
e:
	if l1 <= c {
		goto b
	}
	if l2 < c {
		goto a
	}
	goto b
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k + 1
	goto a
}
func Fn41444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, h, d, b, c, f, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(g-e, i(80))
	d = h
	b = e + 48
c:
	if d == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	if l2 < l1 {
		goto e
	}
	if c < l1 {
		goto a
	}
	if c <= l2 {
		goto b
	}
a:
	d = d + -1
	b = b + 80
	goto c
d:
	return
b:
	if l3 != 1 {
		goto f
	}
	f = b + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = j + 1
	goto a
e:
	if l1 <= c {
		goto b
	}
	if l2 < c {
		goto a
	}
	goto b
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k + 1
	goto a
}
func Fn41644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, j, c, d, k, l, n, e, f, o, q, r, b, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch g {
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
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	goto e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	r = Fn31840(m, l3, q)
	a = m.M
	b = r
	goto a
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	e = l + n*44
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < f {
		goto g
	}
	b = e + 4
	goto a
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	c = h + j*44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < d) {
		b = c + 4
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	b = k + d*24
	goto a
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	b = o + f*24
	goto a
f:
	return
}
func Fn41733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, j, c, d, k, l, n, e, f, o, q, r, b, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch g {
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
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	goto e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	r = Fn33797(m, l3, q)
	a = m.M
	b = r
	goto a
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	e = l + n*44
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < f {
		goto g
	}
	b = e + 4
	goto a
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	c = h + j*44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < d) {
		b = c + 4
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	b = k + d*24
	goto a
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	b = o + f*24
	goto a
f:
	return
}
func Fn41881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, g, h, c, j, r, s, t, e, d, b, k, w, l, n i
	var o i
	q = m.G0
	f = q - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, u(l1)))
	c = g - h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	if u(c) < 9 {
		e = g
		d = h
		b = l0
		goto a
	}
	j = Fn9014(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = j
	s = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, u(l1)))
	e = s
	d = t
	b = j
a:
	if e == d {
		l = c
		goto c
	}
	k = e - d
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, b, d, k)
d:
	w = *I(p.Add(a, v(u(l0))+8))
	l = w
c:
	n = b + l
	o = 1
	Fn7889(m, b, n, 62-base.I32_clz(n-b)<<(uint(o)%32), o)
	a = m.M
	m.G0 = f + 16
	return l0
b:
	return 0
}
func Fn42139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, H, I, K, h, L, k, s, N i
	var O, c, e, y, b, z, g, A, B, l, C, t, E, F, o, w d
	var P, Q, n, R, q, r, S, T, U, V, f d
	var x j
	G = base.AtomicLoad32_8u(m, i(0), i(18372944))
	if G&1 != 0 {
		goto c
	}
	H = Fn8947(m, 18372944)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if H == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372936, 8))) = 4599676419421066581
	Fn8949(m, 18372944)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
c:
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = base.F64_mul(O, d(0.32573500793527993))
	x = base.I64_reinterpret_f64(c)
	h = base.I32_wrap_i64(j(v(x)>>32)) & 2147483647
	if u(h) < 1072693248 {
		goto f
	}
	if h+-1072693248|base.I32_wrap_i64(x) != 0 {
		goto g
	}
	o = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
b:
	w = base.F64_mul(o, d(3))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = w
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, 0, 18372936, 8)))
	n = base.F64_mul(Q, base.F64_add(w, w))
	L = m.G0
	k = L - 16
	m.G0 = k
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto h
	}
	if u(s) < 1044816030 {
		f = d(1)
		goto a
	}
	R = Fn11982(m, n, d(0))
	a = m.M
	f = R
a:
	m.G0 = k + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(P, d(1.0233267079464885)), base.F64_add(base.F64_add(f, f), d(-1)))
	return
d:
	return
f:
	if 1071644671 < u(h) {
		goto i
	}
	if u(h+-1048576) < 1044381696 {
		F = c
		goto e
	}
	e = base.F64_mul(c, c)
	o = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto b
g:
	o = base.F64_div(d(0), base.F64_sub(c, c))
	goto b
e:
	o = F
	goto b
i:
	y = d(1)
	b = base.F64_mul(base.F64_sub(y, base.F64_abs(c)), d(0.5))
	z = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), y))
	g = base.F64_sqrt(b)
	if u(h) < 1072640819 {
		goto j
	}
	A = base.F64_add(base.F64_mul(g, z), g)
	t = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(A, A), d(-6.123233995736766e-17)))
k:
	if x < 0 {
		goto l
	}
	E = t
m:
	F = E
	goto e
j:
	B = d(0.7853981633974483)
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	C = base.F64_div(base.F64_sub(b, base.F64_mul(l, l)), base.F64_add(g, l))
	t = base.F64_add(base.F64_sub(base.F64_sub(B, base.F64_add(l, l)), base.F64_sub(base.F64_mul(base.F64_add(g, g), z), base.F64_sub(d(6.123233995736766e-17), base.F64_add(C, C)))), B)
	goto k
l:
	E = base.F64_neg(t)
	goto m
h:
	if !(u(s) < 2146435072) {
		f = base.F64_sub(n, n)
		goto a
	}
	N = Fn11984(m, n, k)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	r = *D(p.Add(a, u(k)))
	switch N & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	S = Fn11982(m, r, q)
	a = m.M
	f = S
	goto a
p:
	V = Fn11985(m, r, q, 1)
	a = m.M
	f = V
	goto a
o:
	U = Fn11982(m, r, q)
	a = m.M
	f = base.F64_neg(U)
	goto a
n:
	T = Fn11985(m, r, q, 1)
	a = m.M
	f = base.F64_neg(T)
	goto a
}
func Fn42412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, e, f, k, g, l i
	var h, n, o d
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l0 + -1
	e = base.I32_div_s(c, i(5))
	f = e & -2147483647
	if f == 1 {
		h = d(240)
	} else {
		h = d(60)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	Fn42410(m, l1, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if f != 1 {
	} else {
		n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*D(p.Add(a, u(l1))) = base.F64_add(n, d(0.5))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, v(u(l1))+8)) = base.F64_add(o, d(0.8660254037844386))
	}
	m.G0 = b + 16
	g = 5
	l = base.I32_div_s(c, i(10))
	return c - e*g + l*g + 1
}
func Fn42744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var g, h, j, b, c i
	var o, q, k, r, s, e, l, f, t, n d
	g = l3 + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 176, 4)))
	j = h << 3
	o = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l3+j+16)), 0, 8)))
	k = *D(p.Add(a, u(l3)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	l = base.F64_mul(e, e)
	b = h
	c = g + j
	f = q
	for {
		if b == 0 {
			break
		}
		t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		b = b + -1
		c = c + -8
		f = base.F64_add(base.F64_mul(l, f), t)
		continue
		break
	}
	n = base.F64_mul(e, s)
	return base.F64_add(base.F64_mul(n, f), base.F64_sub(base.F64_mul(r, o), base.F64_div(base.F64_mul(k, n), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(k, l))))))
}
func Fn42760(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, E, h, y, F, G, k, z, H, J, l, A, K, L, n, B i
	var N i
	var O, P, Q, f, R, S, T, U, o, V, W, X, g, Y, Z, aa d
	var ab, q, ac, ad, ae, r, af, b, ag, s, t, ah, ai, aj, ak, c d
	var al, w, x, am, an, ao, ap, e, aq d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	switch C + -2 {
	case 0:
		O = *D(p.Add(a, v(u(l0))+8))
		P = *D(p.Add(a, v(u(l0))+24))
		Q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		f = base.F64_sub(P, Q)
		E = m.G0
		h = E - 16
		m.G0 = h
		y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
		if 1072243195 < u(y) {
			if u(y) < 2146435072 {
				F = Fn11984(m, f, h)
				a = m.M
				S = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				T = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
				U = Fn11988(m, S, T, F&1)
				a = m.M
				o = U
			} else {
				o = base.F64_sub(f, f)
			}
		} else {
			if u(y) < 1044381696 {
				o = f
			} else {
				R = Fn11988(m, f, d(0), 0)
				a = m.M
				o = R
			}
		}
		m.G0 = h + 16
		r = base.F64_add(O, o)
	default:
		ad = *D(p.Add(a, v(u(l0))+8))
		ae = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		r = base.F64_sub(ad, ae)
	case 2:
		V = *D(p.Add(a, v(u(l0))+32))
		W = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		X = *D(p.Add(a, v(u(l0))+24))
		g = base.F64_sub(W, X)
		G = m.G0
		k = G - 16
		m.G0 = k
		z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
		if 1072243195 < u(z) {
			if u(z) < 2146435072 {
				H = Fn11984(m, g, k)
				a = m.M
				Z = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
				aa = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				ab = Fn11988(m, Z, aa, H&1)
				a = m.M
				q = ab
			} else {
				q = base.F64_sub(g, g)
			}
		} else {
			if u(z) < 1044381696 {
				q = g
			} else {
				Y = Fn11988(m, g, d(0), 0)
				a = m.M
				q = Y
			}
		}
		m.G0 = k + 16
		ac = *D(p.Add(a, v(u(l0))+40))
		r = base.F64_mul(ac, base.F64_sub(V, q))
	}
	af = *D(p.Add(a, u(l0)))
	b = base.F64_mul(l1, af)
	J = m.G0
	l = J - 16
	m.G0 = l
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(A) {
		if u(A) < 2146435072 {
			K = Fn11984(m, b, l)
			a = m.M
			s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			t = *D(p.Add(a, u(l)))
			switch K & 3 {
			default:
				ah = Fn11985(m, t, s, 1)
				a = m.M
				c = ah
			case 1:
				ai = Fn11982(m, t, s)
				a = m.M
				c = ai
			case 2:
				aj = Fn11985(m, t, s, 1)
				a = m.M
				c = base.F64_neg(aj)
			case 3:
				ak = Fn11982(m, t, s)
				a = m.M
				c = base.F64_neg(ak)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(A) < 1045430272 {
			c = b
		} else {
			ag = Fn11985(m, b, d(0), 0)
			a = m.M
			c = ag
		}
	}
	m.G0 = l + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(r, c)
	L = m.G0
	n = L - 16
	m.G0 = n
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(B) {
		if u(B) < 2146435072 {
			N = Fn11984(m, b, n)
			a = m.M
			w = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
			x = *D(p.Add(a, u(n)))
			switch N & 3 {
			default:
				am = Fn11982(m, x, w)
				a = m.M
				e = am
			case 1:
				an = Fn11985(m, x, w, 1)
				a = m.M
				e = base.F64_neg(an)
			case 2:
				ao = Fn11982(m, x, w)
				a = m.M
				e = base.F64_neg(ao)
			case 3:
				ap = Fn11985(m, x, w, 1)
				a = m.M
				e = ap
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(B) < 1044816030 {
			e = d(1)
		} else {
			al = Fn11982(m, b, d(0))
			a = m.M
			e = al
		}
	}
	m.G0 = n + 16
	aq = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(aq, base.F64_mul(r, e))
	return
}
func Fn42825(m *base.Module, l0 int32, l1 float64, l2 int32) float64 {
	a := m.M
	var n, o, q, r, s, c, f, t i
	var w, x, g, h, k, l, y, b, z, A, B, C, e d
	n = base.AtomicLoad32_8u(m, i(0), i(18375952))
	if n&1 != 0 {
		goto b
	}
	o = Fn8947(m, 18375952)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375944, 8))) = 4609753056924675352
	Fn8949(m, 18375952)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, 0, 18375944, 8)))
	g = d(1)
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = base.F64_mul(l1, h)
	l = d(0.5)
	y = Fn9793(m, base.F64_div(base.F64_sub(g, k), base.F64_add(k, g)), base.F64_mul(h, l))
	a = m.M
	b = base.F64_mul(base.F64_add(x, w), l)
	s = m.G0
	c = s - 16
	m.G0 = c
	f = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(f) {
		goto d
	}
	if u(f) < 1044381696 {
		e = b
		goto a
	}
	z = Fn11988(m, b, d(0), 0)
	a = m.M
	e = z
a:
	m.G0 = c + 16
	return base.F64_mul(y, e)
c:
	return d(0)
d:
	if !(u(f) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	t = Fn11984(m, b, c)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	C = Fn11988(m, A, B, t&1)
	a = m.M
	e = C
	goto a
}
func Fn43855(m *base.Module, l0 int32) {
	a := m.M
	var k, l, d, b, e, q, r, s, n, f, o, g, h, t, j, c i
	var w, x i
	k = l0 + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 8
	if l == d {
		goto a
	}
	b = l
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	m.T0[r].(func(*base.Module, i))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
c:
	n = *I(p.Add(a, v(u(b))+4))
	if n == 0 {
		goto e
	}
	f = n
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o != 0 {
		f = o
		goto f
	}
	j = f
g:
	if j != d {
		b = j
		goto b
	}
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn43848(m, k, w)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn43848(m, k, x)
	a = m.M
	Fn9018(m, c, 28)
	a = m.M
h:
	*I(p.Add(a, v(u(l0))+4)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	return
d:
	return
e:
	g = b
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != t {
		g = h
		goto i
	}
	j = h
	goto g
}
func Fn43971(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, e, j, k, l, c, f, n, o, q, d, g, r, s, t i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11000396
	Fn43972(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	if b == e {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+8))
	f = 0
	*I(p.Add(a, v(u(l0))+8)) = f
	if c == f {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = *I(p.Add(a, v(u(l0))+4))
	g = 0
	*I(p.Add(a, v(u(l0))+4)) = g
	if d == g {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	m.T0[s].(func(*base.Module, i))(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	return l0
a:
	return 0
}
func Fn44066(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, f i
	a = Fn52582(m, l0, 4, 17818768)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 240, 4))) = d
	*I(p.Add(c, v(u(a))+208)) = d
	*J(p.Add(c, v(u(a))+200)) = 0
	*I(p.Add(c, v(u(a))+188)) = d
	e = 1
	*B(p.Add(c, v(u(a))+184)) = b(e)
	*I(p.Add(c, v(u(a))+180)) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 308, 4))) = d
	*I(p.Add(c, v(u(a))+176)) = 11001316
	*I(p.Add(c, u(a))) = 11001272
	*B(p.Add(c, v(u(a))+82)) = b(e)
	*I(p.Add(c, v(u(a))+220)) = a + 88
	*I(p.Add(c, v(u(a))+216)) = a + 40
	f = *I(p.Add(c, base.MemoryEA(m, 0, 17711180, 4)))
	*I(p.Add(c, v(u(a))+192)) = f
	*I(p.Add(c, v(u(a))+60)) = f
	return a
}
func Fn44070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, ap, d, c, f, aq, S, x, y, T, z, A, U, V, C, D i
	var W, g, e, q, X, E, Y, Z, aa, ab, F, r, ac, l, G, s i
	var K, ad, ae, L, af, t, n, ar, N, as, O, ag, w, ah, at, P i
	var ai, Q, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, o, aj, ak, al, R, am, an j
	_, _ = ar, ay
	ao = 0
	ap = m.G0
	d = ap - 112
	m.G0 = d
	aA = *J(p.Add(a, base.MemoryEA(m, 0, 1539602, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 8))) = aA
	aB = *J(p.Add(a, k[11]))
	*J(p.Add(a, u(d))) = aB
	c = d | 12
	f = l0 + 106
	if (f^c)&3 == ao {
		goto e
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	l = c
	G = f
	s = aq
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(s)
	if s&255 != 0 {
		goto f
	}
	n = l
d:
	ar = 0
	aC = *J(p.Add(a, base.MemoryEA(m, 0, 1539617, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+7)), 0, 8))) = aC
	aD = *J(p.Add(a, k[12]))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = aD
	o = j(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))))
	N = n + 14
	as = m.G0
	O = as - 16
	m.G0 = O
	if !(-1 < o) {
	}
	ag = Fn65655(m, O+15, o)
	a = m.M
	w = N + ag
	if ag&1 != 0 {
		goto g
	}
	P = w
	al = o
h:
	if u(P) <= u(N) {
		goto i
	}
	ai = P
	R = al
j:
	Q = ai + -2
	am = 100
	an = base.I64_div_u_s(R, am)
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(R-an*am)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))) = h(au)
	if u(N) < u(Q) {
		ai = Q
		R = an
		goto j
	}
i:
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(av)
	m.G0 = O + 16
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i, i) i)(m, l1, d, w-d, 15060140)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto k
	}
	m.G0 = d + 112
	return 0
b:
	n = t
	goto d
e:
	if f&3 == 0 {
		g = c
		e = f
		goto a
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(S)
	if S != 0 {
		goto l
	}
	n = c
	goto d
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = -2139062144
	if (16843008-q|q)&X != X {
		l = g
		G = e
		s = q
		goto c
	}
	E = g
	Y = e
	Z = q
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = Z
	aa = 4
	ab = E + aa
	F = Y + aa
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ac = -2139062144
	if (16843008-r|r)&ac == ac {
		E = ab
		Y = F
		Z = r
		goto m
	}
	l = ab
	G = F
	s = r
	goto c
l:
	x = c + 1
	y = l0 + 107
	if y&3 == 0 {
		g = x
		e = y
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(T)
	if T == 0 {
		t = x
		goto b
	}
	z = c + 2
	A = l0 + 108
	if A&3 == 0 {
		g = z
		e = A
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(U)
	if U == 0 {
		t = z
		goto b
	}
	V = 3
	C = c + V
	D = l0 + 109
	if D&V == 0 {
		g = C
		e = D
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(W)
	if W == 0 {
		t = C
		goto b
	}
	g = c + 4
	e = l0 + 110
	goto a
f:
	K = G + 1
	ad = l
n:
	ae = 1
	L = ad + ae
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(af)
	if af != 0 {
		K = K + ae
		ad = L
		goto n
	}
	t = L
	goto b
g:
	ah = w + -1
	aj = 10
	ak = base.I64_div_u_s(o, aj)
	at = base.I32_wrap_i64(o-ak*aj) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(at)
	P = ah
	al = ak
	goto h
k:
	return 0
}
func Fn44106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, V, c, W, l, X, n, z, d, A, Y, o, C, q, Z, aa i
	var ab, r, ac, s, D, g, E, ad, t, F, w, ae, af, ag, ah, ai i
	var aj i
	var ak, e, G, K, L, x, N, O, al, am, f, P, Q, R, y, S j
	var T j
	_, _, _ = U, ab, ai
	U = 0
	V = m.G0
	c = V - 256
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, 0, 1020503, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = W
	ak = *J(p.Add(a, k[13]))
	*J(p.Add(a, u(c))) = ak
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	l = c | 11
	X = m.G0
	n = X - 16
	m.G0 = n
	if -1 < e {
	} else {
	}
	z = Fn65655(m, n+15, e)
	a = m.M
	d = l + z
	if z&1 != 0 {
		A = d + -1
		G = 10
		K = base.I64_div_u_s(e, G)
		Y = base.I32_wrap_i64(e-K*G) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(Y)
		o = A
		L = K
	} else {
		o = d
		L = e
	}
	if u(o) <= u(l) {
	} else {
		C = o
		x = L
		for {
			q = C + -2
			N = 100
			O = base.I64_div_u_s(x, N)
			Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(x-O*N)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(Z)
			if u(l) < u(q) {
				C = q
				x = O
				continue
			}
			break
			break
		}
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aa)
	m.G0 = n + 16
	ab = 0
	al = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 8))) = al
	am = *J(p.Add(a, k[15]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = am
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	r = d + 12
	ac = m.G0
	s = ac - 16
	m.G0 = s
	if -1 < f {
	} else {
	}
	D = Fn65655(m, s+15, f)
	a = m.M
	g = r + D
	if D&1 != 0 {
		E = g + -1
		P = 10
		Q = base.I64_div_u_s(f, P)
		ad = base.I32_wrap_i64(f-Q*P) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ad)
		t = E
		R = Q
	} else {
		t = g
		R = f
	}
	if u(t) <= u(r) {
	} else {
		F = t
		y = R
		for {
			w = F + -2
			S = 100
			T = base.I64_div_u_s(y, S)
			ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(y-T*S)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(ae)
			if u(r) < u(w) {
				F = w
				y = T
				continue
			}
			break
			break
		}
	}
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(af)
	m.G0 = s + 16
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i, i) i)(m, l1, c, g-c, 15060140)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		return 0
	}
	m.G0 = c + 256
	return 0
}
func Fn44167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, k, l, n, o, d, q, r, s i
	var t, w j
	_, _ = n, r
	e = m.G0
	a = e - 928
	m.G0 = a
	c = Fn45684(m, a+28, l1, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 896, 1))))
	if g != 0 {
		d = 1
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 1
	*I(p.Add(b, v(u(a))+16)) = 512
	*I(p.Add(b, v(u(a))+20)) = a + 16
	t = *J(p.Add(b, v(u(a))+20))
	*J(p.Add(b, v(u(a))+8)) = t
	h = Fn45687(m, c, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = h
b:
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 6929, 1))))
	r = Fn45685(m, c)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 928
		return d & (q ^ 1)
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn45685(m, c)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn44168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, d, D, E, F, G, q, J, K, f, L, g, r, c, s, N i
	var l, t, n, O, P, Q, R, S i
	var e, w, x, y, o, z, A j
	_, _ = E, Q
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18385200, 4)))
	E = Fn52070(m, l0, 1409262, D, 9359917, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l2
	*I(p.Add(a, u(d))) = 17711136
	q = l0 + G
	e = base.I64_extend_i32_u(l1)
	J = Fn9424(m, q, 1409245, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = q + J
	L = m.G0
	g = L - 16
	m.G0 = g
	if !(-1 < e) {
	}
	r = Fn65655(m, g+15, e)
	a = m.M
	c = f + r
	if r&1 != 0 {
		goto b
	}
	l = c
	y = e
c:
	if u(l) <= u(f) {
		goto d
	}
	t = l
	o = y
e:
	n = t + -2
	z = 100
	A = base.I64_div_u_s(o, z)
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(o-A*z)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(O)
	if u(f) < u(n) {
		t = n
		o = A
		goto e
	}
d:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(P)
	m.G0 = g + 16
	Q = 0
	R = i(*H(p.Add(a, k[16])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 2))) = h(R)
	S = *I(p.Add(a, k[17]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = S
	m.G0 = d + 16
	return c
a:
	return 0
b:
	s = c + -1
	w = 10
	x = base.I64_div_u_s(e, w)
	N = base.I32_wrap_i64(e-x*w) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(N)
	l = s
	y = x
	goto c
}
func Fn44338(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, a, c, d, k, e, l, f, g i
	var n j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 0
	c = a + 8
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, u(a))) = c
	d = l0 + 92
	Fn44661(m, d, a+4, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *I(p.Add(b, v(u(a))+8))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 0
	*I(p.Add(b, v(u(a))+4)) = a + 8
	Fn44339(m, d, a+4)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		n = *J(p.Add(b, v(u(a))+8))
		m.G0 = a + 16
		f = 575
		g = 12
		return e + i(u((32-base.I32_clz(e))*f)>>(uint(g)%32)) + i(u((64-base.I32_wrap_i64(base.I64_clz(n)))*f)>>(uint(g)%32)) + 3
	}
a:
	return 0
}
func Fn44684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, l, e, n i
	var o, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = 4
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	return l0
}
func Fn44759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, l, n, o, q, f j
	var r, s, c, t, e, w, d, x, y, z, A i
	_ = x
	g = 0
	r = m.G0
	s = 16
	c = r - s
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8))), v(g))
	t = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	if e != 0 {
		A = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6326, 1))) = b(A)
		o = *J(p.Add(a, v(u(e))+v(k[18])))
		q = *J(p.Add(a, v(u(e))+v(k[19])))
		f = o*1000000 + q
	} else {
		w = m.G0
		d = w - 16
		m.G0 = d
		if c == 0 {
		} else {
			x = Fn9092(m, 0, d)
			a = m.M
			h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
			y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			z = base.I32_div_s(y, i(1000))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_s(z)
		}
		m.G0 = d + 16
		l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		f = l*1000000 + n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = f
	m.G0 = c + 16
	return
}
func Fn45369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, b, h, k, l, n, d, o, q, r, s, t, w, e i
	var x, y i
	var z j
	_, _ = t, x
	f = m.G0
	c = f - 96
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = Fn45978(m, c+12, l0+8, l0+36, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn45984(m, b, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		e = 1
		goto c
	}
	d = Fn45365(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = Fn45980(m, b, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = d | q
c:
	x = Fn45979(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = c + 96
	return e
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = Fn45979(m, b)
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
a:
	return 0
	goto a
}
func Fn45395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, b, j, f, k, g, l, n, o i
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 4
	e = l0 + d
	b = Fn9646(m, c+d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	f = Fn45393(m, e, b)
	a = m.M
	if f != l0+8 {
		k = Fn45399(m, e, f)
		a = m.M
		g = 1
	} else {
		g = 0
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(b)))
		o = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	m.G0 = c + 16
	return base.B2i32(g == 0)
}
func Fn45487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, ao, c, G, k, H, r, ap, e, aq, J, ar, s, as, at, f i
	var g, t, l, K, L, au, N, O, P, Q, w, R, T, U, V, av i
	var W, x, y, X, Y, n, z, aw, h, ax, Z, ay, A, az, aA, d i
	var aa, j, C, o, ab, ac, aB, ad, ae, af, ag, D, ah, ai, aj, ak i
	var aC, al, E, am, aD, an, q i
	F = 0
	ao = m.G0
	c = ao - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = F
	G = 1555618
	k = c + 12
	if l1 != 0 {
		r = l1
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if H != 0 {
		r = H
		goto d
	}
	f = 0
a:
	if f != 0 {
		goto i
	}
	q = 1
b:
	m.G0 = c + 16
	return q
i:
	g = f
e:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	l = g + 1
	K = t & 255
	if K == 32 {
		g = l
		goto e
	}
	if 4294967290 < u(t+-14) {
		g = l
		goto e
	}
	switch K + -43 {
	case 0:
		L = 1
		goto f
	default:
	case 2:
		goto j
	}
	N = t
	O = g + 0
	P = 1
k:
	Q = N + -48
	if 9 < u(Q) {
		x = 0
		goto l
	}
	w = O + 1
	R = Q
	T = 0
m:
	U = 10
	V = T*U - R
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	W = av + -48
	if u(W) < u(U) {
		w = w + 1
		R = W
		T = V
		goto m
	}
	x = V
l:
	if P != 0 {
		goto n
	}
	y = x
o:
	if y == 0 {
		q = F
		goto b
	}
	X = y
p:
	Y = 1555618
	n = c + 12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if z != 0 {
		goto q
	}
	d = 0
c:
	aa = base.B2i32(d == 0)
	if d == 0 {
		q = aa
		goto b
	}
	j = d
g:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	o = j + 1
	ab = C & 255
	if ab == 32 {
		j = o
		goto g
	}
	if 4294967290 < u(C+-14) {
		j = o
		goto g
	}
	switch ab + -43 {
	case 0:
		ac = 1
		goto h
	default:
	case 2:
		goto r
	}
	ad = C
	ae = j + 0
	af = 1
s:
	ag = ad + -48
	if 9 < u(ag) {
		E = 0
		goto t
	}
	D = ae + 1
	ah = ag
	ai = 0
u:
	aj = 10
	ak = ai*aj - ah
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	al = aC + -48
	if u(al) < u(aj) {
		D = D + 1
		ah = al
		ai = ak
		goto u
	}
	E = ak
t:
	if af != 0 {
		goto v
	}
	am = E
w:
	*I(p.Add(a, v(u(c))+8)) = am
	Fn45488(m, c, l0, c+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto x
	}
	an = X + -1
	if an != 0 {
		X = an
		goto p
	}
	q = aa
	goto b
d:
	ap = Fn9488(m, r, G)
	a = m.M
	e = r + ap
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aq == 0 {
		J = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = J
		f = J
		goto a
	}
	ar = Fn9473(m, e, G)
	a = m.M
	s = e + ar
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if as != 0 {
		at = 0
		*B(p.Add(a, u(s))) = b(at)
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = s + 1
		f = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	f = e
	goto a
f:
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	N = au
	O = l
	P = L
	goto k
j:
	L = 0
	goto f
n:
	y = 0 - x
	goto o
q:
	aw = Fn9488(m, z, Y)
	a = m.M
	h = z + aw
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ax == 0 {
		Z = 0
		*I(p.Add(a, u(n))) = Z
		d = Z
		goto c
	}
	ay = Fn9473(m, h, Y)
	a = m.M
	A = h + ay
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if az != 0 {
		aA = 0
		*B(p.Add(a, u(A))) = b(aA)
		*I(p.Add(a, u(n))) = A + 1
		d = h
		goto c
	}
	*I(p.Add(a, u(n))) = 0
	d = h
	goto c
h:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	ad = aB
	ae = o
	af = ac
	goto s
r:
	ac = 0
	goto h
v:
	am = 0 - E
	goto w
x:
	return 0
}
func Fn45490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, o, q, F, h, f, G, j, r, s, b i
	var H, t, c, d, w, J, k, x, l, n, y, K, L, e, N, O i
	var z i
	_, _ = D, G
	A = m.G0
	g = A - 16
	m.G0 = g
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, v(u(l0))+4))
	D = Fn28934(m, l0, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return 0
	}
	o = 8
	q = g + o
	F = *I(p.Add(a, v(u(l0))+8))
	h = l0 + o
	f = *I(p.Add(a, v(u(l0))+4))
	G = base.B2i32(f < 0)
	if f < 0 {
		j = F
	} else {
		j = h
	}
	if C < 0 {
		r = B
	} else {
		r = h
	}
	s = l1 - r
	b = j + s
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f < 0 {
		t = H
	} else {
		t = f
	}
	c = j + t<<2
	d = c + -4
	if b == d {
		e = c
	} else {
		if d != c {
			w = b + 4
			if w != d {
				if c+0 != c {
					L = Fn45493(m, b, d, c)
					a = m.M
					e = L
				} else {
					l = c + -4
					n = l - b
					y = c - n
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					if l == b {
					} else {
						if n == 0 {
						} else {
							base.MemoryCopy(m, y, b, n)
						}
					}
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = K
					e = y
				}
			} else {
				J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				k = c - d
				if k == 0 {
				} else {
					base.MemoryCopy(m, b, w, k)
				}
				x = b + k
				*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = J
				e = x
			}
		} else {
			e = b
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = c
	*I(p.Add(a, u(q))) = e
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, v(u(l0))+8))
	m.G0 = g + 16
	if N < 0 {
		z = O
	} else {
		z = h
	}
	return z + s
}
func Fn45621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, d, o, q, h, e, r, s, j, f, k, l, c i
	g = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6323, 1))))
	if n != 0 {
		c = g
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	if l2 != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if o != 3 {
		c = g
		goto a
	}
c:
	if l2 != 0 {
		h = l2
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4)))
	h = q
d:
	e = 1
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17708168, 4)))
	if s == r {
		goto e
	}
	if h&-9 == 1205 {
		c = e
		goto a
	}
e:
	j = d + 52
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if f != 0 {
		goto g
	}
	return 0
a:
	return c
b:
	if l3 == 0 {
		c = e
		goto a
	}
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(l)
	c = l
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	if k == 1297 {
		c = e
		goto a
	}
	if k != 1806 {
		j = f + 236
		goto f
	}
	goto b
	goto b
}
func Fn45752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, l, e, n, o, b, q, r, f, s, t, w, g, x, c i
	var y, z, h, A, B, C i
	_ = B
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1508, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	e = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if e == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8560, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	r = *I(p.Add(a, v(u(b))+4))
	if r < 0 {
		goto d
	}
	f = b + 8
e:
	s = *I(p.Add(a, v(u(l0))+v(k[20])))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	Fn45716(m, l0, f+t*136)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
b:
	return
a:
	return
c:
	if e != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14236, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8560, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	if z < 0 {
		goto f
	}
	h = c + 8
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	B = Fn45715(m, l0, g, h+A*136, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
d:
	f = q
	goto e
f:
	h = y
	goto g
}
func Fn45755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, o, h, q, r, s, t, f, c, w, x, k, l, b i
	var y, z, A, B, C, D, E, F, n i
	var G, H, K, L, N, O, P, Q, R, S j
	_ = x
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto a
	}
	e = d
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < d {
		goto c
	}
	h = o
d:
	if e != h {
		f = g
		c = d
		goto e
	}
	q = Fn45729(m, l0, e<<1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		n = 1
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	f = s
	c = t
e:
	w = *I(p.Add(a, v(u(l0))+8))
	x = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	k = l0 + 8
i:
	if c < 0 {
		goto j
	}
	l = c
k:
	b = k + l*136
	if c < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 1
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = y
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = z
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = N
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = A
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = O
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = B
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = P
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = C
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(92), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = E
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = S
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = F
	n = 0
g:
	return n
a:
	e = g
	goto b
c:
	h = 1
	goto d
f:
	return 0
h:
	k = w
	goto i
j:
	l = f
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = f + 1
	goto m
}
func Fn45876(m *base.Module, l0 int32) {
	a := m.M
	var b, d, h, e, c, j, f, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, g, E, F, G, H i
	_, _ = l, n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = *I(p.Add(a, u(b)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	c = e + 776
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j&15 != 0 {
		goto a
	}
	f = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if k == f {
		goto b
	}
a:
	l = Fn9547(m, c, 0)
	a = m.M
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 856, 4))) = 0
	n = Fn9550(m, c)
	a = m.M
	o = *I(p.Add(a, v(u(b))+4))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if q == 1 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 14932, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(r+w*56)), 20, 4)))
		y = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), u(y))
		return
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 14932, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+D*56)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if F == 1 {
		G = 4
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(G))
		return
	}
	H = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(H))
	return
}
func Fn46437(m *base.Module) int32 {
	c := m.M
	var f, a, g, h, k, e i
	var d j
	f = m.G0
	a = Fn52206(m, 152, 16)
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
			*J(p.Add(c, v(u(a))+8)) = -1
			k = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(k)
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 36, 8))) = d
			*I(p.Add(c, v(u(a))+32)) = 11060012
			*I(p.Add(c, u(a))) = 11059776
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a+44)), 0, 8))) = d
			*J(p.Add(c, base.MemoryEA(m, v(u(a+52)), 0, 8))) = d
			base.MemoryFill(m, a+64, i(0), i(88))
		}
		if a != 0 {
			e = a + 32
		} else {
			e = 0
		}
		return e
	}
}
func Fn46912(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, g, d, e, h, k, l i
	var f j
	a = Fn9012(m, 88)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = f
	d = 1
	*B(p.Add(c, v(u(a))+8)) = b(d)
	*I(p.Add(c, v(u(a))+4)) = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 1))) = b(d)
	*I(p.Add(c, v(u(a))+16)) = 11027292
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	e = 40
	base.MemoryFill(m, a+e, i(0), e)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 64, 8))) = 0
	*I(p.Add(c, v(u(a))+40)) = 11027476
	*I(p.Add(c, base.MemoryEA(m, v(u(a+72)), 0, 4))) = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 84, 4))) = 11026808
	h = 1
	*B(p.Add(c, v(u(a))+80)) = b(h)
	*I(p.Add(c, u(a))) = l1
	Fn46910(m, a)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn46878(m, l0+52, a)
	c = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn46930(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, g, d, e, h, k, l i
	var f j
	a = Fn9012(m, 88)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = f
	d = 1
	*B(p.Add(c, v(u(a))+8)) = b(d)
	*I(p.Add(c, v(u(a))+4)) = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 1))) = b(d)
	*I(p.Add(c, v(u(a))+16)) = 11027292
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	e = 40
	base.MemoryFill(m, a+e, i(0), e)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 64, 8))) = 0
	*I(p.Add(c, v(u(a))+40)) = 11027476
	*I(p.Add(c, base.MemoryEA(m, v(u(a+72)), 0, 4))) = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 84, 4))) = 11026808
	h = 1
	*B(p.Add(c, v(u(a))+80)) = b(h)
	*I(p.Add(c, u(a))) = l1
	Fn46927(m, a)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn46920(m, l0+52, a)
	c = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn46948(m *base.Module, l0 int32) {
	a := m.M
	var c, g, h, d, k, l, n, o, e, q, r, f, s, t, w, x i
	var y, z, A, C i
	var D j
	_ = y
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-48)), 0, 4)))
	d = c + h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	D = m.T0[l].(func(*base.Module, i) j)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = D
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-48)), 0, 4)))
	f = e + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 1
	*J(p.Add(a, v(u(l0))+44)) = 8589934593
	y = Fn12400(m, l0+64, w)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(A)
		C = 0
		*B(p.Add(a, v(u(l0))+32)) = b(C)
		*I(p.Add(a, v(u(l0))+76)) = 16044116
		return
	}
a:
	return
}
func Fn46950(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, g, d, e, h, k, l i
	var f j
	a = Fn9012(m, 88)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = f
	d = 1
	*B(p.Add(c, v(u(a))+8)) = b(d)
	*I(p.Add(c, v(u(a))+4)) = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 1))) = b(d)
	*I(p.Add(c, v(u(a))+16)) = 11027292
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	e = 40
	base.MemoryFill(m, a+e, i(0), e)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 64, 8))) = 0
	*I(p.Add(c, v(u(a))+40)) = 11027476
	*I(p.Add(c, base.MemoryEA(m, v(u(a+72)), 0, 4))) = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 84, 4))) = 11026808
	h = 1
	*B(p.Add(c, v(u(a))+80)) = b(h)
	*I(p.Add(c, u(a))) = l1
	Fn46948(m, a)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn46939(m, l0+52, a)
	c = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn47020(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, g, d, e, h, k, l i
	var f j
	a = Fn9012(m, 88)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = f
	d = 1
	*B(p.Add(c, v(u(a))+8)) = b(d)
	*I(p.Add(c, v(u(a))+4)) = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 1))) = b(d)
	*I(p.Add(c, v(u(a))+16)) = 11027292
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	e = 40
	base.MemoryFill(m, a+e, i(0), e)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 64, 8))) = 0
	*I(p.Add(c, v(u(a))+40)) = 11027476
	*I(p.Add(c, base.MemoryEA(m, v(u(a+72)), 0, 4))) = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 84, 4))) = 11026808
	h = 1
	*B(p.Add(c, v(u(a))+80)) = b(h)
	*I(p.Add(c, u(a))) = l1
	Fn47018(m, a)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn47006(m, l0+52, a)
	c = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn47046(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, f, d, g, h, k i
	var e j
	a = Fn9012(m, 104)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = e
	d = 1
	*B(p.Add(c, v(u(a))+8)) = b(d)
	*I(p.Add(c, v(u(a))+4)) = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 1))) = b(d)
	*I(p.Add(c, v(u(a))+16)) = 11027292
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = e
	base.MemoryFill(m, a+40, i(0), i(56))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 76, 8))) = 0
	*I(p.Add(c, v(u(a))+40)) = 11027920
	*I(p.Add(c, base.MemoryEA(m, v(u(a+84)), 0, 4))) = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 100, 4))) = 11026808
	g = 1
	*B(p.Add(c, v(u(a))+96)) = b(g)
	*I(p.Add(c, u(a))) = l1
	Fn47035(m, a)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47027(m, l0+52, a)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn47925(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s i
	var t j
	_, _, _, _ = h, k, q, s
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 416
	*I(p.Add(a, v(u(b))+8)) = 507941
	c = l0 + 40
	*I(p.Add(a, v(u(b))+4)) = c
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&15 != 0 {
		goto a
	}
	d = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if g == d {
		goto b
	}
a:
	h = Fn9547(m, c, 0)
	a = m.M
b:
	k = Fn47844(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	Fn47086(m, 18388412)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		s = Fn9550(m, c)
		a = m.M
		m.G0 = b + 16
		return
	}
c:
	o = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = Fn12971(m, b+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
d:
	return
}
func Fn47990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b+4, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l2)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn47988(m, l0, l1, b+4, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, w)
	a = m.M
c:
	m.G0 = b + 16
	return n
a:
	return 0
b:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, s)
	a = m.M
d:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn48536(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, g, h, k, e i
	var d j
	f = m.G0
	a = Fn52206(m, 152, 16)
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
			*J(p.Add(c, v(u(a))+8)) = -1
			k = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(k)
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 36, 8))) = d
			*I(p.Add(c, v(u(a))+32)) = 11060012
			*I(p.Add(c, u(a))) = 11059776
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a+44)), 0, 8))) = d
			*J(p.Add(c, base.MemoryEA(m, v(u(a+52)), 0, 8))) = d
			base.MemoryFill(m, a+64, i(0), i(88))
		}
		if a != 0 {
			e = a + 32
		} else {
			e = 0
		}
		return e
	}
}
func Fn48761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, c, g, h, k, l, n, o, q, d, r, s, t, w i
	var x i
	var y j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f+l2<<2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g&h != 0 {
		goto a
	}
b:
	Fn47992(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	return
a:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if q < 0 {
		goto e
	}
	y = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	d = 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = r
	return
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if k != 1 {
		goto f
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if l == 0 {
		goto b
	}
	goto a
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1690, 1))))
	if o != 1 {
		goto b
	}
	goto a
e:
	s = *I(p.Add(a, u(l3)))
	t = *I(p.Add(a, v(u(l3))+4))
	Fn16351(m, l0, s, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
d:
	return
}
func Fn48942(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11061292
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11061100
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, d)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, f)
		a = m.M
	}
	g = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, h)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11061592
	*I(p.Add(a, u(b))) = 11061464
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < j {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, k)
		a = m.M
	}
	return b
}
func Fn49986(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, d, e, l, n, o, c, q, r, s, f, t, g i
	var w j
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if k != 0 {
		goto b
	}
	d = 1275266
c:
	e = Fn48481(m)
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
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	if w != -1 {
		g = 0
		goto f
	}
	d = 91628
	goto c
a:
	return 0
d:
	f = r
	goto e
}
func Fn50002(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, e, c, k, l, n, o, q, r, s, t i
	_ = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = 11021644
	*I(p.Add(a, v(u(l0))+32)) = 11074816
	*I(p.Add(a, u(l0))) = 11074528
	d = l0 + 140
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if b == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, d, f)
		a = m.M
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, d, g)
		a = m.M
		h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < h {
		} else {
			j = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, j)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	e = l0 + 128
	c = *I(p.Add(a, v(u(l0))+132))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46564(m, e, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46564(m, e, l)
		a = m.M
		Fn46582(m, c+16)
		a = m.M
		Fn9018(m, c, 40)
		a = m.M
	}
	n = Fn49980(m, l0+100)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	q = i(*S(p.Add(a, v(u(l0))+63)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, v(u(l0))+52))
		Fn9058(m, r)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11075200
	*I(p.Add(a, u(l0))) = 11075072
	s = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, t)
		a = m.M
	}
	return l0
}
func Fn50581(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, l, n, o, c, q, d, r, f, g, s, e, t, w i
	var x, y i
	var z j
	_ = q
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	z = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 91, 1))))
	q = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	d = l0 + 80
d:
	r = *I(p.Add(a, v(u(l0))+84))
	if c < 0 {
		goto e
	}
	f = c
f:
	g = Fn50813(m, base.I32_wrap_i64(z), d, d+f, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	t = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+92)) = t
	if e == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return g
a:
	return 0
c:
	d = o
	goto d
e:
	f = r
	goto f
}
func Fn50989(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = l, o, r, t
	d = l1
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 11089305
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 1))) = b(d)
	if l0 == a {
		goto c
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = 0
	Fn51141(m, a+16, a)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn51141(m, a, l0)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn51141(m, l0, a+16)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = Fn51115(m, a+16)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = Fn51115(m, a)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 32
	return l0
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	l = Fn51115(m, a+16)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn51115(m, a)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn51152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, j, r, b, s, k, l, t, e, w, c, d, f, g, x i
	var n, y, h i
	_ = s
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if q < 0 {
		goto b
	}
	j = l1
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	s = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	k = l0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	if b < 0 {
		goto f
	}
	e = b
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = e
	d = l
	f = j
	g = k
h:
	if c == 0 {
		goto i
	}
	if d == w {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if x == n {
		goto j
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if y != n {
		goto a
	}
j:
	h = 1
	c = c + -1
	d = d + h
	f = f + h
	g = g + h
	goto h
b:
	j = o
	goto c
d:
	k = r
	goto e
f:
	e = t
	goto g
a:
	return base.B2i32(c == 0)
i:
	*I(p.Add(a, u(l2))) = l + e
	goto a
}
func Fn51885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, l, n, o, q, r, d, s i
	_ = j
	if l2 != 1064 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if e != 2 {
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18389928, 4)))
	*I(p.Add(a, k[24])) = g + 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = h + 1
b:
	j = Fn23156(m, 18389932, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	return 0
a:
	n = i(*S(p.Add(a, base.MemoryEA(m, 0, 18389943, 1))))
	if -1 < n {
		goto e
	}
	o = 0
	*I(p.Add(a, k[22])) = o
	q = *I(p.Add(a, k[23]))
	d = q
f:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(s)
	goto d
c:
	return 0
e:
	r = 0
	*B(p.Add(a, k[21])) = b(r)
	d = 18389932
	goto f
}
func Fn52056(m *base.Module, l0 int32) {
	var S u
	a := m.M
	var o, c, f, q, r, s, t, w, x, g, y, h, T, z, A, C i
	var D, E, F, G, H, V, J, W, j, X, K, b, Y, L, Z, N i
	var aa, ab, l, d, ac, e, n, ad, O, ae, P, Q, R i
	o = 0
	c = 16
	f = 5
d:
	q = f + -1
	r = c + -4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[25]))), 0, 4)))
	if u(o) < u(s) {
		c = r
		f = q
		goto d
	}
	t = o - s
	w = l0 + r
	if f+-2 < 1 {
		G = w
		H = t
		goto e
	}
	x = w
	g = t
	y = q
	h = c + 11140556
f:
	S++
	if S&8191 == 0 {
		base.SpinRelax()
	}
	T = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	if z == T {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = base.I32_div_u_s(g, A)
	D = g - C*A
	E = z + C<<2
	F = y + -1
	if 1 < F {
		x = E
		g = D
		y = F
		h = h + -4
		goto f
	}
	G = E
	H = D
e:
	V = 0
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4)))))
	if J == V {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = J + W*H
g:
	if j != 0 {
		goto h
	}
	Fn52049(m, l0+20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if K == 0 {
		goto i
	}
	b = K
j:
	Y = 0
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	if Z&1 == Y {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if N == 0 {
		goto c
	}
	m.T0[N].(func(*base.Module, i))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	Fn9058(m, b)
	a = m.M
	if L != 0 {
		b = L
		goto j
	}
i:
	Fn52049(m, l0+20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = l0
	d = 0
k:
	ac = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if e == ac {
		goto l
	}
	if d == 0 {
		goto m
	}
	n = 0
n:
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+n, i(0), 4)))))
	Fn52051(m, ad, d+-1)
	a = m.M
	O = n + 4
	if O != 1024 {
		n = O
		goto n
	}
	P = e
o:
	Fn9058(m, P)
	a = m.M
l:
	Q = 4
	R = d + 1
	if R != Q {
		l = l + Q
		d = R
		goto k
	}
	return
b:
	j = 0
	goto g
a:
	return
m:
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+-4, i(0), 4)))))
	P = ae
	goto o
}
func Fn52068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, f, g, h, a, d, j, q, k, l, r, n, s, o i
	e = 510
	f = l1 + e
	if e < l2-l1 {
		goto b
	}
	g = l2
c:
	if l2 != 0 {
		goto d
	}
	h = f
e:
	a = 0
f:
	d = l0 + a
	if h-l1 == a {
		goto g
	}
	j = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1+a)), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(j)
	if j != 0 {
		a = a + 1
		goto f
	}
h:
	if a == 0 {
		o = l0
		goto i
	}
	k = l0 + a
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(k+-1)), 0, 1))))
	if l == 0 {
		goto a
	}
	if l == 47 {
		goto a
	}
	r = 47
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(r)
	n = k + 1
	s = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 1))) = b(s)
	o = n
i:
	return o
b:
	g = f
	goto c
d:
	h = g
	goto e
g:
	q = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l0+a)), 0, 1))) = b(q)
	goto h
a:
	return d
}
func Fn52108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, c, g, j, h, k i
	if l3 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		b = *I(p.Add(a, v(u(l1))+8))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
	}
	e = l0 + l2&127<<2
	f = e + 668
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 668, 4)))
	*I(p.Add(a, v(u(l1))+8)) = c
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1 + 8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if g&32 == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+44)) = g & -33
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		h = -1
		*I(p.Add(a, v(u(l0))+64)) = j + h
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1216, 4)))
		*I(p.Add(a, v(u(l0))+1216)) = k + h
	}
	return
}
func Fn52158(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, c, h, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = 7
	g = d + f
	c = i(-2) << (uint(g&f) % 32)
	h = *I(p.Add(a, u(l0)))
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h
b:
	*I(p.Add(a, v(u(l0))+8)) = 0
	*B(p.Add(a, v(u(l0))+11)) = b(c)
	return
a:
	e = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h + i(u(d+31)>>(uint(e)%32))&536870908 + -4
	switch i(u(g)>>(uint(e)%32)) & e {
	default:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
	}
	*I(p.Add(a, v(u(l0))+8)) = -16777216
	*B(p.Add(a, v(u(l0))+10)) = b(c)
	return
d:
	*I(p.Add(a, v(u(l0))+8)) = -256
	*B(p.Add(a, v(u(l0))+9)) = b(c)
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = -1
	*B(p.Add(a, v(u(l0))+8)) = b(c)
	return
}
func Fn52187(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, j, e, k, l, f, n, g, h, o, q, b, r i
	_, _ = l, r
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18399588, 4)))
	d = 18400816
	j = i(*B(p.Add(a, base.MemoryEA(m, 18400816, 0, 1))))
	if j&15 != 0 {
		goto b
	}
	e = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if k == e {
		goto c
	}
b:
	l = Fn9547(m, d, 0)
	a = m.M
c:
	f = 1017540
	if l0 < 0 {
		b = f
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(c)))
	if (n-g)>>3 <= l0 {
		b = f
		goto a
	}
	h = g + l0<<3
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if o != 0 {
		goto d
	}
	b = 1017607
a:
	r = Fn9550(m, 18400816)
	a = m.M
	return b
d:
	q = *I(p.Add(a, u(h)))
	b = q
	goto a
}
func Fn52343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, g, h, c, e, j, d i
	f = m.G0
	a = f - 160
	m.G0 = a
	g = Fn52202(m, l0, a+16, l2)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g != 0 {
		goto d
	}
	d = 1
b:
	m.G0 = a + 160
	return d
d:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 4)))
	if l1 == 0 {
		goto a
	}
	if c&127 == 0 {
		goto a
	}
	if c&57344 != 32768 {
		goto a
	}
	e = 53
e:
	*I(p.Add(b, u(a))) = l0
	Fn52183(m, 2, e, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		d = 0
		goto b
	}
c:
	return 0
a:
	if c&57346 != 32770 {
		d = 2
		goto b
	}
	e = 54
	goto e
}
func Fn52822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, l, f, n, o, q, b, r, s, g, h, c, j, t, w i
	var x, y, k, z, A i
	_, _, _, _, _ = o, r, t, x, z
	d = 96
	if l1 == 0 {
		b = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	if e == 0 {
		b = d
		goto b
	}
	l = Fn9478(m, l2)
	a = m.M
	f = Fn26876(m, e, l2, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != -1 {
		b = f
		goto b
	}
	o = Fn9391(m, l2, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	r = Fn9415(m, b, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if g == 0 {
		goto c
	}
	h = g
	c = l2 + 1
d:
	j = base.I32_extend8_s(h)
	if b != j {
		goto e
	}
	t = Fn9415(m, b, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	x = Fn9415(m, j, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if k != 0 {
		h = k
		c = c + 1
		goto d
	}
c:
	z = Fn9415(m, b, l0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
}
func Fn52979(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r i
	var s j
	d = m.G0
	c = d - 16
	m.G0 = c
	b = Fn9646(m, c+4, 9359917)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn53440(m, b, l0, 1, 0)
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
	return f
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
	return 0
	goto a
}
func Fn53053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, c, l, d, n, o, e, q, f, r i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if h != 0 {
		goto a
	}
	j = 0
	c = *I(p.Add(a, k[26]))
	if l1 == j {
		goto c
	}
	if c == 0 {
		goto a
	}
c:
	if l1 != 0 {
		e = c
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9916788
	*I(p.Add(a, v(u(b))+8)) = 22829
	l = *I(p.Add(a, k[28]))
	d = 1
	Fn55720(m, l+80, d, d, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, k[26]))
	e = o
d:
	q = *I(p.Add(a, k[27]))
	f = 1
	Fn57097(m, q, l1^f|base.B2i32(e == f))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return 0
b:
	return 0
}
func Fn53110(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, c, d, e, f, g, h, l, n, o i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = c & 32
	if d != 0 {
		e = 9359917
	} else {
		e = 1535504
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	if d != 0 {
		f = 0
	} else {
		f = 768
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	if c&1 != 0 {
		g = -132
	} else {
		g = -137
	}
	h = 1
	*I(p.Add(a, u(b))) = i(u(g+k) >> (uint(h) % 32))
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	Fn25222(m, n, h, 139, 1275308, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn53123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, l, n, o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		goto b
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if d != 0 {
		goto c
	}
	e = Fn57687(m, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+l1<<2)), 0, 4)))
	b = l0 + 8
	Fn53124(m, h+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, k[29]))
	Fn58617(m, l, b, l2, l3&65535)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
c:
	Fn58989(m, 1471140, 337615, 398)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 203333, 337615, 397)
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
func Fn53412(m *base.Module, l0 int32) {
	a := m.M
	var o, b, q, c, r, d, e, g, h, s, j, k, l, n, f, t i
	var w, x i
	_ = w
	o = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if b == o {
		goto b
	}
	if 50799999 < u(l0+50800016) {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = q + l0&3<<2 + 256
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = Fn53365(m, t, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
b:
	return
c:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		f = r + l0&63<<2
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, u(c)))
	if d != e {
		goto e
	}
	j = 0
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = 2
	if j != 0 {
		goto g
	}
	n = k + l0&63<<(uint(l)%32)
h:
	f = n
	goto a
e:
	g = Fn9494(m, e, l0, (d-e)>>2)
	a = m.M
	if g != 0 {
		goto i
	}
	h = d
j:
	s = *I(p.Add(a, v(u(c))+4))
	j = base.B2i32(h != s)
	goto f
i:
	h = g
	goto j
g:
	n = k + l0&3<<(uint(l)%32) + 256
	goto h
d:
	return
}
func Fn53436(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r i
	var s j
	d = m.G0
	c = d - 16
	m.G0 = c
	b = Fn9646(m, c+4, 9359917)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn53440(m, l0, b, 2, 0)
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
	return f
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
	return 0
	goto a
}
func Fn53437(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r i
	var s j
	d = m.G0
	c = d - 16
	m.G0 = c
	b = Fn9646(m, c+4, 9359917)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn53440(m, l0, b, 3, 0)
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
	return f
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
	return 0
	goto a
}
func Fn53481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, q, c, r, e, f, h, j, s, k, l, n, o, g, t i
	var w, x i
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if 50799999 < u(b+50800016) {
		c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
		if c != 0 {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			f = *I(p.Add(a, u(c)))
			if e != f {
				h = Fn9494(m, f, b, (e-f)>>2)
				a = m.M
				if h != 0 {
					j = h
				} else {
					j = e
				}
				s = *I(p.Add(a, v(u(c))+4))
				k = base.B2i32(j != s)
			} else {
				k = 0
			}
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			n = 2
			if k != 0 {
				o = l + b&3<<(uint(n)%32) + 256
			} else {
				o = l + b&63<<(uint(n)%32)
			}
			g = o
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			g = r + b&63<<2
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = q + b&3<<2 + 256
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = Fn53479(m, t, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	return w
}
func Fn53505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, k, c, g, d, e, l, n, o, A, q, r, s, t, C, w i
	var j, x, D, E, F, G, y, J, f, K, L i
	z = m.G0
	k = 16
	c = z - k
	m.G0 = c
	g = 8
	d = c + g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+54)), 0, 4)))
	l = 24
	n = 65280
	o = e<<(uint(l)%32) | e&n<<(uint(g)%32) | (i(u(e)>>(uint(g)%32))&n | i(u(e)>>(uint(l)%32)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	q = i(u(o)>>6) & 15
	if q != 0 {
		r = i(512) << (uint(q) % 32)
	} else {
		r = 16384
	}
	s = r & 130560
	t = A<<(uint(k)%32)&-131072 | s
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = i(u(o)>>1) & 15
	if w != 0 {
		j = t | 131072
		x = i(512) << (uint(w) % 32) & 130048
	} else {
		j = t & 16645632
		x = s
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(j)
	D = i(u(j) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(D)
	*I(p.Add(a, u(d))) = x | C&-131072
	E = i(*H(p.Add(a, v(u(d))+4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))) = h(E)
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = F&-131072 | G&131071
	y = l0 + 10
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	f = 16
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	L = i(u(J<<(uint(f)%32)&16515072|K<<(uint(f)%32)&196608) >> (uint(f) % 32))
	*B(p.Add(a, u(y))) = b(L)
	m.G0 = c + f
	return
}
func Fn53966(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, o, q, r, s, l, e, n, f, g, t, h, d i
	var w, x i
	_ = r
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = l0 + 4
	if j == k {
		goto a
	}
	b = j
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if c == 0 {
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
	Fn9058(m, c)
	a = m.M
c:
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto e
	}
	e = l
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n != 0 {
		e = n
		goto f
	}
	h = e
g:
	if h != k {
		b = h
		goto b
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn54005(m, l0, w)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn54005(m, l0, x)
	a = m.M
	Fn9058(m, d)
	a = m.M
h:
	return l0
d:
	return 0
e:
	f = b
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != t {
		f = g
		goto i
	}
	h = g
	goto g
}
func Fn53971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, c, d i
	var k j
	e = m.G0
	if l3 == 0 {
		goto a
	}
	if u(l3) < 268435456 {
		goto e
	}
	Fn54026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l3<<4
	d = l2 - l1
	if l2 == l1 {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, d)
d:
	*I(p.Add(a, v(u(l0))+4)) = b + d
	goto a
b:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	Fn9058(m, c)
	a = m.M
f:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	return
e:
	b = Fn54025(m, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn54049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, j, d, e, k, c, l, n, o, q, r, s, f i
	_, _ = n, r
	g = m.G0
	b = g - 160
	m.G0 = b
	if l1 != 0 {
		d = l1
		goto c
	}
	h = Fn52143(m, 17820760)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = h
c:
	e = Fn52805(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if -1 < e {
		f = e
		goto d
	}
	c = Fn52838(m, b+8, 1, 12792)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	n = Fn9639(m, c+4, 411234, 34)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	r = Fn59015(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = -1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	m.G0 = b + 160
	return
a:
	return
b:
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
func Fn54149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, q, d, e, r, b, s, j, f, k, l, t, w, x, y, z i
	var g, n, A, c, o, B i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 372, 4)))
	if q == 0 {
		goto b
	}
	d = h
	e = 0
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = r + e*112
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	if s&1152 != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if j == 0 {
		c = d
		goto a
	}
	f = 12
	k = j
	l = 0
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+f)), 0, 2))))
	if u(w) <= u(l1) {
		g = k
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, l2, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(b))+12))
	g = z
e:
	n = l + 1
	if u(n) < u(g) {
		f = f + 24
		k = g
		l = n
		goto d
	}
	A = *I(p.Add(a, u(l0)))
	c = A
a:
	o = e + 1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 4)))
	if u(o) < u(B) {
		d = c
		e = o
		goto c
	}
b:
	return
f:
	return
}
func Fn54227(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	c = e + 384
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn15025(m, f+776, 2, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 10281964
	Fn15035(m, h+776, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn54279(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var d, q, e, n, f, g, h, o, r, b, k, c i
	var s, t, w, l, x j
	_ = r
	d = 1
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(l1) < v(s) {
		c = d
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if l1 == t {
		c = d
		goto a
	}
	Fn58832(m, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = *J(p.Add(a, u(l0)))
	if v(l1) < v(w) {
		goto c
	}
	return 0
a:
	return c
b:
	return 0
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+24))
	f = n
	g = e
d:
	h = i(u(g) >> 1)
	o = f + h<<3
	l = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	r = base.B2i32(v(l) < v(l1))
	if v(l) < v(l1) {
		goto e
	}
	b = f
f:
	if v(l) < v(l1) {
		goto g
	}
	k = h
h:
	if k != 0 {
		f = b
		g = k
		goto d
	}
	if b != n+e<<3 {
		goto i
	}
	return 1
e:
	b = o + 8
	goto f
g:
	k = g + (h ^ -1)
	goto h
i:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	c = base.B2i32(v(l1) < v(x))
	goto a
}
func Fn54746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, d, b, k, e, f, l, n, o, q, r, g, h, s, t i
	var w, x i
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	b = Fn59044(m, l0, j, l2, c, c, d&255, i(u(d)>>8)&273|512, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+48))
	if e&128 == 0 {
		g = e
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+32))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	n = Fn9478(m, f)
	a = m.M
	o = Fn59051(m, l, f, n+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = o
	r = *I(p.Add(a, v(u(l1))+48))
	g = r
b:
	if g&64 == 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l1))+28))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	t = Fn9478(m, h)
	a = m.M
	w = Fn59051(m, s, h, t+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = w
c:
	return b
a:
	return 0
}
func Fn54973(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, j, k, l, n, d, o, q, r, s, t, e, c i
	_ = o
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn54981(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 10 {
		goto c
	}
	c = 1037
b:
	m.G0 = b + 16
	return c
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = Fn57587(m, j, b+11, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	c = 1016
	goto b
a:
	return 0
d:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if n != 1 {
		c = 0
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == -1 {
		goto e
	}
	o = Fn57604(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = -1
e:
	r = *I(p.Add(a, v(u(l0))+4))
	s = Fn57602(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	e = 1016
g:
	c = e
	goto b
f:
	e = 0
	goto g
}
func Fn55040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, e, f, g, c, l, n, h, j, k i
	if l3 == l4 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
		if l0 == l2 {
		} else {
			if l3 != b {
				d = 1
				e = l3
				for {
					f = d + 1
					g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
					if g != b {
						d = f
						e = g
						continue
					}
					break
					break
				}
				c = f
			} else {
				c = 1
			}
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
			*I(p.Add(a, v(u(l2))+8)) = l - c
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			*I(p.Add(a, v(u(l0))+8)) = n + c
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = j
		*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = h
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		*I(p.Add(a, u(l3))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = l3
		*I(p.Add(a, u(l1))) = b
		*I(p.Add(a, v(u(b))+4)) = l1
	}
	return
}
func Fn55062(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, d, s, t i
	var w, x j
	_ = k
	b = m.G0
	c = Fn9055(m, 112)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = Fn55064(m, c)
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
func Fn55063(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, d, s, t i
	var w, x j
	_ = k
	b = m.G0
	c = Fn9055(m, 248)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = Fn55025(m, c)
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
func Fn55277(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, c, j, k, l, n, o, b, f, q, d, g, r, s i
	_ = l
	h = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		b = e
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4)))
	if j != 12231 {
		goto d
	}
	Fn58989(m, 1469476, 517310, 93)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return l0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	d = f
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto f
	}
	goto b
d:
	l = Fn53157(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	b = o
	goto c
e:
	return 0
}
func Fn55450(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B j
	_, _, _, _, _ = g, r, t, x, z
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	g = Fn8422(m, b+12, l0+f+28)
	a = m.M
	c = Fn8427(m, b+12, 17640416)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, c, 10)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	t = Fn8423(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn8135(m, l0, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn8097(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
b:
	q = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn8423(m, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn55494(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, d, s, t i
	var w, x j
	_ = k
	b = m.G0
	c = Fn9055(m, 168)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = Fn55530(m, c)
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
func Fn55828(m *base.Module, l0 int32, l1 int64, l2 float32) {
	a := m.M
	var f, y, b, z, r, s, c, t, l, n, g, h, k, d, e, w i
	var o, q, A, B, C, D, E, G, H, K i
	var x, L, N j
	_ = G
	f = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	t = -1
	if c == f {
		o = t
		goto a
	}
	if f < c {
		goto f
	}
	d = f
	e = c
g:
	if d != e {
		goto b
	}
	if c <= d {
		goto b
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(s+e<<4)), 0, 8)))
	if l1 != L {
		goto h
	}
	q = e
d:
	if -1 < q {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	B = Fn59005(m, A, b+32, b+40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto e
	}
	*F(p.Add(a, v(u(b))+16)) = l2
	N = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = N
	Fn55826(m, l0, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+120))
	G = Fn59001(m, E, b+32, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = K + 48
e:
	m.G0 = b + 48
	return
a:
	q = o
	goto d
f:
	l = f
	n = c
i:
	g = (n + l) >> 1
	x = *J(p.Add(a, base.MemoryEA(m, v(u(s+g<<4)), 0, 8)))
	if v(l1) <= v(x) {
		goto j
	}
	h = g + 1
	k = n
k:
	if h < k {
		l = h
		n = k
		goto i
	}
	d = h
	e = k
	goto g
j:
	if !(v(l1) < v(x)) {
		q = g
		goto d
	}
	h = l
	k = g + -1
	goto k
b:
	if d != 0 {
		goto l
	}
	w = -1
m:
	o = w
	goto a
h:
	if e == 0 {
		o = t
		goto a
	}
	goto b
l:
	w = 0 - d
	goto m
c:
	return
}
func Fn55851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, a, h, k, l, n, o, q, r, d, s, e i
	var f j
	g = m.G0
	a = g - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 8))) = f
	*I(p.Add(c, v(u(a))+40)) = 0
	k = 32
	*B(p.Add(c, v(u(a))+36)) = b(k)
	*J(p.Add(c, u(a))) = f
b:
	l = Fn55852(m, h, a+44, l1+l2, a, a+16)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	e = 0
d:
	m.G0 = a + 48
	return e
e:
	e = d
	goto d
c:
	o = *I(p.Add(c, u(a)))
	q = *I(p.Add(c, v(u(a))+4))
	r = *I(p.Add(c, v(u(l0))+4))
	d = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, o, q, a+16)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	goto e
a:
	return 0
}
func Fn56369(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, c, j, k, l, n, o, b, f, q, d, g, r, s i
	_ = l
	h = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		b = e
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4)))
	if j != 12231 {
		goto d
	}
	Fn58989(m, 1469476, 518209, 3173)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return l0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	d = f
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto f
	}
	goto b
d:
	l = Fn53157(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	b = o
	goto c
e:
	return 0
}
func Fn56676(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, l, n i
	var c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	c = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	e = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto b
	}
	if e != -1 {
		goto c
	}
b:
	f = *I(p.Add(a, k[30]))
	if u((f+-1)&b) <= 37 {
		goto d
	}
	Fn57541(m, b, e, 4, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn57541(m, b+4, base.I32_wrap_i64(j(v(c)>>32)), 2, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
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
func Fn56724(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, l, n i
	var c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	c = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	e = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto b
	}
	if e != -1 {
		goto c
	}
b:
	f = *I(p.Add(a, k[30]))
	if u((f+-1)&b) <= 37 {
		goto d
	}
	Fn57541(m, b, e, 4, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn57541(m, b+4, base.I32_wrap_i64(j(v(c)>>32)), 2, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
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
func Fn56738(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, l, n i
	var c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	c = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	e = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto b
	}
	if e != -1 {
		goto c
	}
b:
	f = *I(p.Add(a, k[30]))
	if u((f+-1)&b) <= 37 {
		goto d
	}
	Fn57541(m, b, e, 4, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn57541(m, b+4, base.I32_wrap_i64(j(v(c)>>32)), 2, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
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
func Fn56793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, j, d, b, e, f, g, k, l, n i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	c = 8
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	d = h<<(uint(c)%32) | j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = *I(p.Add(a, v(u(l1))+4))
	e = 24
	f = 65280
	g = b<<(uint(e)%32) | b&f<<(uint(c)%32) | (i(u(b)>>(uint(c)%32))&f | i(u(b)>>(uint(e)%32)))
	*I(p.Add(a, u(l0))) = g
	if g == -1 {
		goto b
	}
	if u(d) <= 37 {
		goto c
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if !(u((k+-1)&(l1+4)) <= 37) {
		return
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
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
func Fn56894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, f, g, q, r, d, e, b, k, l, n i
	var s, t, w, x, y j
	o = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if l3 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	s = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(f)+32) <= v(s) {
		d = c
		e = f
		goto b
	}
	g = Fn59052(m, l3, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	d = g
	e = r
b:
	b = d + e
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 32
	k = 24
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = t
	l = 16
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = w
	n = 8
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = y
d:
	*H(p.Add(a, v(u(l0))+4)) = h(o)
	return
a:
	*I(p.Add(a, u(l0))) = l1
	goto d
c:
	return
}
func Fn56895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, b, k, l, n, o, q, c, e, r, s, f, t i
	var d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l2
	*I(p.Add(a, v(u(l0))+8)) = l5
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	*I(p.Add(a, v(u(l0))+4)) = h
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d&4294967295*1048577 + j(v(d)>>32) ^ 1653893711
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 184, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 1))))
	if base.B2i32(k < 0) == n&1 {
		goto b
	}
	Fn54441(m, l3, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn58989(m, 0, 338796, 159)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *I(p.Add(a, v(u(l0))+8))
	if c&24576 == 0 {
		goto c
	}
	if c&8192 != 0 {
		goto d
	}
	e = 1
e:
	f = e
f:
	*I(p.Add(a, v(u(l0))+12)) = f
	t = *I(p.Add(a, v(u(l0))+32))
	if t != 1 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = c & -1537
g:
	return l0
a:
	return 0
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	s = i(*B(p.Add(a, v(u(b))+42)))
	f = i(u(r|s<<8&32512+64)>>3) + 1
	goto f
d:
	e = 12
	goto e
}
func Fn57289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, k, l j
	var c, n, o, q, r, s, t i
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	k = 4278190080
	l = 8
	*J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = a<<(uint(d)%64) | a&e<<(uint(f)%64) | (a&g<<(uint(h)%64) | a&k<<(uint(l)%64)) | (j(v(a)>>(uint(l)%64))&k | j(v(a)>>(uint(h)%64))&g | (j(v(a)>>(uint(f)%64))&e | j(v(a)>>(uint(d)%64))))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 508, 4)))
	n = 24
	o = 65280
	q = 8
	r = *I(p.Add(b, base.MemoryEA(m, 0, 18517172, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l0, 508)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	return base.B2i32(c<<(uint(n)%32)|c&o<<(uint(q)%32)|(i(u(c)>>(uint(q)%32))&o|i(u(c)>>(uint(n)%32))) == s)
}
func Fn57424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	var h, l, n, o, q, r, s j
	_, _ = d, g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 1 {
		goto a
	}
	d = 0
	h = *J(p.Add(a, base.MemoryEA(m, 0, 1142728, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = h
	l = *J(p.Add(a, k[33]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = l
	n = *J(p.Add(a, k[34]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = n
	o = *J(p.Add(a, k[35]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = o
b:
	b = 1
c:
	return b
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 2 {
		b = 0
		goto c
	}
	g = 0
	q = *J(p.Add(a, base.MemoryEA(m, 0, 1273779, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+15)), 0, 8))) = q
	r = *J(p.Add(a, k[31]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = r
	s = *J(p.Add(a, k[32]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = s
	goto b
}
func Fn57687(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, d, s, t i
	var w, x j
	_ = k
	b = m.G0
	c = Fn9055(m, 88)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = Fn57684(m, c)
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
func Fn57827(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var d, o, q, r, s, t, w, x, y j
	var h, e, k, l, z, A, f, g, n, c, C i
	d = l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	o = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(k)+8) <= v(o) {
		f = e
		g = k
		goto a
	}
	l = Fn59052(m, h, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	f = l
	g = A
a:
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + n
	c = f + g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(d)
	q = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+6)) = b(q)
	r = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+5)) = b(r)
	s = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+4)) = b(s)
	t = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+3)) = b(t)
	w = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+2)) = b(w)
	x = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+1)) = b(x)
	y = j(v(d) >> 56)
	*B(p.Add(a, u(c))) = b(y)
	Fn57818(m, l0, l1, c, n, 3, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
b:
	return
}
func Fn57948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, k, l, c, n i
	var o j
	d = m.G0
	b = d - 432
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 1))))
	if f&1 != 0 {
		goto c
	}
	Fn57945(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = b + 432
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 428, 4))) = 0
	*I(p.Add(a, v(u(b))+12)) = 1789
	*I(p.Add(a, v(u(b))+8)) = 518078
	*I(p.Add(a, v(u(b))+16)) = 100
	o = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = o
	h = Fn59087(m, l1, l2, b+16, -1, b, b+428)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn57947(m, l0, l1, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+428))
	if c == 0 {
		goto b
	}
	Fn57949(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
}
func Fn57959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, d, l, e, n, f, c, o, q i
	var r j
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 == 0 {
		c = l2
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if h&4 == 0 {
			c = l2
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			d = k + l2*12
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
			n = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))))
			if n&4095 != 0 {
				f = i(u(e) >> 16)
			} else {
				f = e & 32767
			}
			c = f
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 130
	*I(p.Add(a, v(u(b))+8)) = 517987
	r = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = r
	Fn57954(m, l0, l1, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c<<2+12)), 0, 4)))
	m.G0 = b + 16
	return q & -2147483648
}
func Fn57960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, d, l, e, n, f, c, o, q i
	var r j
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 == 0 {
		c = l2
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if h&4 == 0 {
			c = l2
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			d = k + l2*12
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
			n = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))))
			if n&4095 != 0 {
				f = i(u(e) >> 16)
			} else {
				f = e & 32767
			}
			c = f
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 140
	*I(p.Add(a, v(u(b))+8)) = 517987
	r = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = r
	Fn57954(m, l0, l1, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c<<2+12)), 0, 4)))
	m.G0 = b + 16
	return q & 536870912
}
func Fn58000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, c, d, e, f, g, h, j, q, r, s, t, w, l i
	var x i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = m.G4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if d != 0 {
		f = d
	} else {
		e = 17643464
		*I(p.Add(a, k[36])) = e
		f = e
	}
	g = c >> 31
	h = c ^ g - g
	if 79 < u(h) {
		j = 0
	} else {
		j = h
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(j<<1)), 9714976, 2))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	s = Fn9264(m, q+9713392, r)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = c
	if w < 0 {
		l = t
	} else {
		l = l1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l
	Fn52877(m, l0, 2, 1810, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn58134(m *base.Module, l0 int32) {
	a := m.M
	var c, k, e, f, g, d, l, h, n, b, o, j, q, r, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = c + k
	f = 0
	g = *I(p.Add(a, v(u(c))+20))
	if g == f {
		b = f
		goto c
	}
	d = g
f:
	if u(e) < u(d) {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if u(d+l) < u(e) {
		goto d
	}
	b = d
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if e == b+o {
		goto a
	}
	j = e - b
	*I(p.Add(a, v(u(b))+40)) = j
	if c == b {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if j != q {
		goto a
	}
	Fn59057(m, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	Fn59059(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
e:
	return
g:
	b = f
	goto c
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if h != 0 {
		d = h
		goto f
	}
	goto g
b:
	return
}
func Fn58396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, e, r, b, s, t, w, f, x, d i
	var g, h, y j
	k = m.G0
	c = k - 16
	m.G0 = c
	l = Fn58397(m, 2, l0, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 10 {
		d = 10
		goto b
	}
	o = Fn58397(m, 65569, l0, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 10 {
		d = 10
		goto b
	}
	e = 0
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 50000000
	r = m.G0
	b = r - 16
	m.G0 = b
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if g < 1 {
		goto c
	}
	h = base.I64_div_u_s(g, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	y = h*3294967296 + g
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(y)
	s = m.G1
e:
	t = Fn9094(m, b, b)
	a = m.M
	if t != -1 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4)))
	if w == 27 {
		goto e
	}
c:
	m.G0 = b + 16
	f = Fn58397(m, 65569, l0, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 10 {
		d = f
		goto b
	}
	if u(e) < 99 {
		e = e + 1
		goto d
	}
	d = f
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn58469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, c, d, e, f, g, h, j, q, r, s, t, w, l i
	var x i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = m.G4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if d != 0 {
		f = d
	} else {
		e = 17643464
		*I(p.Add(a, k[36])) = e
		f = e
	}
	g = c >> 31
	h = c ^ g - g
	if 79 < u(h) {
		j = 0
	} else {
		j = h
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(j<<1)), 9714976, 2))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	s = Fn9264(m, q+9713392, r)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = c
	if w < 0 {
		l = t
	} else {
		l = l1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l
	Fn52877(m, l0, 1, 1811, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn58525(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, d, l, e, n, o, q, r i
	var s j
	_ = q
	f = l0
	g = m.G0
	c = g - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 3285
	*I(p.Add(a, v(u(c))+8)) = 503904
	s = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = s
	Fn52839(m, 18459444, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 14870593, 1))) = b(f)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18459444), 4))), u(d))
	l = base.AtomicLoad32_8u(m, d, i(18459472))
	if l != 1 {
		goto b
	}
	e = 0
	base.AtomicStore32_8(m, e, i(18459472), e)
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18459448, 4)))
	Fn57688(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[37])) = r + 1
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn58667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, k, d, e, f, g, l, n i
	var o, h, q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(464), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = base.I64_extend_i32_u(l1)
	*J(p.Add(a, v(u(l0))+8)) = o
	*J(p.Add(a, u(l0))) = base.I64_extend_i32_u(c)
	b = -1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	d = k & 240
	if d == 16 {
		e = b
		f = b
		g = b
		goto b
	}
	if d != 32 {
		goto c
	}
	h = *J(p.Add(a, v(u(l1))+20))
	e = base.I32_wrap_i64(h)
	f = base.I32_wrap_i64(j(v(h) >> 32))
	g = l2
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = g
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+24)) = e
	q = Fn57019(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = q
	return
c:
	Fn58989(m, 0, 507017, 671)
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
func Fn58724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, d, s, t i
	var w, x j
	_ = k
	b = m.G0
	c = Fn9055(m, 32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = Fn58726(m, c, l1)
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
func Fn58902(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	switch d {
	case 0, 1:
		goto c
	case 2, 3:
		goto b
	default:
	}
	Fn58989(m, 0, 503479, 2378)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1076350, 503479, 2371)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 205698, 503479, 2364)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if f != 1 {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if b == 0 {
		goto e
	}
	c = 0
	*I(p.Add(a, v(u(l0))+136)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 5
	*I(p.Add(a, v(u(l0))+100)) = c
f:
	g = *I(p.Add(a, v(u(l0))+96))
	if g != 1 {
		goto d
	}
	return
c:
	Fn58903(m, l0, 1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
a:
	return
}
func Fn59007(m *base.Module) {
	a := m.M
	var n, o, c, d, q, r, e, s, f, t, w, g, x, y, z, h i
	var k, A, l, C, D i
	var E j
	n = m.G1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+536)), 0, 1))))
	if o != 0 {
	} else {
		c = m.G1
		d = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c+536)), 0, 1))) = b(d)
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 1))))
		if q&d == 0 {
			e = m.G1
			s = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(e+512)), 0, 1))) = b(s)
			f = e + 508
			t = m.G1
			w = *I(p.Add(a, base.MemoryEA(m, v(u(t+376)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
			g = f
		} else {
			r = m.G1
			g = r + 508
		}
		x = m.G1
		y = m.G1
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+504)), 0, 1))))
		if z != 0 {
		} else {
			h = m.G1
			k = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(h+504)), 0, 1))) = b(k)
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+512)), 0, 1))))
			if A&k != 0 {
			} else {
				l = m.G1
				C = 1
				*B(p.Add(a, base.MemoryEA(m, v(u(l+512)), 0, 1))) = b(C)
				D = Fn9565(m)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(l+508)), 0, 4))) = D
			}
		}
		E = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(x+528)), 0, 8))) = E
	}
	return
}
func Fn59029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, w, y, z, l, c, af, n, o, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, A, au, av, aw, ax, ay, az, aA, aB i
	var b, C, aC, g, q, r, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, d, h, aR, D, E, aS, F, G, aT, H, J, aU i
	var K, L, aV, N, O, aW, aX, P, aY, aZ, Q, bw, a0, a1, e, R i
	var a2, j, s, t, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, S, k, f, bi, T, U, bj, V, W, bk, X, Y, bl i
	var Z, aa, bm, ab, ac, bn, bo, ad, bp, bq, br, bx, by, bz, bA, x i
	var bs, bt, bu, bv i
	ae = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = ae
	z = -8
m:
	l = w + z
	c = 8
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 1))))
	n = -1804972288
	o = 1463735687
	ag = (y^af)<<(uint(c)%32) ^ n + y ^ o + af
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+9)), 0, 1))))
	ai = (ag^ah)<<(uint(c)%32) ^ n + ag ^ o + ah
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+10)), 0, 1))))
	ak = (ai^aj)<<(uint(c)%32) ^ n + ai ^ o + aj
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
	am = (ak^al)<<(uint(c)%32) ^ n + ak ^ o + al
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 1))))
	ao = (am^an)<<(uint(c)%32) ^ n + am ^ o + an
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+13)), 0, 1))))
	aq = (ao^ap)<<(uint(c)%32) ^ n + ao ^ o + ap
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+14)), 0, 1))))
	as = (aq^ar)<<(uint(c)%32) ^ n + aq ^ o + ar
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+15)), 0, 1))))
	A = (as^at)<<(uint(c)%32) ^ n + as ^ o + at
	au = z + c
	if u(au) < 16 {
		y = A
		z = au
		goto m
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 1))))
	aw = 8
	ax = -1804972288
	ay = 1463735687
	az = (A^av)<<(uint(aw)%32) ^ ax + A ^ ay + av
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 25, 1))))
	aB = (az^aA)<<(uint(aw)%32) ^ ax + az ^ ay + aA
	b = w + 4
	C = 0
n:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	g = 8
	q = -1804972288
	r = 1463735687
	aD = (C^aC)<<(uint(g)%32) ^ q + C ^ r + aC
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	aF = (aD^aE)<<(uint(g)%32) ^ q + aD ^ r + aE
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	aH = (aF^aG)<<(uint(g)%32) ^ q + aF ^ r + aG
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	aJ = (aH^aI)<<(uint(g)%32) ^ q + aH ^ r + aI
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 1))))
	aL = (aJ^aK)<<(uint(g)%32) ^ q + aJ ^ r + aK
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+5)), 0, 1))))
	aN = (aL^aM)<<(uint(g)%32) ^ q + aL ^ r + aM
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+6)), 0, 1))))
	aP = (aN^aO)<<(uint(g)%32) ^ q + aN ^ r + aO
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+7)), 0, 1))))
	d = (aP^aQ)<<(uint(g)%32) ^ q + aP ^ r + aQ
	h = b + g
	if u(h) < u(w+20) {
		b = h
		C = d
		goto n
	}
	switch i(6) {
	default:
		aZ = d
	case 1:
		aX = h
		P = d
		goto a
	case 2:
		N = h
		O = d
		goto b
	case 3:
		K = h
		L = d
		goto c
	case 4:
		H = h
		J = d
		goto d
	case 5:
		F = h
		G = d
		goto e
	case 6:
		D = h
		E = d
		goto f
	case 7:
		goto o
	}
p:
	Q = w + 38
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	a0 = bw + -46
	a1 = a0 & -8
	if a1 != 0 {
		goto q
	}
	k = Q
	f = 0
r:
	switch a0 & 7 {
	default:
		bq = f
	case 1:
		bo = k
		ad = f
		goto g
	case 2:
		ab = k
		ac = f
		goto h
	case 3:
		Z = k
		aa = f
		goto i
	case 4:
		X = k
		Y = f
		goto j
	case 5:
		V = k
		W = f
		goto k
	case 6:
		T = k
		U = f
		goto l
	case 7:
		goto s
	}
t:
	br = aZ + bq
	bx = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 24, 4)))
	m.T0[by].(func(*base.Module, i, i, i, i, i, i))(m, l0, aB, br, l1, l2, l3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto u
	}
	if l2 == aB {
		goto v
	}
	bA = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 16, 4)))
	bs = 24
	bt = 65280
	bu = 8
	if l2 != x<<(uint(bs)%32)|x&bt<<(uint(bu)%32)|(i(u(x)>>(uint(bu)%32))&bt|i(u(x)>>(uint(bs)%32))) {
		bv = ae
		goto w
	}
v:
	bv = base.B2i32(l1 == 0) | base.B2i32(l1 == br)
w:
	return bv
a:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	aZ = (P^aY)<<8 ^ -1804972288 + P ^ 1463735687 + aY
	goto p
b:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	aX = N + 1
	P = (O^aW)<<8 ^ -1804972288 + O ^ 1463735687 + aW
	goto a
c:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	N = K + 1
	O = (L^aV)<<8 ^ -1804972288 + L ^ 1463735687 + aV
	goto b
d:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	K = H + 1
	L = (J^aU)<<8 ^ -1804972288 + J ^ 1463735687 + aU
	goto c
e:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	H = F + 1
	J = (G^aT)<<8 ^ -1804972288 + G ^ 1463735687 + aT
	goto d
f:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	F = D + 1
	G = (E^aS)<<8 ^ -1804972288 + E ^ 1463735687 + aS
	goto e
o:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	D = b + 9
	E = (d^aR)<<8 ^ -1804972288 + d ^ 1463735687 + aR
	goto f
q:
	e = Q
	R = 0
x:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	j = 8
	s = -1804972288
	t = 1463735687
	a3 = (R^a2)<<(uint(j)%32) ^ s + R ^ t + a2
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	a5 = (a3^a4)<<(uint(j)%32) ^ s + a3 ^ t + a4
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	a7 = (a5^a6)<<(uint(j)%32) ^ s + a5 ^ t + a6
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	a9 = (a7^a8)<<(uint(j)%32) ^ s + a7 ^ t + a8
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 1))))
	bb = (a9^ba)<<(uint(j)%32) ^ s + a9 ^ t + ba
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+5)), 0, 1))))
	bd = (bb^bc)<<(uint(j)%32) ^ s + bb ^ t + bc
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+6)), 0, 1))))
	bf = (bd^be)<<(uint(j)%32) ^ s + bd ^ t + be
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+7)), 0, 1))))
	bh = (bf^bg)<<(uint(j)%32) ^ s + bf ^ t + bg
	S = e + j
	if u(S) < u(Q+a1) {
		e = S
		R = bh
		goto x
	}
	k = S
	f = bh
	goto r
g:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	bq = (ad^bp)<<8 ^ -1804972288 + ad ^ 1463735687 + bp
	goto t
h:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	bo = ab + 1
	ad = (ac^bn)<<8 ^ -1804972288 + ac ^ 1463735687 + bn
	goto g
i:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	ab = Z + 1
	ac = (aa^bm)<<8 ^ -1804972288 + aa ^ 1463735687 + bm
	goto h
j:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	Z = X + 1
	aa = (Y^bl)<<8 ^ -1804972288 + Y ^ 1463735687 + bl
	goto i
k:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	X = V + 1
	Y = (W^bk)<<8 ^ -1804972288 + W ^ 1463735687 + bk
	goto j
l:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	V = T + 1
	W = (U^bj)<<8 ^ -1804972288 + U ^ 1463735687 + bj
	goto k
s:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	T = k + 1
	U = (f^bi)<<8 ^ -1804972288 + f ^ 1463735687 + bi
	goto l
u:
	return 0
}
func Fn59083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, d, l, e, n, f, c, o, q i
	var r j
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 == 0 {
		c = l2
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if h&4 == 0 {
			c = l2
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			d = k + l2*12
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
			n = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))))
			if n&4095 != 0 {
				f = i(u(e) >> 16)
			} else {
				f = e & 32767
			}
			c = f
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 156
	*I(p.Add(a, v(u(b))+8)) = 340804
	r = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = r
	Fn57954(m, l0, l1, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c<<2+12)), 0, 4)))
	m.G0 = b + 16
	return q & 1073741824
}
func Fn59349(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, g, b, h, e, k, f, l, n, o, q, r, s, t, w i
	var x i
	var y, z j
	_, _ = k, s
	d = m.G0
	c = Fn60392(m, 28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	b = Fn59265(m, c, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11206272
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	*I(p.Add(a, v(u(b))+20)) = o
c:
	return c
a:
	return 0
b:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
d:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	s = Fn59267(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto b
}
func Fn59431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	q := m.M
	var e, c, d, f, a, b, g, h, j, k, l, n, o i
	if l0 != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	e = 0
f:
	return e
d:
	if l1 == 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	c = l0
	d = l1
	f = l2
g:
	a = i(*B(p.Add(q, base.MemoryEA(m, v(u(d)), 0, 1))))
	b = i(*B(p.Add(q, base.MemoryEA(m, v(u(c)), 0, 1))))
	if b != 0 {
		goto h
	}
	if a&255 != 0 {
		goto i
	}
	g = 0
j:
	return g
e:
	e = -1
	goto f
a:
	return 1
c:
	return o
b:
	o = 0
	goto c
h:
	if a&255 == 0 {
		goto a
	}
	if u((b+-65)&255) < 26 {
		goto k
	}
	h = b
l:
	if u((a+-65)&255) < 26 {
		goto m
	}
	j = a
n:
	k = h - j&255
	if k != 0 {
		o = k
		goto c
	}
	l = 1
	n = f + -1
	if n != 0 {
		c = c + l
		d = d + l
		f = n
		goto g
	}
	goto b
i:
	g = -1
	goto j
k:
	h = b | 32
	goto l
m:
	j = a | 32
	goto n
}
func Fn59493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, j, o, q, r, s, t, c, k, w, x, y, z, A, C, D i
	var E, d, e, f, g, l, F, G, h, b i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = -4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+j)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+j)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if q != t {
		goto a
	}
	c = 1
	if l0 == l1 {
		b = c
		goto b
	}
	k = 16
	w = Fn60587(m, l0+k, l1+k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	if y != z {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	if A != C {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 1))))
	if D != E {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+128))
	e = *I(p.Add(a, v(u(l0))+128))
	if d == e {
		b = c
		goto b
	}
	if d == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != g {
		goto e
	}
	h = 1
c:
	if h != 0 {
		b = c
		goto b
	}
a:
	b = 0
b:
	return b
d:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if l != F {
		h = 0
		goto c
	}
	G = Fn9463(m, f, g, l)
	a = m.M
	h = base.B2i32(G == 0)
	goto c
}
func Fn59630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, w, x, y, z, c, A, g, C, h, j, e, k, l, D i
	var f, n, o, E, q, F, r, G, d, J, s i
	if l1&-1024 == 55296 {
		s = 1
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if 65535 < u(l1) {
			if 1114111 < u(l1) {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				d = G + -1
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				if l1 < y {
					c = *I(p.Add(a, u(b)))
					A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 1))))
					if A != 0 {
						g = 128
					} else {
						g = 2040
					}
					C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+l1>>14<<1+g)), 0, 2))))
					h = i(*T(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l1)>>8)&62+C<<1)), 0, 2))))
					j = h & 65535
					e = i(u(l1) >> 4)
					k = e & 31
					if h < 0 {
						f = 1
						n = 2
						o = c + j&32767<<(uint(f)%32) + e&24<<(uint(f)%32) + i(u(k)>>(uint(n)%32))&6
						E = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
						q = e & 7 << (uint(f) % 32)
						F = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+q)), 2, 2))))
						r = E<<(uint(q+n)%32)&196608 | F
					} else {
						l = 1
						D = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+k<<(uint(l)%32)+j<<(uint(l)%32))), 0, 2))))
						r = D
					}
					d = r + l1&15
				} else {
					z = *I(p.Add(a, v(u(b))+12))
					d = z + -2
				}
			}
		} else {
			w = *I(p.Add(a, u(b)))
			x = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+i(u(l1)>>5)&134217726)), 0, 2))))
			d = l1&63 + x
		}
		J = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+d<<1)), 0, 2))))
		s = J
	}
	return s & 65535
}
func Fn59694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, a, g, h, k, l, n, o, q, r, s, t, w, d i
	var e, x j
	_, _ = r, t
	c = 0
	f = m.G0
	a = f - 80
	m.G0 = a
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c < g {
		d = c
		goto b
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = e
	*J(p.Add(b, u(a))) = e
	Fn60355(m, a+16, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, a+16, l2)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn60353(m, a+16)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = base.B2i32(n != 0)
b:
	m.G0 = a + 80
	return d
a:
	return 0
c:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn60353(m, a+16)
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
	goto a
}
func Fn60073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, c, g, d, h, k, l, n, o i
	var q, r, s j
	_ = n
	e = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = d
	h = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(d)
	if d < g {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	*I(p.Add(a, v(u(c))+16)) = 11206052
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = q
	r = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = r
	Fn60074(m, c+8, l2, c+16, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = Fn59114(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
c:
	return
}
func Fn60141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, k, f, c, g, d, l, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = Fn9471(m, e, k)
	a = m.M
	if 0 <= f {
		goto d
	}
	*I(p.Add(a, u(l0))) = l1
	j = b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = j
a:
	return 1
f:
	*I(p.Add(a, v(u(c))+4)) = l1
	j = d
	goto e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	*I(p.Add(a, u(l0))) = l1
	goto a
d:
	c = b
	g = f
g:
	if g != 0 {
		goto h
	}
	return 0
b:
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	goto a
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = Fn9471(m, e, l)
	a = m.M
	if h < 0 {
		goto f
	}
	c = d
	g = h
	goto g
	goto b
}
func Fn60485(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, c, h, j, l, d, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn60451(m, b+112, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn60451(m, b, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 11206224 {
		goto b
	}
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == g {
		goto d
	}
	h = *I(p.Add(a, k[38]))
	m.T0[c].(func(*base.Module, i, i))(m, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l0 == 11206224 {
		goto c
	}
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == l {
		goto e
	}
	n = *I(p.Add(a, k[38]))
	m.T0[d].(func(*base.Module, i, i))(m, n, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
d:
	Fn9058(m, b)
	a = m.M
	goto b
c:
	return
e:
	Fn9058(m, l0)
	a = m.M
	goto c
}
func Fn60695(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, d, o, q, r, s, e, t, w, x, y, b, z, f i
	var A, C, g, D, h i
	var k j
	_, _ = C, D
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12884, 1))))
	if l == 0 {
		n = m.G1
		c = 131
		*I(p.Add(a, base.MemoryEA(m, v(u(n+496)), 0, 4))) = c
		return c
	}
	d = *I(p.Add(a, v(u(l0))+508))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 665, 1))))
	if o != 0 {
		e = d
		goto b
	}
	q = Fn60666(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		h = -1
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+508))
	e = s
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 672, 4)))
	w = Fn52168(m, t, 0, 0, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+96)) = 0
	y = *I(p.Add(a, v(u(l0))+508))
	b = y + 536
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if z&15 != 0 {
		goto d
	}
	f = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if A == f {
		goto e
	}
d:
	C = Fn9547(m, b, 0)
	a = m.M
e:
	g = *I(p.Add(a, v(u(l0))+508))
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 680, 8))) = k
	D = Fn9550(m, g+536)
	a = m.M
	*J(p.Add(a, v(u(l0))+528)) = k
	h = w
c:
	return h
a:
	return 0
}
func Fn60801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, g, j, l, b, n, c, o, d, e, q, r i
	_, _ = l, r
	f = 18400760
	h = i(*B(p.Add(a, base.MemoryEA(m, 18400760, 0, 1))))
	if h&15 != 0 {
		goto a
	}
	g = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if j == g {
		goto b
	}
a:
	l = Fn9547(m, f, 0)
	a = m.M
b:
	b = Fn60800(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4))) = b
	c = b + 360
	o = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18527556, 4)))
	if d == o {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	*I(p.Add(a, u(d))) = c
g:
	*I(p.Add(a, k[39])) = c
	*I(p.Add(a, v(u(b))+364)) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	*I(p.Add(a, v(u(l0))+156)) = q + -1
d:
	r = Fn9550(m, 18400760)
	a = m.M
	return b
c:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	goto g
}
func Fn60840(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, j, k, l, e, n, o, q, r, s, t, w, x, y i
	var f, z, A, c i
	_ = w
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	Fn61201(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 1))))
	if j != 1 {
		c = d
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 596, 4)))
	e = m.T0[l].(func(*base.Module, i, i) i)(m, l0, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(6288), 4)))))
	if r == 0 {
		goto c
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 572, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+472))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 200, 1))))
	A = z & 249
	*B(p.Add(a, v(u(f))+200)) = b(A)
c:
	c = e
b:
	return c
a:
	return 0
}
func Fn60885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var l, n, g, o, q, r, a, h, d, k, s i
	var f, e j
	l = m.G0
	n = *I(p.Add(c, base.MemoryEA(m, v(u(l3)), 8, 4)))
	g = *I(p.Add(c, v(u(l3))+4))
	if u(n-g) < 536 {
		goto a
	}
	*I(p.Add(c, v(u(l3))+4)) = g + 536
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
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 504, 8))) = 0
	s = 1
	*B(p.Add(c, v(u(a))+496)) = b(s)
	*J(p.Add(c, v(u(a))+480)) = 2357546545458577
	*I(p.Add(c, v(u(a))+472)) = 0
	*I(p.Add(c, u(a))) = 11537116
	*I(p.Add(c, v(u(a))+500)) = a
c:
	return a
a:
	o = Fn52150(m, l3, 536)
	c = m.M
	q = m.ExcPending
	if q == 0 {
		a = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	c = m.M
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
func Fn60938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, a, g, h, j, d, e, k, l, n, o, q, r, s, t, w i
	_ = r
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	*I(p.Add(c, v(u(a))+40)) = 0
	h = 32
	*B(p.Add(c, v(u(a))+36)) = b(h)
	j = *I(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(j)), 8, 4)))
	e = l1 + l2
	k = Fn60907(m, d, a+44, e, a, a+16)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
c:
	n = *I(p.Add(c, u(a)))
	o = *I(p.Add(c, v(u(a))+4))
	q = *I(p.Add(c, v(u(l0))+4))
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, n, o, a+16)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn60907(m, d, a+44, e, a, a+16)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
b:
	m.G0 = a + 48
	return 0
a:
	return 0
}
func Fn61066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, j, k, c, d, e, l, n, o, q, r, s, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn61065(m, l0, l1, 0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 456, 4)))
	d = Fn9478(m, c)
	a = m.M
	if 64 < u(d) {
		goto c
	}
	e = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	Fn52178(m, 126, 64, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(n+496)), 0, 4))) = 126
	f = -1
e:
	m.G0 = b + 16
	return f
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	q = *I(p.Add(a, v(u(l0))+568))
	r = m.T0[q].(func(*base.Module, i) i)(m, o)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto e
	}
a:
	return 0
c:
	e = c + d + -64
	goto d
}
func Fn61493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, l, w, r, q, c, x, d, y, S, T, z, A, n, C i
	var V, W, X, g, Y, f, Z, D, E, aa, ab, F, G, ac, H, K i
	var ad, L, ae, af, ag, ah, ai, aj, N, ak, al, O, am, P, Q, an i
	var ao, ap, aq, ar, as i
	var at, au, R, av, o, aw, ax, h, ay, s, az, aA, aB, aC, aD, aE j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+4))
	if 16 < u(r) {
		c = 0
		goto b
	}
	if l != 0 {
		goto i
	}
	q = t + 176
j:
	if i(1)<<(uint(r)%32)&130879 != 0 {
		goto k
	}
	if r != 6 {
		goto l
	}
	c = q + 8
b:
	x = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = w & 1
	if y == 0 {
		goto m
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = at + 1
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(c))+8)) = au - R
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	o = 0 - R
	if v(av) <= v(o) {
		goto n
	}
	*J(p.Add(a, v(u(c))+16)) = o
n:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(o) <= v(aw) {
		h = o
		goto c
	}
	*J(p.Add(a, v(u(c))+24)) = o
	h = o
c:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = ay + base.I64_extend_i32_u(x)
	if w&2 == 0 {
		goto d
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if S != 0 {
		goto o
	}
	T = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if z == T {
		goto p
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	n = A
q:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = -1
	C = n + 32
	if u(C) < u(A+z<<5) {
		n = C
		goto q
	}
p:
	V = 1
	*B(p.Add(a, v(u(d))+1)) = b(V)
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	g = W + X<<5
	az = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = az + 1
	if y == 0 {
		goto e
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(g))+8)) = aA + h
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if v(aB) <= v(h) {
		goto r
	}
	*J(p.Add(a, v(u(g))+16)) = h
r:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(h) <= v(aC) {
		goto e
	}
	*J(p.Add(a, v(u(g))+24)) = h
e:
	Y = i(*B(p.Add(a, u(l0))))
	if Y&4 == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 124, 4))) = x
	*J(p.Add(a, v(u(f))+64)) = 0
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 8)))
	*J(p.Add(a, v(u(f))+16)) = aD
	if l == 0 {
		goto s
	}
	*I(p.Add(a, v(u(f))+92)) = l
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, v(u(f))+112)) = aE
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	E = Z & -4
t:
	*I(p.Add(a, v(u(f))+104)) = E
	aa = i(*B(p.Add(a, v(u(d))+438)))
	if aa != 1 {
		goto f
	}
	ab = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	if F == ab {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1364, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1368, 4)))
	H = 136
	base.MemoryCopy(m, ac+G*H, f, H)
	K = G + 1
	if u(K) < u(F) {
		L = K
		goto u
	}
	ad = 1
	*B(p.Add(a, v(u(d))+1360)) = b(ad)
	L = 0
u:
	*I(p.Add(a, v(u(d))+1364)) = L
f:
	ae = i(*B(p.Add(a, v(u(d))+439)))
	if ae != 1 {
		goto g
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
	if ag == af {
		goto g
	}
	ah = 0
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ah, i(18691008), 4))), base.Ui32(i(1))))
	aj = *I(p.Add(a, k[40]))
	N = base.I32_rem_u_s(ai, aj)
	if N != 0 {
		goto v
	}
	ak = 1
	*B(p.Add(a, k[41])) = b(ak)
v:
	al = *I(p.Add(a, k[42]))
	O = 136
	base.MemoryCopy(m, al+N*O, f, O)
g:
	am = *I(p.Add(a, v(u(d))+448))
	*I(p.Add(a, v(u(d))+448)) = am + -136
d:
	if l1 != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, v(u(l0))+4))
	switch Q + -4 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if Q != 14 {
		goto a
	}
	if e == 0 {
		goto a
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 672, 1))))
	Fn61842(m, P, e, (ar^-1)&1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto h
	}
a:
	return
i:
	q = l + 544
	goto j
k:
	c = q + 88
	goto b
l:
	c = q + 48
	goto b
m:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = ax + 1
	h = 0
	goto c
s:
	D = 0
	*I(p.Add(a, v(u(f))+92)) = D
	*J(p.Add(a, v(u(f))+112)) = 0
	E = D
	goto t
x:
	if e == 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 4)))
	*I(p.Add(a, v(u(e))+544)) = aq + -1
	return
w:
	if e == 0 {
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 672, 1))))
	if an != 1 {
		goto y
	}
	Fn61842(m, P, e, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto h
	}
	return
y:
	ap = *I(p.Add(a, v(u(e))+544))
	*I(p.Add(a, v(u(e))+544)) = ap + -1
	return
h:
	return
}
func Fn61624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, l, av, aw, V, W, c, e, X, ax, ay, g, Y, az, o, aA i
	var aB, q, aC, aD, r, F, s, aE, Z, aF, aG, aH, aa, aI, aJ, ab i
	var G, ac, aK, aL, H, J, h, n, aM, aN, ad, ae, d, f, af, aO i
	var aP, j, ag, ah, aQ, t, aR, aS, w, aT, aU, x, K, y, aV, ai i
	var aW, aX, aY, aj, aZ, a0, ak, L, al, a1, a2, N, O, am, a3, z i
	var a4, an, ao, a5, a6, P, a7, k, ap, a8, A, a9, ba, C, bb, bc i
	var D, Q, E, bd, aq, be, bf, bg, ar, bh, bi, as, R, at, bj, bk i
	var S, T i
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aC, aG, aJ, aS, aT, aX, a0, a6, ba, bb, bf, bi
	au = m.G0
	l = au - 16
	m.G0 = l
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if av != 0 {
		goto j
	}
	aw = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if V == aw {
		goto k
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	c = W
l:
	e = 0
	base.AtomicStore32_8(m, c, e, e)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(e))
	X = c + 36
	if u(X) < u(W+V*36) {
		c = X
		goto l
	}
k:
	ax = 1
	*B(p.Add(a, u(l0))) = b(ax)
j:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	g = ay + l2*36
	Y = 0
	az = 1
	base.AtomicStore32_8(m, g, Y, az)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o == Y {
		goto m
	}
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(20), 4)))))
	if u(aA) < u(o) {
		goto n
	}
	aB = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(20), 4))), base.Ui32(o)))
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto o
	}
p:
	h = 0
q:
	if h == 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+804))
	if n == 0 {
		goto a
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aM != 0 {
		goto r
	}
	aN = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if ad == aN {
		goto s
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 572, 4)))
	d = ae
t:
	f = 0
	base.AtomicStore32_8(m, d, f, f)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+8, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+12, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+16, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+20, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+24, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+28, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+32, i(0), 4))), u(f))
	af = d + 36
	if u(af) < u(ae+ad*36) {
		d = af
		goto t
	}
s:
	aO = 1
	*B(p.Add(a, u(n))) = b(aO)
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 572, 4)))
	j = aP + l2*36
	ag = l + 8
	ah = 0
	aQ = 1
	base.AtomicStore32_8(m, j, ah, aQ)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == ah {
		goto u
	}
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(20), 4)))))
	if u(aR) < u(t) {
		goto v
	}
	aS = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(20), 4))), base.Ui32(t)))
u:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if w != 0 {
		goto w
	}
a:
	am = *I(p.Add(a, v(u(l0))+808))
	if am == 0 {
		goto x
	}
	a3 = m.G0
	z = a3 - 16
	m.G0 = z
	a4 = Fn61783(m, am)
	a = m.M
	an = l2 * 36
	ao = Fn61593(m, a4+an, h, z)
	a = m.M
	if ao == 0 {
		goto y
	}
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	a6 = Fn61593(m, a5+an, ao, z+8)
	a = m.M
y:
	m.G0 = z + 16
e:
	m.G0 = l + 16
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = J
	*I(p.Add(a, u(l))) = H
	h = l
	goto q
f:
	aK = 0
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), u(aK))
	H = ac
	J = ab - aL
	goto b
o:
	aH = 28
	aa = g + aH
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(28), 4)))))
	if u(aI) < u(q) {
		ab = q
		G = aa
		ac = 0
		goto f
	}
	aJ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aa, i(0), 4))), base.Ui32(q)))
	goto p
n:
	aC = 20
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(20), 4)))))
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(20), 4))), u(r))
	F = o - aD
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if s == r {
		H = F
		J = r
		goto b
	}
	aE = 28
	Z = g + aE
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(28), 4)))))
	if u(aF) < u(s) {
		ab = s
		G = Z
		ac = F
		goto f
	}
	aG = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, Z, i(0), 4))), base.Ui32(s)))
	H = F
	J = r
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = O
	*I(p.Add(a, u(ag))) = N
	goto a
g:
	a1 = 0
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), u(a1))
	N = al
	O = ak - a2
	goto c
w:
	aY = 28
	aj = j + aY
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(28), 4)))))
	if u(aZ) < u(w) {
		ak = w
		L = aj
		al = 0
		goto g
	}
	a0 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aj, i(0), 4))), base.Ui32(w)))
	goto a
v:
	aT = 20
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(20), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(20), 4))), u(x))
	K = t - aU
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if y == x {
		N = K
		O = x
		goto c
	}
	aV = 28
	ai = j + aV
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(28), 4)))))
	if u(aW) < u(y) {
		ak = y
		L = ai
		al = K
		goto g
	}
	aX = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4))), base.Ui32(y)))
	N = K
	O = x
	goto c
x:
	P = 0
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(18695460), 4)))))
	k = a7 + l2*36
	ap = l + 8
	a8 = 1
	base.AtomicStore32_8(m, k, P, a8)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == P {
		goto z
	}
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(20), 4)))))
	if u(a9) < u(A) {
		goto A
	}
	ba = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, k, i(20), 4))), base.Ui32(A)))
z:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if C != 0 {
		goto B
	}
h:
	goto e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = T
	*I(p.Add(a, u(ap))) = S
	goto h
i:
	bj = 0
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), u(bj))
	S = at
	T = as - bk
	goto d
B:
	bg = 28
	ar = k + bg
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(28), 4)))))
	if u(bh) < u(C) {
		as = C
		R = ar
		at = 0
		goto i
	}
	bi = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4))), base.Ui32(C)))
	goto h
A:
	bb = 20
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(20), 4)))))
	D = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(20), 4))), u(D))
	Q = A - bc
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if E == D {
		S = Q
		T = D
		goto d
	}
	bd = 28
	aq = k + bd
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(28), 4)))))
	if u(be) < u(E) {
		as = E
		R = aq
		at = Q
		goto i
	}
	bf = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aq, i(0), 4))), base.Ui32(E)))
	S = Q
	T = D
	goto d
}
func Fn61625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, l, av, aw, V, W, c, e, X, ax, ay, g, Y, az, o, aA i
	var aB, q, aC, aD, r, F, s, aE, Z, aF, aG, aH, aa, aI, aJ, ab i
	var G, ac, aK, aL, H, J, h, n, aM, aN, ad, ae, d, f, af, aO i
	var aP, j, ag, ah, aQ, t, aR, aS, w, aT, aU, x, K, y, aV, ai i
	var aW, aX, aY, aj, aZ, a0, ak, L, al, a1, a2, N, O, am, a3, z i
	var a4, an, ao, a5, a6, P, a7, k, ap, a8, A, a9, ba, C, bb, bc i
	var D, Q, E, bd, aq, be, bf, bg, ar, bh, bi, as, R, at, bj, bk i
	var S, T i
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aC, aG, aJ, aS, aT, aX, a0, a6, ba, bb, bf, bi
	au = m.G0
	l = au - 16
	m.G0 = l
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if av != 0 {
		goto j
	}
	aw = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if V == aw {
		goto k
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	c = W
l:
	e = 0
	base.AtomicStore32_8(m, c, e, e)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(e))
	X = c + 36
	if u(X) < u(W+V*36) {
		c = X
		goto l
	}
k:
	ax = 1
	*B(p.Add(a, u(l0))) = b(ax)
j:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	g = ay + l2*36
	Y = 0
	az = 1
	base.AtomicStore32_8(m, g, Y, az)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o == Y {
		goto m
	}
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(24), 4)))))
	if u(aA) < u(o) {
		goto n
	}
	aB = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(24), 4))), base.Ui32(o)))
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto o
	}
p:
	h = 0
q:
	if h == 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+804))
	if n == 0 {
		goto a
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aM != 0 {
		goto r
	}
	aN = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if ad == aN {
		goto s
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 572, 4)))
	d = ae
t:
	f = 0
	base.AtomicStore32_8(m, d, f, f)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+8, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+12, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+16, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+20, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+24, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+28, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+32, i(0), 4))), u(f))
	af = d + 36
	if u(af) < u(ae+ad*36) {
		d = af
		goto t
	}
s:
	aO = 1
	*B(p.Add(a, u(n))) = b(aO)
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 572, 4)))
	j = aP + l2*36
	ag = l + 8
	ah = 0
	aQ = 1
	base.AtomicStore32_8(m, j, ah, aQ)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == ah {
		goto u
	}
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(24), 4)))))
	if u(aR) < u(t) {
		goto v
	}
	aS = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(24), 4))), base.Ui32(t)))
u:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if w != 0 {
		goto w
	}
a:
	am = *I(p.Add(a, v(u(l0))+808))
	if am == 0 {
		goto x
	}
	a3 = m.G0
	z = a3 - 16
	m.G0 = z
	a4 = Fn61783(m, am)
	a = m.M
	an = l2 * 36
	ao = Fn61594(m, a4+an, h, z)
	a = m.M
	if ao == 0 {
		goto y
	}
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	a6 = Fn61594(m, a5+an, ao, z+8)
	a = m.M
y:
	m.G0 = z + 16
e:
	m.G0 = l + 16
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = J
	*I(p.Add(a, u(l))) = H
	h = l
	goto q
f:
	aK = 0
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), u(aK))
	H = ac
	J = ab - aL
	goto b
o:
	aH = 32
	aa = g + aH
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4)))))
	if u(aI) < u(q) {
		ab = q
		G = aa
		ac = 0
		goto f
	}
	aJ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aa, i(0), 4))), base.Ui32(q)))
	goto p
n:
	aC = 24
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(24), 4)))))
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(24), 4))), u(r))
	F = o - aD
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if s == r {
		H = F
		J = r
		goto b
	}
	aE = 32
	Z = g + aE
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4)))))
	if u(aF) < u(s) {
		ab = s
		G = Z
		ac = F
		goto f
	}
	aG = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, Z, i(0), 4))), base.Ui32(s)))
	H = F
	J = r
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = O
	*I(p.Add(a, u(ag))) = N
	goto a
g:
	a1 = 0
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), u(a1))
	N = al
	O = ak - a2
	goto c
w:
	aY = 32
	aj = j + aY
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(32), 4)))))
	if u(aZ) < u(w) {
		ak = w
		L = aj
		al = 0
		goto g
	}
	a0 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aj, i(0), 4))), base.Ui32(w)))
	goto a
v:
	aT = 24
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(24), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(24), 4))), u(x))
	K = t - aU
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if y == x {
		N = K
		O = x
		goto c
	}
	aV = 32
	ai = j + aV
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(32), 4)))))
	if u(aW) < u(y) {
		ak = y
		L = ai
		al = K
		goto g
	}
	aX = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4))), base.Ui32(y)))
	N = K
	O = x
	goto c
x:
	P = 0
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(18695460), 4)))))
	k = a7 + l2*36
	ap = l + 8
	a8 = 1
	base.AtomicStore32_8(m, k, P, a8)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == P {
		goto z
	}
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(24), 4)))))
	if u(a9) < u(A) {
		goto A
	}
	ba = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, k, i(24), 4))), base.Ui32(A)))
z:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if C != 0 {
		goto B
	}
h:
	goto e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = T
	*I(p.Add(a, u(ap))) = S
	goto h
i:
	bj = 0
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), u(bj))
	S = at
	T = as - bk
	goto d
B:
	bg = 32
	ar = k + bg
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(32), 4)))))
	if u(bh) < u(C) {
		as = C
		R = ar
		at = 0
		goto i
	}
	bi = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4))), base.Ui32(C)))
	goto h
A:
	bb = 24
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(24), 4)))))
	D = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(24), 4))), u(D))
	Q = A - bc
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if E == D {
		S = Q
		T = D
		goto d
	}
	bd = 32
	aq = k + bd
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(32), 4)))))
	if u(be) < u(E) {
		as = E
		R = aq
		at = Q
		goto i
	}
	bf = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aq, i(0), 4))), base.Ui32(E)))
	S = Q
	T = D
	goto d
}
func Fn61820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, j, k, ag, g, ah, l, K, ai, aj, L, ak, al, h, am, an i
	var N, O, c, d, P, ao, ap, e, Q, R, aq, n, ar, as, o, at i
	var au, q, z, r, av, S, aw, ax, ay, T, az, aA, V, A, W, aB i
	var aC, C, D, X, aD, s, aE, Y, Z, aF, aG, E, aH, f, aa, aI i
	var t, aJ, aK, w, aL, aM, x, F, y, aN, ab, aO, aP, aQ, ac, aR i
	var aS, ad, G, ae, aT, aU, H, J i
	_, _, _, _, _, _, _, _, _, _, _ = aj, al, as, at, ax, aA, aG, aK, aL, aP, aS
	af = m.G0
	j = af - 16
	m.G0 = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3768, 4)))
	if k == 0 {
		goto i
	}
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = Fn61622(m, k)
	a = m.M
	l = Fn61593(m, ah+l2*36, l1, g)
	a = m.M
	if l == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 804, 4)))
	if K == 0 {
		goto j
	}
	ai = Fn62156(m, K)
	a = m.M
	aj = Fn61593(m, ai+l2*36, l, g+8)
	a = m.M
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 808, 4)))
	if L == 0 {
		goto k
	}
	Fn61785(m, L, l, l2)
	a = m.M
d:
	m.G0 = g + 16
e:
	m.G0 = j + 16
	return
i:
	h = *I(p.Add(a, v(u(l0))+3764))
	if h == 0 {
		goto a
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if am != 0 {
		goto l
	}
	an = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if N == an {
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 572, 4)))
	c = O
n:
	d = 0
	base.AtomicStore32_8(m, c, d, d)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(d))
	P = c + 36
	if u(P) < u(O+N*36) {
		c = P
		goto n
	}
m:
	ao = 1
	*B(p.Add(a, u(h))) = b(ao)
l:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 572, 4)))
	e = ap + l2*36
	Q = j + 8
	R = 0
	aq = 1
	base.AtomicStore32_8(m, e, R, aq)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == R {
		goto o
	}
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4)))))
	if u(ar) < u(n) {
		goto p
	}
	as = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(n)))
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto q
	}
a:
	X = *I(p.Add(a, v(u(l0))+3760))
	if X == 0 {
		goto r
	}
	aD = m.G0
	s = aD - 16
	m.G0 = s
	aE = Fn61783(m, X)
	a = m.M
	Y = l2 * 36
	Z = Fn61593(m, aE+Y, l1, s)
	a = m.M
	if Z == 0 {
		goto s
	}
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	aG = Fn61593(m, aF+Y, Z, s+8)
	a = m.M
s:
	m.G0 = s + 16
	goto e
k:
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	al = Fn61593(m, ak+l2*36, l, g+8)
	a = m.M
	goto d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = D
	*I(p.Add(a, u(Q))) = C
	goto a
f:
	aB = 0
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), u(aB))
	C = W
	D = V - aC
	goto b
q:
	ay = 28
	T = e + ay
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4)))))
	if u(az) < u(o) {
		V = o
		A = T
		W = 0
		goto f
	}
	aA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), base.Ui32(o)))
	goto a
p:
	at = 20
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4)))))
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), u(q))
	z = n - au
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r == q {
		C = z
		D = q
		goto b
	}
	av = 28
	S = e + av
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4)))))
	if u(aw) < u(r) {
		V = r
		A = S
		W = z
		goto f
	}
	ax = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4))), base.Ui32(r)))
	C = z
	D = q
	goto b
r:
	E = 0
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(18695460), 4)))))
	f = aH + l2*36
	aa = j + 8
	aI = 1
	base.AtomicStore32_8(m, f, E, aI)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t == E {
		goto t
	}
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4)))))
	if u(aJ) < u(t) {
		goto u
	}
	aK = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), base.Ui32(t)))
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if w != 0 {
		goto v
	}
g:
	goto e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = J
	*I(p.Add(a, u(aa))) = H
	goto g
h:
	aT = 0
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), u(aT))
	H = ae
	J = ad - aU
	goto c
v:
	aQ = 28
	ac = f + aQ
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4)))))
	if u(aR) < u(w) {
		ad = w
		G = ac
		ae = 0
		goto h
	}
	aS = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), base.Ui32(w)))
	goto g
u:
	aL = 20
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), u(x))
	F = t - aM
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y == x {
		H = F
		J = x
		goto c
	}
	aN = 28
	ab = f + aN
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4)))))
	if u(aO) < u(y) {
		ad = y
		G = ab
		ae = F
		goto h
	}
	aP = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4))), base.Ui32(y)))
	H = F
	J = x
	goto c
}
func Fn61821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, j, k, ag, g, ah, l, K, ai, aj, L, ak, al, h, am, an i
	var N, O, c, d, P, ao, ap, e, Q, R, aq, n, ar, as, o, at i
	var au, q, z, r, av, S, aw, ax, ay, T, az, aA, V, A, W, aB i
	var aC, C, D, X, aD, s, aE, Y, Z, aF, aG, E, aH, f, aa, aI i
	var t, aJ, aK, w, aL, aM, x, F, y, aN, ab, aO, aP, aQ, ac, aR i
	var aS, ad, G, ae, aT, aU, H, J i
	_, _, _, _, _, _, _, _, _, _, _ = aj, al, as, at, ax, aA, aG, aK, aL, aP, aS
	af = m.G0
	j = af - 16
	m.G0 = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3768, 4)))
	if k == 0 {
		goto i
	}
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = Fn61622(m, k)
	a = m.M
	l = Fn61594(m, ah+l2*36, l1, g)
	a = m.M
	if l == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 804, 4)))
	if K == 0 {
		goto j
	}
	ai = Fn62156(m, K)
	a = m.M
	aj = Fn61594(m, ai+l2*36, l, g+8)
	a = m.M
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 808, 4)))
	if L == 0 {
		goto k
	}
	Fn61786(m, L, l, l2)
	a = m.M
d:
	m.G0 = g + 16
e:
	m.G0 = j + 16
	return
i:
	h = *I(p.Add(a, v(u(l0))+3764))
	if h == 0 {
		goto a
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if am != 0 {
		goto l
	}
	an = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if N == an {
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 572, 4)))
	c = O
n:
	d = 0
	base.AtomicStore32_8(m, c, d, d)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(d))
	P = c + 36
	if u(P) < u(O+N*36) {
		c = P
		goto n
	}
m:
	ao = 1
	*B(p.Add(a, u(h))) = b(ao)
l:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 572, 4)))
	e = ap + l2*36
	Q = j + 8
	R = 0
	aq = 1
	base.AtomicStore32_8(m, e, R, aq)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == R {
		goto o
	}
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4)))))
	if u(ar) < u(n) {
		goto p
	}
	as = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), base.Ui32(n)))
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto q
	}
a:
	X = *I(p.Add(a, v(u(l0))+3760))
	if X == 0 {
		goto r
	}
	aD = m.G0
	s = aD - 16
	m.G0 = s
	aE = Fn61783(m, X)
	a = m.M
	Y = l2 * 36
	Z = Fn61594(m, aE+Y, l1, s)
	a = m.M
	if Z == 0 {
		goto s
	}
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	aG = Fn61594(m, aF+Y, Z, s+8)
	a = m.M
s:
	m.G0 = s + 16
	goto e
k:
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	al = Fn61594(m, ak+l2*36, l, g+8)
	a = m.M
	goto d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = D
	*I(p.Add(a, u(Q))) = C
	goto a
f:
	aB = 0
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), u(aB))
	C = W
	D = V - aC
	goto b
q:
	ay = 32
	T = e + ay
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4)))))
	if u(az) < u(o) {
		V = o
		A = T
		W = 0
		goto f
	}
	aA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), base.Ui32(o)))
	goto a
p:
	at = 24
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4)))))
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), u(q))
	z = n - au
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r == q {
		C = z
		D = q
		goto b
	}
	av = 32
	S = e + av
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4)))))
	if u(aw) < u(r) {
		V = r
		A = S
		W = z
		goto f
	}
	ax = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4))), base.Ui32(r)))
	C = z
	D = q
	goto b
r:
	E = 0
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(18695460), 4)))))
	f = aH + l2*36
	aa = j + 8
	aI = 1
	base.AtomicStore32_8(m, f, E, aI)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t == E {
		goto t
	}
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4)))))
	if u(aJ) < u(t) {
		goto u
	}
	aK = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4))), base.Ui32(t)))
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if w != 0 {
		goto v
	}
g:
	goto e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = J
	*I(p.Add(a, u(aa))) = H
	goto g
h:
	aT = 0
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), u(aT))
	H = ae
	J = ad - aU
	goto c
v:
	aQ = 32
	ac = f + aQ
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4)))))
	if u(aR) < u(w) {
		ad = w
		G = ac
		ae = 0
		goto h
	}
	aS = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), base.Ui32(w)))
	goto g
u:
	aL = 24
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4))), u(x))
	F = t - aM
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y == x {
		H = F
		J = x
		goto c
	}
	aN = 32
	ab = f + aN
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4)))))
	if u(aO) < u(y) {
		ad = y
		G = ab
		ae = F
		goto h
	}
	aP = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4))), base.Ui32(y)))
	H = F
	J = x
	goto c
}
func Fn61912(m *base.Module) {
	a := m.M
	var r, g, h, j, n, s, t, w, o, q, x, l, c, b, d, y i
	var z, e, A, B, C, D, E, F, f i
	_, _, _, _, _, _ = s, y, z, A, B, D
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699148, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18699180, 4)))
	if h == r {
		l = g
		c = h
	} else {
		if g == 0 {
			l = g
			c = h
		} else {
			j = 168
			n = 0
			for {
				s = 0
				t = *I(p.Add(a, k[43]))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(t+j)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				o = n + 1
				q = *I(p.Add(a, k[44]))
				if u(o) < u(q) {
					j = j + 256
					n = o
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, k[43]))
			l = q
			c = x
		}
	}
	b = 18664832
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
		d = 1
		base.AtomicStore32_8(m, b, i(192), d)
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
		z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
		e = 256 * l
		A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
		B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
		C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
		if C != 0 {
		} else {
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
		if u(e) <= u(E) {
		} else {
			F = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(F))
		}
	}
	f = 0
	*I(p.Add(a, k[43])) = f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18701388), 4))), u(f))
	*I(p.Add(a, k[44])) = f
	return
}
func Fn61916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, h, j, l, n, e, o, f, q, r, s, t, w, x i
	var g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if !(b <= c) {
		return 1
	}
	if !(c <= b) {
		return -1
	}
	d = 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 196, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 112, 15996320, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	e = m.T0[n].(func(*base.Module, i, i, i, i, i, i) i)(m, 15996320, l0+d, h, l2+d, j, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		g = e
		goto b
	}
	f = 200
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 392, 4)))
	s = *I(p.Add(a, k[45]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i, i, i) i)(m, 15996320, l0+f, q, l2+f, r, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
b:
	return g
a:
	return 0
}
func Fn62072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, h, j, k, l, e, n, f, o, q, r, s, t, w i
	var g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if !(b <= c) {
		return 1
	}
	if !(c <= b) {
		return -1
	}
	d = 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 196, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 112, 15996320, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	e = m.T0[l].(func(*base.Module, i, i, i, i, i, i) i)(m, 15996320, l0+d, h, l2+d, j, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		g = e
		goto b
	}
	f = 200
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 392, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, 112, 16005200, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i, i, i) i)(m, 16005200, l0+f, o, l2+f, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = t
b:
	return g
a:
	return 0
}
func Fn62200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, e, k, o, d, f, g, h, l, j, q i
	if l0 == 0 {
		d = l2
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if n == 0 {
		d = l2
		goto a
	}
	c = 0
b:
	e = l2 + c
	if c == 63 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(k)
	if k != 0 {
		c = c + 1
		goto b
	}
c:
	o = 95
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	d = e + 1
a:
	f = l1
	g = d
	h = d - l2 + -64
d:
	if h == 0 {
		goto e
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(l)
	j = 1
	if l != 0 {
		f = f + j
		g = g + j
		h = h + j
		goto d
	}
e:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+63)), 0, 1))) = b(q)
	return l2
}
func Fn62414(m *base.Module, l0 int32, l1 int32) int32 {
	var z u
	a := m.M
	var A, e, c, C, d, o, q, D, f, g, E, h, r, F, s, t i
	var G, H, k, K, w, L, l, N, O, n i
	var x, y j
	_ = L
	A = l1
	e = 0
	if l0 == e {
		n = e
		goto a
	}
	c = Fn9012(m, 40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	*J(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+4)) = b(d)
	*I(p.Add(a, u(c))) = d
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = o
	q = base.B2i32(base.I32_wrap_i64(x) != d)
	D = *I(p.Add(a, v(u(c))+24))
	if D != 0 {
		goto d
	}
	f = q
e:
	if base.I32_wrap_i64(y) != 0 {
		goto f
	}
	g = f
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if E != 0 {
		goto h
	}
	h = g
i:
	if o != 0 {
		goto j
	}
	r = h
k:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), u(r))
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
	if F == 0 {
		n = e
		goto a
	}
	s = 0
	t = 1
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18733400), 4))), base.Ui32(t)))
	*B(p.Add(a, v(u(c))+4)) = b(A)
	*I(p.Add(a, u(c))) = G + t
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(18733396), 4)))))
	if H != 0 {
		goto b
	}
	k = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(18733396), 4))), base.Ui32(k), base.Ui32(c)))
	if K == k {
		goto l
	}
b:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	w = 0
	L = 18733396
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(18733396), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(l))
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(18733396), 4))), base.Ui32(l), base.Ui32(c)))
	if l != N {
		goto b
	}
l:
	O = *I(p.Add(a, u(c)))
	n = O
a:
	return n
c:
	return 0
d:
	f = q | 2
	goto e
f:
	g = f | 4
	goto g
h:
	h = g | 8
	goto i
j:
	r = h | 16
	goto k
}
func Fn62708(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, b, c, A, f, l, n, B, C, o, e, D, q, r, E, F i
	var G, H, K, L, N, O, s, t, d, P, w, g, x, h, Q, R i
	var S, T, V, W, X j
	_, _ = z, R
	z = Fn9559(m, 23987892, 0)
	a = m.M
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, v(u(l0))+24)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, v(u(l0))+32)) = T
	b = l0 + 24
b:
	c = Fn62706(m, b)
	a = m.M
	if c == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	f = c + A&-8
	l = f + 64
	n = *I(p.Add(a, base.MemoryEA(m, 0, 23987932, 4)))
	if l == n {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, 0, 23987940, 4)))
	if u(B) < u(f+120) {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+112)), 0, 4)))
	if C != 0 {
		e = l
		goto f
	}
e:
	o = *I(p.Add(a, k[46]))
	if o == n {
		goto a
	}
	e = o
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	if e == 0 {
		goto a
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = V
	D = *I(p.Add(a, u(b)))
	q = D + 1
g:
	*I(p.Add(a, u(b))) = q
	if c == 0 {
		s = 137
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, r, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G == 0 {
		goto b
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 68, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N != 0 {
		goto b
	}
	W = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(l0))+40)) = W
	X = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+48)) = X
	s = 0
h:
	t = 23987892
i:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, 23987892, 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, 23987892, 4, 4)))
	w = 0
	g = d & 2147483647
	if g == 1 {
		goto j
	}
	x = d + -1
k:
	if g == 2147483647 {
		goto l
	}
	h = x
m:
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(d), base.Ui32(h)))
	if d != Q {
		goto i
	}
	if h != 0 {
		goto d
	}
	if P != 0 {
		goto n
	}
	if -1 < d {
		goto d
	}
n:
	R = Fn9368(m, t, g)
	a = m.M
d:
	return s
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	*I(p.Add(a, v(u(b))+4)) = 0
	q = -1
	goto g
c:
	return 0
j:
	x = w
	goto k
l:
	h = w
	goto m
}
func Fn62806(m *base.Module, l0 int32) int32 {
	var o u
	a := m.M
	var c, q, d, e, g, r i
	var f, h, l, n j
	c = Fn9012(m, 7288)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = f
	*I(p.Add(a, v(u(c))+4)) = 15043508
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 7272, 8))) = f
	*I(p.Add(a, u(c))) = 11553588
	*I(p.Add(a, v(u(c))+8)) = c + 7272
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[47]))), 0, 8))) = f
	h = 0
	d = c + 32
	e = -3600
	for {
		o++
		if o&16383 == 0 {
			base.SpinRelax()
		}
		l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e+18699064, i(0), 8)))))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8))) = l
		n = l + h
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = n
		g = e + 8
		if g != 0 {
			h = n
			d = d + 16
			e = g
			continue
		}
		break
		break
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7284, 1))) = b(r)
	return c
}
func Fn62911(m *base.Module) int32 {
	var h u
	a := m.M
	var O, P, l, e, Q, q, R, S, r, f, T, W, s, t, b, w i
	var x, y, n, g, X, z, Y, Z, A, d, aa, ab, C, ac, D, E i
	var ad, F, G, c, H, o, K i
	var L, N, ae j
	_, _ = Q, X
	Fn61737(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn61739(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	Q = 68
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	r = R + S*576
	if u(r) <= u(q) {
		goto c
	}
	f = q
g:
	h++
	if h&4095 == 0 {
		base.SpinRelax()
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(436), 4)))))
	if T&3 != 2 {
		goto d
	}
	W = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if s == W {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	b = t
h:
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
	base.MemoryFill(m, b+24, i(0), i(192))
	w = b + 216
	if u(w) < u(t+s*216) {
		b = w
		goto h
	}
d:
	x = f + 576
	if u(x) < u(r) {
		f = x
		goto g
	}
c:
	y = l + 1
	if y != 128 {
		l = y
		goto f
	}
	n = 0
i:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n<<2, i(18542488), 4)))))
	if g == 0 {
		goto e
	}
	X = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	A = Y + Z*768
	if u(A) <= u(z) {
		goto e
	}
	d = z
j:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
	if aa&3 != 2 {
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	if ab != 1 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4)))
	if C == 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	Fn61866(m, C, ac)
	a = m.M
a:
	D = d + 768
	if u(D) < u(A) {
		d = D
		goto j
	}
e:
	E = n + 1
	if E != 128 {
		n = E
		goto i
	}
	ad = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if F == ad {
		goto k
	}
	G = *I(p.Add(a, k[48]))
	c = G
l:
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = -1
	base.MemoryFill(m, c+24, i(0), i(192))
	H = c + 216
	if u(H) < u(G+F*216) {
		c = H
		goto l
	}
k:
	o = -3600
m:
	ae = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o+18699064, i(0), 8))), v(ae))
	K = o + 8
	if K != 0 {
		o = K
		goto m
	}
	return 0
b:
	return 0
}
func Fn63360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, f, c, g, h, d i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(j)
	e = l0 + 4
	f = l1 + 12
	if e == f {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
		if 191 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, e, f, c)
			}
		}
	}
	g = l0 + 200
	h = l1 + 208
	if g == h {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
		if 191 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, g, h, d)
			}
		}
	}
	return 0
}
func Fn63361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, f, c, g, h, d i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(j)
	e = l0 + 4
	f = l1 + 16
	if e == f {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
		if 191 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, e, f, c)
			}
		}
	}
	g = l0 + 200
	h = l1 + 212
	if g == h {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
		if 191 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, g, h, d)
			}
		}
	}
	return 0
}
func Fn63364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, k, l, n, o, q, r, g, h, j, s, t, w i
	var x, y, z, A, C, D, E i
	_ = q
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
	Fn63350(m, l2, l0+200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
c:
	Fn63348(m, l2, l0+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d == 0 {
		goto f
	}
	c = 11561752
g:
	e = c + 12
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))))
	if f == 0 {
		goto h
	}
	if f != d {
		c = e
		goto g
	}
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l2, k, l, 16044356)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
f:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if h == g {
		goto i
	}
	j = h + g
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	w = s | t
	*B(p.Add(a, u(j))) = b(w)
j:
	return
a:
	return
i:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if x != 1 {
		goto k
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(y)
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = C
k:
	goto j
}
func Fn63365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, k, l, n, o, q, r, g, h, j, s, t, w i
	var x, y, z, A, C, D, E i
	_ = q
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
	Fn63351(m, l2, l0+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
c:
	Fn63349(m, l2, l0+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d == 0 {
		goto f
	}
	c = 11561752
g:
	e = c + 12
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))))
	if f == 0 {
		goto h
	}
	if f != d {
		c = e
		goto g
	}
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l2, k, l, 16044356)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
f:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if h == g {
		goto i
	}
	j = h + g
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	w = s | t
	*B(p.Add(a, u(j))) = b(w)
j:
	return
a:
	return
i:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if x != 1 {
		goto k
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(y)
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = C
k:
	goto j
}
func Fn63578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, t, H, w, b, J, x, e, y, z, K, A, l, n, C i
	var L, N, f, o, c, D, E, O, F, q, r, G, P, Q, g, s i
	var d, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
		goto d
	}
	k = l0 + 36
	t = 4
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if H != 1 {
		goto i
	}
	b = 1
h:
	J = *I(p.Add(a, v(u(k))+8))
	switch J {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
		x = 0
	}
o:
	e = x
c:
	if e == 0 {
		h = 0
		goto e
	}
	if j == 1 {
		goto d
	}
	y = 0
	z = l1 + 12
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	A = l0 + 65
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	n = i(*B(p.Add(a, v(u(l0))+64)))
	C = *I(p.Add(a, v(u(l0))+60))
	if C != 0 {
		goto p
	}
	if n != 0 {
		o = y & n
		goto f
	}
	if l == K {
		goto q
	}
	c = 0
a:
	if c == 0 {
		h = y
		goto e
	}
	if u(j) < 3 {
		goto d
	}
	D = 0
	E = l1 + 208
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	F = l0 + 405
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	r = i(*B(p.Add(a, v(u(l0))+404)))
	G = *I(p.Add(a, v(u(l0))+400))
	if G != 0 {
		goto r
	}
	if r != 0 {
		s = D & r
		goto g
	}
	if q == O {
		goto s
	}
	d = 0
b:
	if d == 0 {
		h = D
		goto e
	}
d:
	h = 1
e:
	return h
i:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 13, 1))))
	if t < w {
		b = -1
		goto h
	}
	b = base.B2i32(w < t)
	goto h
m:
	x = base.B2i32(0 < b)
	goto o
n:
	e = i(u(b) >> 31)
	goto c
l:
	e = base.B2i32(b < 1)
	goto c
k:
	e = base.B2i32(-1 < b)
	goto c
j:
	e = base.B2i32(b == 0)
	goto c
f:
	c = o
	goto a
p:
	if n == 0 {
		goto t
	}
	f = 1
u:
	switch C + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		o = 0
		goto f
	}
q:
	L = Fn9479(m, z, A, l)
	a = m.M
	c = base.B2i32(L == 0)
	goto a
t:
	N = Fn9479(m, z, A, l)
	a = m.M
	f = N
	goto u
x:
	o = base.B2i32(0 < f)
	goto f
y:
	c = i(u(f) >> 31)
	goto a
w:
	c = base.B2i32(f < 1)
	goto a
v:
	c = base.B2i32(-1 < f)
	goto a
g:
	d = s
	goto b
r:
	if r == 0 {
		goto z
	}
	g = 1
A:
	switch G + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
		s = 0
		goto g
	}
s:
	P = Fn9479(m, E, F, q)
	a = m.M
	d = base.B2i32(P == 0)
	goto b
z:
	Q = Fn9479(m, E, F, q)
	a = m.M
	g = Q
	goto A
D:
	s = base.B2i32(0 < g)
	goto g
E:
	d = i(u(g) >> 31)
	goto b
C:
	d = base.B2i32(g < 1)
	goto b
B:
	d = base.B2i32(-1 < g)
	goto b
}
func Fn63738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, d, z, A, h, l, C, D, n, E, o, f, F, G i
	var q, b, H, r, e, s i
	var g, K, c, t j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w == 0 {
		goto d
	}
	g = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(1500), 4)))))
	if y == 0 {
		c = g
		goto b
	}
	d = *I(p.Add(a, v(u(l1))+v(k[49])))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8412, 1))))
	if z != 1 {
		goto e
	}
	A = *I(p.Add(a, v(u(d))+v(k[52])))
	h = *I(p.Add(a, v(u(d))+v(k[53])))
	if h < 0 {
		goto f
	}
	l = h
g:
	n = l
h:
	if n != 0 {
		c = g
		goto b
	}
	E = *I(p.Add(a, v(u(d))+1492))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(6932), 4)))))
	if o == 0 {
		c = g
		goto b
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 504, 8)))
	c = K
b:
	f = l0 + 40
	F = base.B2i32(c == 0)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if G != 1 {
		goto i
	}
	b = F ^ 1
c:
	H = *I(p.Add(a, v(u(f))+8))
	switch H {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
		r = 0
	}
o:
	e = r
a:
	if e == 0 {
		s = 0
		goto p
	}
d:
	s = 1
p:
	return s
e:
	C = *I(p.Add(a, v(u(d))+v(k[50])))
	D = *I(p.Add(a, v(u(d))+v(k[51])))
	n = (C - D) >> 2
	goto h
f:
	l = A
	goto g
i:
	q = -1
	if c == 0 {
		b = q
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if v(c) < v(t) {
		b = q
		goto c
	}
	b = base.B2i32(v(t) < v(c))
	goto c
m:
	r = base.B2i32(0 < b)
	goto o
n:
	e = i(u(b) >> 31)
	goto a
l:
	e = base.B2i32(b < 1)
	goto a
k:
	e = base.B2i32(-1 < b)
	goto a
j:
	e = base.B2i32(b == 0)
	goto a
}
func Fn64244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, t, H, w, b, J, x, e, y, z, K, A, l, n, C i
	var L, N, f, o, c, D, E, O, F, q, r, G, P, Q, g, s i
	var d, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
		goto d
	}
	k = l0 + 36
	t = 4
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if H != 1 {
		goto i
	}
	b = 1
h:
	J = *I(p.Add(a, v(u(k))+8))
	switch J {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
		x = 0
	}
o:
	e = x
c:
	if e == 0 {
		h = 0
		goto e
	}
	if j == 1 {
		goto d
	}
	y = 0
	z = l1 + 12
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	A = l0 + 65
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	n = i(*B(p.Add(a, v(u(l0))+64)))
	C = *I(p.Add(a, v(u(l0))+60))
	if C != 0 {
		goto p
	}
	if n != 0 {
		o = y & n
		goto f
	}
	if l == K {
		goto q
	}
	c = 0
a:
	if c == 0 {
		h = y
		goto e
	}
	if u(j) < 3 {
		goto d
	}
	D = 0
	E = l1 + 208
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	F = l0 + 405
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	r = i(*B(p.Add(a, v(u(l0))+404)))
	G = *I(p.Add(a, v(u(l0))+400))
	if G != 0 {
		goto r
	}
	if r != 0 {
		s = D & r
		goto g
	}
	if q == O {
		goto s
	}
	d = 0
b:
	if d == 0 {
		h = D
		goto e
	}
d:
	h = 1
e:
	return h
i:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 13, 1))))
	if t < w {
		b = -1
		goto h
	}
	b = base.B2i32(w < t)
	goto h
m:
	x = base.B2i32(0 < b)
	goto o
n:
	e = i(u(b) >> 31)
	goto c
l:
	e = base.B2i32(b < 1)
	goto c
k:
	e = base.B2i32(-1 < b)
	goto c
j:
	e = base.B2i32(b == 0)
	goto c
f:
	c = o
	goto a
p:
	if n == 0 {
		goto t
	}
	f = 1
u:
	switch C + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		o = 0
		goto f
	}
q:
	L = Fn9479(m, z, A, l)
	a = m.M
	c = base.B2i32(L == 0)
	goto a
t:
	N = Fn9479(m, z, A, l)
	a = m.M
	f = N
	goto u
x:
	o = base.B2i32(0 < f)
	goto f
y:
	c = i(u(f) >> 31)
	goto a
w:
	c = base.B2i32(f < 1)
	goto a
v:
	c = base.B2i32(-1 < f)
	goto a
g:
	d = s
	goto b
r:
	if r == 0 {
		goto z
	}
	g = 1
A:
	switch G + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
		s = 0
		goto g
	}
s:
	P = Fn9479(m, E, F, q)
	a = m.M
	d = base.B2i32(P == 0)
	goto b
z:
	Q = Fn9479(m, E, F, q)
	a = m.M
	g = Q
	goto A
D:
	s = base.B2i32(0 < g)
	goto g
E:
	d = i(u(g) >> 31)
	goto b
C:
	d = base.B2i32(g < 1)
	goto b
B:
	d = base.B2i32(-1 < g)
	goto b
}
func Fn64273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, t, H, w, b, J, x, e, y, z, K, A, l, n, C i
	var L, N, f, o, c, D, E, O, F, q, r, G, P, Q, g, s i
	var d, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
		goto d
	}
	k = l0 + 36
	t = 4
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if H != 1 {
		goto i
	}
	b = 1
h:
	J = *I(p.Add(a, v(u(k))+8))
	switch J {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
		x = 0
	}
o:
	e = x
c:
	if e == 0 {
		h = 0
		goto e
	}
	if j == 1 {
		goto d
	}
	y = 0
	z = l1 + 12
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	A = l0 + 65
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	n = i(*B(p.Add(a, v(u(l0))+64)))
	C = *I(p.Add(a, v(u(l0))+60))
	if C != 0 {
		goto p
	}
	if n != 0 {
		o = y & n
		goto f
	}
	if l == K {
		goto q
	}
	c = 0
a:
	if c == 0 {
		h = y
		goto e
	}
	if u(j) < 3 {
		goto d
	}
	D = 0
	E = l1 + 208
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	F = l0 + 405
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	r = i(*B(p.Add(a, v(u(l0))+404)))
	G = *I(p.Add(a, v(u(l0))+400))
	if G != 0 {
		goto r
	}
	if r != 0 {
		s = D & r
		goto g
	}
	if q == O {
		goto s
	}
	d = 0
b:
	if d == 0 {
		h = D
		goto e
	}
d:
	h = 1
e:
	return h
i:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 13, 1))))
	if t < w {
		b = -1
		goto h
	}
	b = base.B2i32(w < t)
	goto h
m:
	x = base.B2i32(0 < b)
	goto o
n:
	e = i(u(b) >> 31)
	goto c
l:
	e = base.B2i32(b < 1)
	goto c
k:
	e = base.B2i32(-1 < b)
	goto c
j:
	e = base.B2i32(b == 0)
	goto c
f:
	c = o
	goto a
p:
	if n == 0 {
		goto t
	}
	f = 1
u:
	switch C + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		o = 0
		goto f
	}
q:
	L = Fn9479(m, z, A, l)
	a = m.M
	c = base.B2i32(L == 0)
	goto a
t:
	N = Fn9479(m, z, A, l)
	a = m.M
	f = N
	goto u
x:
	o = base.B2i32(0 < f)
	goto f
y:
	c = i(u(f) >> 31)
	goto a
w:
	c = base.B2i32(f < 1)
	goto a
v:
	c = base.B2i32(-1 < f)
	goto a
g:
	d = s
	goto b
r:
	if r == 0 {
		goto z
	}
	g = 1
A:
	switch G + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
		s = 0
		goto g
	}
s:
	P = Fn9479(m, E, F, q)
	a = m.M
	d = base.B2i32(P == 0)
	goto b
z:
	Q = Fn9479(m, E, F, q)
	a = m.M
	g = Q
	goto A
D:
	s = base.B2i32(0 < g)
	goto g
E:
	d = i(u(g) >> 31)
	goto b
C:
	d = base.B2i32(g < 1)
	goto b
B:
	d = base.B2i32(-1 < g)
	goto b
}
func Fn64748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, c, j, d, k, l, e, f, n, o, q, r, s, t i
	var w, x i
	_, _, _ = l, t, x
	g = m.G0
	b = g - 1056
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 17
	*I(p.Add(a, v(u(b))+20)) = l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(b))+16)) = h
	c = 17820852
	j = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if j&15 != 0 {
		goto a
	}
	d = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if k == d {
		goto b
	}
a:
	l = Fn9547(m, c, 0)
	a = m.M
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = 0
	n = Fn26889(m, e, e, b+16, 2, 17, f, b+8, b+32, b+12, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, v(u(b))+12))
	s = *I(p.Add(a, v(u(b))+8))
	t = Fn28755(m, q, n, r, s, 16044356, b+4)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = Fn9550(m, 17820852)
		a = m.M
		m.G0 = b + 1056
		return
	}
c:
	return
}
func Fn64957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, b, k, l, f, n, o, q, r, s, t, w, g, h, c i
	var x j
	_ = q
	e = m.G0
	d = 1
	if l0 == 0 {
		c = d
		goto b
	}
	b = Fn52206(m, 4, 48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if b == 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn28679(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	if f != 0 {
		g = 0
		h = b
		goto d
	}
	Fn9058(m, b)
	a = m.M
	g = 1
	h = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	c = g
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if o != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = e
	q = Fn9042(m, i(x))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn52473(m, 84067)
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
	c = d
	goto b
e:
	return 0
}
func Fn64984(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var C, c, o, D, g, E, e, q, f, r, F, k, s, l, G, J i
	var K, L, N, t i
	var d, w, x, y, n, z, A j
	C = m.G0
	c = C - 32
	m.G0 = c
	if l0 == 0 {
		t = 1
		goto b
	}
	if l2 != 0 {
		goto c
	}
	o = -10
d:
	D = m.G0
	g = D - 16
	m.G0 = g
	if -1 < l1 {
		d = l1
		e = c
		goto a
	}
	if -1 < o {
		d = l1
		e = c
		goto a
	}
	E = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(E)
	d = 0 - l1
	e = c + 1
a:
	q = Fn65655(m, g+15, d)
	a = m.M
	f = e + q
	if q&1 != 0 {
		goto e
	}
	k = f
	y = d
f:
	if u(k) <= u(e) {
		goto g
	}
	s = k
	n = y
h:
	l = s + -2
	z = 100
	A = base.I64_div_u_s(n, z)
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n-A*z)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(G)
	if u(e) < u(l) {
		s = l
		n = A
		goto h
	}
g:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(J)
	m.G0 = g + 16
	K = Fn64982(m, l0, c, f-c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = N + 1
	t = K
b:
	m.G0 = c + 32
	return t
c:
	o = 10
	goto d
e:
	r = f + -1
	w = 10
	x = base.I64_div_u_s(d, w)
	F = base.I32_wrap_i64(d-x*w) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(F)
	k = r
	y = x
	goto f
i:
	return 0
}
func Fn65232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h, k, l, n, o, q, r, s i
	var t j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = Fn9646(m, c+4, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn65225(m, l0+32, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
c:
	m.G0 = c + 16
	return g
b:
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
a:
	return 0
	goto a
}
func Fn65317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var f, e, a, g, j, h, c, b i
	*I(p.Add(d, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		b = l1
		goto a
	}
	if l3 == 0 {
		b = l1
		goto a
	}
	f = -1
	e = l3 + f
	a = l1
e:
	g = i(*S(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if -1 < g {
		h = 1
		goto b
	}
	if u(l2+f) <= u(a) {
		goto c
	}
	if 86 < u((g+95)&255) {
		goto c
	}
	j = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))))
	if 161 < u((j+1)&255) {
		h = 2
		goto b
	}
c:
	*I(p.Add(d, u(l4))) = 1
	b = a
a:
	return b - l1
d:
	b = c
	goto a
b:
	c = a + h
	if e == 0 {
		b = c
		goto a
	}
	if u(c) < u(l2) {
		e = e + -1
		a = c
		goto e
	}
	goto d
	goto d
}
func Fn66012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, f, d, l, g, n, h, o, q, b, r, c, s, e i
	if l2 == 0 {
		return -70
	}
	if l4 == 0 {
		return -20
	}
	if u(l2) <= u(l4) {
		f = 15
		goto b
	}
	j = base.I32_div_u_s(l4<<4, l2)
	f = j
b:
	d = f << 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14733404, 4)))
	g = i(u(l2) >> 8)
	n = *I(p.Add(a, v(u(d))+v(k[54])))
	h = l*g + n
	o = *I(p.Add(a, v(u(d))+v(k[55])))
	q = *I(p.Add(a, v(u(d))+v(k[56])))
	if base.B2i32(u(i(u(h)>>5)+h) < u(o*g+q)) == 0 {
		goto c
	}
	b = Fn66001(m, l0, l3, l4, l5, l6, l7)
	a = m.M
	if 4294967176 < u(b) {
		e = b
		goto a
	}
	if !(u(l4) <= u(b)) {
		r = Fn66009(m, l1, l2, l3+b, l4-b, l0)
		a = m.M
		return r
	}
d:
	return -72
a:
	return e
c:
	c = Fn66000(m, l0, l3, l4, l5, l6, l7)
	a = m.M
	if 4294967176 < u(c) {
		e = c
		goto a
	}
	if u(l4) <= u(c) {
		goto d
	}
	s = Fn66010(m, l1, l2, l3+c, l4-c, l0)
	a = m.M
	e = s
	goto a
}
func Fn66449(m *base.Module, l0 int32) {
	var g u
	a := m.M
	var c, h, j, k, l, d, b, n, e, f, o i
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if c&25 != 0 {
		goto c
	}
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(c), base.Ui32(c|8)))
	if h == c {
		goto a
	}
c:
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23988416), 4)))))
	if j == 221 {
		goto d
	}
	Fn66441(m, 23988416)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
d:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 23988420, 4)))
	d = l + 1
e:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if b&17 != 0 {
		goto f
	}
	if b&8 != 0 {
		goto g
	}
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(b|8)))
	if n == b {
		goto a
	}
g:
	e = d + -1
	if 1 < e {
		d = e
		goto e
	}
f:
	f = 0
	Fn66450(m, l0, 14735700, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn66453(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, c, a, d, f, g i
	e = m.G0
	c = 32
	a = e - c
	m.G0 = a
	if l0&(l0<<3^c)&40 == 0 {
		goto b
	}
	d = 9
	if l0&d == d {
		goto c
	}
	if l0&36 == 32 {
		goto d
	}
b:
	m.G0 = a + 32
	return
d:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = l0
	*I(p.Add(b, v(u(a))+16)) = l1
	Fn66502(m, 3, 503593, 1959, 252822, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l0
	*I(p.Add(b, u(a))) = l1
	Fn66502(m, 3, 503593, 1956, 252931, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
