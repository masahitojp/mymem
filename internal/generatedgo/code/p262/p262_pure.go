package p262

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p261"
	"sync/atomic"
	p "unsafe"
)

func Fn209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, o, q, e, r, s, t, f, w, x, g, k, l, b, h i
	var y, z, A, d, B, C, D, E, j, F i
	_ = B
	c = Fn202(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 522226, 890, 321602)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 20, 786690, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
c:
	Fn3453(m, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return j
	}
a:
	return 0
d:
	if c != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 522226, 895, 321602)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, 524303, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = f
	goto c
e:
	if l0 != 0 {
		goto f
	}
	g = -1
g:
	k = 0
	if k < g {
		goto h
	}
	l = k
i:
	b = 0
j:
	if l == b {
		goto k
	}
	h = 0
	if l0 == h {
		d = h
		goto b
	}
	if b < 0 {
		d = h
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if y <= b {
		d = 0
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+b<<2)), 0, 4)))
	d = A
b:
	B = Fn3455(m, c, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = b + 1
	goto j
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = x
	goto g
h:
	l = g
	goto i
k:
	D = Fn210(m, l0, l1, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
	goto c
}
func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, t, b, w, j, k, l, n, e, x, y, o, f, g, q, c i
	var r, h, z, s, A, B, C, D, E, F, G, H i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 4)))
	n = t
	e = d
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 560, 4)))
	y = *I(p.Add(a, u(e)))
	o = n
	f = y
	g = x
f:
	if l4 != 0 {
		goto g
	}
	q = 60
h:
	c = o + q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r != 0 {
		s = r
		goto i
	}
	h = Fn5389(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = h
	if h == 0 {
		goto a
	}
	s = h
i:
	if l1 == 0 {
		goto j
	}
	A = Fn5357(m, s, l1, f, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto a
	}
j:
	if l2 == 0 {
		goto k
	}
	C = *I(p.Add(a, u(c)))
	D = Fn5358(m, C, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		goto a
	}
k:
	if l3 == 0 {
		goto c
	}
	F = *I(p.Add(a, u(c)))
	G = Fn5359(m, F, l3, f, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto a
	}
c:
	return 1
a:
	return 0
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if w != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1768, 4)))
	k = *I(p.Add(a, v(u(b))+4))
	if k != 0 {
		n = j
		e = k
		goto e
	}
	l = 0
	o = j
	f = l
	g = l
	goto f
g:
	q = 64
	goto h
b:
	return 0
}
func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, c, n, o, q, e, r, s, t, w, x i
	var y, z, A, B, f, d i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn221(m, l1, b+12, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531860, 138, 26679)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 20, 247, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o+q*20)), 0, 4)))
	if e == 0 {
		goto e
	}
	r = Fn5350(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
e:
	t = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < t) == 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(b))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+x*20)), 4, 4)))
	Fn3229(m, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *I(p.Add(a, v(u(l0))+20))
		B = *I(p.Add(a, v(u(b))+12))
		f = A + B*20
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l1
		*I(p.Add(a, u(l0))) = f
		d = 1
		goto b
	}
a:
	return 0
c:
	d = 0
	goto b
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, y, d, z, A, j, C, e, D, E, k, l, F, G, J, f i
	var K, L, g, n, o, N, q, O, P, r, Q, s, R, h, t, w i
	var S, x, b i
	c = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	if l1 == c {
		b = c
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 18, 1))))
	if A&3 == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+604))
	if j == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	switch C + -50380843 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = c
	}
a:
	m.G0 = d + 16
	return b
b:
	if l2 == 0 {
		goto g
	}
	e = d + 12
	D = *I(p.Add(a, v(u(l0))+1768))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 18, 2))))
	switch E & 3 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if k != 0 {
		goto k
	}
	l = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 392, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = F
	G = *I(p.Add(a, v(u(l))+388))
	f = G
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = f
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = *I(p.Add(a, v(u(d))+8))
	g = K
	n = L + 1
l:
	o = n + -1
	if o != 0 {
		goto m
	}
	q = 0
n:
	if q == 0 {
		b = c
		goto a
	}
g:
	O = Fn502(m, l0, l1, 131078)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto o
	}
	if O == 0 {
		b = c
		goto a
	}
	r = 1
	Q = *I(p.Add(a, v(u(l0))+60))
	if Q == 0 {
		b = r
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2136, 4)))
	if s == 0 {
		b = r
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2140, 4)))
	h = R
	t = s + 1
p:
	w = t + -1
	if w != 0 {
		goto q
	}
	x = 0
r:
	b = x
	goto a
f:
	if l1 != 24 {
		b = c
		goto a
	}
	goto b
e:
	if l1 == 23 {
		goto b
	}
	b = c
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9370446
	f = 1
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9370444
	f = 1
	goto c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9370444
	f = 2
	goto c
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
	J = *I(p.Add(a, v(u(l0))+2128))
	f = J
	goto c
s:
	q = 1
	goto n
m:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if N != l1 {
		g = g + 2
		n = o
		goto l
	}
	goto s
o:
	return 0
d:
	x = 1
	goto r
q:
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	if S != l1 {
		h = h + 2
		t = w
		goto p
	}
	goto d
	goto d
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, s, t, k, f, g, j, l, n, o, q, r, w, x i
	var y, z, e i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == b {
		e = b
		goto a
	}
	if c&1 != 0 {
		e = b
		goto a
	}
	d = Fn3730(m, c, 531720, 3556)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		e = b
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = i(u(c) >> 1)
	f = t
	g = k
	j = d
d:
	if g == 0 {
		goto e
	}
	if u(f) < 2 {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	o = f + -2
	*I(p.Add(a, v(u(l0))+4)) = o
	q = 2
	*I(p.Add(a, u(l0))) = l + q
	r = 8
	w = n<<(uint(r)%32) | i(u(n)>>(uint(r)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))) = h(w)
	f = o
	g = g + -1
	j = j + q
	goto d
a:
	return e
b:
	return 0
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3734(m, y, 531720, 3566)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	*I(p.Add(a, u(l1))) = d
	e = 1
	goto a
c:
	Fn3734(m, d, 531720, 3562)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return 0
	goto c
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, j, k, d, l, n, o, q, r, s, e, t, w, x i
	var y, f, z, A, b i
	c = 1
	if l2 == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if g != 0 {
		goto e
	}
	if l1 != 1024 {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4)))
	if h != 0 {
		b = c
		goto a
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn2573(m, 523407, 1652, 537131)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	Fn863(m, l0, 47, 233, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return 0
a:
	return b
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if n == 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+936))
	if o == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+164))
	if q != 9 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+2208))
	if r == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+1840))
	if s != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3736, 4)))
	if e == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+32))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3740, 4)))
	x = m.T0[e].(func(*base.Module, i, i) i)(m, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto d
	}
c:
	f = 1
	*I(p.Add(a, v(u(l0))+2204)) = f
	return f
b:
	return 0
d:
	*I(p.Add(a, v(u(l0))+2204)) = 2
	z = Fn583(m, l0, 97)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		b = c
		goto a
	}
	b = 0
	goto a
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, l, n, e, o, q, r, f, g, s, t, w, h, j, x i
	var y, z, k, A, B, b i
	if l0 == 0 {
		return -1
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if d != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531277, 663, 305077)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 32, 121, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return -2
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if q != 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r == 0 {
		h = d
		goto f
	}
e:
	f = 0
	g = Fn1261(m, l0, 6, l3, f, l1, l2, 1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g < 1 {
		b = g
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	h = w
f:
	j = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+8))
	if y != 0 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z == 0 {
		b = j
		goto b
	}
g:
	k = 0
	A = Fn1261(m, l0, 134, l3, k, l1, l2, j, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
b:
	return b
a:
	return 0
}
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, Q, q, f, r, h, R, S, D, E, F, T, b, c, d i
	var s, e, t, w, x, y, G, z, g, k, A, V, H, J, W i
	var B, C, X, Y, K, Z, aa, L, ab, ac, l, N, ad, ae, O, af j
	var ag, P j
	_ = Q
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Q = base.B2i32(n < o)
	if n < o {
		q = l1
	} else {
		q = l2
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if n < o {
		r = l2
	} else {
		r = l1
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = Fn1370(m, l0, h+1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		return 0
	}
	if R != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
		if h == 0 {
		} else {
			D = *I(p.Add(a, u(r)))
			E = f << 2
			F = *I(p.Add(a, u(l0)))
			T = *I(p.Add(a, u(q)))
			if 1 <= f {
				b = F
				c = D
				d = T
				B = 0
				s = f
				for {
					if 3 < u(s) {
						Z = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
						aa = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
						L = B + Z + aa
						*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = u(L)
						t = 4
						ab = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 4))))
						ac = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))))
						l = 32
						N = ab + ac + j(v(L)>>(uint(l)%64))
						*U(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = u(N)
						w = 8
						ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 4))))
						ae = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 4))))
						O = ad + ae + j(v(N)>>(uint(l)%64))
						*U(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4))) = u(O)
						x = 12
						af = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4))))
						ag = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))))
						P = af + ag + j(v(O)>>(uint(l)%64))
						*U(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 4))) = u(P)
						y = 16
						b = b + y
						c = c + y
						d = d + y
						B = j(v(P) >> (uint(l) % 64))
						s = s + -4
						continue
					}
					break
					break
				}
				C = B
				e = 0
				for {
					if f&3<<2 == e {
						break
					}
					X = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))))
					Y = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4))))
					K = C + X + Y
					*U(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = u(K)
					C = j(v(K) >> 32)
					e = e + 4
					continue
					break
				}
				G = base.I32_wrap_i64(C)
			} else {
				G = 0
			}
			z = f - h
			g = G
			k = F + E
			A = D + E
			for {
				if z == 0 {
					break
				}
				V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
				H = V + g
				*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = H
				J = 4
				z = z + 1
				g = base.B2i32(H == 0) & g
				k = k + J
				A = A + J
				continue
				break
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = g
			W = *I(p.Add(a, v(u(l0))+4))
			*I(p.Add(a, v(u(l0))+4)) = W + g
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
		return 1
	}
	return 0
}
func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, g, E, q, r, b, j, e, F, s, t, w, h, c, k i
	var l, x, G, n, H, J, K, y, z, L, N, O, o, P, Q, R i
	var S, f, T, U, A, V, W, C i
	_ = G
	D = m.G0
	d = D - 16
	m.G0 = d
	g = Fn1374(m, l1, l2, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		f = 106
		goto b
	}
	q = 0
	Fn3414(m, l0+8, d+12, q, q)
	a = m.M
	r = 107
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if b == 0 {
		f = r
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = j + -1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if F&4 == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(b))+8))
	t = 0
	if t < s {
		goto f
	}
	w = t
g:
	h = 0
	c = h
	k = h
	l = h
	x = h
h:
	if w == c {
		goto i
	}
	G = base.B2i32(e == c)
	if e == c {
		goto j
	}
	n = x
k:
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+k)), 0, 4)))
	K = Fn1357(m, J)
	a = m.M
	if e == c {
		goto l
	}
	y = 0
m:
	c = c + 1
	k = k + 4
	l = (n^-1)&32 + l + y
	x = n
	goto h
d:
	m.G0 = d + 16
	return C
b:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 520658, 413, 27983)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 5, f, A, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn1363(m, g)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		C = 0
		goto d
	}
a:
	return 0
c:
	if u(o+14) < 15 {
		f = r
		goto b
	}
	P = Fn1697(m, l0, g, d+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	f = 102
	goto b
e:
	if j != 0 {
		goto o
	}
	o = 0
	goto c
f:
	w = s
	goto g
i:
	if j != 0 {
		goto p
	}
	z = 0
q:
	o = z
	goto c
j:
	n = -1
	goto k
l:
	y = K
	goto m
p:
	z = l
	goto q
o:
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+e<<2)), 0, 4)))
	O = Fn1357(m, N)
	a = m.M
	o = O + e<<5
	goto c
n:
	R = Fn1733(m, l0, g, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 1 {
		C = 1
		goto d
	}
	f = 106
	goto b
}
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, A, b, q, C, c, D, E, h, r, F, d, j, k, l, s i
	var t, w, x, y, n, G, H, e, f, g, J, K, z i
	o = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = o
	q = Fn1811(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q
	c = -1
	if q == 0 {
		z = c
		goto d
	}
	D = Fn1813(m, b+12, b+8, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+12))
	if D != 0 {
		goto e
	}
	e = -1
	f = o
	g = c
b:
	Fn3736(m, f, e, 525326, 214)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn1812(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	z = g
d:
	m.G0 = b + 16
	return z
a:
	return 0
e:
	r = Fn1814(m, h, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+4))
	if r != l4 {
		e = r
		f = d
		g = c
		goto b
	}
	j = 0
	if l4 == j {
		n = j
		goto c
	}
	k = l3
	l = d
	s = l4
f:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if t != w {
		goto g
	}
	x = 1
	y = s + -1
	if y != 0 {
		k = k + x
		l = l + x
		s = y
		goto f
	}
	n = j
c:
	if n != 0 {
		e = l4
		f = d
		g = c
		goto b
	}
	G = Fn1820(m, l1, l2, h, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = l4
	f = d
	g = G
	goto b
g:
	n = t - w
	goto c
}
func Fn1948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, S, h, T, U, V, x, W, X, Y, y, b, Z, aa, ab i
	var j, e, ac, z, A, C, g, c, k, l, D, ad, n, ae, af, ag i
	var E, F, ah, ai, aj, o, d, G, ak, al, q, am, H, an, ao, r i
	var ap, aq, ar, as, f, J, at, K, au, s, L, N, O, t, w, av i
	var aw, P i
	_ = ad
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if base.B2i32(Q == 0) == 0 {
		goto g
	}
	R = Fn1373(m, l0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return R
g:
	h = 1
	T = *I(p.Add(a, v(u(l2))+4))
	if T != h {
		goto h
	}
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if V == h {
		x = h
		goto i
	}
h:
	x = 0
i:
	if x == 0 {
		goto j
	}
	W = Fn1369(m, l0, l1)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return base.B2i32(W != 0)
	}
a:
	return 0
j:
	Fn1421(m, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	b = Fn1423(m, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if b == 0 {
		f = y
		goto b
	}
	aa = Fn1939(m, b, l1, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = y
		goto b
	}
	j = *I(p.Add(a, v(u(l2))+4))
	e = j + -1
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if ac&4 == 0 {
		goto k
	}
	z = *I(p.Add(a, v(u(l2))+8))
	A = 0
	if A < z {
		goto l
	}
	C = A
m:
	g = 0
	c = g
	k = g
	l = g
	D = g
n:
	if C == c {
		goto o
	}
	ad = base.B2i32(e == c)
	if e == c {
		goto p
	}
	n = D
q:
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+k)), 0, 4)))
	ag = Fn1357(m, af)
	a = m.M
	if e == c {
		goto r
	}
	E = 0
s:
	c = c + 1
	k = k + 4
	l = (n^-1)&32 + l + E
	D = n
	goto n
b:
	if l4 == 0 {
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if J == 0 {
		goto t
	}
	*I(p.Add(a, v(u(l4))+36)) = J + -1
u:
	return f
c:
	d = o + -2
v:
	if d < 0 {
		goto w
	}
	G = 0
	ak = Fn1943(m, b, b, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = G
		goto b
	}
	q = 0
	if d < q {
		r = q
		goto e
	}
	am = *I(p.Add(a, v(u(l2))+4))
	H = i(u(d) >> 5)
	if am <= H {
		r = q
		goto e
	}
	an = *I(p.Add(a, u(l2)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+H<<2)), 0, 4)))
	r = i(u(ao)>>(uint(d)%32)) & 1
e:
	if r == 0 {
		goto x
	}
	ap = Fn1942(m, b, b, l1, l3, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		f = G
		goto b
	}
x:
	d = d + -1
	goto v
k:
	if j != 0 {
		goto y
	}
	o = 0
	goto c
l:
	C = z
	goto m
o:
	if j != 0 {
		goto z
	}
	F = 0
A:
	o = F
	goto c
p:
	n = -1
	goto q
r:
	E = ag
	goto s
z:
	F = l
	goto A
y:
	ah = *I(p.Add(a, u(l2)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+e<<2)), 0, 4)))
	aj = Fn1357(m, ai)
	a = m.M
	o = aj + e<<5
	goto c
w:
	ar = Fn1369(m, l0, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = base.B2i32(ar != 0)
	goto b
d:
	goto u
t:
	at = *I(p.Add(a, v(u(l4))+24))
	K = at + -1
	*I(p.Add(a, v(u(l4))+24)) = K
	au = *I(p.Add(a, v(u(l4))+20))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(au+K<<2)), 0, 4)))
	L = *I(p.Add(a, v(u(l4))+32))
	if u(L) <= u(s) {
		goto f
	}
	N = *I(p.Add(a, v(u(l4))+12))
	O = s - L
	*I(p.Add(a, v(u(l4))+12)) = N + O
	t = O
	w = (N + -1) & 15
B:
	if t == 0 {
		goto f
	}
	if w != 0 {
		goto C
	}
	av = *I(p.Add(a, v(u(l4))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = aw
	P = 15
D:
	t = t + 1
	w = P
	goto B
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = s
	goto d
C:
	P = w + -1
	goto D
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, f, y, b, l, z, e, A, B, C, D, E, F, G i
	var H, J, K, L, N, O, g, P, c, n, Q, o, R, h, q, r i
	var s, j, k, S, T, t, U i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if w == 0 {
		goto c
	}
	d = 0
	if l3 != 0 {
		b = l3
		l = d
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	f = Fn1418(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	b = f
	l = f
f:
	Fn1421(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = Fn1423(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	B = Fn1373(m, e, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = d
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+40))
	E = Fn1439(m, e, D, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = d
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+40))
	H = *I(p.Add(a, v(u(l0))+80))
	J = Fn1667(m, l1, l2, e, G, b, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = d
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if L == 0 {
		goto g
	}
	c = 1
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
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return c
c:
	return 0
a:
	return 0
g:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 522309, 255, 42619)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 165, g, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = g
	goto b
d:
	goto i
h:
	Q = *I(p.Add(a, v(u(b))+24))
	o = Q + -1
	*I(p.Add(a, v(u(b))+24)) = o
	R = *I(p.Add(a, v(u(b))+20))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(R+o<<2)), 0, 4)))
	q = *I(p.Add(a, v(u(b))+32))
	if u(q) <= u(h) {
		goto e
	}
	r = *I(p.Add(a, v(u(b))+12))
	s = h - q
	*I(p.Add(a, v(u(b))+12)) = r + s
	j = s
	k = (r + -1) & 15
j:
	if j == 0 {
		goto e
	}
	if k != 0 {
		goto k
	}
	S = *I(p.Add(a, v(u(b))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = T
	t = 15
l:
	j = j + 1
	k = t
	goto j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = h
	goto d
k:
	t = k + -1
	goto l
}
func Fn2156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, z, A, B, d, C, e, D, b, o, E, q, F, f, G, H i
	var J, K, L, N, O, P, g, Q, c, r, R, s, S, h, t, w i
	var x, j, k, T, U, y, V, l i
	n = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if z != 0 {
		l = n
		goto c
	}
	A = Fn2069(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		l = n
		goto c
	}
	d = 0
	if l2 != 0 {
		b = l2
		o = d
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	e = Fn1416(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		b = e
		o = e
		goto d
	}
	return 0
c:
	return l
a:
	return 0
d:
	Fn1421(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = Fn1423(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	H = Fn2068(m, l0, l1, q, f, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		c = d
		goto b
	}
	K = Fn2066(m, l0, l1, q, f, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		c = d
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+20))
	if N != 0 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 526294, 1193, 396181)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 786691, g, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = g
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
	Fn1420(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = c
	goto c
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
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, f, k, g, d, l, n, w, o, x, b, q, h, r, s i
	var c, e i
	if l1 != 0 {
		goto f
	}
	j = 32
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if f == 1034 {
		g = j
		goto b
	}
	if f == 1087 {
		g = j
		goto b
	}
	if f == 1035 {
		goto g
	}
	k = 57
h:
	g = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
c:
	e = 1
a:
	return e
f:
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l == d {
		e = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 4)))
	if n == 0 {
		e = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = 32
	x = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if b == 1034 {
		h = o
		goto d
	}
	if b == 1087 {
		h = o
		goto d
	}
	if b == 1035 {
		goto i
	}
	q = 57
j:
	h = q
d:
	if u(w) < u(h) {
		e = d
		goto a
	}
	r = 32
	if b == 1034 {
		c = r
		goto e
	}
	if b == 1087 {
		c = r
		goto e
	}
	if b == 1035 {
		goto k
	}
	s = 57
l:
	c = s
e:
	*I(p.Add(a, u(l2))) = c
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, l1, n, c)
	goto c
g:
	k = 56
	goto h
i:
	q = 56
	goto j
k:
	s = 56
	goto l
}
func Fn3137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, j, e, k, l, f, n, g, o, q, h, r, s, c i
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		c = d
		goto a
	}
	switch l1 + -79 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if l1 == 1 {
		goto f
	}
	if l1 != 128 {
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 1
g:
	if l0 != 0 {
		goto h
	}
	e = 0
i:
	if e != 0 {
		goto j
	}
	return 0
a:
	return c
j:
	if l0 != 0 {
		goto k
	}
	h = 0
l:
	r = Fn1277(m, h, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	return o
d:
	g = 0
	if l2 < g {
		c = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	return 1
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn3734(m, k, 521024, 161)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l3 != 0 {
		goto m
	}
	*I(p.Add(a, u(b))) = 0
	return 1
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = j
	goto i
b:
	return 0
m:
	f = Fn3747(m, l3, 521024, 166)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, u(b))) = f
	return base.B2i32(f != 0)
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	h = q
	goto l
}
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, f, o, g, b, q, r, s, h, t, j, c, w, x i
	var y, d, z, e i
	if l0 == 0 {
		goto d
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if k&8 != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 525369, 367, 536516)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 150, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return -2
e:
	if l1 == 0 {
		e = -1
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g != 0 {
		j = g
		c = 0
		goto c
	}
	b = Fn3230(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = b
	if b != 0 {
		j = b
		c = b
		goto c
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 525369, 378, 536516)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 524294, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return -1
	}
a:
	return 0
b:
	return e
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = Fn2966(m, j, w, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		return 1
	}
	d = 0
	if c == d {
		e = d
		goto b
	}
	*I(p.Add(a, u(l1))) = 0
	Fn3229(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn3328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, e, n, f, c, o, g, q, r, s, h, t, d i
	var k, w, x j
	l = m.G0
	b = l - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = l1
	e = Fn3329(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 1 {
		d = e
		goto b
	}
	f = -2
	if u(l1+f) < 4294967293 {
		d = f
		goto b
	}
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 76
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 428624
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = k
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = o
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = w
	x = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = x
	g = Fn3365(m, l0, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != -2 {
		d = g
		goto b
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 526231, 65, 428120)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 147, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
a:
	return 0
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, f, j, k, e, l, g, c, n, o, q, r, s, d i
	h = m.G0
	b = h - 16
	m.G0 = b
	f = Fn9478(m, l0)
	a = m.M
	if 1 < u(f) {
		goto d
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 524048, 267, 250755)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 121, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 16
	return d
d:
	g = i(u(f) >> 1)
	c = Fn3730(m, g, 524048, 271)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l1 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	o = Fn3756(m, c, g, b+12, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	if l1 == 0 {
		d = c
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = r
	d = c
	goto b
a:
	return 0
c:
	d = 0
	goto b
f:
	Fn3734(m, c, 524048, 282)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, n, s, o, t, h, b, A, q, B, C, D, d, E, F, G i
	var w, j, c, H, r, J, K, L, e, x, k, l, y, N, f, O i
	var P, g i
	if l3 != 0 {
		goto h
	}
	n = -1
i:
	s = 0
	if s < n {
		goto j
	}
	o = s
k:
	if l0 == 0 {
		goto l
	}
	t = 1
	h = l2
	b = 0
m:
	if o == b {
		g = t
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == 0 {
		g = t
		goto a
	}
	q = 0
	if l3 == q {
		d = q
		goto b
	}
	if b < 0 {
		d = q
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if B <= b {
		d = 0
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+b<<2)), 0, 4)))
	d = D
b:
	if d == 0 {
		goto n
	}
	E = *I(p.Add(a, u(h)))
	F = Fn3806(m, l0, E, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	if F == 0 {
		goto f
	}
n:
	h = h + 4
	b = b + 1
	goto m
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = z
	goto i
j:
	o = n
	goto k
a:
	return g
f:
	g = 0
	goto a
l:
	w = 1
	j = l2
	c = 0
o:
	if o == c {
		g = w
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if H == 0 {
		g = w
		goto a
	}
	r = 0
	if l3 == r {
		e = r
		goto c
	}
	if c < 0 {
		e = r
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if J <= c {
		e = 0
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+c<<2)), 0, 4)))
	e = L
c:
	x = *I(p.Add(a, u(j)))
	k = 0
	if l1 == k {
		f = k
		goto d
	}
	if x == 0 {
		f = k
		goto d
	}
	l = l1
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if y == 0 {
		f = k
		goto d
	}
	N = Fn9471(m, x, y)
	a = m.M
	if N != 0 {
		goto q
	}
	f = l
d:
	if f == 0 {
		goto g
	}
	if e == 0 {
		goto g
	}
	O = Fn3854(m, f, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	if O == 0 {
		goto f
	}
g:
	j = j + 4
	c = c + 1
	goto o
e:
	return 0
q:
	l = l + 20
	goto p
}
func Fn4521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, e, f, g, n, o, q, h, r, c, s, t, w, x, y i
	var z, j, k, A, B, C, D, E, F, d i
	l = m.G0
	b = l - 16
	m.G0 = b
	e = b + 12
	f = b + 4
	if e == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = n
	o = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = o
c:
	if f == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = q
d:
	h = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = Fn4558(m, h, b+12, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		d = h
		goto b
	}
	t = *I(p.Add(a, v(u(b))+4))
	w = Fn4572(m, c, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	*I(p.Add(a, v(u(c))+92)) = y & -61441
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if j != 6 {
		goto f
	}
	k = 0
g:
	A = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = A | k
h:
	B = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	D = Fn3238(m, l0, C, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = 1
		goto b
	}
e:
	Fn4602(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	return 0
f:
	if j != 912 {
		goto h
	}
	k = 4096
	goto g
}
func Fn4666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, q, g, r, s, t, w, h, f, x, c, y, z, A, j i
	var B, C, k, D, E, l, n, F, b, G, H, d i
	_, _, _ = s, C, H
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = Fn9558(m, o)
	a = m.M
	if base.B2i32(q == e) == 0 {
		d = e
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+108))
	if g != 0 {
		c = g
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+116))
	s = Fn9562(m, r)
	a = m.M
	t = *I(p.Add(a, v(u(l0))+116))
	w = Fn9564(m, t)
	a = m.M
	if base.B2i32(w == 0) == 0 {
		d = e
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+108))
	if h != 0 {
		c = h
		goto c
	}
	f = Fn4596(m, l0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+108)) = f
	if f != 0 {
		c = f
		goto c
	}
	b = 0
a:
	G = *I(p.Add(a, v(u(l0))+116))
	H = Fn9562(m, G)
	a = m.M
	d = b
b:
	return d
c:
	y = Fn4033(m)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	A = Fn4034(m, y, z)
	a = m.M
	if A == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 1
	b = c
	goto a
d:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	j = *I(p.Add(a, v(u(l0))+112))
	if j != 0 {
		b = j
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+116))
	C = Fn9562(m, B)
	a = m.M
	k = 0
	D = *I(p.Add(a, v(u(l0))+116))
	E = Fn9564(m, D)
	a = m.M
	if base.B2i32(E == k) == 0 {
		d = k
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+112))
	if l != 0 {
		b = l
		goto a
	}
	n = Fn4596(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+112)) = n
	b = n
	goto a
}
func Fn5007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, b, k, f, l, n, e, o, q, r, c, g, s, h, t i
	var w, x, y, z, A, B i
	_, _, _ = l, x, A
	j = m.G0
	d = j - 16
	m.G0 = d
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
	l = Fn1278(m, l2, 9359890)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
g:
	e = 0
	if l1 == e {
		c = e
		goto b
	}
	if b < 0 {
		c = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o <= b {
		c = 0
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+b<<2)), 0, 4)))
	c = r
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto h
	}
	Fn5008(m, l2, g, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h == 0 {
		goto i
	}
	Fn5009(m, l2, 124613, h, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if w == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9359917
	*I(p.Add(a, u(d))) = l3
	x = Fn1302(m, l2, 9325201, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+8))
	A = Fn5323(m, l2, z, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	b = b + 1
	goto c
f:
	m.G0 = d + 16
	return 1
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = k
	goto e
a:
	return 0
}
func Fn5009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, h, r, s, e, f, j, g, c, t, k, l, w, d, x i
	var y, z, A, n, o, C, D i
	_, _, _, _ = r, x, z, C
	q = m.G0
	b = q - 32
	m.G0 = b
	h = 9359917
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(b))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3 + 2
	r = Fn1302(m, l0, 172440, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 9593184
	f = 1
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if j == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = 0
	if g < c {
		d = c
		goto b
	}
	if l2 == 0 {
		d = c
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(u(g) >> 3)
	if t <= k {
		d = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == 0 {
		d = c
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+k)), 0, 1))))
	d = i(u(w)>>(uint((g^-1)&7)%32)) & 1
b:
	if d == 0 {
		n = f
		goto e
	}
	if f != 0 {
		goto f
	}
	x = Fn1278(m, l0, 1553880)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = Fn1278(m, l0, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
e:
	e = e + 12
	f = n
	goto c
a:
	return
d:
	if f != 0 {
		goto g
	}
	o = 9359890
h:
	C = Fn1278(m, l0, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 32
	return
g:
	o = 1861766
	goto h
}
func Fn5395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, l, h, f, n, o, q, d, r, e, s, t, w, j, x i
	var y, z, A, B, C, g, D, E, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = 0
c:
	if c != 0 {
		goto d
	}
	h = -1
e:
	if h <= b {
		goto f
	}
	f = 0
	if c == f {
		d = f
		goto b
	}
	if b < 0 {
		d = f
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n <= b {
		d = 0
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b<<2)), 0, 4)))
	d = q
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l1 != r {
		b = b + 1
		goto c
	}
	k = d
g:
	return k
f:
	e = Fn5377(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 521849, 284, 240657)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 11, 524299, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = l
	goto e
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = l0
	y = *I(p.Add(a, v(u(l0))+8))
	z = Fn4792(m, y, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	return e
a:
	return 0
i:
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 521849, 292, 240657)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 11, 524303, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn5378(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = g
	goto g
}
func Fn5728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, d, g, h, j, k, l, n, o, q, r, s, e, t, b i
	c = 0
	f = m.G0
	d = f - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	if l1 == 0 {
		b = c
		goto b
	}
	if l0 == 0 {
		b = c
		goto b
	}
	g = Fn5725(m, l1, l3, d+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = c
		goto b
	}
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(88), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < j) == 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn4602(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 1
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	if n&61440 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = 1
	o = Fn5736(m, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = o
b:
	m.G0 = d + 16
	return b
a:
	return 0
c:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 530774, 120, 86082)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 786691, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = e
	goto b
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, o, b, e, f, g, q, r, h, s, j, t, w i
	var c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	k = *I(p.Add(a, v(u(l0))+76))
	Fn2711(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+72))
	Fn2711(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+72)) = 0
	b = i(u(l2) >> 1)
	if b != 16 {
		goto d
	}
	e = 810741
	f = 1004634
c:
	g = 0
	q = Fn2718(m, d, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = q
	h = Fn2718(m, d, e, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+72)) = h
	j = *I(p.Add(a, v(u(l0))+76))
	if j == 0 {
		c = g
		goto b
	}
	if h == 0 {
		c = g
		goto b
	}
	t = Fn5903(m, l0+16, l1, b, j, h, d, 0)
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
d:
	if b == 32 {
		goto e
	}
	if b != 24 {
		c = 0
		goto b
	}
	e = 810833
	f = 1004887
	goto c
e:
	e = 810783
	f = 1004676
	goto c
}
func Fn6064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, c, l, n, o, q, r, s, t, d i
	var w i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if e&8 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 525066, 580, 232640)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 114, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	if u(l5) <= u(l3) {
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 525066, 585, 232640)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 106, c, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 525066, 590, 232640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 102, d, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l5
	return 1
}
func Fn6906(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn6905(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn3068(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = Fn5724(m, h, k, b+16, b+20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = Fn5724(m, o, q, b+24, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	x = Fn5724(m, t, w, b+32, b+36)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	B = Fn5724(m, z, A, b+40, b+44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+4)) = D
	E = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = F
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = H
	return b
c:
	return 0
a:
	return 0
b:
	Fn6907(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, r, C, c, s, D, t, E, F, l, d, w, G, e, x i
	var y, H, J, K, L, N, n, O, P, o, f, z, Q, g, R, S i
	var T, U, q, h, A, V, j, W, X, Y, Z, aa, ab, B i
	k = 0
	if l1 == k {
		c = k
		goto c
	}
	b = l1
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if r == 0 {
		c = k
		goto c
	}
	C = Fn9471(m, 112312, r)
	a = m.M
	if C != 0 {
		goto i
	}
	c = b
c:
	if c == 0 {
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s != 0 {
		goto k
	}
	t = -1
l:
	E = Fn3825(m, c, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
j:
	l = 0
	if l1 == l {
		e = l
		goto d
	}
	d = l1
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w == 0 {
		e = l
		goto d
	}
	G = Fn9471(m, 112143, w)
	a = m.M
	if G != 0 {
		goto n
	}
	e = d
d:
	if e == 0 {
		goto o
	}
	x = -1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y == 0 {
		n = x
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if H == 0 {
		n = x
		goto e
	}
	J = Fn1358(m, y)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+12))
	L = Fn1358(m, K)
	a = m.M
	N = Fn1400(m, J, L)
	a = m.M
	n = N
e:
	O = Fn3825(m, e, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
o:
	o = 0
	if l1 == o {
		g = o
		goto f
	}
	f = l1
p:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		g = o
		goto f
	}
	Q = Fn9471(m, 365876, z)
	a = m.M
	if Q != 0 {
		goto q
	}
	g = f
f:
	if g == 0 {
		goto r
	}
	R = Fn1815(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn3825(m, g, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
r:
	q = 0
	if l1 == q {
		j = q
		goto g
	}
	h = l1
s:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == 0 {
		j = q
		goto g
	}
	V = Fn9471(m, 66000, A)
	a = m.M
	if V != 0 {
		goto t
	}
	j = h
g:
	if j == 0 {
		goto u
	}
	W = Fn3859(m, j, 1044931)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
u:
	Y = Fn3427(m, l0+8, 0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		B = 0
		goto v
	}
	aa = Fn7114(m, l0, 0, l1, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = aa
v:
	return B
b:
	return 0
i:
	b = b + 20
	goto h
k:
	D = Fn1358(m, s)
	a = m.M
	t = D
	goto l
a:
	return 0
n:
	d = d + 20
	goto m
q:
	f = f + 20
	goto p
t:
	h = h + 20
	goto s
}
func Fn7326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, c, h, j, e, b, d, l, n, o, q, r, s, t, f, w i
	var g i
	k = m.G0
	c = k - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	h = i(u(l2+7) >> 3)
	if u(l3) < u(h) {
		goto c
	}
	j = l3
d:
	if l2 < 0 {
		goto e
	}
	e = j
f:
	if u(e) < u(l4) {
		goto g
	}
	b = l4
h:
	d = Fn3739(m, b, 528414, 161)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		g = 0
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	o = Fn7327(m, l0, d, b, n, l5, c+12, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	Fn3742(m, d, b, 528414, 177)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 528414, 178, 484565)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 191, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = f
b:
	m.G0 = c + 16
	return g
c:
	j = h
	goto d
e:
	e = l3
	goto f
g:
	b = e
	goto h
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	g = b
	goto b
}
func Fn7767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, E, F, G, J i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	e = i(*H(p.Add(a, v(u(l0))+2)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(e)
	f = *I(p.Add(a, u(l0)))
	c = 8
	g = i(u(f) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(g)
	h = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(h)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(j)
	k = i(*H(p.Add(a, v(u(l0))+6)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))) = b(k)
	l = *I(p.Add(a, v(u(l0))+4))
	n = i(u(l) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))) = b(n)
	o = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))) = b(o)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(q)
	r = i(*H(p.Add(a, v(u(l0))+10)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))) = b(r)
	s = *I(p.Add(a, v(u(l0))+8))
	t = i(u(s) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))) = b(t)
	w = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(x)
	y = i(*H(p.Add(a, v(u(l0))+14)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))) = b(y)
	z = *I(p.Add(a, v(u(l0))+12))
	A = i(u(z) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 1))) = b(A)
	C = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))) = b(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))) = b(D)
	E = i(*H(p.Add(a, v(u(l0))+18)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(E)
	F = *I(p.Add(a, v(u(l0))+16))
	G = i(u(F) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 18, 1))) = b(G)
	J = *I(p.Add(a, v(u(l0))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))) = b(J)
	return
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var b, e, f, c, g, h, k, l, n, o, q, r, s, t, w i
	var d, x, y j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	c = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+64))
	if h == 0 {
		goto b
	}
	if l2 == 0 {
		goto d
	}
	if c < 1 {
		goto b
	}
d:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = -1
	*J(p.Add(a, u(l0))) = 0
	return
c:
	Fn8163(m)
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
e:
	if !(u(l3) < 3) {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = -1
		*J(p.Add(a, u(l0))) = 0
		return
	}
	q = *I(p.Add(a, v(u(l1))+64))
	if 0 < c {
		goto f
	}
	d = 0
g:
	r = Fn9398(m, q, d, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = -1
		*J(p.Add(a, u(l0))) = 0
		return
	}
	t = *I(p.Add(a, v(u(l1))+64))
	x = Fn9400(m, t)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, u(l0))) = y
	return
f:
	d = l2 * base.I64_extend_i32_u(c)
	goto g
}
func Fn8695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, l, d, r, n, f, g, s, t, w, c, x, o, q, y, z i
	var A i
	var C j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4056) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = g + f
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = t
	x = 54
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(x)
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9697152
	q = c + 13
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	z = s&63 | y&61440 | 1344
	*H(p.Add(a, u(q))) = h(z)
	return o
d:
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[0]))) = d
	f = n
	g = d
	goto c
a:
	return 0
}
func Fn8699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, l, d, r, n, f, g, s, t, w, c, x, o, q, y, z i
	var A i
	var C j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4056) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = g + f
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = t
	x = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(x)
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9697592
	q = c + 13
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	z = s&63 | y&61440 | 1344
	*H(p.Add(a, u(q))) = h(z)
	return o
d:
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[0]))) = d
	f = n
	g = d
	goto c
a:
	return 0
}
func Fn8701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, l, d, s, n, f, g, t, w, x, c, o, q, r, y, z i
	var A i
	var C j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4056) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = g + f
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 1))) = b(w)
	o = 63
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(o)
	q = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9697912
	r = c + 13
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	z = t&o | y&61440 | 1344
	*H(p.Add(a, u(r))) = h(z)
	return q
d:
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[0]))) = d
	f = n
	g = d
	goto c
a:
	return 0
}
func Fn8717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, l, d, r, n, f, g, s, t, w, c, x, o, q, y, z i
	var A i
	var C j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4056) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = g + f
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = t
	x = 61
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(x)
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9698240
	q = c + 13
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	z = s&63 | y&61440 | 1344
	*H(p.Add(a, u(q))) = h(z)
	return o
d:
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[0]))) = d
	f = n
	g = d
	goto c
a:
	return 0
}
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, n, r, s, t, w, x, o, y i
	var z, A i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9698128
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = s
	x = 57
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(x)
	o = c + 13
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	z = r&63 | y&61440 | 1344
	*H(p.Add(a, u(o))) = h(z)
	return n
d:
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[0]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, w, f, x, g, h, b, k, l, n, o, c, d, y, z, q i
	var r, A, B, C, s, D, E i
	var e j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = i(*H(p.Add(a, v(u(l0))+5)))
	f = 26
	Fn8730(m, t, l1, w<<(uint(f)%32)>>(uint(f)%32), 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = d
	if d == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(l1))+4))
	q = d
	r = z
c:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, q+r, base.I32_wrap_i64(e), b)
g:
	A = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = A + b
b:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	C = i(*H(p.Add(a, v(u(l0))+5)))
	s = 26
	Fn8730(m, B, l1, C<<(uint(s)%32)>>(uint(s)%32), 0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
f:
	Fn9185(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = n
	goto e
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, h, j, k, l, n, o, q, r, d, e, s, f, g, t, w i
	var x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l5 != 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h == j {
		goto b
	}
a:
	return
b:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 53, 1))) = b(o)
	q = *I(p.Add(a, v(u(l1))+4))
	if l3 != q {
		goto a
	}
	r = 1
	*B(p.Add(a, v(u(l1))+52)) = b(r)
	d = *I(p.Add(a, v(u(l1))+16))
	if d != 0 {
		goto e
	}
	e = 1
	*I(p.Add(a, v(u(l1))+36)) = e
	*I(p.Add(a, v(u(l1))+24)) = l4
	*I(p.Add(a, v(u(l1))+16)) = l2
	if l4 != e {
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+48))
	if s == 1 {
		goto c
	}
	goto a
d:
	if l0 == c {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = Fn9471(m, k, l)
	a = m.M
	if n != 0 {
		goto a
	}
	goto b
c:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 54, 1))) = b(x)
	goto a
e:
	if d != l2 {
		goto f
	}
	f = *I(p.Add(a, v(u(l1))+24))
	if f != 2 {
		g = f
		goto g
	}
	*I(p.Add(a, v(u(l1))+24)) = l4
	g = l4
g:
	if g != 1 {
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+48))
	if t == 1 {
		goto c
	}
	goto a
f:
	w = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l1))+36)) = w + 1
	goto c
}
func Fn9055(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn9056(m, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn9231(m *base.Module, l0 int32) int32 {
	c := m.M
	var h, b, d, j, e, f, k, l, g, a i
	h = m.G0
	b = h - 16
	m.G0 = b
	if 248 < u(l0) {
		goto b
	}
	d = i(*T(p.Add(c, base.MemoryEA(m, v(u(l0<<1)), 9708336, 2))))
	if d != 0 {
		goto c
	}
b:
	j = m.G1
	e = 28
	*I(p.Add(c, base.MemoryEA(m, v(u(j+e)), 0, 4))) = e
	a = -1
a:
	m.G0 = b + 16
	return a
c:
	if -2 < d {
		goto d
	}
	switch d&255 + -1 {
	case 0:
		a = 200809
		goto a
	case 1:
		goto e
	default:
	case 3:
		goto f
	case 5, 6:
		goto g
	case 9:
		goto h
	case 10:
		goto i
	}
d:
	a = d
	goto a
h:
	a = 0
	goto a
g:
	f = 1
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	k = Fn9155(m, b+12)
	c = m.M
	l = *I(p.Add(c, v(u(b))+12))
	if k != 0 {
		goto j
	}
	g = l
k:
	a = g
	goto a
i:
	a = 2147483647
	goto a
f:
	a = 65536
	goto a
e:
	a = 131072
	goto a
j:
	g = f
	goto k
}
func Fn9593(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var b, e, f, g, h, a i
	var c, k, d, l j
	b = -1
	c = l1 & 9223372036854775807
	k = 9223090561878065152
	if c == k {
		goto b
	}
	e = base.B2i32(v(k) < v(c))
c:
	if e != 0 {
		a = b
		goto a
	}
	d = l3 & 9223372036854775807
	l = 9223090561878065152
	if d == l {
		goto d
	}
	f = base.B2i32(v(l) < v(d))
e:
	if f != 0 {
		a = b
		goto a
	}
	if base.B2i32(l2|l0|(d|c) == 0) == 0 {
		goto f
	}
	return 0
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	if l3&l1 < 0 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	g = base.B2i32(l1 < l3)
i:
	if g != 0 {
		a = b
		goto a
	}
	return base.B2i32(l0^l2|(l1^l3) != 0)
g:
	if l1 == l3 {
		goto j
	}
	h = base.B2i32(l3 < l1)
k:
	if h != 0 {
		a = b
		goto a
	}
	a = base.B2i32(l0^l2|(l1^l3) != 0)
	goto a
h:
	g = base.B2i32(v(l0) < v(l2))
	goto i
j:
	h = base.B2i32(v(l2) < v(l0))
	goto k
}
func Fn9731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, j, K, w, L, d, x, y, z, A, C, k, l, n, D i
	var E, o, F, h, N, q, r, g, s, O, G, P, e, t, H, J i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 5
	*I(p.Add(a, v(u(l1))+4)) = l2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4292, 4)))
	if f == 0 {
		H = l2
		goto e
	}
	c = 0
	if f == c {
		d = c
		goto a
	}
	j = Fn313(m, f)
	a = m.M
	if j == 0 {
		d = c
		goto a
	}
	K = Fn4797(m, j)
	a = m.M
	if K <= c {
		d = c
		goto a
	}
	w = Fn4798(m, j, c)
	a = m.M
	if w == 0 {
		d = c
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	d = L
a:
	if d != 0 {
		goto f
	}
	t = l2
c:
	H = t - base.B2i32(d != 0)
e:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(J)
	return J
f:
	x = 0
	y = l2
	z = x
	A = d
	C = x
g:
	k = -1023 - l2 + y
	l = z
	n = A
h:
	D = l2 + l
	if k != 0 {
		goto i
	}
	h = 1024
j:
	N = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(N)
	q = l2 + h
	r = C + 1
	g = 0
	if f == g {
		e = g
		goto b
	}
	s = Fn313(m, f)
	a = m.M
	if s == 0 {
		e = g
		goto b
	}
	O = Fn4797(m, s)
	a = m.M
	if O <= r {
		e = g
		goto b
	}
	G = Fn4798(m, s, r)
	a = m.M
	if G == 0 {
		e = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	e = P
b:
	if e == 0 {
		t = q
		goto c
	}
	if h < 1024 {
		y = q
		z = h
		A = e
		C = r
		goto g
	}
	t = q
	goto c
d:
	h = F
	goto j
i:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(E)
	o = 1
	F = l + o
	if E != 0 {
		k = k + o
		l = F
		n = n + o
		goto h
	}
	goto d
	goto d
}
func Fn9987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, w, f, g, x, y, d, l, z, e, n, h, o, k, q i
	var A, r, C, s i
	var D, E j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(t) {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, v(u(c))+4))
	g = (l1*20 + 7) & -8
	if u(w-f) < u(g) {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = f + g
	d = f
c:
	if d != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	x = Fn52150(m, c, g)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = x
		goto c
	}
	return 0
d:
	l = *I(p.Add(a, v(u(l0))+8))
	if l == 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+4))
	e = 0
	n = l
f:
	h = d + e
	o = 16
	k = z + e
	q = k + o
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h+o)), 0, 1))) = b(A)
	D = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = D
	r = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(k+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+r)), 0, 8))) = E
	C = 0
	*B(p.Add(a, u(q))) = b(C)
	s = n + -1
	if s != 0 {
		e = e + 20
		n = s
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = d
	goto a
}
func Fn10112(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, n, o, e, c, f, g, q, h, r, s, t, w, x, y, z i
	var A, C, D, k, l, E, F i
	var G j
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if n == d {
		goto a
	}
	o = m.G1
	e = 0
	c = d
	f = e
	g = e
c:
	q = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	G = m.T0[s].(func(*base.Module, i) j)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if y != 1 {
		goto e
	}
	z = 1
	*B(p.Add(a, v(u(l0))+106)) = b(z)
a:
	return 0
f:
	return base.I64_extend_i32_u(k)
b:
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	goto a
d:
	return 0
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8964, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 72, 4)))
	if D == 3 {
		goto b
	}
	k = g ^ base.B2i32(G != 0)
	l = f + 1
	E = *I(p.Add(a, v(u(l0))+128))
	if u(E) <= u(l) {
		goto f
	}
	c = c + 4
	f = l
	g = k
	goto c
	goto b
}
func Fn10141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, t j
	var g, w, h, c, k, x, y, z, A, C, D, E, l, n, o, F i
	var G, d, H, K, L, N, O, e, P, Q i
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = g
	c = w
	k = 0
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 188, 4)))
	q = m.T0[y].(func(*base.Module, i) j)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = q | r
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 192, 4)))
	s = m.T0[C].(func(*base.Module, i) j)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = s | t
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	l = k | E
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o != 0 {
		h = n
		c = o
		k = l
		goto b
	}
	F = l & 1
	*B(p.Add(a, v(u(l0))+105)) = b(F)
	G = *I(p.Add(a, v(u(l0))+164))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 84, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	e = Fn9959(m, l1, L, d, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = e
	if e == 0 {
		goto c
	}
	Q = 1
	*B(p.Add(a, v(u(l0))+103)) = b(Q)
c:
	return base.B2i32(e == 0)
a:
	return 0
}
func Fn10422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, e, h, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = n
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn9646(m, d+4, 468838)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = Fn52206(m, 12, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 9755492
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(l)
c:
	n = Fn28845(m, l1, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return
a:
	return
b:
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
d:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn10629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, k, l, n, o, b, q, r, s, t, f, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, N, O i
	var e, P, d, g j
	_ = y
	h = m.G0
	c = h - 16
	m.G0 = c
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch n {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		d = 0
	}
a:
	Fn27277(m, l, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = i(*B(p.Add(a, v(u(l1))+28)))
	if J != 0 {
		goto g
	}
	g = d
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i) i)(m, l0, g, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.G0 = c + 16
	return N
d:
	E = *I(p.Add(a, v(u(l1))+4))
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, v(u(l1))+8))
	d = base.I64_extend_i32_u(E*100 + F*10000 + G)
	goto a
e:
	P = Fn65689(m, l1, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = P
	goto a
f:
	o = m.G0
	b = o - 48
	m.G0 = b
	q = *I(p.Add(a, v(u(l1))+24))
	if 499999 < u(q) {
		goto i
	}
	r = *I(p.Add(a, v(u(l1))+16))
	s = *I(p.Add(a, v(u(l1))+12))
	t = *I(p.Add(a, v(u(l1))+20))
	e = base.I64_extend_i32_u(r*100 + s*10000 + t)
c:
	m.G0 = b + 48
	d = e
	goto a
i:
	f = *I(p.Add(a, v(u(l1))+20))
	if !(58 < u(f)) {
		w = *I(p.Add(a, v(u(l1))+12))
		x = *I(p.Add(a, v(u(l1))+16))
		e = base.I64_extend_i32_u(w*10000+f+x*100) + 1
		goto c
	}
	base.MemoryCopy(m, b+4, l1, i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	y = Fn65693(m, b+4, 500000000, b+44)
	a = m.M
	z = *I(p.Add(a, v(u(b))+20))
	A = *I(p.Add(a, v(u(b))+16))
	C = *I(p.Add(a, v(u(b))+24))
	e = base.I64_extend_i32_u(z*100 + A*10000 + C)
	goto c
b:
	return 0
g:
	g = 0 - d
	goto h
}
func Fn10740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, n, d, e, o, q, r, s, t, w, x i
	var y, z, c, A i
	var C j
	_ = o
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	C = m.T0[k].(func(*base.Module, i, i, i, i, i, i) j)(m, l3, l1, l2, g, b+8, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if n != 34 {
		goto c
	}
	d = 1
	e = 0
	o = Fn10626(m, l0, d, 1264, d, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 3
b:
	A = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = C
	m.G0 = b + 16
	return c
a:
	return 0
c:
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6244, 4)))
	if t == 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(b))+8))
	x = *I(p.Add(a, v(u(b))+12))
	y = Fn10625(m, l0, l3, l1, l2, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = 3
		goto b
	}
d:
	c = 0
	goto b
}
func Fn10774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, f, w, g, e, h, x, j, y, k, l, z i
	var n, A, C, c, D, E i
	var F d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	F = m.T0[q].(func(*base.Module, i) d)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn52026(m, F, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn28811(m, l1, 30, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f&2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
c:
	if f == 4 {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if x != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	z = base.I32_div_s(y+k, l)
	n = 2
	A = *I(p.Add(a, v(u(l1))+4))
	C = base.I32_div_s(A+k, l)
	c = j
e:
	if u(j+z<<(uint(n)%32)+C<<(uint(n)%32)) <= u(c) {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if D == 0 {
		c = c + 4
		goto e
	}
b:
	return l1
a:
	return 0
f:
	E = 0
	*B(p.Add(a, v(u(l1))+12)) = b(E)
	goto b
}
func Fn10922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, e, k, l, j, n, c, b, o, q, r, s, t, w, x i
	var y, z, A, f, d, C, D, E, F, G, H i
	_ = G
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, v(u(l0))+96))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	j = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, g, h, h+e, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if u(j) < u(e) {
		goto c
	}
	c = e
d:
	b = *I(p.Add(a, v(u(l0))+144))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	if o != 1 {
		f = c
		d = b
		goto b
	}
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1435, 1))))
	if s&128 != 0 {
		f = c
		d = b
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(b))+108))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, b, t, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+144))
	f = y
	d = A
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i, i, i, i) i)(m, d, l1, l2, C, D, f, 128)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return l2
	}
a:
	return 0
c:
	c = j
	goto d
}
func Fn10960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, h, c, k, l, n, o, q, d, e, r, s i
	var f j
	g = 4
	if u(l7) < u(g) {
		h = l7
	} else {
		h = g
	}
	c = Fn10623(m, l0, l1, base.I32_wrap_i64(j(-1)<<(uint(base.I64_extend_i32_u(h<<3))%64))^-1, l2, l3, l4, l5)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = l8
	*I(p.Add(a, u(c))) = 9767332
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 1))))
	if k&16 == 0 {
	} else {
		l = *I(p.Add(a, v(u(c))+100))
		*I(p.Add(a, v(u(c))+100)) = l | 128
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 2
	n = *I(p.Add(a, v(u(c))+96))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 88, 4)))
	q = base.I32_div_u_s(n, o)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = q
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 8))) = f
	*J(p.Add(a, v(u(c))+180)) = f
	*J(p.Add(a, v(u(c))+160)) = f
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(d)
	*I(p.Add(a, v(u(c))+216)) = d
	e = 15060140
	*I(p.Add(a, v(u(c))+212)) = e
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+188)) = e
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = e
	*I(p.Add(a, v(u(c))+156)) = l7
	*I(p.Add(a, u(c))) = 9774432
	r = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = r | 16
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 400, 4)))
	*I(p.Add(a, v(u(l6))+400)) = s + 1
	return c
}
func Fn11628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, d, n, o, q, r, s, t, w, x, y i
	var e, z, A, C, D, E, F, G, H, J, K, L, f, N, O, P i
	var Q, R, S, T, b i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 2 {
		b = c
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if l != 0 {
		goto c
	}
	d = 99278
d:
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 664, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9471(m, d, q)
	a = m.M
	if s != 0 {
		b = c
		goto b
	}
	if l0 != l1 {
		goto e
	}
	return 1
b:
	return b
a:
	return 0
c:
	d = 99290
	goto d
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = Fn13483(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn13483(m, w)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 80, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, e, A, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = c
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+116))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	f = Fn13483(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn13483(m, J)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 80, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, f, O, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = S
	goto b
}
func Fn11862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, g, e, d, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y, z j
	_ = l
	f = m.G0
	c = f - 16
	m.G0 = c
	b = Fn9646(m, c+4, 285975)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 16
	d = Fn52206(m, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823668
	y = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = y
	*I(p.Add(a, v(u(d))+4)) = 0
c:
	l = Fn28845(m, l1, b, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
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
	return
a:
	return
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto f
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn12021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, o, G, H, K, L, N, q, O, r, P, Q, s, t i
	var c, d, e, R, h, w, x, y, S, T, k i
	var f, z, V, A, g, l, W, n, C, X j
	_ = S
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 132, 4)))
	f = m.T0[E].(func(*base.Module, i) j)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if G != 0 {
		k = o
		goto b
	}
	H = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8964, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 72, 4)))
	if N != 3 {
		goto c
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		k = o
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = r
	*B(p.Add(a, v(u(l1))+12)) = b(r)
	*J(p.Add(a, u(l1))) = 1
d:
	k = l1
b:
	return k
a:
	return 0
c:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if P != 1 {
		goto e
	}
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(Q)
	g = f
f:
	if base.B2i32(g == 0) == 0 {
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
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	n = g
	h = e<<2 + R + -4
	w = e
l:
	C = base.I64_div_u_s(n, j(1000000000))
	X = C*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = u(X)
	x = w + -1
	if x != 0 {
		n = C
		h = h + -4
		w = x
		goto l
	}
k:
	if d < c {
		goto m
	}
	y = 0
n:
	S = Fn28811(m, l1, 30, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
e:
	z = 63
	V = j(v(f) >> (uint(z) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(V)
	A = f >> (uint(z) % 64)
	g = f ^ A - A
	goto f
g:
	s = 0
	l = g
o:
	t = s + 1
	W = base.I64_div_u_s(l, j(1000000000))
	if 999999999 < v(l) {
		s = t
		l = W
		goto o
	}
	c = t
	goto h
i:
	e = c
	goto j
m:
	y = 2
	goto n
}
func Fn13071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, c, e i
	var E d
	var F j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch h + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(c)
	return c
b:
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = e
	return e
d:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 132, 4)))
	F = m.T0[y].(func(*base.Module, i) j)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if A != 1 {
		goto f
	}
	base.MemoryFill(m, l1, i(0), i(40))
	goto b
e:
	t = Fn13069(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
c:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	E = m.T0[n].(func(*base.Module, i) d)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if q != 1 {
		goto g
	}
	base.MemoryFill(m, l1, i(0), i(40))
	goto b
a:
	return 0
g:
	r = Fn27283(m, E, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
f:
	C = Fn27284(m, F, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
}
func Fn13242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, n, g, h, d, c, o, k, e, q, r, s, t, l, w, x i
	var y j
	f = 0
	n = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 132, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 4)))
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = 0
	*I(p.Add(a, v(u(c))+140)) = d
	*I(p.Add(a, v(u(c))+136)) = h
	*I(p.Add(a, v(u(c))+132)) = g
	*I(p.Add(a, v(u(c))+128)) = l1
	*B(p.Add(a, v(u(c))+124)) = b(f)
	*I(p.Add(a, v(u(c))+120)) = d
	*I(p.Add(a, v(u(c))+116)) = h
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, u(c))) = 9927408
	if d == f {
		k = f
	} else {
		o = Fn9478(m, d)
		a = m.M
		k = o
	}
	*I(p.Add(a, v(u(c))+60)) = k
	*I(p.Add(a, v(u(c))+56)) = d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = e
	*B(p.Add(a, v(u(c))+152)) = b(e)
	*B(p.Add(a, v(u(c))+124)) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(e)
	*I(p.Add(a, v(u(c))+172)) = e
	*I(p.Add(a, v(u(c))+168)) = l2
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, u(c))) = 9929868
	*I(p.Add(a, v(u(c))+160)) = c + 168
	q = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = q + 1
	Fn13246(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		s = i(m.ExcTag)
		y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
		if t != 1 {
		} else {
			l = 0
			*I(p.Add(a, v(u(c))+36)) = l
			*B(p.Add(a, v(u(c))+40)) = b(l)
			w = *I(p.Add(a, v(u(c))+24))
			Fn9058(m, w)
			a = m.M
			*J(p.Add(a, v(u(c))+24)) = 0
		}
		{
			m.ExcTag = u(s)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		return 0
	}
	x = 0
	*B(p.Add(a, v(u(c))+103)) = b(x)
	return c
}
func Fn13317(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, h, a, d, k, l, n, o, q, r, s, e, t, w, f, x i
	var y j
	g = 0
	h = m.G0
	a = h - 112
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(g)
	d = 80
	*I(p.Add(c, v(u(a))+24)) = d
	*I(p.Add(c, v(u(a))+16)) = d
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(c, v(u(a))+20)) = k
	*I(p.Add(c, v(u(a))+12)) = a + 32
	l = m.G1
	n = *I(p.Add(c, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	o = Fn13318(m, l0, n, a+12)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		s = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))))
		if s != 1 {
		} else {
			e = 0
			*I(p.Add(c, v(u(a))+24)) = e
			*B(p.Add(c, v(u(a))+28)) = b(e)
			t = *I(p.Add(c, v(u(a))+12))
			Fn9058(m, t)
			c = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		return 0
	}
	w = i(*B(p.Add(c, v(u(a))+28)))
	if w != 1 {
	} else {
		f = 0
		*I(p.Add(c, v(u(a))+24)) = f
		*B(p.Add(c, v(u(a))+28)) = b(f)
		x = *I(p.Add(c, v(u(a))+12))
		Fn9058(m, x)
		c = m.M
	}
	m.G0 = a + 112
	return o
}
func Fn13325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, k, l, n, o, q, r, s, t, w, e, x, y i
	var z, A, C, f, D, E, F, G, H, J, d i
	_ = x
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	if j == l {
		d = l0
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 21 {
		d = l0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 364, 4)))
	t = *I(p.Add(a, v(u(l1))+40))
	w = *I(p.Add(a, v(u(l1))+36))
	e = (t - w) << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(s+e)), 0, 4))) = l0
	x = Fn9897(m, l1+32, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+12))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 109, 1))) = b(A)
	C = *I(p.Add(a, v(u(l1))+364))
	f = Fn9798(m, 164)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	E = *I(p.Add(a, v(u(l0))+132))
	F = *I(p.Add(a, v(u(l0))+136))
	G = *I(p.Add(a, v(u(l0))+140))
	H = Fn13049(m, f, l1+256, C+e, E, F, G, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = H
	goto b
}
func Fn13405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, y, g, k, l, z, c, A, h, n, o, q, r, s, C, D i
	var E, F, G, H, K, e i
	var f, t, L, w, x j
	d = 0
	y = m.G0
	g = y - 48
	m.G0 = g
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if (k|l)&1 == d {
		goto e
	}
	z = i(*B(p.Add(a, v(u(l0))+106)))
	if z&1 != 0 {
		e = d
		goto a
	}
e:
	if l&1 != 0 {
		goto c
	}
	if k&1 == 0 {
		goto f
	}
	c = g + 8
	A = i(*B(p.Add(a, v(u(l0))+98)))
	f = *J(p.Add(a, v(u(l0))+168))
	switch A + -7 {
	case 0, 5:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
	base.MemoryFill(m, c, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = -1
b:
	o = i(*B(p.Add(a, v(u(l0))+104)))
	q = 6
	if u(o) < u(q) {
		goto j
	}
	r = q
k:
	s = Fn27294(m, g+8, l0+144, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	if s != 0 {
		e = d
		goto a
	}
	D = 1
	*B(p.Add(a, v(u(l0))+176)) = b(D)
c:
	e = l0 + 144
a:
	m.G0 = g + 48
	return e
f:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 672, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G == 0 {
		e = d
		goto a
	}
	K = i(*B(p.Add(a, v(u(l0))+106)))
	if K&1 != 0 {
		e = d
		goto a
	}
	goto c
g:
	Fn65700(m, c, f)
	a = m.M
	goto b
h:
	Fn65700(m, c, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 2
	*I(p.Add(a, v(u(c))+8)) = 0
	*J(p.Add(a, u(c))) = 0
	t = 63
	L = j(v(f) >> (uint(t) % 64))
	*B(p.Add(a, v(u(c))+28)) = b(L)
	w = f >> (uint(t) % 64)
	x = f ^ w - w
	*I(p.Add(a, v(u(c))+24)) = base.I32_wrap_i64(x) & 16777215
	h = base.I32_wrap_i64(j(v(x) >> 24))
	n = 63
	*I(p.Add(a, v(u(c))+20)) = h & n
	*I(p.Add(a, v(u(c))+16)) = i(u(h)>>6) & n
	*I(p.Add(a, v(u(c))+12)) = i(u(h)>>12) & 1023
	goto b
j:
	r = o
	goto k
d:
	return 0
}
func Fn13902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, o, q, g, h, r, s, t, c, k, w, x, y, f i
	var l, n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = 32
	n = base.I64_extend_i32_u(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(e)<<(uint(l)%64) | n
	b = *I(p.Add(a, v(u(d))+4))
	*J(p.Add(a, u(l0))) = base.I64_extend_i32_u(b)<<(uint(l)%64) | n
	if b == e {
		goto b
	}
	o = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	g = 2
	h = o + q<<(uint(g)%32)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(b)>>6)&67108860)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b&255<<(uint(g)%32))), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 109, 1))))
	if t != 1 {
		f = b
		goto a
	}
	c = b + 1
c:
	if e == c {
		goto d
	}
	k = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(c)>>6)&67108860)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c&255<<2)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 109, 1))))
	if y != k {
		goto e
	}
	c = c + k
	goto c
b:
	return
a:
	*I(p.Add(a, v(u(l0))+4)) = f
	goto b
e:
	f = c + 0
	goto a
d:
	f = e
	goto a
}
func Fn13918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, o, q, g, h, r, s, t, c, k, w, x, y, f i
	var l, n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = 32
	n = base.I64_extend_i32_u(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(e)<<(uint(l)%64) | n
	b = *I(p.Add(a, v(u(d))+4))
	*J(p.Add(a, u(l0))) = base.I64_extend_i32_u(b)<<(uint(l)%64) | n
	if b == e {
		goto b
	}
	o = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	g = 2
	h = o + q<<(uint(g)%32)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(b)>>6)&67108860)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b&255<<(uint(g)%32))), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 109, 1))))
	if t != 1 {
		f = b
		goto a
	}
	c = b + 1
c:
	if e == c {
		goto d
	}
	k = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(c)>>6)&67108860)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c&255<<2)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 109, 1))))
	if y != k {
		goto e
	}
	c = c + k
	goto c
b:
	return
a:
	*I(p.Add(a, v(u(l0))+4)) = f
	goto b
e:
	f = c + 0
	goto a
d:
	f = e
	goto a
}
func Fn14349(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, g, r, s, t, w, c, h, j, k, x, d, l, e, n, y i
	var z, A, C, f, o, D, E, F, G i
	_, _, _ = s, A, F
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 1))))
	if q != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(l0))+508)) = g
	*B(p.Add(a, v(u(l0))+512)) = b(g)
	r = *I(p.Add(a, v(u(l0))+496))
	Fn9058(m, r)
	a = m.M
	*J(p.Add(a, v(u(l0))+496)) = 0
b:
	s = Fn13942(m, l0+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+132))
	if w == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+132)) = 0
c:
	c = l0 + 84
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == 0 {
		goto d
	}
	j = 0
	*I(p.Add(a, u(c))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = j
	k = 18399584
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(c))+4)) = k
	x = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = x
	d = h
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, d)
	a = m.M
	if l != 0 {
		d = l
		goto e
	}
d:
	e = *I(p.Add(a, v(u(l0))+80))
	n = 0
	*I(p.Add(a, v(u(l0))+80)) = n
	if e == n {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	f = *I(p.Add(a, v(u(l0))+76))
	o = 0
	*I(p.Add(a, v(u(l0))+76)) = o
	if f == o {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	return l0
a:
	return 0
}
func Fn14724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, e, n, o, f, q, g, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, L, h, c, d, j, N i
	k = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12)))
	l = *I(p.Add(a, base.MemoryEA32(m, u(k), 176, 180)))
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 464, 465))) = b(base.B2i32(l != 0))
	e = 2
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA32(m, u(n), 200, 204)))
	f = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		c = f
		d = e
		goto b
	}
	g = 1
	r = i(*B(p.Add(a, v(u(l0))+464)))
	if r != g {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+276))
	w = Fn28181(m, l1, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, v(u(l0))+464)) = b(y)
	if w != 0 {
		c = g
		d = e
		goto b
	}
d:
	z = i(*B(p.Add(a, v(u(l0))+177)))
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA32(m, u(l0), 468, 472)))
	if A == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA32(m, u(C), 56, 60)))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA32(m, u(E), 248, 252)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+468))
	J = *I(p.Add(a, v(u(l0))+36))
	K = Fn28417(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = 120
		d = e
		goto b
	}
c:
	h = 0
	c = h
	d = h
b:
	j = *I(p.Add(a, v(u(l0))+8))
	N = 0
	*B(p.Add(a, base.MemoryEA32(m, u(j), 1690, 1691))) = b(N)
	*B(p.Add(a, v(u(j))+1689)) = b(d)
	return c
a:
	return 0
}
func Fn14996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, e, q, r, s, f, g, c, h, t, w, j, x, y, k i
	var l, z, d, b i
	if i(1)<<(uint(l1)%32)&1792 == 0 {
		goto c
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 2))))
	if n&63743 != 0 {
		goto d
	}
	return 0
a:
	return b
b:
	b = 1
	goto a
c:
	h = 0
	if l1 != 4 {
		b = h
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))))
	if t&128 == 0 {
		b = h
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 4)))
	j = w + 1
	*I(p.Add(a, v(u(l0))+516)) = j
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14844852, 4)))
	l = base.B2i32(u(k) <= u(j))
	z = *I(p.Add(a, v(u(l0))+512))
	if u(z) < u(k) {
		goto e
	}
	d = l | 2
f:
	if y == d {
		b = x
		goto a
	}
	*I(p.Add(a, v(u(l0))+520)) = d
	goto b
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	e = o + 1
	*I(p.Add(a, v(u(l0))+512)) = e
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	s = *I(p.Add(a, v(u(l0))+516))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14844852, 4)))
	g = base.B2i32(u(f) <= u(s))
	if u(e) < u(f) {
		goto g
	}
	c = g | 2
h:
	if r == c {
		b = q
		goto a
	}
	*I(p.Add(a, v(u(l0))+520)) = c
	goto b
g:
	c = g
	goto h
e:
	d = l
	goto f
}
func Fn15007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, h, k, g, l, n, c, o, q, D, E, e, r, s i
	var F, G, d, t, w, K, x, L, N, O, y, P, f, z, A i
	var Q j
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2 + 20
	h = b + 8
	k = b + 4
	g = Fn15050(m, C, k)
	a = m.M
	if g != 0 {
		goto c
	}
	e = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = e
	*I(p.Add(a, u(h))) = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if r == s {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	G = *I(p.Add(a, u(l2)))
	d = r
	t = 0
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 536, 4)))
	L = *I(p.Add(a, v(u(w))+20))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+L<<1)), 0, 2))))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+G<<1)), 0, 2))))
	if (N^-1)&O != 0 {
		f = t
		goto e
	}
	y = d + 12
	P = *I(p.Add(a, v(u(d))+12))
	if P == F {
		A = y
		goto f
	}
	f = y
e:
	z = *I(p.Add(a, u(d)))
	if z != s {
		d = z
		t = f
		goto d
	}
	if f == 0 {
		goto b
	}
	A = f
f:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = Q
g:
	m.G0 = b + 16
	return
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = g
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if c == 0 {
		e = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if q != D {
		e = c
		goto a
	}
	E = Fn9463(m, o+6, l+6, q)
	a = m.M
	if E == 0 {
		n = c
		goto h
	}
	e = c
	goto a
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 3
	goto g
}
func Fn15193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, c, C, D, E, F, G, o, q, l, n, H, K, L, N i
	var f, r, d, O, g, P, s, Q, R, S, T, h, t, U, w, x i
	var V, W, y, X, e, z, k i
	var Y j
	A = m.G0
	b = A - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l1 == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 840, 4)))
	D = *I(p.Add(a, v(u(c))+836))
	if C == D {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	E = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = E
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = Y
	F = Fn15650(m, c, b, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	k = base.B2i32(F == 0)
c:
	m.G0 = b + 16
	return k
e:
	o = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if q == 0 {
		k = o
		goto c
	}
	l = q
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	K = Fn9471(m, H, c+100)
	a = m.M
	if K != 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(n))+24))
	N = Fn9471(m, L, l1)
	a = m.M
	if N != 0 {
		goto d
	}
	f = n + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	O = m.G0
	g = O - 16
	m.G0 = g
	if d == 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if P == 0 {
		goto b
	}
	s = Fn15750(m, d, g+12)
	a = m.M
	if s == 0 {
		goto b
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(f))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	T = *I(p.Add(a, v(u(f))+8))
	e = base.B2i32(R&S == T)
a:
	m.G0 = g + 16
	if e == 0 {
		goto d
	}
	k = 0
	goto c
f:
	return 0
h:
	k = o
	goto c
d:
	z = *I(p.Add(a, u(l)))
	if z != 0 {
		l = z
		goto g
	}
	goto h
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if h == 0 {
		e = 1
		goto a
	}
	if r == 0 {
		goto i
	}
	t = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	w = Fn15753(m, U, r, h)
	a = m.M
	x = base.B2i32(w == t)
	if w == t {
		e = x
		goto a
	}
	if d == 0 {
		e = x
		goto a
	}
j:
	V = Fn9478(m, d)
	a = m.M
	W = Fn9478(m, h)
	a = m.M
	y = 0
	X = Fn52146(m, d, V, h, W, y, 92, 95, 37)
	a = m.M
	e = base.B2i32(X == y)
	goto a
i:
	if d != 0 {
		goto j
	}
	e = 0
	goto a
}
func Fn15420(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, h, k, l, n, c, g, o, q, r, s, t, w, x i
	var y i
	var z, A j
	_, _ = r, x
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = 0
	e = 9687496
	*I(p.Add(a, v(u(l0))+56)) = e
	f = *I(p.Add(a, base.MemoryEA(m, 4, 9687504, 4)))
	*I(p.Add(a, u(l0))) = f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 8, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = k
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 4)))
	c = l0 + n
	g = l0 + 4
	Fn8070(m, c, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(q)
	*J(p.Add(a, v(u(c))+72)) = -4294967296
	*I(p.Add(a, v(u(l0))+56)) = e
	*I(p.Add(a, u(l0))) = 9687476
	r = Fn15198(m, g, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return l0
a:
	w = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	x = Fn8075(m, l0+56)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
c:
	return 0
b:
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn15648(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, j, k, l, n, o, q, c, r, s, e, f, t i
	var w i
	_, _ = j, t
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if d == 0 {
		goto c
	}
	h = 0
	j = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(l0))+848)) = h
c:
	k = *I(p.Add(a, v(u(l0))+840))
	l = *I(p.Add(a, v(u(l0))+836))
	if k == l {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0 + 100
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 564
	n = *I(p.Add(a, v(u(l0))+196))
	*I(p.Add(a, v(u(b))+4)) = n
	o = *I(p.Add(a, v(u(l0))+820))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17821820, 4)))
	c = Fn15880(m, q, l0, b, l0+836)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+848)) = c
	if c == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, v(u(l0))+824)) = s
	e = l0 + 860
	f = c + 116
	if e == f {
		goto a
	}
	t = Fn15676(m, e, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
d:
	*I(p.Add(a, v(u(l0))+824)) = 0
	goto a
}
func Fn15690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, y, d, h, z, b, A, o, e, B, k, f, l, C, q, D i
	var E, r, F, s, G, H, t, c, w, J, x, K, n i
	var L j
	g = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == g {
		n = g
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if z == 0 {
		n = g
		goto b
	}
	b = Fn15671(m, d+12, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	k = l2 & 233258047 & B
	if k == 0 {
		goto f
	}
	f = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == 0 {
		c = f
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if C == 0 {
		c = f
		goto a
	}
	q = Fn15680(m, l, e+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	if q == 0 {
		c = f
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if H&k != k {
		c = f
		goto a
	}
f:
	t = *I(p.Add(a, u(e)))
	if t != 0 {
		e = t
		goto e
	}
d:
	c = 0
a:
	w = 0
	J = *I(p.Add(a, v(u(b))+8))
	Fn15730(m, b, J)
	a = m.M
	x = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = w
	if x == w {
		goto h
	}
	K = *I(p.Add(a, v(u(b))+4))
	Fn9018(m, x, K<<2)
	a = m.M
h:
	n = c
b:
	m.G0 = d + 32
	return n
c:
	return 0
g:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn15730(m, b, F)
	a = m.M
	s = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = r
	if s == r {
		goto i
	}
	G = *I(p.Add(a, v(u(b))+4))
	Fn9018(m, s, G<<2)
	a = m.M
i:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto c
}
func Fn15765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, t, g, h, d, w, o, j, q, k, x, r, l, s i
	var n, y, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if e == f {
		goto c
	}
	c = 0
	if e == c {
		b = c
		goto a
	}
	if f == 0 {
		b = c
		goto a
	}
	t = Fn9471(m, e, f)
	a = m.M
	if t != 0 {
		b = c
		goto a
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	if g == h {
		goto d
	}
	d = 0
	if g == d {
		b = d
		goto a
	}
	if h == 0 {
		b = d
		goto a
	}
	w = Fn9471(m, g, h)
	a = m.M
	if w != 0 {
		b = d
		goto a
	}
d:
	o = *I(p.Add(a, u(l0)))
	if o != 0 {
		goto e
	}
	j = 9359917
f:
	q = *I(p.Add(a, u(l1)))
	if q != 0 {
		goto g
	}
	k = 9359917
h:
	if j == k {
		goto b
	}
	x = Fn9471(m, j, k)
	a = m.M
	if x == 0 {
		goto b
	}
	return 0
a:
	return b
b:
	r = *I(p.Add(a, v(u(l0))+32))
	if r != 0 {
		goto i
	}
	l = 9359917
j:
	s = *I(p.Add(a, v(u(l1))+32))
	if s != 0 {
		goto k
	}
	n = 9359917
l:
	if l != n {
		goto m
	}
	return 1
e:
	j = o
	goto f
g:
	k = q
	goto h
m:
	y = Fn9471(m, l, n)
	a = m.M
	b = base.B2i32(y == 0)
	goto a
i:
	l = r
	goto j
k:
	n = s
	goto l
}
func Fn15768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, h, d, j, l, n, o, q, r, s, t, e, w, x, y, z i
	var A, B, C, D, f, E, F, G, H, J, K, L, N, g, O, P i
	var Q, R, S, T, U, b i
	c = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, d, j, l, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+48))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = *I(p.Add(a, k[1]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, e, w, x, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = c
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	G = *I(p.Add(a, k[1]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, f, E, F, G)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		b = c
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+48))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Q = *I(p.Add(a, k[1]))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, g, O, P, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = base.B2i32(T != 0)
b:
	return b
a:
	return 0
}
func Fn16347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>4) {
		goto a
	}
	if 268435456 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn15103(m, c+12, l1, (r-h)>>4, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+15)&-16
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn15105(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn16436(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn14592(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn14594(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn16469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var e, l, c, f, g, n, h, o, q, r, d, k, s, t, w, x i
	var y i
	var z j
	_ = w
	e = l5
	l = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l4
	*I(p.Add(a, v(u(l0))+4)) = l1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = l7
	*I(p.Add(a, v(u(l0))+32)) = l6
	*I(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, u(l0))) = 9976404
	if e == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4)))
	if 7 < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(c))+36)) = 0
	g = 8
	*I(p.Add(a, v(u(c))+280)) = g
	h = g
c:
	o = Fn13441(m, l1+4, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4))) = o
a:
	return l0
b:
	n = *I(p.Add(a, v(u(c))+36))
	if n != 0 {
		goto a
	}
	h = f
	goto c
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	*I(p.Add(a, v(u(l0))+12)) = k
	if d == k {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
f:
	return 0
}
func Fn16476(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, t, k, w, d, l, x, f, e, y, z, b, A, C, D i
	var E, n, F, G, H, K, L, c, o, N, q, O, r, P, g i
	var Q, R j
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	k = m.T0[t].(func(*base.Module, i) i)(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		g = k
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l == x {
		q = d
		goto f
	}
	f = l
	e = d
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if Q&R == 0 {
		c = e
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1695, 1))))
	if C != 0 {
		c = e
		goto b
	}
	D = i(*B(p.Add(a, v(u(b))+1688)))
	if D != 1 {
		goto h
	}
	E = i(*B(p.Add(a, v(u(b))+1690)))
	if E != 0 {
		c = e
		goto b
	}
h:
	n = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, v(u(b))+56))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 248, 4)))
	m.T0[H].(func(*base.Module, i, i))(m, n, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+12))
	c = L
b:
	o = f + 12
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if o != N {
		f = o
		e = c
		goto g
	}
	q = c
f:
	O = *I(p.Add(a, v(u(l0))+4))
	r = Fn25289(m, O, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	switch r + 1 {
	case 0:
		g = 1
	case 1:
		goto d
	default:
		goto e
	}
c:
	return g
d:
	g = r
	goto c
a:
	return 0
	goto d
}
func Fn16575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, f, g, w, x, c, y, k, d, l, h, z, e, n i
	var o, A, q, B i
	var C, D, r j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(s) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = *I(p.Add(a, v(u(b))+4))
	g = l1 << 4
	if u(t-f) < u(g) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = f + g
	c = f
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	w = Fn52150(m, b, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto c
	}
	return 0
d:
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto e
	}
	k = 0
	d = k
	l = k
f:
	h = c + d
	z = *I(p.Add(a, v(u(l0))+4))
	e = z + d
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = C
	n = 8
	o = e + n
	D = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+n)), 0, 8))) = D
	r = 0
	*J(p.Add(a, u(o))) = r
	*J(p.Add(a, u(e))) = r
	A = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = A
	q = l + 1
	B = *I(p.Add(a, v(u(l0))+8))
	if u(q) < u(B) {
		d = d + 16
		l = q
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn16876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, f, w, g, e, h, x, j, y, k, l, z i
	var n, A, C, c, D, E i
	var F d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	F = m.T0[q].(func(*base.Module, i) d)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn52026(m, F, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn28811(m, l1, 30, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f&2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
c:
	if f == 4 {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if x != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	z = base.I32_div_s(y+k, l)
	n = 2
	A = *I(p.Add(a, v(u(l1))+4))
	C = base.I32_div_s(A+k, l)
	c = j
e:
	if u(j+z<<(uint(n)%32)+C<<(uint(n)%32)) <= u(c) {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if D == 0 {
		c = c + 4
		goto e
	}
b:
	return l1
a:
	return 0
f:
	E = 0
	*B(p.Add(a, v(u(l1))+12)) = b(E)
	goto b
}
func Fn16878(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, c d
	var e, g, h, s, t, w, x i
	var k, y, z, l, A, n, C, o, q, r, D j
	f = d(0)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if g == 0 {
		c = f
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 300, 4)))
	if h == 0 {
		c = f
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 525, 1))))
	if s != 1 {
		c = f
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 304, 8)))
	if k == y {
		goto b
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	q = z
c:
	r = -1
	D = *J(p.Add(a, v(u(e))+240))
	c = base.F64_div(base.F64_convert_i64_u(q+r), base.F64_convert_i64_s(D+r))
a:
	return c
b:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 1))))
	if t != 0 {
		goto d
	}
	n = l + 1
e:
	*J(p.Add(a, v(u(l0))+224)) = n
	C = *J(p.Add(a, v(u(e))+248))
	if k != C {
		goto f
	}
	x = 1
	*B(p.Add(a, v(u(l0))+232)) = b(x)
f:
	o = *J(p.Add(a, v(u(l0))+216))
	if o == 1 {
		c = f
		goto a
	}
	q = o
	goto c
d:
	w = 0
	*B(p.Add(a, v(u(l0))+232)) = b(w)
	A = *J(p.Add(a, v(u(l0))+216))
	*J(p.Add(a, v(u(l0))+216)) = A + l
	n = 1
	goto e
}
func Fn16881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, f, w, g, e, h, x, j, y, k, l, z i
	var n, A, C, c, D, E i
	var F d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	F = m.T0[q].(func(*base.Module, i) d)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn52026(m, F, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn28811(m, l1, 30, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f&2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
c:
	if f == 4 {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if x != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	z = base.I32_div_s(y+k, l)
	n = 2
	A = *I(p.Add(a, v(u(l1))+4))
	C = base.I32_div_s(A+k, l)
	c = j
e:
	if u(j+z<<(uint(n)%32)+C<<(uint(n)%32)) <= u(c) {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if D == 0 {
		c = c + 4
		goto e
	}
b:
	return l1
a:
	return 0
f:
	E = 0
	*B(p.Add(a, v(u(l1))+12)) = b(E)
	goto b
}
func Fn16923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, k, l, g, n, o, q, r, c, s, t, w, x, y, z i
	var A, C, D, h, E, F, G, H, d, J, K, L, N, O, P, Q i
	var R, e i
	_, _ = z, P
	f = 1
	j = Fn16857(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		e = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn13322(m, g, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = c
	if c == 0 {
		e = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 664, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, c, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+128))
	if C != 3 {
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 84, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = Fn13322(m, h, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = d
	if d == 0 {
		e = f
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 664, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, d, L)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	R = 1
	*B(p.Add(a, v(u(l0))+103)) = b(R)
	e = 0
b:
	return e
a:
	return 0
}
func Fn17007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, e, h, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = n
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn9646(m, d+4, 96754)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = Fn52206(m, 12, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 9755492
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 170, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(l)
c:
	n = Fn28845(m, l1, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return
a:
	return
b:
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
d:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn17259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn17260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn17709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, d, l, n, c, o, q, r, s, e, t, w, f, x, y i
	var z, A, B, C, D i
	var E, F, g, G j
	_, _, _ = q, A, C
	k = m.G0
	b = k - 48
	m.G0 = b
	d = Fn17912(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = n
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = E
	c = l0 + 168
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = Fn17913(m, c, b+32, l1, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn17914(m, l0, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = Fn17915(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	w = *I(p.Add(a, u(e)))
	f = b + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = g
	*I(p.Add(a, u(f))) = w
	*J(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, v(u(b))+8)) = F
	x = 1029
	*H(p.Add(a, v(u(b))+30)) = h(x)
	Fn17916(m, l0, b+8, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	C = Fn17561(m, b+8)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
b:
	z = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn17561(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn18136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, j, q, r, f, s, k, t, d, w, l, x, y, g, z i
	var e, A, n, C, D, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	j = *I(p.Add(a, v(u(c))+12))
	if 0 < o-j {
		f = j
		goto b
	}
	Fn17613(m, c, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+12))
	f = r
b:
	*I(p.Add(a, v(u(c))+12)) = f + 1
	s = 37
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(s)
	k = l1 & 255
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>4))), 10041776, 1))))
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	l = *I(p.Add(a, v(u(d))+12))
	if 0 < w-l {
		g = l
		goto c
	}
	Fn17613(m, d, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(d))+12))
	g = y
c:
	*I(p.Add(a, v(u(d))+12)) = g + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(t)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k&15)), 10041776, 1))))
	e = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	n = *I(p.Add(a, v(u(e))+12))
	if 0 < A-n {
		h = n
		goto d
	}
	Fn17613(m, e, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(e))+12))
	h = D
d:
	*I(p.Add(a, v(u(e))+12)) = h + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(z)
	return
a:
	return
}
func Fn18152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, e, n, o, f, g, q, r, s, h, t, w, x, y, k i
	var z, d i
	var A j
	l = m.G0
	c = l - 32
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l3
	e = 0
	Fn52178(m, 3238, e, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(o)
	d = e
b:
	m.G0 = c + 32
	return d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) <= u(l3+-1) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l3
	g = 0
	Fn52178(m, 3238, g, c+16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(r)
		d = g
		goto b
	}
a:
	return 0
d:
	s = *I(p.Add(a, u(l0)))
	h = Fn9782(m, c+20, s, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(l1))) = A
	k = 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4))) = z
	d = 1
	goto b
}
func Fn18731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, d, A, C, o, k, q, l, f, c, g, r, D, s, E, t i
	var w, j, h, e, x, F, G, y, H, K, L, N, n, O, P, Q i
	var R i
	z = m.G0
	d = z - 16
	m.G0 = d
	Fn18763(m, d+4, l1, l2, l3)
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
func Fn18934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, g, h, w, x, c, y, k, d, l, e, z, f, n i
	var o, q, r, A i
	var B, C, D, E j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(s) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, v(u(b))+4))
	h = l1 << 5
	if u(t-g) < u(h) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = g + h
	c = g
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	w = Fn52150(m, b, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto c
	}
	return 0
d:
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto e
	}
	k = 0
	d = k
	l = k
f:
	e = c + d
	z = *I(p.Add(a, v(u(l0))+4))
	f = z + d
	B = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = B
	n = 24
	C = *J(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 8))) = C
	o = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 8))) = D
	q = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 8))) = E
	r = l + 1
	A = *I(p.Add(a, v(u(l0))+8))
	if u(r) < u(A) {
		d = d + 32
		l = r
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn18964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, g, h, w, x, c, y, k, d, l, e, z, f, n i
	var o, q, r, A i
	var B, C, D, E j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(s) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, v(u(b))+4))
	h = l1 << 5
	if u(t-g) < u(h) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = g + h
	c = g
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	w = Fn52150(m, b, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto c
	}
	return 0
d:
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto e
	}
	k = 0
	d = k
	l = k
f:
	e = c + d
	z = *I(p.Add(a, v(u(l0))+4))
	f = z + d
	B = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = B
	n = 24
	C = *J(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 8))) = C
	o = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 8))) = D
	q = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 8))) = E
	r = l + 1
	A = *I(p.Add(a, v(u(l0))+8))
	if u(r) < u(A) {
		d = d + 32
		l = r
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn18978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, g, h, w, x, c, y, k, d, l, e, z, f, n i
	var o, q, r, A i
	var B, C, D, E j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(s) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, v(u(b))+4))
	h = l1 << 5
	if u(t-g) < u(h) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = g + h
	c = g
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	w = Fn52150(m, b, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto c
	}
	return 0
d:
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto e
	}
	k = 0
	d = k
	l = k
f:
	e = c + d
	z = *I(p.Add(a, v(u(l0))+4))
	f = z + d
	B = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = B
	n = 24
	C = *J(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 8))) = C
	o = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 8))) = D
	q = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 8))) = E
	r = l + 1
	A = *I(p.Add(a, v(u(l0))+8))
	if u(r) < u(A) {
		d = d + 32
		l = r
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn19057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn19161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn19567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, o, q, h, r, s, e, t, d, w, f, g i
	var k j
	l = m.G0
	c = l - 32
	m.G0 = c
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if (n-o)&1 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
	h = 0
	Fn52178(m, 1582, h, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = h
c:
	m.G0 = c + 32
	return g
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 960, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if e == 0 {
		g = e
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	d = Fn17305(m, e, l1, c+8, c+28)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(f)
		*I(p.Add(a, v(u(d))+952)) = f
		*I(p.Add(a, v(u(d))+948)) = 15060140
		*J(p.Add(a, v(u(d))+940)) = 0
		*I(p.Add(a, u(d))) = 10023504
		*B(p.Add(a, v(u(d))+132)) = b(f)
		g = e
		goto c
	}
b:
	return 0
}
func Fn19636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, d, l, e j
	var t, n, f, w, x, g, y, o, k, c, q, z, A i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	t = 12
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = f
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	w = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(w)
	x = 256
	*H(p.Add(a, v(u(l0))+96)) = h(x)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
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
	k = 1
	*I(p.Add(a, v(u(l0))+136)) = k
	*B(p.Add(a, v(u(l0))+132)) = b(k)
	*I(p.Add(a, v(u(l0))+128)) = k
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = l3
	*B(p.Add(a, v(u(l0))+196)) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = c
	q = 15060140
	*I(p.Add(a, v(u(l0))+188)) = q
	*J(p.Add(a, v(u(l0))+180)) = e
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = q
	*J(p.Add(a, v(u(l0))+160)) = e
	*I(p.Add(a, u(l0))) = 10061672
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = e
	z = base.B2i32(u(l3) < 5) & i(base.Ui32(i(23))>>(uint(l3)%32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 1))) = b(z)
	A = base.B2i32(u(l3) < 6) & i(base.Ui32(i(43))>>(uint(l3&63)%32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 205, 1))) = b(A)
	return l0
}
func Fn20132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, d, w, l, x, n, y, z, A, C, o, D, E, e, F, c i
	var q, h, G, r, f i
	var g, H, s j
	t = m.G0
	d = t - 48
	m.G0 = d
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if w != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+v(k[2])))
	if l == 512 {
		goto a
	}
	if l == 1024 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = x
	n = 0
	Fn52178(m, 3566, n, d+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	f = n
b:
	m.G0 = d + 48
	return f
a:
	if l3 == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	A = *I(p.Add(a, v(u(l3))+24))
	if z == A {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		f = o
		goto b
	}
c:
	return 0
d:
	E = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if e == 0 {
		f = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = g
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	h = 0
	*I(p.Add(a, v(u(c))+128)) = h
	*I(p.Add(a, v(u(c))+112)) = h
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	s = H * 21
	if base.I32_wrap_i64(j(v(s)>>32)) != 0 {
		goto e
	}
	r = base.I32_wrap_i64(s)
f:
	*I(p.Add(a, v(u(c))+80)) = r
	*I(p.Add(a, u(c))) = 9910760
	f = e
	goto b
e:
	r = -1
	goto f
}
func Fn20240(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, j, e, k, c, l, n, f, o i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		h = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	*I(p.Add(a, u(l0))) = 10183180
	j = i(*B(p.Add(a, v(u(l0))+196)))
	if j != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		k = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	c = *I(p.Add(a, v(u(l0))+160))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+164)) = c
		l = *I(p.Add(a, v(u(l0))+168))
		Fn9018(m, c, l-c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9948048
	n = i(*B(p.Add(a, v(u(l0))+40)))
	if n != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		o = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn20243(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, j, e, k, c, l, n, f, o i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		h = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	*I(p.Add(a, u(l0))) = 10183180
	j = i(*B(p.Add(a, v(u(l0))+196)))
	if j != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		k = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	c = *I(p.Add(a, v(u(l0))+160))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+164)) = c
		l = *I(p.Add(a, v(u(l0))+168))
		Fn9018(m, c, l-c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9948048
	n = i(*B(p.Add(a, v(u(l0))+40)))
	if n != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		o = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn20296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, x, k, l, f, y, n, z, g, A, o, C, q, D, e, r i
	var s, E, F, G i
	var d, t, w j
	c = Fn9798(m, 184)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		l = *I(p.Add(a, u(l1)))
		f = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
		y = 12
		*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
		n = 15060140
		*I(p.Add(a, v(u(c))+44)) = n
		*B(p.Add(a, v(u(c))+40)) = b(f)
		*I(p.Add(a, v(u(c))+36)) = f
		*I(p.Add(a, v(u(c))+32)) = n
		*I(p.Add(a, v(u(c))+28)) = f
		*J(p.Add(a, v(u(c))+20)) = d
		*I(p.Add(a, u(c))) = 9948048
		z = 243
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(z)
		*H(p.Add(a, v(u(c))+96)) = h(f)
		*J(p.Add(a, v(u(c))+88)) = 4294967295
		*J(p.Add(a, v(u(c))+80)) = d
		g = 1
		*B(p.Add(a, v(u(c))+76)) = b(g)
		*J(p.Add(a, v(u(c))+68)) = d
		*B(p.Add(a, v(u(c))+64)) = b(g)
		*J(p.Add(a, v(u(c))+56)) = d
		A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
		if A&4096 != 0 {
			o = g
		} else {
			o = 3
		}
		*I(p.Add(a, v(u(c))+52)) = o
		t = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = t
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = t
		C = m.G1
		q = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
		*I(p.Add(a, v(u(c))+20)) = D
		*I(p.Add(a, v(u(q))+8)) = c
		w = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = w
		e = 0
		*B(p.Add(a, v(u(c))+111)) = b(e)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = w
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 111, 1))))
		*B(p.Add(a, v(u(c))+111)) = b(r)
		s = 1
		*I(p.Add(a, v(u(c))+136)) = s
		*B(p.Add(a, v(u(c))+132)) = b(s)
		*I(p.Add(a, v(u(c))+128)) = 2
		*I(p.Add(a, v(u(c))+112)) = e
		*I(p.Add(a, v(u(c))+124)) = k
		*I(p.Add(a, v(u(c))+120)) = l
		*I(p.Add(a, u(c))) = 10053140
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(e)
		*I(p.Add(a, v(u(c))+172)) = e
		*I(p.Add(a, v(u(c))+164)) = e
		*I(p.Add(a, v(u(c))+160)) = 9359917
		*I(p.Add(a, v(u(c))+116)) = c + 120
		E = *I(p.Add(a, v(u(c))+44))
		*I(p.Add(a, v(u(c))+168)) = E
		F = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
		G = r | F
		*B(p.Add(a, v(u(c))+111)) = b(G)
	}
	return c
}
func Fn20551(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, l, e, n, o, q, r, s, t, w i
	var x j
	_, _, _ = l, q, w
	f = m.G0
	b = f - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 256
	*I(p.Add(a, v(u(b))+20)) = 509096
	c = l0 + 6856
	*I(p.Add(a, v(u(b))+16)) = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[3]))), 0, 1))))
	if g&15 != 0 {
		goto b
	}
	d = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if h == d {
		goto a
	}
b:
	l = Fn9547(m, c, 0)
	a = m.M
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 4)))
	*I(p.Add(a, v(u(l0))+v(k[4]))) = e + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	Fn20552(m, b+8, l0+1984, b+28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	s = i(*B(p.Add(a, v(u(b))+12)))
	if s != 1 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+28))
	w = Fn9550(m, c)
	a = m.M
	m.G0 = b + 32
	return t
c:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = Fn12971(m, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn20973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, e, h, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = n
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn9646(m, d+4, 368552)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = Fn52206(m, 12, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 9755492
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(l)
c:
	n = Fn28845(m, l1, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return
a:
	return
b:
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
d:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn20977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, e, h, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = n
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn9646(m, d+4, 58875)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = Fn52206(m, 12, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 9755492
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(l)
c:
	n = Fn28845(m, l1, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return
a:
	return
b:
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
d:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn21348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, r, s, t, h, w, x, d, e, c, j, f, y, l i
	var z, n, o, A, B i
	q = m.G0
	b = q - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < 65 {
		goto a
	}
	if l1 != 2 {
		goto d
	}
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	Fn52178(m, 1059, 0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
a:
	m.G0 = b + 32
	return base.B2i32(64 < u(g))
d:
	t = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1756, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	d = 1059
	e = 0
	c = -40
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[6]))), 0, 4)))
	if d < f {
		goto b
	}
	if j+f <= d {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	l = 2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+(d-f)<<(uint(l)%32)+e<<(uint(l)%32))), 0, 4)))
	o = z
g:
	A = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = A
	Fn25222(m, h, 1, 1059, o, b+16)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto a
	}
e:
	return 0
c:
	o = 433701
	goto g
b:
	n = c + 4
	if n != 0 {
		e = j + e
		c = n
		goto f
	}
	goto c
	goto c
}
func Fn21887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, k, d, l, e, n, o, q, b, c, r, s, t i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 4)))
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(l-e) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
b:
	c = l0 + h
	if b != 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
d:
	return 1
a:
	n = Fn52150(m, d, 8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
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
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4)))
	*I(p.Add(a, v(u(c))+276)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4)))
	*I(p.Add(a, v(u(c))+280)) = t + 1
	goto d
}
func Fn21919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn21926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn21981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, l, b, n, c, o, q, d, r, s, t, w, x, e, y i
	var z, A, C, D, E, f, F, g i
	h = Fn13023(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		g = 1
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1043, 1))))
	if n != 0 {
		goto d
	}
	c = 0
	Fn52178(m, 1351, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 1
b:
	return g
a:
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if q != 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, d, r, 72354)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	e = *I(p.Add(a, k[1]))
	y = *I(p.Add(a, v(u(l0))+140))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, e, y, 72208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1096, 4))) = 2
c:
	E = *I(p.Add(a, v(u(l0))+112))
	f = Fn12350(m, l1, E, l0+132, l0+140, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	g = base.B2i32(f == 0)
	goto b
}
func Fn22026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, e, h, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = n
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn9646(m, d+4, 468838)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = Fn52206(m, 12, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 9755492
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(l)
c:
	n = Fn28845(m, l1, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return
a:
	return
b:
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
d:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn22036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, j, k, l, n, d, e, b, o, q, f, r, s, t, w i
	var g, x, y, z, A, B, C, D, E, F, G i
	if l2 < 64 {
		goto d
	}
	c = 0
	Fn52178(m, 1473, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
e:
	return 1
b:
	return 0
c:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 40, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 236, 4)))
	Fn25545(m, z, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d == e {
		goto c
	}
	b = d
f:
	o = *I(p.Add(a, v(u(l0))+32))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	f = 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<(uint(f)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b&255<<(uint(f)%32))), 0, 4)))
	t = Fn22036(m, s, b, l2+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	g = b + 1
	if e == g {
		goto c
	}
	b = g
	goto f
a:
	return 0
}
func Fn22216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aC, aD, Y, Z, aE, r, aF, aG, aa, ab, ac, ad, g, s, aH, t i
	var ae, h, aI, aJ, w, af, j, aK, aL, k, aM, aN, aO, e, aP, c i
	var f, aQ, x, aR, y, z, aS, ag, l, ah, aT, aU, A, aV, ai, C i
	var D, aj, E, ak, F, al, am, an, n, G, ao, J, K, ap, L, aq i
	var N, ar, as, aW, aX, O, P, at, Q, au, R, av, aw, S, T, ax i
	var U, ay, V, az, aA, d, aB, o, q, W, X i
	if l5 != 0 {
		X = 122
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 0
	*I(p.Add(a, v(u(l0))+56)) = l4
	*I(p.Add(a, v(u(l0))+48)) = l3
	aC = *I(p.Add(a, v(u(l0))+8))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 160, 4)))
	Y = aD + l2*112
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 52, 4)))
	aE = m.G1
	r = 0
	if l4 == r {
		h = r
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+384)), 0, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 1394, 1))))
	if aG&1 != 0 {
		goto i
	}
	aa = 12
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Y+aa)), 0, 4)))
	if ab == 0 {
		h = r
		goto c
	}
	ac = 24
	ad = 0
	g = Z + ac
	s = l4
k:
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-10)), 0, 2))))
	t = ad + aH
	if u(Z+ab*ac) <= u(g) {
		h = t
		goto c
	}
	ae = 1
	if u(ae) < u(s) {
		ad = t
		g = g + 24
		s = i(u(s) >> (uint(ae) % 32))
		goto k
	}
	h = t
c:
	*I(p.Add(a, v(u(l0))+52)) = h
	aI = *I(p.Add(a, v(u(l0))+8))
	Fn26234(m, aI, l1, l2, l0+48, l0+36)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+36))
	af = *I(p.Add(a, v(u(l0))+40))
	if u(af) < u(w) {
		o = w
		q = 120
		W = af
		goto f
	}
	j = w
l:
	aK = *I(p.Add(a, u(l0)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 116, 4)))
	k = m.T0[aL].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, j, l1, l2, l3, l4, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	if k == 120 {
		goto g
	}
	if k == 137 {
		goto g
	}
	aN = *I(p.Add(a, v(u(l0))+40))
	o = j
	q = k
	W = aN
f:
	if u(W) < u(o) {
		X = q
		goto d
	}
	*I(p.Add(a, v(u(l0))+24)) = o
	X = q
d:
	return X
i:
	aa = 16
	goto j
e:
	return 0
m:
	o = d
	q = k
	W = aB
	goto f
g:
	aO = *I(p.Add(a, v(u(l0))+12))
	e = aO + 132
	aP = m.G0
	c = aP - 16
	f = j + 1
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(aQ) <= u(f) {
		d = -1
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aR = *I(p.Add(a, u(e)))
	y = i(u(f) >> 5)
	z = aR + y<<2
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = aS
	ag = 3
	l = i(u(f)>>(uint(ag)%32)) & ag
	if l == 0 {
		goto h
	}
	if l == 0 {
		goto h
	}
	base.MemoryFill(m, c+8, i(0), l)
h:
	ah = c + 8 | l
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	aU = aT & (i(255) << (uint(f&7) % 32))
	*B(p.Add(a, u(ah))) = b(aU)
	A = *I(p.Add(a, v(u(c))+8))
	if z != x {
		goto n
	}
	aV = *I(p.Add(a, v(u(e))+8))
	ai = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = A & (aV ^ ai)
	C = 0
	D = f&-32 + ai
o:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+C)), 0, 1))))
	if aj == 0 {
		goto p
	}
	E = 0
	ak = D
q:
	F = 1
	al = ak + F
	if i(u(aj)>>(uint(E)%32))&F == 0 {
		E = E + F
		ak = al
		goto q
	}
	d = al
a:
	aB = *I(p.Add(a, v(u(l0))+40))
	if u(d) <= u(aB) {
		j = d
		goto l
	}
	goto m
b:
	d = -1
	goto a
n:
	if A != 0 {
		goto r
	}
	an = z
	n = y<<5 | 31
s:
	G = an + 4
	if u(x) <= u(G) {
		goto t
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if ao == 0 {
		an = G
		n = n + 32
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ao
	J = 0
	K = n
u:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+J)), 0, 1))))
	if ap == 0 {
		goto v
	}
	L = 0
	aq = K
w:
	N = 1
	ar = aq + N
	if i(u(ap)>>(uint(L)%32))&N == 0 {
		L = L + N
		aq = ar
		goto w
	}
	d = ar
	goto a
p:
	am = C + 1
	if am != 4 {
		C = am
		D = D + 8
		goto o
	}
	goto b
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = A
	S = 0
	T = y<<5 + -1
x:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+S)), 0, 1))))
	if ax == 0 {
		goto y
	}
	U = 0
	ay = T
z:
	V = 1
	az = ay + V
	if i(u(ax)>>(uint(U)%32))&V == 0 {
		U = U + V
		ay = az
		goto z
	}
	d = az
	goto a
t:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aX = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aW & (aX ^ -1)
	O = 0
	P = c + 12
A:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if at == 0 {
		goto B
	}
	Q = 0
	au = n - O
C:
	R = 1
	av = au + R
	if i(u(at)>>(uint(Q)%32))&R == 0 {
		Q = Q + R
		au = av
		goto C
	}
	d = av
	goto a
v:
	as = J + 1
	if as != 4 {
		J = as
		K = K + 8
		goto u
	}
	goto b
B:
	aw = O + -8
	if aw != -32 {
		O = aw
		P = P + 1
		goto A
	}
	goto b
y:
	aA = S + 1
	if aA != 4 {
		S = aA
		T = T + 8
		goto x
	}
	goto b
	goto b
}
func Fn22399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, f, l, n, z, A, g, o, q, r, s, C, D, E, d, c i
	var e, F, G, H, K, L, N, O, P, Q, R, t, w, h i
	var x, k, S j
	y = m.G0
	f = y - 16
	m.G0 = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1024, 4)))
	g = n
	o = l
	q = A + 1072
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 272, 4)))
	if C == 0 {
		goto e
	}
	D = Fn9798(m, 264)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = x
	*J(p.Add(a, u(f))) = x
	d = 1
	c = Fn12990(m, D)
	a = m.M
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = k
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	e = 0
	*I(p.Add(a, v(u(c))+112)) = e
	*I(p.Add(a, v(u(c))+120)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = e
	*I(p.Add(a, v(u(c))+196)) = 9
	*B(p.Add(a, v(u(c))+184)) = b(e)
	*I(p.Add(a, v(u(c))+180)) = e
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, v(u(c))+172)) = e
	*J(p.Add(a, v(u(c))+164)) = k
	*I(p.Add(a, u(c))) = 9916812
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+204)) = c + 208
	F = i(*B(p.Add(a, v(u(g))+111)))
	*B(p.Add(a, v(u(c))+111)) = b(F)
	*J(p.Add(a, v(u(c))+188)) = 1
	*B(p.Add(a, v(u(c))+200)) = b(e)
	S = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = S
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 44, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, c, G, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		h = d
		goto b
	}
	O = Fn12283(m, c, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		h = d
		goto b
	}
	Q = Fn12285(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		h = d
		goto b
	}
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if w != 0 {
		g = w
		o = t
		q = r
		goto d
	}
c:
	h = 0
b:
	m.G0 = f + 16
	return h
a:
	return 0
}
func Fn22488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn22491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn22501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, q, r, s, t, e, w, f, g, h, k, x, y, b, z, A i
	var C, d, D, E, F, G, H, l, J, K, n, L, N, O, c i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if o != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	s = Fn14716(m, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
c:
	e = -1
	w = *I(p.Add(a, v(u(l1))+4))
	f = i(j(e<<(uint(w)%32)) ^ j(e))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	if l3&4 != 0 {
		goto d
	}
	x = Fn14719(m, k, h, g, f, 1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
a:
	return 0
d:
	b = Fn14719(m, k, h, g, f, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if C == 0 {
		c = b
		goto b
	}
	d = *I(p.Add(a, v(u(l1))+16))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+l4)), 0, 1))))
	if D != 1 {
		c = b
		goto b
	}
	if b == 120 {
		l = d
		goto e
	}
	E = *I(p.Add(a, v(u(l1))+12))
	F = Fn16213(m, l0, d, E, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = b
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+16))
	l = H
e:
	J = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(l0))+56))
	n = -1
	L = *I(p.Add(a, v(u(l1))+4))
	N = Fn14719(m, J, K, l, i(j(n<<(uint(L)%32))^j(n)), 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
b:
	return c
}
func Fn22542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn22822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>3) {
		goto a
	}
	if 536870912 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn22825(m, c+12, l1, (r-h)>>3, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+7)&-8
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn22827(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn22977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, f, c, E, Y, l, F, G, n, Z, o, H, K, q, aa i
	var r, L, N, O, s, ab, P, g, d, e, ac, t, z, ad, Q, R i
	var S, A, C, w, h, k, x, T, ae, U, D, y, af, ag i
	var V, W, ah, ai j
	X = m.G0
	b = X - 64
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == 0 {
		goto d
	}
	c = *I(p.Add(a, u(l1)))
	E = 0
	if c&3 == E {
		goto e
	}
	if f == 0 {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if Y != 46 {
		goto h
	}
	h = c
	k = f
b:
	x = h
	T = k
i:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ae != 46 {
		goto j
	}
	D = x
k:
	if D == 0 {
		goto d
	}
	y = D - c
	if y != -1 {
		goto l
	}
d:
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = V
	W = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(b))) = W
	*J(p.Add(a, v(u(b))+8)) = V
	*J(p.Add(a, v(u(b))+48)) = W
	Fn22975(m, l0, b+8, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
m:
	m.G0 = b + 64
	return
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = y
	*I(p.Add(a, v(u(b))+36)) = f + (y ^ -1)
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+32)) = c + y + 1
	ah = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+24)) = ah
	ai = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+16)) = ai
	Fn22975(m, l0, b+24, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	goto m
c:
	D = 0
	goto k
a:
	if g == 0 {
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ac == 46 {
		C = d
		w = e
		goto g
	}
	if u(e) < 4 {
		C = d
		w = e
		goto g
	}
	t = d
	z = e
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Q = ad ^ 774778414
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		h = t
		k = z
		goto b
	}
	S = t + 4
	A = z + -4
	if 3 < u(A) {
		t = S
		z = A
		goto n
	}
	C = S
	w = A
g:
	if w == 0 {
		goto c
	}
	h = C
	k = w
	goto b
e:
	g = base.B2i32(f != E)
	d = c
	e = f
	goto a
h:
	l = f + -1
	F = 0
	G = base.B2i32(l != F)
	n = c + 1
	if n&3 == F {
		g = G
		d = n
		e = l
		goto a
	}
	if l == 0 {
		g = G
		d = n
		e = l
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if Z == 46 {
		h = n
		k = l
		goto b
	}
	o = f + -2
	H = 0
	K = base.B2i32(o != H)
	q = c + 2
	if q&3 == H {
		g = K
		d = q
		e = o
		goto a
	}
	if o == 0 {
		g = K
		d = q
		e = o
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aa == 46 {
		h = q
		k = o
		goto b
	}
	r = f + -3
	L = 0
	N = base.B2i32(r != L)
	O = 3
	s = c + O
	if s&O == L {
		g = N
		d = s
		e = r
		goto a
	}
	if r == 0 {
		g = N
		d = s
		e = r
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ab == 46 {
		h = s
		k = r
		goto b
	}
	P = f + -4
	g = base.B2i32(P != 0)
	d = c + 4
	e = P
	goto a
j:
	U = T + -1
	if U != 0 {
		x = x + 1
		T = U
		goto i
	}
	goto c
f:
	return
}
func Fn23018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, d, h, j, k, l, n, o, q, r, e, s, t, w i
	var x, y, z, A, C, D, f, E, F, G, H, J i
	_, _, _, _, _, _, _, _ = h, l, o, t, x, A, F, H
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = g & 1
	if b != 0 {
		goto c
	}
	c = 1529782
d:
	if b != 0 {
		goto e
	}
	d = 14
f:
	h = Fn28764(m, l2, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+4)))
	if k&2 == 0 {
		goto g
	}
	l = Fn28764(m, l2, 780750, 7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 1
c:
	c = 1529917
	goto d
e:
	d = 6
	goto f
a:
	return 0
g:
	o = Fn28764(m, l2, 1498852, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	s = Fn9478(m, e)
	a = m.M
	t = Fn28764(m, l2, e, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn28764(m, l2, 1498852, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(l0))+4)))
	if z&4 == 0 {
		goto b
	}
	A = Fn28764(m, l2, 1498177, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	E = Fn9478(m, f)
	a = m.M
	F = Fn28764(m, l2, f, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn28764(m, l2, 1498852, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, d, X, Y, n, Z, E, aa, s, ab, F, ac, G, ad, ae i
	var af, ag, ah, K, e, L, ai, N, O, aj, ak, P, Q, o, q, al i
	var am, t, k, an, ao, ap, r, w, R, S, aq, f, ar, as, c, at i
	var T, x, U, V, y, z, A i
	var l, W, g j
	C = 0
	D = 1
	d = Fn9798(m, 124)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	y = D
	z = C
	A = 140
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = z
	return y
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	n = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = l
	Z = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	E = 15060140
	*I(p.Add(a, v(u(d))+44)) = E
	*B(p.Add(a, v(u(d))+40)) = b(n)
	*I(p.Add(a, v(u(d))+36)) = n
	*I(p.Add(a, v(u(d))+32)) = E
	*I(p.Add(a, v(u(d))+28)) = n
	*J(p.Add(a, v(u(d))+20)) = l
	*I(p.Add(a, u(d))) = 9948048
	aa = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(aa)
	*H(p.Add(a, v(u(d))+96)) = h(n)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = l
	s = 1
	*B(p.Add(a, v(u(d))+76)) = b(s)
	*J(p.Add(a, v(u(d))+68)) = l
	*B(p.Add(a, v(u(d))+64)) = b(s)
	*J(p.Add(a, v(u(d))+56)) = l
	ab = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ab&4096 != 0 {
		goto f
	}
	F = 3
g:
	*I(p.Add(a, v(u(d))+52)) = F
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = W
	ac = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = ad
	*I(p.Add(a, v(u(G))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4))) = 9
	*I(p.Add(a, v(u(d))+112)) = 208036
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4))) = Y
	*I(p.Add(a, u(d))) = 9919868
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = d
	ae = *I(p.Add(a, v(u(l0))+124))
	if ae != 0 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 68, 4)))
	ah = m.G0
	K = 32
	e = ah - K
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ag + K
	Fn13902(m, e+12, e+28)
	a = m.M
	L = *I(p.Add(a, v(u(e))+16))
	ai = *I(p.Add(a, v(u(e))+28))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	if L == N {
		w = 0
		goto c
	}
	O = *I(p.Add(a, v(u(e))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	P = aj + ak<<2
	Q = *I(p.Add(a, v(u(e))+24))
	o = L
	q = 0
i:
	if q == 0 {
		goto j
	}
	w = 0
c:
	m.G0 = e + 32
	*I(p.Add(a, v(u(l0))+124)) = w
h:
	R = 144
	S = Fn9798(m, 296)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if S == 0 {
		y = D
		z = C
		A = R
		goto b
	}
	f = 0
	ar = *I(p.Add(a, v(u(l0))+140))
	as = *I(p.Add(a, v(u(l0))+124))
	c = Fn10571(m, S, ar, as)
	a = m.M
	at = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(at)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(f)
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	T = 1
	*I(p.Add(a, v(u(c))+80)) = T
	*I(p.Add(a, u(c))) = 9758276
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(f)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = g
	*B(p.Add(a, v(u(c))+272)) = b(f)
	*I(p.Add(a, v(u(c))+268)) = f
	x = 15060140
	*I(p.Add(a, v(u(c))+264)) = x
	*J(p.Add(a, v(u(c))+256)) = g
	*B(p.Add(a, v(u(c))+252)) = b(f)
	*I(p.Add(a, v(u(c))+248)) = f
	*I(p.Add(a, v(u(c))+244)) = x
	*J(p.Add(a, v(u(c))+236)) = g
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = x
	*I(p.Add(a, v(u(c))+220)) = f
	*B(p.Add(a, v(u(c))+216)) = b(T)
	U = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+172)) = U + 4
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = V
	*I(p.Add(a, v(u(c))+136)) = V
	*I(p.Add(a, u(c))) = 9757524
	y = f
	z = c
	A = R
	goto b
a:
	return 0
f:
	F = s
	goto g
k:
	w = t
	goto c
j:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(o)>>6)&67108860)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+o&255<<2)), 0, 4)))
	if q != 0 {
		goto l
	}
	t = am
m:
	k = o + 1
n:
	if Q != k {
		goto o
	}
	r = Q
p:
	*I(p.Add(a, v(u(e))+16)) = r
	if r != N {
		o = r
		q = t
		goto i
	}
	goto k
l:
	t = q
	goto m
d:
	r = k + 0
	goto p
o:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(k)>>6)&67108860)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+k&255<<2)), 0, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 109, 1))))
	if ap != 0 {
		k = k + 1
		goto n
	}
	goto d
	goto d
}
func Fn23597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z j
	var l, e, n, o, b, c, q, r, s, t, f, w, g, h, d, x i
	var y, A, B, k i
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	l = base.I32_wrap_i64(j(v(z)>>9)) & 1073741823
	if u(l) < 4 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n == 0 {
		goto a
	}
	o = -1
	if u(n) <= u(l1+o) {
		k = o
		goto b
	}
	b = e + l
	c = e + 4
	q = l1
c:
	r = c + 5
	if u(b) < u(r) {
		goto a
	}
	s = c + 9
	if u(b) < u(s) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if t == 0 {
		goto a
	}
	f = s
	w = t
d:
	g = f + 4
	if u(b) < u(g) {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if h == 0 {
		goto a
	}
	if u(i(u(b-g)>>4)) < u(h) {
		goto a
	}
	d = g + h<<4
	x = w + -1
	if x != 0 {
		f = d
		w = x
		goto d
	}
	y = q + -1
	if y != 0 {
		c = d
		q = y
		goto c
	}
	if u(b) < u(d) {
		k = 1
		goto b
	}
	A = Fn10168(m, l2, c, d-c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	k = A
b:
	return k
a:
	return 1
e:
	return 0
}
func Fn23898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, k, A, ab, f, d, C, D, ac, l, g, E, F, G, ad, x i
	var n, H, ae, af, ag, K, o, y, L, ah, c, N, ai, q, O, P i
	var Q, aj, h, e, R, S, ak, r, j, T, U, V, al, z, s, W i
	var am, an, ao, X, t, Y, Z, ap, w i
	aa = m.G0
	k = aa - 16
	m.G0 = k
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ab = m.G0
	f = ab - 400
	m.G0 = f
	d = 0
g:
	C = f + d
	if d == 192 {
		goto h
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(D)
	if D != 0 {
		d = d + 1
		goto g
	}
i:
	l = 0
	g = d + 2
j:
	E = f + g
	if l == 192 {
		goto k
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E+-1)), 0, 1))) = b(F)
	G = 1
	if F != 0 {
		l = l + G
		g = g + G
		goto j
	}
l:
	x = 0
	if A == x {
		o = x
		goto b
	}
	n = A
m:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 192, 4)))
	if ae != g {
		goto c
	}
	af = *I(p.Add(a, v(u(H))+188))
	ag = Fn9463(m, af, f, g)
	a = m.M
	if ag != 0 {
		goto c
	}
	o = n
b:
	m.G0 = f + 400
	if o != 0 {
		goto n
	}
	if l3 != 0 {
		w = 0
		goto a
	}
	Y = 1100
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = l2
	Z = 0
	Fn52178(m, Y, Z, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto p
	}
	w = Z
a:
	m.G0 = k + 16
	return w
d:
	w = q
	goto a
n:
	y = 0
	L = 9359917
	ah = m.G0
	c = ah - 432
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
	Fn12245(m, c+20, y, L, L)
	a = m.M
	*I(p.Add(a, v(u(c))+420)) = 4414
	*I(p.Add(a, v(u(c))+416)) = 512374
	N = 0
	*I(p.Add(a, v(u(c))+16)) = N
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = y
	Fn15005(m, c+424, l0+860, c)
	a = m.M
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4)))
	m.G0 = c + 432
	if base.B2i32(ai != N) == 0 {
		goto q
	}
	q = o
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1808, 4)))
	if O == 0 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if 10 < u(P) {
		goto s
	}
	if i(1)<<(uint(P)%32)&1856 != 0 {
		goto d
	}
s:
	Q = *I(p.Add(a, v(u(q))+8))
	aj = m.G0
	h = aj - 400
	m.G0 = h
	e = 0
t:
	R = h + e
	if e == 192 {
		goto u
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(S)
	if S != 0 {
		e = e + 1
		goto t
	}
v:
	r = 0
	j = e + 2
w:
	T = h + j
	if r == 192 {
		goto x
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T+-1)), 0, 1))) = b(U)
	V = 1
	if U != 0 {
		r = r + V
		j = j + V
		goto w
	}
y:
	z = 0
	if Q == z {
		t = z
		goto e
	}
	s = Q
z:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 192, 4)))
	if am != j {
		goto f
	}
	an = *I(p.Add(a, v(u(W))+188))
	ao = Fn9463(m, an, h, j)
	a = m.M
	if ao != 0 {
		goto f
	}
	t = s
e:
	m.G0 = h + 400
	if t != 0 {
		q = t
		goto r
	}
q:
	if l3 != 0 {
		w = y
		goto a
	}
	Y = 1099
	goto o
h:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ac)
	goto i
k:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+-1)), 0, 1))) = b(ad)
	goto l
A:
	o = x
	goto b
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if K != 0 {
		n = K
		goto m
	}
	goto A
u:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ak)
	goto v
x:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T+-1)), 0, 1))) = b(al)
	goto y
B:
	t = z
	goto e
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if X != 0 {
		s = X
		goto z
	}
	goto B
p:
	return 0
}
func Fn24175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, j, l, n, c, o, q, r, s, d, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, e, N, O i
	var P, Q, R i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if f != 0 {
		return 1
	}
	if l1 != 0 {
		g = base.AtomicLoad32_8u(m, l0, i(3296))
		return g
	}
	b = *I(p.Add(a, v(u(l0))+v(k[7])))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 1 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+v(k[7])))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
b:
	d = Fn24176(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	return 0
c:
	e = Fn24176(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 84, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, e)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return Q
	}
a:
	return 0
d:
	A = Fn24124(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 5216, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 192, 4)))
	F = Fn24124(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 5216, 4)))
	K = m.T0[E].(func(*base.Module, i) i)(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K
}
func Fn25602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, d, k, l, n, o, q, r, e, s, t, f, w i
	var g, x j
	_, _ = k, n
	c = 0
	h = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = c
	d = 15060140
	*I(p.Add(a, v(u(l0))+32)) = d
	g = 0
	*J(p.Add(a, v(u(l0))+24)) = g
	*B(p.Add(a, v(u(l0))+20)) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = d
	*J(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = l1
	k = Fn28763(m, l0+4, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28763(m, l0+24, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l0
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if r != 1 {
		goto b
	}
	e = 0
	*I(p.Add(a, v(u(l0))+36)) = e
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	s = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, s)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
b:
	t = i(*B(p.Add(a, v(u(l0))+20)))
	if t != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(l0))+16)) = f
	*B(p.Add(a, v(u(l0))+20)) = b(f)
	w = *I(p.Add(a, v(u(l0))+4))
	Fn9058(m, w)
	a = m.M
	*J(p.Add(a, v(u(l0))+4)) = 0
c:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
}
func Fn25709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, c, h, k, l, f, n, o, q, r, s, t, w, x, y i
	var z, A, d i
	var C, D j
	_ = r
	e = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 188, 4)))
	C = m.T0[k].(func(*base.Module, i) j)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if C&-2305843009213693953 != 0 {
		d = e
		goto b
	}
	f = l1 + 99
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 99, 1))))
	if n != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = 13417
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 300, 4)))
	D = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = D
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l1, c+8, 2, c+20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 1
	*B(p.Add(a, v(u(l1))+99)) = b(t)
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if w&1 != 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 76, 4)))
	z = Fn25698(m, l1, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	m.G0 = c + 32
	return d
a:
	return 0
}
func Fn25918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn26068(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	a := m.M
	var s, b, t, w, e, f, x, c, g, h, k, l, n, o, y, q i
	var d, z, r j
	s = m.G0
	b = s - 16
	m.G0 = b
	d = l2 | l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 304, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(w+l3*56)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4)))
	if f == 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(e))+148))
	c = x
	g = f << 4
b:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if z&d == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if r&d != r {
		goto d
	}
c:
	h = g + -16
	if h != 0 {
		c = c + 16
		g = h
		goto b
	}
a:
	k = 1
	l = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l + k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if n < 0 {
		goto e
	}
	if n <= l {
		q = k
		goto f
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	o = 8
	Fn26062(m, b+o, l0+o, b, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
d:
	q = 0
f:
	m.G0 = b + 16
	return q
g:
	return 0
}
func Fn26143(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, f, g, o, q, d, e, h, j, r, k, s i
	l = m.G0
	c = l - 224
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	base.MemoryFill(m, c+16, i(0), i(196))
	f = 16
	g = Fn52009(m, n, f, 0, c+f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+16))
	d = -61
c:
	e = c + 16 + d
	if d == 0 {
		goto d
	}
	h = 61
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+d+h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 1))) = b(j)
	if j != 0 {
		d = d + 1
		goto c
	}
e:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+65)), 0, 1))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+61)), 0, 4))) = 1852400223
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 16
	Fn52178(m, 1273, k, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 224
	return g
a:
	return 0
d:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+61)), 0, 1))) = b(r)
	goto e
}
func Fn26348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, e, g, h, j, k, l, n, o, q, d, A, r, s, c, f i
	var C, t, w, x, y, D, E i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	e = *I(p.Add(a, u(l3)))
	g = 1
	h = 2
	if e&256 != 0 {
		goto c
	}
	j = g
d:
	k = 0
	if e&8192 != 0 {
		goto e
	}
	l = 2
f:
	if e&4096 != 0 {
		goto g
	}
	n = l
h:
	o = i(*B(p.Add(a, u(l3))))
	switch o + -1 {
	case 0:
		q = 15
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5, 6:
		goto n
	case 7:
		goto o
	default:
	}
	switch o + -130 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	q = 0
i:
	d = q
b:
	A = *I(p.Add(a, u(l3)))
	r = A & 383
	switch r + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	default:
	}
	switch r + -257 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	default:
		s = 0
	}
I:
	c = s
a:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+132)) = f
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+124)) = f
	*I(p.Add(a, v(u(l0))+120)) = e << 17 >> 31 & 14971
	*I(p.Add(a, v(u(l0))+116)) = k
	*I(p.Add(a, v(u(l0))+112)) = f
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+28)) = i(u(e)>>6)&4096 | e<<(uint(g)%32)&1024 | i(u(e)>>(uint(g)%32))&65536 | i(u(e)>>(uint(h)%32))&131072 | j
	*I(p.Add(a, v(u(l0))+24)) = f
	*B(p.Add(a, v(u(l0))+20)) = b(f)
	*I(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+4)) = f
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l2
	C = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = C
	t = 56
	base.MemoryFill(m, l0+t, i(0), t)
	*I(p.Add(a, v(u(l0))+68)) = n
	*I(p.Add(a, v(u(l0))+48)) = z
	*I(p.Add(a, v(u(l0))+44)) = e << 20 >> 31
	*I(p.Add(a, v(u(l0))+40)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = base.I64_extend_i32_s(c)
	*I(p.Add(a, v(u(l0))+52)) = 17709728
	w = 0
	*B(p.Add(a, v(u(l0))+689)) = b(w)
	*B(p.Add(a, v(u(l0))+656)) = b(w)
	x = l0 + 140
	base.MemoryFill(m, x, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y == 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = l0
K:
	*I(p.Add(a, v(u(l1))+4)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4))) = l3
	*I(p.Add(a, v(u(l0))+964)) = 0
	*I(p.Add(a, u(l0))) = 10809624
	D = 1
	*B(p.Add(a, v(u(l0))+960)) = b(D)
	E = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, v(u(l3))+4)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 972, 4))) = E
	return l0
c:
	j = h
	goto d
e:
	l = 1
	goto f
g:
	n = k
	goto h
o:
	d = 9
	goto b
n:
	d = 5
	goto b
m:
	d = 6
	goto b
r:
	d = 4
	goto b
l:
	d = 23
	goto b
q:
	d = 3
	goto b
k:
	d = 22
	goto b
p:
	d = 2
	goto b
j:
	d = 21
	goto b
H:
	s = l3 + 24
	goto I
E:
	c = l3 + 24
	goto a
A:
	c = l3 + 24
	goto a
G:
	c = l3 + 24
	goto a
F:
	c = l3 + 24
	goto a
D:
	c = l3 + 24
	goto a
C:
	c = l3 + 24
	goto a
B:
	c = l3 + 24
	goto a
z:
	c = l3 + 24
	goto a
w:
	c = l3 + 24
	goto a
s:
	c = l3 + 24
	goto a
y:
	c = l3 + 24
	goto a
x:
	c = l3 + 24
	goto a
v:
	c = l3 + 24
	goto a
u:
	c = l3 + 24
	goto a
t:
	c = l3 + 24
	goto a
J:
	*I(p.Add(a, u(l1))) = l0
	goto K
}
func Fn26407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, c, S, T, U, V, q, W, g, r, s, t, w, X, f, x i
	var d, h, y, k, z, l, Y, Z, aa, ab, A, C, D, ac, n, o i
	var E, F, G, H, K, L, N, ad, ae, af, O, P, e i
	var Q j
	R = m.G0
	c = R - 96
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 80
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	q = m.T0[V].(func(*base.Module, i, i, i) i)(m, l3, c+16, c+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if q != 0 {
		goto e
	}
	e = 1
a:
	m.G0 = c + 96
	return e
c:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(O != P))
	e = P
	goto a
d:
	N = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, l3, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae < 0 {
		e = N
		goto a
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if 1 < v(Q) {
		e = N
		goto a
	}
	O = base.I32_wrap_i64(Q)
	goto c
b:
	return 0
e:
	g = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, base.MemoryEA(m, 14840060, 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s != 0 {
		goto f
	}
	t = 0
	F = t
	G = t
g:
	if F != 0 {
		goto h
	}
	H = 0
i:
	K = H
j:
	L = K + -1
	if 0 <= L {
		O = L
		goto c
	}
	e = 1
	goto a
f:
	w = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = s
	x = w
	d = 1
	h = w
k:
	if g == 0 {
		D = f
		goto l
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	k = f
	z = g
	l = q
m:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+Y)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+aa)), 0, 1))))
	if Z != ab {
		n = x
		o = h
		goto n
	}
	A = 1
	C = z + -1
	if C != 0 {
		k = k + A
		z = C
		l = l + A
		goto m
	}
	D = f + g
l:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ac == 0 {
		K = d
		goto j
	}
	n = d
	o = h + 1
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r+d<<2)), 0, 4)))
	if E != 0 {
		f = E
		x = n
		d = d + 1
		h = o
		goto k
	}
	F = base.B2i32(o == 1)
	G = n
	goto g
h:
	H = G
	goto i
}
func Fn26584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn26599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
f:
	return
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return
}
func Fn27284(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, c, k, d, l, n, o, q, r, e, s, t, f i
	var w j
	g = m.G0
	a = g - 528
	m.G0 = a
	h = m.G1
	c = h + 384
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = a + 524
	w = Fn65678(m, l0, l1, l2, d)
	b = m.M
	Fn27277(m, k, d)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 524, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(b, u(c)))
	*J(p.Add(b, u(a))) = l0
	q = Fn9423(m, a+8, 512, 448906, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+520)) = q
	e = 1
	s = Fn27278(m, o, e, a+8, -2, 0)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		f = e
		goto c
	}
b:
	f = base.B2i32(w == -1)
c:
	m.G0 = a + 528
	return f
a:
	return 0
}
func Fn27290(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var D, c, E, h, F, d, G, k, l, H, n, o, K, f, q, r i
	var s, t, w, L, g, N, x, e, O, P, Q, R, S, y, T, U i
	var z i
	var V, A, W, C j
	D = m.G0
	c = D - 528
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = 0
	E = m.G1
	h = E + 384
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	d = c + 524
	if l0 < 8385960 {
		goto d
	}
	if v(l0) < 10000000000 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = 0
	V = Fn65678(m, l0, l1, k, d)
	a = m.M
	if V != -1 {
		x = k
		goto c
	}
	*I(p.Add(a, u(d))) = G
e:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 59
	*J(p.Add(a, v(u(l1))+12)) = 253403071302
	l = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = l
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = H | l
	e = 1
a:
	Fn27277(m, F, c+524)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(c))+524))
	if P == 0 {
		goto f
	}
	Q = *I(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = l0
	R = Fn9423(m, c+8, 512, 448906, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+520)) = R
	y = 1
	T = Fn27278(m, Q, y, c+8, 2, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		z = y
		goto g
	}
f:
	z = e
g:
	m.G0 = c + 528
	return z
c:
	e = x
	goto a
d:
	if !(-8385960 < l0) {
		base.MemoryFill(m, l1, i(0), i(40))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 59
		*J(p.Add(a, v(u(l1))+12)) = 253403071302
		n = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = n
		o = 1
		*B(p.Add(a, v(u(l1))+28)) = b(o)
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		*I(p.Add(a, u(d))) = K | n
		e = o
		goto a
	}
	A = 63
	W = j(v(l0) >> (uint(A) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))) = b(W)
	C = l0 >> (uint(A) % 64)
	f = base.I32_wrap_i64(l0 ^ C - C)
	q = 100
	r = base.I32_div_u_s(f, q)
	s = f - r*q
	if 59 < u(s) {
		goto h
	}
	t = base.I32_rem_u_s(r, i(100))
	if u(t) < 60 {
		goto i
	}
h:
	base.MemoryFill(m, l1, i(0), i(40))
	w = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = w
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = L | w
	e = 1
	goto a
i:
	g = 0
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	*I(p.Add(a, v(u(l1))+20)) = s
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(l1))+16)) = t
	*I(p.Add(a, v(u(l1))+24)) = g
	N = base.I32_div_u_s(f, i(10000))
	*I(p.Add(a, v(u(l1))+12)) = N
	x = g
	goto c
b:
	return 0
}
func Fn27625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, e, q, r, s, f, t, g, l, w, n, x, y, z, A i
	var C, D, d i
	var E, F j
	_, _ = y, z
	o = m.G0
	c = o - 128
	m.G0 = c
	e = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if q&e == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = r
	Fn52178(m, 1766, 0, c+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	d = e
a:
	m.G0 = c + 128
	return d
b:
	f = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 1))))
	if t&2 != 0 {
		d = f
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[8])))
	if g == 0 {
		d = f
		goto a
	}
	if g < 1 {
		goto d
	}
	l = c + 32
	w = Fn65738(m, l1+6560, l, 1028868)
	a = m.M
	n = l + w
	x = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(x)
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[8]))), 8, 8)))
	y = Fn65654(m, E, n+1, 10)
	a = m.M
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = c + 32
	Fn52178(m, 3138, 0, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = 1
		goto a
	}
c:
	return 0
d:
	z = 0
	A = i(*H(p.Add(a, base.MemoryEA(m, 0, 791124, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 2))) = h(A)
	F = *J(p.Add(a, k[9]))
	*J(p.Add(a, v(u(c))+32)) = F
	goto e
}
func Fn27653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, x, b, y, c, z, A, j, C, l, D, E, F, e, f, d i
	var n, g, G, o, H, q, r, J, K, s, L, t, N, O, w i
	_, _ = A, O
	h = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17706320, 4)))
	c = Fn52209(m, h, y, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	w = 1
f:
	m.G0 = b + 16
	return w
e:
	A = Fn9550(m, 17820852)
	a = m.M
	j = Fn64581(m, c, 0, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if -1 < j {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	D = Fn9478(m, c)
	a = m.M
	if u(D) <= u(l) {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	e = 10937
	f = 0
	d = -40
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 4)))
	if e < g {
		goto c
	}
	if n+g <= e {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	o = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(e-g)<<(uint(o)%32)+f<<(uint(o)%32))), 0, 4)))
	r = H
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = c + l
	*I(p.Add(a, u(b))) = J
	Fn25222(m, l1, 1, 10937, r, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	Fn9058(m, c)
	a = m.M
	s = 17820852
	L = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if L&15 != 0 {
		goto i
	}
	t = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if N == t {
		goto j
	}
i:
	O = Fn9547(m, s, 0)
	a = m.M
j:
	w = i(u(j) >> 31)
	goto f
a:
	return 0
d:
	r = 433701
	goto h
c:
	q = d + 4
	if q != 0 {
		f = n + f
		d = q
		goto g
	}
	goto d
	goto d
}
func Fn27722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, f, t, w, x, c, g, h, d, l, y, z, e i
	var n, o, q, A, r j
	s = m.G0
	b = s - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f != 0 {
		goto d
	}
	t = Fn22967(m, l1+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	Fn52178(m, 1230, 0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return base.B2i32(f == 0)
d:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	c = l0 + 5984
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[10]))), 32, 4)))
	if g == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if h == 0 {
		goto c
	}
	d = h
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn9018(m, d, 32)
	a = m.M
	if l != 0 {
		d = l
		goto e
	}
c:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[11]))), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[12]))), 0, 8))) = o
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6016, 4)))
	if y != 0 {
		goto f
	}
	q = -1
	*J(p.Add(a, v(u(l0))+v(k[13]))) = q
	*J(p.Add(a, v(u(l0))+v(k[10]))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6024, 4))) = c
	*I(p.Add(a, v(u(l0))+v(k[14]))) = c
	*I(p.Add(a, v(u(l0))+v(k[11]))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[15]))), 0, 8))) = q
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6028, 4)))
	*I(p.Add(a, v(u(l0))+v(k[16]))) = z + 1
	goto a
b:
	return 0
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6020, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if A != n {
		goto a
	}
	r = -1
	*J(p.Add(a, v(u(e))+8)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = r
	goto a
}
func Fn28068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, g, e, d, o, q, h, r, j, k, s, t, f, w, l i
	_ = s
	n = m.G0
	c = n - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	if l2 == 0 {
		goto c
	}
	g = 1
	e = l3 + g
	d = Fn52206(m, e, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		l = g
		goto d
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, d, l2, e)
e:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+l3)), 0, 1))) = b(q)
	h = c + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = h
	Fn28069(m, c+24, l0, h, 9958345, c+20, c+19)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	*I(p.Add(a, v(u(j))+12)) = d
	if k == 0 {
		f = d
		goto b
	}
	Fn9058(m, k)
	a = m.M
	f = d
b:
	w = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = f
	l = 0
d:
	m.G0 = c + 32
	return l
c:
	s = Fn28070(m, l0, c+12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = 0
		goto b
	}
a:
	return 0
}
func Fn28175(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, x, y, z, A, C, D, E, d i
	var F, G, e, H, b, f, K, L, g, c i
	var N, h, k, O j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if l == 0 {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
		if q != 1 {
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1070, 1))))
			if x != 1 {
				E = *I(p.Add(a, v(u(l0))+100))
				d = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
				F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 252, 4)))
				e = m.T0[G].(func(*base.Module, i, i) i)(m, d, 18)
				a = m.M
				H = m.ExcPending
				if H != 0 {
					return 0
				}
				if e != 0 {
					c = e
				} else {
					b = 0
					f = *I(p.Add(a, v(u(l0))+156))
					if f == b {
						c = b
					} else {
						K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						if K == 0 {
							c = b
						} else {
							L = *I(p.Add(a, v(u(l0))+100))
							g = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
							O = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 8)))
							if O != 0 {
								c = b
							} else {
								*J(p.Add(a, v(u(g))+96)) = l1
								c = b
							}
						}
					}
				}
				return c
			}
			y = *I(p.Add(a, v(u(l0))+100))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
			A = *I(p.Add(a, v(u(l0))+168))
			C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 524, 4)))
			D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
			h = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
			if v(l1) < v(h) {
				k = h
			} else {
				k = l1
			}
			*J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8))) = k
			return 0
		}
		r = *I(p.Add(a, v(u(l0))+100))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
		t = *I(p.Add(a, v(u(l0))+144))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
		N = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8))) = N
		return 0
	}
	n = *I(p.Add(a, v(u(l0))+100))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 8))) = l1
	return 0
}
func Fn28724(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, n, f, o, c, q, r, s, t, w, x, g, y, z i
	var A, B, C, D, h, E, F, G, H, j, d i
	_ = n
	e = 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	n = base.B2i32(b < 0)
	if b < 0 {
		goto c
	}
	f = b
d:
	if f == 0 {
		d = e
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	if b < 0 {
		goto e
	}
	c = l0
f:
	if c == 0 {
		d = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, 15078284, c, 533567)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto g
	}
	return 2
a:
	return d
c:
	f = l
	goto d
e:
	c = o
	goto f
g:
	w = *I(p.Add(a, u(l0)))
	x = i(*S(p.Add(a, v(u(l0))+11)))
	if x < 0 {
		goto h
	}
	g = l0
i:
	y = *I(p.Add(a, k[17]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, 15078284, g, 441359)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto j
	}
	return 3
b:
	return 0
j:
	C = *I(p.Add(a, u(l0)))
	D = i(*S(p.Add(a, v(u(l0))+11)))
	if D < 0 {
		goto k
	}
	h = l0
l:
	E = *I(p.Add(a, k[17]))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i) i)(m, 15078284, h, 470757)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto m
	}
	j = 1
n:
	d = j
	goto a
h:
	g = w
	goto i
k:
	h = C
	goto l
m:
	j = 4
	goto n
}
func Fn28812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, f, g, h, j, c, n, o, q, d, k, r, s, t, w i
	var x, y, e i
	l = m.G0
	b = l - 16
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	c = l2 + base.B2i32(l2 == l3) + 2
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if u(c) < u(n) {
		goto a
	}
	o = Fn28750(m, l4, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	d = 16
	if l0&d == 0 {
		e = d
		goto c
	}
	k = 0
	Fn52178(m, 1041, k, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = d
c:
	m.G0 = b + 16
	return e
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, u(l1)))
	h = 1
	if u(h) < u(g) {
		goto f
	}
	j = h
g:
	c = f + j + base.B2i32(0 < f) + 2
	goto e
f:
	j = g
	goto g
a:
	s = *I(p.Add(a, u(l4)))
	t = Fn52019(m, l1, s, b+12, l2, l3)
	a = m.M
	*I(p.Add(a, v(u(l4))+8)) = 15078284
	w = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l4))+4)) = w
	x = Fn28811(m, l1, l0, t)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto c
	}
b:
	return 0
}
func Fn28828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, b, k, l, n, o, q, r, d, f, s, t, w, x, y i
	var e, g, z, A, B, C, D, E i
	var F j
	_, _ = x, D
	h = m.G0
	c = h - 96
	m.G0 = c
	b = Fn28818(m, c+4, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn28825(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = Fn28819(m, n+-92)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	g = 0
	*I(p.Add(a, v(u(b))+88)) = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = z + o
	if e == g {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = Fn17281(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = c + 96
	return
b:
	r = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	f = 0
	*I(p.Add(a, v(u(b))+88)) = f
	if d == f {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = Fn17281(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn28829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, b, k, l, n, o, q, r, d, f, s, t, w, x, y i
	var e, g, z, A, B, C, D, E i
	var F j
	_, _ = x, D
	h = m.G0
	c = h - 96
	m.G0 = c
	b = Fn28818(m, c+4, l1, l2, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn28825(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = Fn28819(m, n+-92)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	g = 0
	*I(p.Add(a, v(u(b))+88)) = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = z + o
	if e == g {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = Fn17281(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = c + 96
	return
b:
	r = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	f = 0
	*I(p.Add(a, v(u(b))+88)) = f
	if d == f {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = Fn17281(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn28904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, A, c, C, D, e, r, E, F, f, l, d, g, G, H, n i
	var h, s, t, K, o, w, L, N, x, k, y, O, P, Q, R, S i
	var T, U i
	var z, V j
	q = l4
	A = m.G0
	c = A - 80
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	D = *I(p.Add(a, v(u(l1))+4))
	if D < 0 {
		goto d
	}
	e = l1 + 8
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = e
	r = e + l2<<2
	*I(p.Add(a, v(u(c))+72)) = r
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = z
	*J(p.Add(a, v(u(c))+4)) = z
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, u(c))) = E
	F = m.G0
	f = F - 16
	m.G0 = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	if l == d {
		h = l
		goto b
	}
	g = l
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 5 {
		h = g
		goto b
	}
	n = g + 4
	if n != d {
		g = n
		goto f
	}
	h = n
b:
	if h != d {
		goto g
	}
	k = 0
a:
	m.G0 = f + 16
	if k != 0 {
		goto h
	}
	y = 0
i:
	O = Fn28906(m, l0, e, r, q, l5, y, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	T = *I(p.Add(a, v(u(c))+4))
	if -1 < T {
		goto k
	}
	U = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, U)
	a = m.M
k:
	m.G0 = c + 80
	return O
d:
	e = C
	goto e
j:
	Q = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if -1 < R {
		goto l
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9058(m, S)
	a = m.M
l:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))) = b(q)
	s = 0
	t = h + 4
	if t == d {
		k = s
		goto a
	}
	K = i(*B(p.Add(a, v(u(f))+15)))
	o = t
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if L == 5 {
		goto c
	}
	if K&1 == 0 {
		goto n
	}
	N = Fn28989(m, w)
	a = m.M
	if N != 0 {
		goto c
	}
n:
	x = o + 4
	if x != d {
		o = x
		goto m
	}
	k = s
	goto a
c:
	k = 1
	goto a
h:
	y = c
	goto i
}
func Fn29020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l5
	*I(p.Add(a, v(u(l0))+28)) = l4
	*I(p.Add(a, v(u(l0))+24)) = l3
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
e:
	return 0
c:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < t {
		goto f
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto e
}
func Fn29830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, d, X, f, g, t, w, x, y, z, h, A, B, C, D, E i
	var k, b, F, G, H, K, L, N, Y, c, O, P, Q, Z, R, l i
	var n, o, q, e, r, S, T, U, aa, s, V i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	W = m.G0
	d = W - 32
	m.G0 = d
	if l3 < 2 {
		goto a
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ac
	X = base.I32_div_s(l3+-2, i(2))
	f = l0
	g = 0
c:
	t = 1
	w = g << (uint(t) % 32)
	x = w | t
	y = 24
	z = f + g*y
	h = z + y
	A = w + 2
	if A < l3 {
		goto d
	}
	k = x
	b = h
e:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ad
	F = 16
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+F)), 0, 8))) = ae
	if k <= X {
		f = b
		g = k
		goto c
	}
	G = b + 8
	H = d + 16
	if b != l1+-24 {
		goto f
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ag
a:
	m.G0 = d + 32
	return
d:
	B = z + 48
	C = Fn29593(m, h, B)
	a = m.M
	if C != 0 {
		goto g
	}
	D = h
h:
	if C != 0 {
		goto i
	}
	E = x
j:
	k = E
	b = D
	goto e
g:
	D = B
	goto h
i:
	E = A
	goto j
f:
	K = l1 + -16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = ah
	L = l1 + -8
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(K))) = aj
	s = 24
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8)))
	*J(p.Add(a, u(L))) = ak
	N = base.I32_div_s(b+s-l0, s)
	Y = m.G0
	c = Y - 32
	m.G0 = c
	if N < 2 {
		goto b
	}
	O = i(u(N+-2) >> 1)
	P = l0 + O*24
	V = 0
	Q = b + V
	Z = Fn29593(m, P, Q)
	a = m.M
	if Z == V {
		goto b
	}
	R = 16
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841320
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = am
	n = Q
	q = O
	r = P
	l = n
	o = q
	e = r
k:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = an
	S = 16
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(e+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+S)), 0, 8))) = ao
	if o == 0 {
		goto l
	}
	T = i(u(o+-1) >> 1)
	U = l0 + T*24
	aa = Fn29593(m, U, c+8)
	a = m.M
	if aa != 0 {
		n = e
		q = T
		r = U
		l = n
		o = q
		e = r
		goto k
	}
l:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = aq
b:
	m.G0 = c + 32
	goto a
	goto a
}
func Fn30317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, y, z, f, g, h, A, j, k, B, l, C, D, n i
	var E, o, q, F, r, s, G, t, w, H, x, d i
	e = 32
	b = l2 + e
	c = l1 + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if y != z {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	if f != g {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(h) {
		j = -1
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841568, 4)))
	j = A
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(k) {
		l = -1
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 10841568, 4)))
	l = B
f:
	return base.B2i32(j < l)
a:
	return d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(s) {
		t = -1
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10841568, 4)))
	t = G
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(w) {
		x = -1
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10841568, 4)))
	x = H
h:
	d = base.B2i32(t < x)
	goto a
d:
	if f != -1 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch C + -1 {
	case 0:
		d = 0
		goto a
	case 1:
		goto j
	default:
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(n) {
		o = -1
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 10841592, 4)))
	o = E
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(q) {
		r = -1
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10841592, 4)))
	r = F
l:
	return base.B2i32(o < r)
i:
	if g != -1 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch D + -1 {
	case 0:
		d = 1
		goto a
	case 1:
		goto m
	default:
		goto b
	}
j:
	return 1
m:
	return 0
}
func Fn30350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, y, z, f, g, h, A, j, k, B, l, C, D, n i
	var E, o, q, F, r, s, G, t, w, H, x, d i
	e = 88
	b = l2 + e
	c = l1 + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if y != z {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if f != g {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(h) {
		j = -1
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841568, 4)))
	j = A
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(k) {
		l = -1
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 10841568, 4)))
	l = B
f:
	return base.B2i32(j < l)
a:
	return d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(s) {
		t = -1
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10841568, 4)))
	t = G
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(w) {
		x = -1
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10841568, 4)))
	x = H
h:
	d = base.B2i32(t < x)
	goto a
d:
	if f != -1 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch C + -1 {
	case 0:
		d = 0
		goto a
	case 1:
		goto j
	default:
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(n) {
		o = -1
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 10841592, 4)))
	o = E
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(q) {
		r = -1
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10841592, 4)))
	r = F
l:
	return base.B2i32(o < r)
i:
	if g != -1 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch D + -1 {
	case 0:
		d = 1
		goto a
	case 1:
		goto m
	default:
		goto b
	}
j:
	return 1
m:
	return 0
}
func Fn30411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, c, n, e, f, g, h, k, o, q, d i
	var r, s, t, w, x, y, z, A j
	l = m.G0
	b = l - 32
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = s
	c = Fn30412(m, l0, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = c + 8
	f = b + 16
	if c != l1+-24 {
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = w
a:
	m.G0 = b + 32
	return
b:
	return
c:
	g = l1 + -16
	x = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = x
	h = l1 + -8
	y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(g))) = z
	d = 24
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8)))
	*J(p.Add(a, u(h))) = A
	k = c + d
	o = base.I32_div_s(k-l0, d)
	Fn30413(m, l0, k, l2, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn30940(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, f, c, k, o, l i
	var d, e, n j
	g = 0
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = d
	*J(p.Add(a, v(u(l0))+16)) = d
	*I(p.Add(a, u(l0))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = d
	*J(p.Add(a, v(u(l0))+40)) = d
	h = 10841320
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
	f = g
	for {
		c = l0 + f
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = e
		n = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = n
		k = 56
		*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = e
		o = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 1))) = b(o)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = n
		l = f + k
		if l != 112 {
			f = l
			continue
		}
		break
		break
	}
	return l0
}
func Fn31364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, q, r, s, t, w, b, x, c, y, f, g, h, z i
	var k, l, A, B, C, D, E, F, G, e, H i
	var K, L j
	n = m.G0
	d = n - 32
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	r = Fn31365(m, l0, (o-q)>>5+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	b = Fn31366(m, d+12, r, (t-w)>>5, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10842776
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, v(u(b))+8)) = c + 32
	f = 24
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*I(p.Add(a, v(u(c))+8)) = 10841320
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = K
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(b))+4))
	k = z + (g - h)
	Fn31371(m, l0, g, h, k)
	a = m.M
	*I(p.Add(a, v(u(b))+4)) = k
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = l
	A = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+4)) = l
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
	Fn31372(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, H-e)
	a = m.M
b:
	m.G0 = d + 32
	return G
a:
	return 0
}
func Fn31378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, k, o, e, b, q, l, n, g i
	var h, r, s d
	var t, w, x j
	if l0 == l1 {
		goto a
	}
	f = 0
	c = l0
c:
	k = c + 32
	if k == l1 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	r = *D(p.Add(a, v(u(c))+24))
	if base.F64_gt(h, r) == 0 {
		goto d
	}
	t = *J(p.Add(a, v(u(c))+48))
	o = *I(p.Add(a, v(u(c))+32))
	e = f
e:
	b = l0 + e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = q
	l = b + 16
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = x
	if e != 0 {
		goto f
	}
	g = l0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = o
	*J(p.Add(a, u(l))) = t
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = h
d:
	f = f + 32
	c = k
	goto c
a:
	return
b:
	g = l0 + n + 32
	goto g
f:
	n = e + -32
	s = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	if base.F64_gt(h, s) != 0 {
		e = n
		goto e
	}
	goto b
	goto b
}
func Fn31414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, s, t, E, w, F, j, k, G, l, H, J, n, K, L, x i
	var c, f, N, O, P, o, y, z, q, d, b, e, A, B, C, D i
	var g, h i
	r = l0 + 4
	if l1 == r {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if t <= s {
		goto f
	}
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == E {
		n = l1
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w == 0 {
		goto h
	}
	F = Fn31423(m, w)
	a = m.M
	l = F
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if J <= H {
		goto b
	}
	n = l
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l1
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l3
b:
	o = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y != 0 {
		goto l
	}
	g = o
	h = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	return h
f:
	if s <= t {
		goto k
	}
	L = m.G0
	x = 16
	c = L - x
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	Fn31422(m, c+12, 1)
	a = m.M
	f = *I(p.Add(a, v(u(c))+12))
	m.G0 = c + x
	if f == r {
		goto m
	}
	N = *I(p.Add(a, u(l4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if O <= N {
		goto b
	}
m:
	P = *I(p.Add(a, v(u(l1))+4))
	if P != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l1 + 4
h:
	j = l1
o:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j == G {
		j = k
		goto o
	}
	l = k
	goto i
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	return n + 4
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	return f
l:
	z = *I(p.Add(a, u(l4)))
	d = o
	e = y
	q = d
	b = e
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if A <= z {
		goto p
	}
	B = *I(p.Add(a, u(b)))
	if B != 0 {
		d = b
		e = B
		q = d
		b = e
		goto c
	}
	g = b
	h = b
	goto a
d:
	g = b
	h = C
	goto a
p:
	if z <= A {
		g = b
		h = q
		goto a
	}
	C = b + 4
	D = *I(p.Add(a, v(u(b))+4))
	if D != 0 {
		d = C
		e = D
		q = d
		b = e
		goto c
	}
	goto d
	goto d
}
func Fn31626(m *base.Module, l0 int32) {
	a := m.M
	var x, b, h, j, k, l, y, z, n, o, A, C, q, r, D, E i
	var s, F, G, H, d, c, e, f, J, t, w, g, K, L i
	x = m.G0
	b = x - 16
	m.G0 = b
	h = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != j {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		n = z + k&15*248
	} else {
		n = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = n
	*I(p.Add(a, u(h))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = A + C
	r = o + i(u(q)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != o {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		s = E + q&15*248
	} else {
		s = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	H = *I(p.Add(a, v(u(b))+4))
	d = F
	c = G
	for {
		if c == H {
			break
		}
		e = 0
		for {
			if e != 208 {
				g = c + e
				K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+140)), 0, 1))))
				if K != 0 {
				} else {
					L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+141)), 0, 1))))
					if L&1 != 0 {
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(g+136)), 0, 4))) = 0
					}
				}
				e = e + 104
				continue
			}
			break
			break
		}
		f = c + 248
		*I(p.Add(a, v(u(b))+12)) = f
		J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if f-J != 3968 {
			c = f
			continue
		}
		t = d + 4
		*I(p.Add(a, v(u(b))+8)) = t
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		*I(p.Add(a, v(u(b))+12)) = w
		d = t
		c = w
		continue
		break
	}
	m.G0 = b + 16
	return
}
func Fn32988(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, f, c, k, o, l i
	var d, e, n j
	g = 0
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = d
	*J(p.Add(a, v(u(l0))+16)) = d
	*I(p.Add(a, u(l0))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = d
	*J(p.Add(a, v(u(l0))+40)) = d
	h = 10841392
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
	f = g
	for {
		c = l0 + f
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = e
		n = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = n
		k = 56
		*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = e
		o = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 1))) = b(o)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = n
		l = f + k
		if l != 112 {
			f = l
			continue
		}
		break
		break
	}
	return l0
}
func Fn33349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, q, r, s, t, w, b, x, c, y, f, g, h, z i
	var k, l, A, B, C, D, E, F, G, e, H i
	var K, L j
	n = m.G0
	d = n - 32
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	r = Fn33350(m, l0, (o-q)>>5+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	b = Fn33351(m, d+12, r, (t-w)>>5, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10842776
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(c))) = y
	*I(p.Add(a, v(u(b))+8)) = c + 32
	f = 24
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*I(p.Add(a, v(u(c))+8)) = 10841392
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = K
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(b))+4))
	k = z + (g - h)
	Fn33356(m, l0, g, h, k)
	a = m.M
	*I(p.Add(a, v(u(b))+4)) = k
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = l
	A = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, v(u(b))+4)) = l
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
	Fn33357(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, H-e)
	a = m.M
b:
	m.G0 = d + 32
	return G
a:
	return 0
}
func Fn33363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, k, o, e, b, q, l, n, g i
	var h, r, s d
	var t, w, x j
	if l0 == l1 {
		goto a
	}
	f = 0
	c = l0
c:
	k = c + 32
	if k == l1 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	r = *D(p.Add(a, v(u(c))+24))
	if base.F64_gt(h, r) == 0 {
		goto d
	}
	t = *J(p.Add(a, v(u(c))+48))
	o = *I(p.Add(a, v(u(c))+32))
	e = f
e:
	b = l0 + e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = q
	l = b + 16
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = x
	if e != 0 {
		goto f
	}
	g = l0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = o
	*J(p.Add(a, u(l))) = t
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = h
d:
	f = f + 32
	c = k
	goto c
a:
	return
b:
	g = l0 + n + 32
	goto g
f:
	n = e + -32
	s = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	if base.F64_gt(h, s) != 0 {
		e = n
		goto e
	}
	goto b
	goto b
}
func Fn33561(m *base.Module, l0 int32) {
	a := m.M
	var x, b, h, j, k, l, y, z, n, o, A, C, q, r, D, E i
	var s, F, G, H, d, c, e, f, J, t, w, g, K, L i
	x = m.G0
	b = x - 16
	m.G0 = b
	h = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != j {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		n = z + k&15*248
	} else {
		n = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = n
	*I(p.Add(a, u(h))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = A + C
	r = o + i(u(q)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != o {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		s = E + q&15*248
	} else {
		s = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	H = *I(p.Add(a, v(u(b))+4))
	d = F
	c = G
	for {
		if c == H {
			break
		}
		e = 0
		for {
			if e != 208 {
				g = c + e
				K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+140)), 0, 1))))
				if K != 0 {
				} else {
					L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+141)), 0, 1))))
					if L&1 != 0 {
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(g+136)), 0, 4))) = 0
					}
				}
				e = e + 104
				continue
			}
			break
			break
		}
		f = c + 248
		*I(p.Add(a, v(u(b))+12)) = f
		J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if f-J != 3968 {
			c = f
			continue
		}
		t = d + 4
		*I(p.Add(a, v(u(b))+8)) = t
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		*I(p.Add(a, v(u(b))+12)) = w
		d = t
		c = w
		continue
		break
	}
	m.G0 = b + 16
	return
}
func Fn33724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, t, l, C, E, c, w, x, e, F, G, y, f, H i
	var J, n, K, g, L, N, O i
	var P, Q, o, q, z, h, j, k, r, s, R, S, T, U, V, W d
	A = m.G0
	b = A - 32
	m.G0 = b
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = P
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = Q
	B = m.G0
	t = 16
	l = B - t
	m.G0 = l
	C = Fn29441(m, b, b+24, l+15)
	a = m.M
	m.G0 = l + t
	if C != 0 {
		goto b
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	o = *D(p.Add(a, v(u(l2))+8))
	q = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(o, q)
	Fn29844(m, c+8)
	a = m.M
	w = 1
	z = *D(p.Add(a, v(u(c))+8))
	if base.F64_eq(z, d(3.141592653589793)) != 0 {
		e = w
		goto a
	}
	if base.F64_eq(z, d(-3.141592653589793)) != 0 {
		e = w
		goto a
	}
	x = 0
	h = d(6.283185307179586)
	j = base.F64_sub(o, base.F64_mul(base.F64_floor(base.F64_div(o, h)), h))
	k = base.F64_sub(q, base.F64_mul(base.F64_floor(base.F64_div(q, h)), h))
	if base.F64_lt(k, j) != 0 {
		goto c
	}
	r = k
d:
	if base.F64_gt(r, d(3.141592653589793)) == 0 {
		e = x
		goto a
	}
	if base.F64_lt(j, k) != 0 {
		goto e
	}
	s = k
f:
	if base.F64_lt(s, d(3.141592653589793)) == 0 {
		e = x
		goto a
	}
	e = base.F64_gt(base.F64_sub(r, s), d(3.141592653589793))
a:
	m.G0 = c + 16
	if e == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	*I(p.Add(a, v(u(l3))+16)) = F + 1
g:
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(b))) = R
	*I(p.Add(a, v(u(b))+20)) = 0
	G = m.G0
	y = 16
	f = G - y
	m.G0 = f
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_s(H)
	J = Fn29441(m, b, f+8, f+7)
	a = m.M
	m.G0 = f + y
	if J == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = S
	n = 16
	K = m.G0
	g = K - n
	m.G0 = g
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_s(L)
	N = Fn29441(m, b+24, g+8, g+7)
	a = m.M
	m.G0 = g + n
	if N != 0 {
		goto b
	}
h:
	Fn33726(m, b, l1, l2, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	T = *D(p.Add(a, u(b)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, u(l3))) = base.F64_add(T, U)
	V = *D(p.Add(a, v(u(b))+8))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(l3))+8)) = base.F64_add(V, W)
b:
	m.G0 = b + 32
	return
c:
	r = j
	goto d
e:
	s = j
	goto f
i:
	return
}
func Fn33800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, e, g, h, t, k, b, w, f, x i
	var l, n, o j
	var q, r d
	s = m.G0
	c = s - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != g {
		goto b
	}
	l = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = l
	n = 9218868437227405311
	*J(p.Add(a, v(u(l1))+8)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = l
	*J(p.Add(a, v(u(l1))+16)) = n
a:
	m.G0 = c + 16
	return
b:
	h = e + 24
	if h == g {
		t = m.G0
		k = 32
		b = t - k
		m.G0 = b
		o = 9221120237041090560
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = o
		*J(p.Add(a, v(u(b))+16)) = o
		*I(p.Add(a, v(u(b))+8)) = 10841392
		Fn32869(m, e, b+8)
		a = m.M
		q = *D(p.Add(a, v(u(b))+24))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = q
		r = *D(p.Add(a, v(u(b))+16))
		*D(p.Add(a, v(u(l1))+32)) = r
		*D(p.Add(a, v(u(l1))+16)) = q
		*D(p.Add(a, v(u(l1))+8)) = r
		m.G0 = b + k
		goto a
	}
	Fn32868(m, l2, e, h, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	f = e + 48
d:
	if f == g {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = f + -24
	Fn32871(m, l1, c+8, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = f + 24
		goto d
	}
c:
	return
}
func Fn34257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, e, g, h, t, k, b, w, f, x i
	var l, n, o j
	var q, r d
	s = m.G0
	c = s - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != g {
		goto b
	}
	l = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = l
	n = 9218868437227405311
	*J(p.Add(a, u(l1))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = l
	*J(p.Add(a, v(u(l1))+8)) = n
a:
	m.G0 = c + 16
	return
b:
	h = e + 24
	if h == g {
		t = m.G0
		k = 32
		b = t - k
		m.G0 = b
		o = 9221120237041090560
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = o
		*J(p.Add(a, v(u(b))+16)) = o
		*I(p.Add(a, v(u(b))+8)) = 10841392
		Fn32869(m, e, b+8)
		a = m.M
		q = *D(p.Add(a, v(u(b))+24))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = q
		r = *D(p.Add(a, v(u(b))+16))
		*D(p.Add(a, v(u(l1))+16)) = r
		*D(p.Add(a, v(u(l1))+8)) = q
		*D(p.Add(a, u(l1))) = r
		m.G0 = b + k
		goto a
	}
	Fn34260(m, l2, e, h, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	f = e + 48
d:
	if f == g {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = f + -24
	Fn34261(m, l1, c+8, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = f + 24
		goto d
	}
c:
	return
}
func Fn34280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, e, g, h, t, k, b, w, f, x i
	var l, n, o j
	var q, r d
	s = m.G0
	c = s - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != g {
		goto b
	}
	l = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = l
	n = 9218868437227405311
	*J(p.Add(a, u(l1))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = l
	*J(p.Add(a, v(u(l1))+8)) = n
a:
	m.G0 = c + 16
	return
b:
	h = e + 24
	if h == g {
		t = m.G0
		k = 32
		b = t - k
		m.G0 = b
		o = 9221120237041090560
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = o
		*J(p.Add(a, v(u(b))+16)) = o
		*I(p.Add(a, v(u(b))+8)) = 10841392
		Fn32869(m, e, b+8)
		a = m.M
		q = *D(p.Add(a, v(u(b))+24))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = q
		r = *D(p.Add(a, v(u(b))+16))
		*D(p.Add(a, v(u(l1))+16)) = r
		*D(p.Add(a, v(u(l1))+8)) = q
		*D(p.Add(a, u(l1))) = r
		m.G0 = b + k
		goto a
	}
	Fn34260(m, l2, e, h, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	f = e + 48
d:
	if f == g {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = f + -24
	Fn34261(m, l1, c+8, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = f + 24
		goto d
	}
c:
	return
}
func Fn34797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, d, e, f, w, x, y i
	var g, z, A, B, C, D, h, E, F, G, H, J, K, L, N, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if o == c {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto c
	}
	d = 24
	e = 0
d:
	f = e + 1
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(w-x, i(24))
	if u(y) <= u(f) {
		goto b
	}
	g = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 88, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = g
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	h = D + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = d + 24
		e = f
		goto d
	}
	b = g
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 136, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn34801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, d, e, f, w, x, y i
	var g, z, A, B, C, D, h, E, F, G, H, J, K, L, N, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if o == c {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto c
	}
	d = 24
	e = 0
d:
	f = e + 1
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(w-x, i(24))
	if u(y) <= u(f) {
		goto b
	}
	g = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 88, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = g
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	h = D + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = d + 24
		e = f
		goto d
	}
	b = g
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 136, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn34806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, d, e, f, w, x, y i
	var g, z, A, B, C, D, h, E, F, G, H, J, K, L, N, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if o == c {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto c
	}
	d = 20
	e = 0
d:
	f = e + 1
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(w-x, i(20))
	if u(y) <= u(f) {
		goto b
	}
	g = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = g
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	h = D + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = d + 20
		e = f
		goto d
	}
	b = g
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 144, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn34816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, d, e, f, w, x, y i
	var g, z, A, B, C, D, h, E, F, G, H, J, K, L, N, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if o == c {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto c
	}
	d = 20
	e = 0
d:
	f = e + 1
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(w-x, i(20))
	if u(y) <= u(f) {
		goto b
	}
	g = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = g
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	h = D + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = d + 20
		e = f
		goto d
	}
	b = g
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 144, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn34827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, d, e, f, w, x, y i
	var g, z, A, B, C, D, h, E, F, G, H, J, K, L, N, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if o == c {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto c
	}
	d = 44
	e = 0
d:
	f = e + 1
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(w-x, i(44))
	if u(y) <= u(f) {
		goto b
	}
	g = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = g
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	h = D + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = d + 44
		e = f
		goto d
	}
	b = g
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 152, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn34837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, d, e, f, w, x, y i
	var g, z, A, B, C, D, h, E, F, G, H, J, K, L, N, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if o == c {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto c
	}
	d = 44
	e = 0
d:
	f = e + 1
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(w-x, i(44))
	if u(y) <= u(f) {
		goto b
	}
	g = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = g
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	h = D + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = d + 44
		e = f
		goto d
	}
	b = g
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 152, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn35268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, b, f, q, r, s, t, w, x, y, g i
	var z, c, h, A, B, C, D, E, F, G, d i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 7 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	b = o
d:
	f = base.B2i32(b != e)
	if b == e {
		d = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = Fn35268(m, l0, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = b + 4
		goto d
	}
	d = f
b:
	return d
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 7 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	z = *I(p.Add(a, v(u(l2))+4))
	c = z
f:
	h = base.B2i32(c != g)
	if c == g {
		d = h
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = Fn35268(m, l0, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = c + 4
		goto f
	}
	d = h
	goto b
a:
	return 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
}
func Fn35301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, b, f, q, r, s, t, w, x, y, g i
	var z, c, h, A, B, C, D, E, F, G, d i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 7 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	b = o
d:
	f = base.B2i32(b != e)
	if b == e {
		d = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = Fn35301(m, l0, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = b + 4
		goto d
	}
	d = f
b:
	return d
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 7 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	z = *I(p.Add(a, v(u(l2))+4))
	c = z
f:
	h = base.B2i32(c != g)
	if c == g {
		d = h
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = Fn35301(m, l0, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = c + 4
		goto f
	}
	d = h
	goto b
a:
	return 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
}
func Fn37241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, y, z, f, g, h, A, j, k, B, l, C, D, n i
	var E, o, q, F, r, s, G, t, w, H, x, d i
	e = 32
	b = l2 + e
	c = l1 + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if y != z {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	if f != g {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(h) {
		j = -1
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10888548, 4)))
	j = A
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(k) {
		l = -1
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 10888548, 4)))
	l = B
f:
	return base.B2i32(j < l)
a:
	return d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(s) {
		t = -1
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10888548, 4)))
	t = G
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(w) {
		x = -1
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10888548, 4)))
	x = H
h:
	d = base.B2i32(t < x)
	goto a
d:
	if f != -1 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch C + -1 {
	case 0:
		d = 0
		goto a
	case 1:
		goto j
	default:
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(n) {
		o = -1
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 10888572, 4)))
	o = E
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(q) {
		r = -1
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10888572, 4)))
	r = F
l:
	return base.B2i32(o < r)
i:
	if g != -1 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch D + -1 {
	case 0:
		d = 1
		goto a
	case 1:
		goto m
	default:
		goto b
	}
j:
	return 1
m:
	return 0
}
func Fn37263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, y, z, f, g, h, A, j, k, B, l, C, D, n i
	var E, o, q, F, r, s, G, t, w, H, x, d i
	e = 88
	b = l2 + e
	c = l1 + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if y != z {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if f != g {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(h) {
		j = -1
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10888548, 4)))
	j = A
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(k) {
		l = -1
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 10888548, 4)))
	l = B
f:
	return base.B2i32(j < l)
a:
	return d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(s) {
		t = -1
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10888548, 4)))
	t = G
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(w) {
		x = -1
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10888548, 4)))
	x = H
h:
	d = base.B2i32(t < x)
	goto a
d:
	if f != -1 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch C + -1 {
	case 0:
		d = 0
		goto a
	case 1:
		goto j
	default:
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(n) {
		o = -1
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 10888572, 4)))
	o = E
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 5 < u(q) {
		r = -1
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10888572, 4)))
	r = F
l:
	return base.B2i32(o < r)
i:
	if g != -1 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch D + -1 {
	case 0:
		d = 1
		goto a
	case 1:
		goto m
	default:
		goto b
	}
j:
	return 1
m:
	return 0
}
func Fn37560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, c, h, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z j
	_, _, _ = q, t, x
	d = m.G0
	b = d - 32
	m.G0 = b
	Fn30488(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	c = g
c:
	if c == f {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843264
	*I(p.Add(a, v(u(b))+8)) = 10843180
	h = 0
	*I(p.Add(a, v(u(b))+20)) = h
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = k
	Fn37559(m, c, b+8, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+12))
	o = *I(p.Add(a, v(u(b))+16))
	if n == o {
		goto e
	}
	q = Fn34750(m, l1, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
e:
	x = Fn30458(m, b+8)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = c + 24
		goto c
	}
a:
	return
d:
	m.G0 = b + 32
	return
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn30458(m, b+8)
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
func Fn39819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, e, k, l, n, o, q, f, r, s, t, w, x i
	var y, z i
	var A d
	var B j
	_, _ = w, y
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn40060(m, l0, l2, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+8))
	e = *I(p.Add(a, v(u(b))+4))
	k = base.I32_div_s(c-e, i(24))
	if u(k) < 4 {
		f = 2
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(A, d(0)) == 0 {
		goto e
	}
	l = Fn40076(m, l1, e, c, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
b:
	if c == e {
		goto c
	}
	if f != 2 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+4))
	Fn39776(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	y = Fn29799(m, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	m.G0 = b + 16
	return f
a:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn29799(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
d:
	return 0
e:
	o = Fn40077(m, l1, c, e, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn40209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, t, b, h, w, j, x, y, q, c, f, k, z, e, l, A i
	var r, n, B, s, C, g i
	var E, F, G, H, I, K, L, N d
	o = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(b))) = H
	h = 16
	w = m.G0
	j = w - h
	m.G0 = j
	x = Fn29441(m, b+24, b+h, j+15)
	a = m.M
	m.G0 = j + h
	if x != 0 {
		g = o
		goto a
	}
	y = m.G0
	q = 16
	c = y - q
	m.G0 = c
	I = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_abs(I)
	*J(p.Add(a, u(c))) = 4614256656552045848
	f = Fn29370(m, c+8, c)
	a = m.M
	m.G0 = c + q
	k = 16
	z = m.G0
	e = z - k
	m.G0 = e
	K = *D(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_abs(K)
	*J(p.Add(a, u(e))) = 4614256656552045848
	l = Fn29370(m, e+8, e)
	a = m.M
	m.G0 = e + k
	if f == 0 {
		goto c
	}
	if l != 0 {
		g = o
		goto a
	}
c:
	A = m.G0
	r = 16
	n = A - r
	m.G0 = n
	B = Fn29441(m, b+8, b, n+15)
	a = m.M
	m.G0 = n + r
	if B == 0 {
		goto d
	}
	s = Fn40137(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if l|(f|s) == 0 {
		goto b
	}
	g = f & (s ^ 1)
a:
	m.G0 = b + 32
	return g
b:
	L = *D(p.Add(a, v(u(b))+24))
	N = *D(p.Add(a, v(u(b))+16))
	g = base.F64_gt(L, N)
	goto a
d:
	if f|l != 0 {
		g = f
		goto a
	}
	goto b
e:
	return 0
}
func Fn40418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, c, n, d, e, f, g, h, o, q, j, k, r i
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		e = l1
	} else {
		if c == l3 {
			e = l1
		} else {
			d = l3 - c
			if d == 0 {
			} else {
				base.MemoryCopy(m, l1, c, d)
			}
			e = l1 + d
		}
	}
	if l3 == 0 {
	} else {
		f = c + n*24
		if l3 == f {
		} else {
			g = f - l3
			if g == 0 {
			} else {
				base.MemoryCopy(m, e, l3, g)
			}
		}
	}
	h = 0
	*I(p.Add(a, v(u(b))+4)) = h
	if c == h {
	} else {
		o = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, o, q*24)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	j = b + 4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if k == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
		Fn9018(m, k, r*24)
		a = m.M
	}
	m.G0 = b + 16
	return
}
func Fn42335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, T, t, w, U, V, W, X, f, L, b, Y, x, y, Z, aa d
	var ab, ac, g, ad, z, A, ae, af, ag, ah, h, N, O, P, ai, c d
	var aj, B, C, ak, al, am, an, k, ao, E, F, ap, aq, ar, as, l d
	var Q d
	var at, n, G, au, R, S, av, o, H, aw, ax, q, I, ay, az, r i
	var J, aA, aB, s, K, aC i
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	at = m.G0
	n = at - 16
	m.G0 = n
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto f
	}
	if u(G) < 1045430272 {
		f = e
		goto a
	}
	T = Fn11985(m, e, d(0), 0)
	a = m.M
	f = T
a:
	m.G0 = n + 16
	if base.F64_lt(e, d(0)) != 0 {
		goto g
	}
	L = d(2.67595)
h:
	R = -21
	b = e
i:
	S = R + 1
	if S == 0 {
		P = b
		goto j
	}
	av = m.G0
	o = av - 16
	m.G0 = o
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto k
	}
	if u(H) < 1044816030 {
		g = d(1)
		goto b
	}
	Y = Fn11982(m, b, d(0))
	a = m.M
	g = Y
b:
	m.G0 = o + 16
	ax = m.G0
	q = ax - 16
	m.G0 = q
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto l
	}
	if u(I) < 1045430272 {
		h = b
		goto c
	}
	ad = Fn11985(m, b, d(0), 0)
	a = m.M
	h = ad
c:
	m.G0 = q + 16
	N = base.F64_div(base.F64_sub(base.F64_add(b, h), base.F64_mul(f, L)), base.F64_add(g, d(1)))
	O = base.F64_sub(b, N)
	if base.F64_lt(base.F64_abs(N), d(1e-07)) == 0 {
		R = S
		b = O
		goto i
	}
	P = O
j:
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = base.F64_mul(P, d(0.5))
	az = m.G0
	r = az - 16
	m.G0 = r
	J = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(J) {
		goto m
	}
	if u(J) < 1044816030 {
		k = d(1)
		goto d
	}
	aj = Fn11982(m, c, d(0))
	a = m.M
	k = aj
d:
	m.G0 = r + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(ai, d(0.85)), k)
	aB = m.G0
	s = aB - 16
	m.G0 = s
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto n
	}
	if u(K) < 1045430272 {
		l = c
		goto e
	}
	ao = Fn11985(m, c, d(0), 0)
	a = m.M
	l = ao
e:
	m.G0 = s + 16
	if base.F64_lt(c, d(0)) != 0 {
		goto o
	}
	Q = d(1.75859)
p:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(l, Q)
	return
f:
	if !(u(G) < 2146435072) {
		f = base.F64_sub(e, e)
		goto a
	}
	au = Fn11984(m, e, n)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	w = *D(p.Add(a, u(n)))
	switch au & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	U = Fn11985(m, w, t, 1)
	a = m.M
	f = U
	goto a
s:
	X = Fn11982(m, w, t)
	a = m.M
	f = base.F64_neg(X)
	goto a
r:
	W = Fn11985(m, w, t, 1)
	a = m.M
	f = base.F64_neg(W)
	goto a
q:
	V = Fn11982(m, w, t)
	a = m.M
	f = V
	goto a
g:
	L = d(2.43763)
	goto h
k:
	if !(u(H) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	aw = Fn11984(m, b, o)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	y = *D(p.Add(a, u(o)))
	switch aw & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	Z = Fn11982(m, y, x)
	a = m.M
	g = Z
	goto b
v:
	ac = Fn11985(m, y, x, 1)
	a = m.M
	g = ac
	goto b
u:
	ab = Fn11982(m, y, x)
	a = m.M
	g = base.F64_neg(ab)
	goto b
t:
	aa = Fn11985(m, y, x, 1)
	a = m.M
	g = base.F64_neg(aa)
	goto b
l:
	if !(u(I) < 2146435072) {
		h = base.F64_sub(b, b)
		goto c
	}
	ay = Fn11984(m, b, q)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	A = *D(p.Add(a, u(q)))
	switch ay & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	ae = Fn11985(m, A, z, 1)
	a = m.M
	h = ae
	goto c
y:
	ah = Fn11982(m, A, z)
	a = m.M
	h = base.F64_neg(ah)
	goto c
x:
	ag = Fn11985(m, A, z, 1)
	a = m.M
	h = base.F64_neg(ag)
	goto c
w:
	af = Fn11982(m, A, z)
	a = m.M
	h = af
	goto c
m:
	if !(u(J) < 2146435072) {
		k = base.F64_sub(c, c)
		goto d
	}
	aA = Fn11984(m, c, r)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	C = *D(p.Add(a, u(r)))
	switch aA & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	ak = Fn11982(m, C, B)
	a = m.M
	k = ak
	goto d
B:
	an = Fn11985(m, C, B, 1)
	a = m.M
	k = an
	goto d
A:
	am = Fn11982(m, C, B)
	a = m.M
	k = base.F64_neg(am)
	goto d
z:
	al = Fn11985(m, C, B, 1)
	a = m.M
	k = base.F64_neg(al)
	goto d
n:
	if !(u(K) < 2146435072) {
		l = base.F64_sub(c, c)
		goto e
	}
	aC = Fn11984(m, c, s)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	F = *D(p.Add(a, u(s)))
	switch aC & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	ap = Fn11985(m, F, E, 1)
	a = m.M
	l = ap
	goto e
E:
	as = Fn11982(m, F, E)
	a = m.M
	l = base.F64_neg(as)
	goto e
D:
	ar = Fn11985(m, F, E, 1)
	a = m.M
	l = base.F64_neg(ar)
	goto e
C:
	aq = Fn11982(m, F, E)
	a = m.M
	l = aq
	goto e
o:
	Q = d(1.93052)
	goto p
}
func Fn42964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, o, r, b, s, c, t, w, x, y, z, A, B, C, E i
	var F, g, n, G, H, K, L i
	var h, N, k, l, O, P, Q, R, e d
	var T, U, V j
	_ = C
	q = m.G0
	f = q - 16
	m.G0 = f
	o = Fn9012(m, 304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	b = Fn41958(m, o, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10980196
	c = Fn9646(m, f+4, 114676)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = Fn41900(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	F = m.G0
	g = F - 16
	m.G0 = g
	n = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(n) {
		goto f
	}
	if u(n) < 1044816030 {
		e = d(1)
		goto a
	}
	N = Fn11982(m, h, d(0))
	a = m.M
	e = N
a:
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8))) = e
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto g
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
g:
	*I(p.Add(a, u(b))) = 10979732
	*J(p.Add(a, v(u(b))+32)) = 0
	m.G0 = f + 16
	return b
b:
	E = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, o, 304)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
d:
	return 0
c:
	B = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	C = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
e:
	x = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto c
f:
	if !(u(n) < 2146435072) {
		e = base.F64_sub(h, h)
		goto a
	}
	G = Fn11984(m, h, g)
	a = m.M
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	l = *D(p.Add(a, u(g)))
	switch G & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	O = Fn11982(m, l, k)
	a = m.M
	e = O
	goto a
k:
	R = Fn11985(m, l, k, 1)
	a = m.M
	e = R
	goto a
j:
	Q = Fn11982(m, l, k)
	a = m.M
	e = base.F64_neg(Q)
	goto a
i:
	P = Fn11985(m, l, k, 1)
	a = m.M
	e = base.F64_neg(P)
	goto a
}
func Fn42972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, o, r, b, s, c, t, w, x, y, z, A, B, C, E i
	var F, g, n, G, H, K, L i
	var h, N, k, l, O, P, Q, R, e d
	var T, U, V j
	_ = C
	q = m.G0
	f = q - 16
	m.G0 = f
	o = Fn9012(m, 304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	b = Fn41958(m, o, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10980360
	c = Fn9646(m, f+4, 1071258)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = Fn41900(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	F = m.G0
	g = F - 16
	m.G0 = g
	n = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(n) {
		goto f
	}
	if u(n) < 1044816030 {
		e = d(1)
		goto a
	}
	N = Fn11982(m, h, d(0))
	a = m.M
	e = N
a:
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8))) = e
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto g
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
g:
	*I(p.Add(a, u(b))) = 10980360
	*J(p.Add(a, v(u(b))+32)) = 0
	m.G0 = f + 16
	return b
b:
	E = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, o, 304)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
d:
	return 0
c:
	B = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	C = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
e:
	x = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto c
f:
	if !(u(n) < 2146435072) {
		e = base.F64_sub(h, h)
		goto a
	}
	G = Fn11984(m, h, g)
	a = m.M
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	l = *D(p.Add(a, u(g)))
	switch G & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	O = Fn11982(m, l, k)
	a = m.M
	e = O
	goto a
k:
	R = Fn11985(m, l, k, 1)
	a = m.M
	e = R
	goto a
j:
	Q = Fn11982(m, l, k)
	a = m.M
	e = base.F64_neg(Q)
	goto a
i:
	P = Fn11985(m, l, k, 1)
	a = m.M
	e = base.F64_neg(P)
	goto a
}
func Fn43551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, e, h, c, f, k, l, n, o, q i
	var d, r j
	_, _ = k, o
	g = l1
	e = 0
	h = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = 10996380
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = e
	*I(p.Add(a, v(u(l0))+72)) = l2
	*I(p.Add(a, v(u(l0))+40)) = 11000552
	*I(p.Add(a, v(u(l0))+8)) = 11000240
	c = l0 + 4
	*I(p.Add(a, v(u(l0))+12)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = l0 + 40
	*I(p.Add(a, v(u(l0))+80)) = c
	f = l0 + 8
	*I(p.Add(a, v(u(l0))+68)) = f
	*I(p.Add(a, v(u(l0))+64)) = c
	k = Fn52582(m, l0+96, 4, 17818768)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		r = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = h
		o = Fn43955(m, f)
		a = m.M
		q = m.ExcPending
		if q != 0 {
		} else {
			{
				m.ExcTag = u(n)
				m.ExcVals[0] = v(r)
				m.ExcPending = 1
			}
		}
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = 0
	*I(p.Add(a, v(u(l0))+276)) = 9359917
	*B(p.Add(a, v(u(l0))+272)) = b(g)
	return l0
}
func Fn43690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, e, h, c, f, k, l, n, o, q i
	var d, r j
	_, _ = k, o
	g = l1
	e = 0
	h = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = 10997248
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = e
	*I(p.Add(a, v(u(l0))+72)) = l2
	*I(p.Add(a, v(u(l0))+40)) = 11000552
	*I(p.Add(a, v(u(l0))+8)) = 11000208
	c = l0 + 4
	*I(p.Add(a, v(u(l0))+12)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = l0 + 40
	*I(p.Add(a, v(u(l0))+80)) = c
	f = l0 + 8
	*I(p.Add(a, v(u(l0))+68)) = f
	*I(p.Add(a, v(u(l0))+64)) = c
	k = Fn52582(m, l0+96, 4, 17818768)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		r = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = h
		o = Fn43955(m, f)
		a = m.M
		q = m.ExcPending
		if q != 0 {
		} else {
			{
				m.ExcTag = u(n)
				m.ExcVals[0] = v(r)
				m.ExcPending = 1
			}
		}
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = 0
	*I(p.Add(a, v(u(l0))+276)) = 9359917
	*B(p.Add(a, v(u(l0))+272)) = b(g)
	return l0
}
func Fn44368(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, t, w, b, j, x, y, k, c, l, z, n i
	var o, q, r, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = 11003180
	*I(p.Add(a, u(l0))) = 11003136
	d = *I(p.Add(a, v(u(l0))+92))
	if d == 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
a:
	e = 0
	*I(p.Add(a, v(u(l0))+92)) = e
	f = *I(p.Add(a, v(u(l0))+104))
	if f == e {
		goto b
	}
	Fn9058(m, f)
	a = m.M
b:
	g = 0
	*I(p.Add(a, v(u(l0))+104)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if h == g {
		goto c
	}
	t = Fn44910(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	Fn9018(m, t, 96)
	a = m.M
c:
	b = *I(p.Add(a, v(u(l0))+268))
	if b == 0 {
		goto e
	}
	j = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	Fn44942(m, b+48, x)
	a = m.M
	y = *I(p.Add(a, v(u(b))+32))
	Fn44947(m, b+20, y)
	a = m.M
	k = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = j
	if k == j {
		goto f
	}
	Fn9058(m, k)
	a = m.M
f:
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+8)) = c
	Fn9058(m, c)
	a = m.M
g:
	Fn9018(m, b, 64)
	a = m.M
e:
	*I(p.Add(a, v(u(l0))+136)) = 11011844
	l = *I(p.Add(a, v(u(l0))+140))
	if l == 0 {
		goto h
	}
	z = i(*B(p.Add(a, v(u(l0))+144)))
	if z != 1 {
		goto i
	}
	Fn9058(m, l)
	a = m.M
i:
	*I(p.Add(a, v(u(l0))+140)) = 0
h:
	*I(p.Add(a, u(l0))) = 11144928
	n = *I(p.Add(a, v(u(l0))+92))
	if n == 0 {
		goto j
	}
	Fn9058(m, n)
	a = m.M
j:
	o = 0
	*I(p.Add(a, v(u(l0))+92)) = o
	q = *I(p.Add(a, v(u(l0))+104))
	if q == o {
		goto k
	}
	Fn9058(m, q)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+104)) = 0
	r = l0 + 112
	Fn52628(m, r)
	a = m.M
	s = l0 + 124
	Fn52628(m, s)
	a = m.M
	Fn52627(m, s)
	a = m.M
	Fn52627(m, r)
	a = m.M
	return l0
d:
	return 0
}
func Fn44855(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var G, H, q, J, r, s, g, t, K, h, e, L, w, j, x, k i
	var N, O, P, Q, R, S, y, c, T, z, V, W, f, l, X, n i
	var o, Y, A, Z, C, D, E, F i
	_, _, _, _ = H, O, T, Z
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = Fn9559(m, G+4, 0)
	a = m.M
	q = l0 + 12
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, v(u(l0))+8))
	if r < 0 {
		goto c
	}
	s = r
d:
	g = 0
e:
	if g <= s+-1 {
		goto f
	}
	t = *I(p.Add(a, u(l0)))
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(K)
	h = t + 4
g:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	w = 0
	j = e & 2147483647
	if j == 1 {
		goto h
	}
	x = e + -1
i:
	if j == 2147483647 {
		goto j
	}
	k = x
k:
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(e), base.Ui32(k)))
	if e != N {
		goto g
	}
	if k != 0 {
		goto b
	}
	if L != 0 {
		goto l
	}
	if -1 < e {
		goto b
	}
l:
	O = Fn9368(m, h, j)
	a = m.M
b:
	P = *I(p.Add(a, v(u(l0))+8))
	if -1 < P {
		goto m
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, Q)
	a = m.M
m:
	return l0
c:
	s = J
	goto d
f:
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, v(u(l0))+8))
	if S < 0 {
		goto n
	}
	y = q
o:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y+g<<2)), 0, 4)))
	if c == 0 {
		goto p
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = c + 28
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if V == 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if W == 0 {
		goto a
	}
	f = c + 40
q:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(l), base.Ui32(l|-2147483648)))
	if l != X {
		goto q
	}
	n = c + 36
r:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(o), base.Ui32(o+1)))
	if o != Y {
		goto r
	}
	A = 2147483647
	Z = Fn9368(m, n, A)
	a = m.M
	C = *I(p.Add(a, u(f)))
	if C&A == 0 {
		goto a
	}
	D = C
s:
	E = 0
	Fn9503(m, f, E, D, E)
	a = m.M
	F = *I(p.Add(a, u(f)))
	if F&2147483647 != 0 {
		D = F
		goto s
	}
a:
	Fn9058(m, c)
	a = m.M
p:
	g = g + 1
	goto e
h:
	x = w
	goto i
j:
	k = w
	goto k
n:
	y = R
	goto o
}
func Fn44864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, b, c, o, q, r, e, s, t, w, x, y, f, g, h i
	var k, l i
	var z, A j
	_ = w
	n = m.G0
	d = 16
	b = n - d
	m.G0 = b
	c = Fn52206(m, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	l = 2
c:
	m.G0 = b + 16
	return l
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(c))) = z
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, v(u(l0))+8))
	if r < 0 {
		goto d
	}
	e = l0 + 12
e:
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+s<<2+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	w = Fn44865(m, t, l1+8, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	h = *I(p.Add(a, v(u(b))+12))
	k = 0
	*I(p.Add(a, v(u(b))+12)) = k
	if h == k {
		goto g
	}
	Fn9058(m, h)
	a = m.M
g:
	l = 0
	goto c
a:
	return 0
d:
	e = q
	goto e
f:
	y = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = 0
	*I(p.Add(a, v(u(b))+12)) = g
	if f == g {
		goto h
	}
	Fn9058(m, f)
	a = m.M
h:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn45108(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, f, d, r, s, c, g, h, j, t, e, k, l, n, o i
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))) = b(q)
	*I(p.Add(a, u(l0))) = 11014072
	f = l0 + 140
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if d == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn45103(m, f, r)
		a = m.M
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn45103(m, f, s)
		a = m.M
		Fn9018(m, d, 24)
		a = m.M
	}
	c = l0 + 88
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(c))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(c))+8)) = j
		*I(p.Add(a, v(u(c))+4)) = j
		t = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+12)) = t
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
	*I(p.Add(a, v(u(l0))+72)) = 11014576
	*I(p.Add(a, v(u(l0))+52)) = 11014108
	l = *I(p.Add(a, v(u(l0))+80))
	if l == 0 {
	} else {
		Fn9058(m, l)
		a = m.M
	}
	n = 0
	*I(p.Add(a, v(u(l0))+84)) = n
	*J(p.Add(a, v(u(l0))+76)) = 0
	*I(p.Add(a, v(u(l0))+56)) = 11014160
	o = *I(p.Add(a, v(u(l0))+64))
	if o == n {
	} else {
		Fn9058(m, o)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+68)) = 0
	*J(p.Add(a, v(u(l0))+60)) = 0
	return l0
}
func Fn45600(m *base.Module, l0 int32, l1 int32) {
	var z u
	a := m.M
	var o, A, C, q, r, c, f, D, E, F, G, H, J, K, L, s i
	var g, t, h, j, N, k, w, O, e, d, P, x, l, y, n, Q i
	var R i
	_, _, _ = A, G, R
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = Fn9563(m, o+4, 0)
	a = m.M
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(C)
	q = *I(p.Add(a, u(l0)))
	r = l0 + 4
	if q == r {
		goto a
	}
	c = q
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if f != l1 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
f:
	G = Fn45610(m, l0, c)
	a = m.M
	H = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < H {
		goto g
	}
	J = *I(p.Add(a, v(u(c))+16))
	K = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, J, K&2147483647)
	a = m.M
g:
	Fn9018(m, c, 32)
	a = m.M
	Fn45599(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	w = *I(p.Add(a, v(u(l0))+24))
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(O)
	e = w + 4
h:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = 0
	l = d & 2147483647
	if l == 1 {
		goto i
	}
	y = d + -1
j:
	if l == 2147483647 {
		goto k
	}
	n = y
l:
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(d), base.Ui32(n)))
	if d != Q {
		goto h
	}
	if n != 0 {
		goto c
	}
	if P != 0 {
		goto m
	}
	if -1 < d {
		goto c
	}
m:
	R = Fn9368(m, e, l)
	a = m.M
c:
	return
e:
	s = *I(p.Add(a, v(u(c))+4))
	if s == 0 {
		goto n
	}
	g = s
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		g = t
		goto o
	}
	k = g
p:
	if k != r {
		c = k
		goto d
	}
	goto a
b:
	return
n:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != N {
		h = j
		goto q
	}
	k = j
	goto p
i:
	y = x
	goto j
k:
	n = x
	goto l
}
func Fn45708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, d, q, r, e, b, c, h, s, t, j, k, w, l i
	var x, f i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	if -1 < o {
		goto b
	}
	g = n
c:
	if u(l1) <= u(g) {
		f = 0
		goto a
	}
	d = Fn52206(m, l1*536, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if d == 0 {
		f = 1
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto e
	}
	b = e
f:
	if b == 0 {
		l = e
		goto g
	}
	c = 0
	h = b
h:
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+4))
	if t < 0 {
		goto i
	}
	j = l0 + 8
j:
	base.MemoryCopy(m, d+c, j+c, i(536))
	k = h + -1
	if k != 0 {
		c = c + 536
		h = k
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+4))
	l = w
g:
	if -1 < l {
		goto k
	}
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, x)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	f = 0
a:
	return f
b:
	g = 1
	goto c
d:
	return 0
e:
	b = r
	goto f
i:
	j = s
	goto j
}
func Fn45759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, q, r, s, t, w, x, y, z, g, c, d, h, e i
	var b, j, f, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	if l != 64 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l3)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l3)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+z)), 204, 1))))
	if g == 254 {
		goto c
	}
	c = g
d:
	if c == 0 {
		goto a
	}
	d = 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3+68+d<<2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if e == 0 {
		goto f
	}
	b = e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l1
	j = *I(p.Add(a, v(u(b))+8))
	if j != 0 {
		b = j
		goto g
	}
	f = *I(p.Add(a, v(u(l1))+52))
	if f == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b
h:
	*I(p.Add(a, v(u(l1))+52)) = e
	*I(p.Add(a, v(u(b))+8)) = f
f:
	*I(p.Add(a, v(u(h))+16)) = 0
	k = d + 1
	if k != c {
		d = k
		goto e
	}
a:
	return
b:
	return
c:
	c = 1
	goto d
}
func Fn45997(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, e, f, c, o, q, g, d, r, h, s, t, w, x, y i
	var z, A, B, k, l i
	var C j
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != f {
		goto a
	}
	l = 0
b:
	m.G0 = b + 16
	return l
a:
	c = e
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if q < 0 {
		goto d
	}
	g = c
e:
	d = Fn9646(m, b+4, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	h = Fn45996(m, l0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, A, B&2147483647)
	a = m.M
h:
	k = c + 12
	if h|base.B2i32(k == f) == 0 {
		c = k
		goto c
	}
	l = h
	goto b
g:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < w {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, x, y&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
f:
	return 0
d:
	g = o
	goto e
}
func Fn46208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46172(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46174(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46175(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46177(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46059(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46061(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46185(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46187(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46178(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46180(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46182(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46184(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46188(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46190(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46191(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46193(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46091(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46093(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46099(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46101(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46106(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46108(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46196(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46198(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46199(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46201(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46202(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46204(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46128(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46130(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, r, b, s, t, w, k, d, l, e, x, n, f i
	var g, y, z i
	var A j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	if u(l1) <= u((q-h)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	b = Fn46135(m, c+12, l1, (r-h)>>2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = w - k
	l = t - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(b))+12)) = x
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = f + (n-f+3)&-4
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, y-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn46137(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn46728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, A, l, g, C, D, n, o, E, F, q, G, K, L, N, j i
	var d, O, r, P, Q, s, e, t, w, R, k, f, x, y, z, T i
	var U, V, W i
	c = Fn16235(m, 424, l1, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if l != 0 {
		goto c
	}
	g = l0 + 32
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	n = *I(p.Add(a, v(u(l0))+44))
	if n != 0 {
		j = n
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+28))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	q = o + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
e:
	d = c + 20
	O = 4
	if D < 0 {
		goto f
	}
	r = g
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if Q < 0 {
		goto h
	}
	s = j
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(O)
	e = 0
j:
	t = d + e
	if e == 192 {
		goto k
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+7)), 0, 1))) = b(w)
	if w != 0 {
		e = e + 1
		goto j
	}
l:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	k = 0
	f = e + 8
m:
	x = d + f
	if k == 192 {
		goto n
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	z = 1
	if y != 0 {
		k = k + z
		f = f + z
		goto m
	}
o:
	U = f + -5
	*H(p.Add(a, u(d))) = h(U)
	V = i(*H(p.Add(a, v(u(d))+2)))
	W = f - V + -8
	*H(p.Add(a, v(u(d))+4)) = h(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = 250
	*I(p.Add(a, v(u(c))+416)) = 512947
	*I(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, u(c))) = 4294967306
	return c
a:
	return 0
c:
	g = l
	goto d
f:
	r = C
	goto g
h:
	s = P
	goto i
k:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+7)), 0, 1))) = b(R)
	goto l
n:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(T)
	goto o
}
func Fn46902(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, j, c, k, l, f, n, o, q, r, s, t, w, h, g, x i
	var y, d i
	_ = s
	e = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = l1
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*I(p.Add(a, v(u(c))+12)) = e
	*B(p.Add(a, v(u(c))+11)) = b(e)
	Fn46877(m, l0, c+16, c+12, c+11)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(c))+11)))
	if l != 1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = e
b:
	m.G0 = c + 32
	return d
a:
	return 0
c:
	f = *I(p.Add(a, v(u(c))+12))
	if f == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	d = 0
	goto b
d:
	*I(p.Add(a, v(u(c))+4)) = 0
	s = Fn47833(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	h = 0
	g = Fn47905(m, w, c+16, h, h, c+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto b
	}
	y = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = y
	d = g
	goto b
}
func Fn46978(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, j, c, k, l, f, n, o, q, r, s, t, w, h, g, x i
	var y, d i
	_ = s
	e = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = l1
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*I(p.Add(a, v(u(c))+12)) = e
	*B(p.Add(a, v(u(c))+11)) = b(e)
	Fn46971(m, l0, c+16, c+12, c+11)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(c))+11)))
	if l != 1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = e
b:
	m.G0 = c + 32
	return d
a:
	return 0
c:
	f = *I(p.Add(a, v(u(c))+12))
	if f == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	d = 0
	goto b
d:
	*I(p.Add(a, v(u(c))+4)) = 0
	s = Fn47833(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	h = 0
	g = Fn47914(m, w, c+16, h, h, c+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto b
	}
	y = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = y
	d = g
	goto b
}
func Fn47184(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47185(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47186(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47187(m, l0+64, l1+36, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 60, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47188(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn47196(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47197(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47198(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47199(m, l0+64, l1+36, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 60, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47200(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn47208(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47209(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47210(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47211(m, l0+64, l1+40, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47212(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn47220(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47221(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47222(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47223(m, l0+64, l1+40, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47224(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn47232(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47233(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47234(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47235(m, l0+64, l1+36, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 60, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47236(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn47244(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47245(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47246(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47247(m, l0+64, l1+40, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 96, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47248(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn47256(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47257(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47258(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47259(m, l0+64, l1+40, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47260(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn47268(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47269(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47270(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47271(m, l0+64, l1+40, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47272(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn47280(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, d, g, h, k, l, n, o, e, q i
	var r j
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = c
	d = a + 24
	Fn47281(m, a, l0, d, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if h != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11027292
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(b, v(u(a))+8)) = r
	Fn47282(m, a+24, l0+32, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if l != 0 {
		goto d
	}
	Fn47283(m, l0+64, l1+36, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 60, 1))))
	if o != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+24)) = 11026808
	e = a + 24
	Fn47284(m, a, l0+96, e, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = a + 32
	return
a:
	return
}
func Fn49790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, k, l, c, n, o, q, r, s, t, w i
	var x i
	var y j
	_, _ = e, w
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn46689(m, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn48765(m, l2, l0+8, 265285, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn48765(m, l2, l0+12, 331605, 6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	y = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = y
	Fn48766(m, l2, b, 235213, 5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn49029(m, l2, l0+20, 296120, 6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q + -1
	Fn48765(m, l2, b+12, 34232, 10)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = t + -8
	w = Fn48911(m, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn49846(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, c, o, g, h, q, r, s, t, d, j, w, x, y i
	var e, z, A, B, k, C, f i
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if n != 0 {
		goto d
	}
	d = 1107732
b:
	j = Fn48446(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = m.T0[y].(func(*base.Module, i) i)(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if B < 0 {
		goto e
	}
	k = e
f:
	*I(p.Add(a, u(b))) = k
	Fn52178(m, 3506, 0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 1
c:
	m.G0 = b + 16
	return f
d:
	c = 0
	o = *I(p.Add(a, v(u(l0))+136))
	g = i(*S(p.Add(a, v(u(l0))+143)))
	if g < c {
		goto g
	}
	h = g
h:
	if h == 0 {
		d = 1133558
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if q != r {
		f = c
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if s != t {
		f = c
		goto c
	}
	d = 1143223
	goto b
g:
	h = o
	goto h
a:
	return 0
e:
	k = A
	goto f
}
func Fn50496(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, f, d, k, l, n, o, q, r, g, s, t, w, x, y i
	var z, A i
	var c, C j
	_, _ = k, r
	e = 0
	h = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = -1
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*I(p.Add(a, v(u(l0))+32)) = 11081984
	*I(p.Add(a, u(l0))) = 11081748
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = c
	*I(p.Add(a, v(u(l0))+60)) = 11021644
	*I(p.Add(a, v(u(l0))+56)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = c
	*I(p.Add(a, v(u(l0))+64)) = l0 + 68
	*I(p.Add(a, v(u(l0))+76)) = l0 + 80
	d = l0 + 60
	k = Fn49979(m, l0+92, 18389820)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = h
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11021644
		o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
		Fn46572(m, l0+76, o)
		a = m.M
		q = *I(p.Add(a, v(u(d))+8))
		Fn46564(m, l0+64, q)
		a = m.M
		r = 11082140
		g = *I(p.Add(a, base.MemoryEA(m, 11082140, 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g+-24)), 0, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, 11082140, 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = t
		w = *I(p.Add(a, u(l0)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-20)), 0, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, 11082140, 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = y
		z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
		if -1 < z {
		} else {
			A = *I(p.Add(a, v(u(l0))+16))
			Fn9058(m, A)
			a = m.M
		}
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = -1
	return l0
}
func Fn50590(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j, k, l, n, o, q, r, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11083824
	*I(p.Add(a, u(l0))) = 11083540
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if d != 1 {
		goto a
	}
	e = i(*S(p.Add(a, v(u(l0))+107)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+96))
	Fn9058(m, f)
	a = m.M
a:
	b = *I(p.Add(a, v(u(l0))+92))
	c = 0
	*I(p.Add(a, v(u(l0))+92)) = c
	if b == c {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
c:
	k = i(*S(p.Add(a, v(u(l0))+91)))
	if -1 < k {
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+80))
	Fn9058(m, l)
	a = m.M
e:
	n = i(*B(p.Add(a, v(u(l0))+68)))
	if n != 1 {
		goto b
	}
	o = i(*S(p.Add(a, v(u(l0))+67)))
	if -1 < o {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+56))
	Fn9058(m, q)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+32)) = 11082972
	*I(p.Add(a, u(l0))) = 11082844
	r = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+16))
	Fn9058(m, s)
	a = m.M
f:
	return l0
d:
	return 0
}
func Fn51200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, g, j, k, l, n, o, q, r, s, t i
	switch l2 {
	case 0:
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		c = Fn9012(m, 20)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(g)
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = j
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(k)
		l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
		return
	case 1:
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n
		*I(p.Add(a, u(l0))) = 0
		return
	case 2:
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		Fn9018(m, o, 20)
		a = m.M
		*I(p.Add(a, u(l1))) = 0
		return
	case 3:
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
		if r != 11097180 {
			*I(p.Add(a, u(l1))) = 0
			return
		}
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		return
	case 4:
		e = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
		*I(p.Add(a, u(l1))) = 11097172
		return
	default:
		t = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(t)
		*I(p.Add(a, u(l1))) = 11097172
		return
	}
}
func Fn51559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, q, r, G, H, c, J, K, d, L, e, N, f, O i
	var s, P, t, Q, w, h, j, k, x, y, z, A, C, l, R, T i
	var U, D, g, V, E, F i
	_, _, _ = L, O, V
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if n == o {
		goto b
	}
	b = n
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = q + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	c = m.T0[H].(func(*base.Module, i) i)(m, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	L = base.B2i32(d < 0)
	if d < 0 {
		goto f
	}
	e = d
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	O = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	s = f
i:
	if e != s {
		goto c
	}
	P = *I(p.Add(a, u(c)))
	if d < 0 {
		goto j
	}
	t = c
k:
	Q = *I(p.Add(a, u(l1)))
	if f < 0 {
		goto l
	}
	w = l1
m:
	h = 0
	if e == h {
		l = h
		goto d
	}
	j = t
	k = w
	x = e
n:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if y != z {
		goto o
	}
	A = 1
	C = x + -1
	if C != 0 {
		j = j + A
		k = k + A
		x = C
		goto n
	}
	l = h
d:
	if l != 0 {
		goto c
	}
	R = Fn8999(m, r, 11105348, 11105396, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn46194(m, l0+136, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
b:
	return 1
c:
	D = b + 4
	g = *I(p.Add(a, v(u(l0))+140))
	V = base.B2i32(b == g)
	if b == g {
		goto p
	}
	E = D
q:
	if b == g {
		goto r
	}
	F = D
s:
	if F != o {
		b = E
		goto e
	}
	goto b
a:
	return 0
f:
	e = K
	goto g
h:
	s = N
	goto i
j:
	t = P
	goto k
l:
	w = Q
	goto m
o:
	l = y - z
	goto d
p:
	E = b
	goto q
r:
	F = g
	goto s
}
func Fn51760(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H, K, L j
	_ = f
	c = m.G0
	b = Fn52206(m, 296, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	f = Fn51687(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	K = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = K
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	m.T0[q].(func(*base.Module, i))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 84, 4)))
	L = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 4)))
	m.T0[y].(func(*base.Module, i, j))(m, b, L)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 68, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, b, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return b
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
d:
	h = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn51889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, l, d, q, f, r, s, t, w, x, y, z j
	var A, n, B, C, D, c, g, k, o i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(e) < v(b) {
		f = e
		goto a
	}
	l = 1
	if b == 0 {
		goto b
	}
	d = j(v(b+l)>>(uint(l)%64)) + b
c:
	if v(d) <= v(b) {
		f = e
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = 48
	B = Fn17634(m, l3, A, base.I32_wrap_i64(b)*n, base.I32_wrap_i64(d)*n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	*J(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+16)) = B
	q = *J(p.Add(a, u(l0)))
	f = q
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = D + base.I32_wrap_i64(f)*48
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	g = 16
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = s
	k = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = t
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))) = h(o)
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = y
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 22, 2))) = h(o)
	z = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = z + 1
	return
b:
	d = 16
	goto c
d:
	return
}
func Fn52046(m *base.Module, l0 int32, l1 int32) int32 {
	var e u
	a := m.M
	var f, d, g, t, l, n, o, b, h, w, x, q, j, c, y, z i
	var A, B, r, C, s, k i
	f = l1 + 8
	d = 0
b:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	g = 0
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	t = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+d+g<<2, i(0), 4)))))
	if l == t {
		goto d
	}
	n = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o == 0 {
		k = n
		goto a
	}
	b = o
	h = f
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	q = b + x
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if b != l {
		r = q
		goto f
	}
	c = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = A
	*I(p.Add(a, v(u(c))+20)) = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = B + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = j
	r = h
f:
	if j != 0 {
		b = j
		h = r
		goto e
	}
	C = *I(p.Add(a, u(f)))
	if C == 0 {
		k = n
		goto a
	}
d:
	s = g + 1
	if s != 4 {
		g = s
		goto c
	}
	if u(d) < 16320 {
		d = d + 64
		goto b
	}
	k = 0
a:
	return k
}
func Fn52103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var r u
	a := m.M
	var s, t j
	var c, w, h, x, y, k, z, A, l, C, D, n, o, d, E, b i
	var F, G, H, e, f, K, L, N, q, g, O, P, Q i
	_, _, _, _, _ = w, D, G, L, P
	if l5 == 0 {
		goto b
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1248, 8)))
	*J(p.Add(a, v(u(l0))+1248)) = s + 1
	c = l0 + 112
	w = Fn9550(m, c)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	k = Fn52216(m, x, y, l3, t, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if A&15 != 0 {
		goto d
	}
	l = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if C == l {
		goto e
	}
d:
	D = Fn9547(m, c, 0)
	a = m.M
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if u(l4) <= u(k) {
		goto f
	}
	o = n | 1
g:
	*I(p.Add(a, v(u(l2))+44)) = o
	d = *I(p.Add(a, v(u(l2))+20))
	if d == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	b = E
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		goto i
	}
	G = Fn9521(m, b, 1)
	a = m.M
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	*I(p.Add(a, v(u(b))+52)) = 0
	if b != d {
		b = N
		goto h
	}
	*I(p.Add(a, v(u(l2))+20)) = 0
	return
a:
	return
b:
	q = l2 + 20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
l:
	*I(p.Add(a, u(q))) = l1
m:
	P = Fn9522(m, l1, l0+112)
	a = m.M
	Q = *I(p.Add(a, v(u(l1))+52))
	if Q != 0 {
		goto m
	}
	goto a
c:
	return
f:
	*I(p.Add(a, v(u(l2))+40)) = k
	o = n | 2
	goto g
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if H == 0 {
		goto n
	}
	e = b + 8
o:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != K {
		goto o
	}
	L = Fn9368(m, e, 1)
	a = m.M
n:
	goto j
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = O
	*I(p.Add(a, v(u(g))+52)) = l1
	goto l
}
func Fn52833(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	_, _, _, _ = o, s, y, z
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if d != 0 {
		goto c
	}
	e = 0
	base.AtomicStore32_8(m, b, i(5), e)
c:
	f = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if g == f {
		goto d
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if h != -268435456 {
		goto e
	}
d:
	c = 536870912
	j = 0
	l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(c)))
	if l+c <= j {
		goto f
	}
	n = base.AtomicLoad32_8u(m, b, i(4))
	if n != 1 {
		goto a
	}
	o = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = t + 1
	return
f:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if w == -536870912 {
		goto g
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if x != -805306368 {
		goto h
	}
g:
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	return
b:
	return
h:
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn52845(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	_, _, _, _ = o, s, y, z
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if d != 0 {
		goto c
	}
	e = 0
	base.AtomicStore32_8(m, b, i(5), e)
c:
	f = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if g == f {
		goto d
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if h != -268435456 {
		goto e
	}
d:
	c = 536870912
	j = 0
	l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(c)))
	if l+c <= j {
		goto f
	}
	n = base.AtomicLoad32_8u(m, b, i(4))
	if n != 1 {
		goto a
	}
	o = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = t + 1
	return
f:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if w == -536870912 {
		goto g
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if x != -805306368 {
		goto h
	}
g:
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	return
b:
	return
h:
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn53120(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, d, o, q, r, s, t, w, x, y, c, z, A, B i
	var C, D i
	var f, g, e, h, E, F j
	_ = w
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if -1 < n {
		goto c
	}
	d = 1
d:
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(o))
	q = base.AtomicLoad32_8u(m, l0, i(28))
	if q != 1 {
		goto e
	}
	r = 0
	base.AtomicStore32_8(m, l0, i(28), r)
	s = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = x + 1
e:
	if u(d) < 1000 {
		goto f
	}
	f = 100000000
g:
	if u(d) < 100 {
		goto h
	}
	g = f
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	y = m.G0
	c = y - 16
	m.G0 = c
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	if e < 1 {
		goto b
	}
	h = base.I64_div_u_s(e, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
	E = h*3294967296 + e
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(E)
	z = m.G1
j:
	A = Fn9094(m, c, c)
	a = m.M
	if A != -1 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+28)), 0, 4)))
	if B == 27 {
		goto j
	}
b:
	m.G0 = c + 16
	*I(p.Add(a, v(u(b))+20)) = 1569
	*I(p.Add(a, v(u(b))+16)) = 337518
	F = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = F
	Fn52839(m, l0, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+36))
	if D < 0 {
		d = d + 1
		goto d
	}
c:
	m.G0 = b + 32
	return
a:
	return
f:
	f = 1000000
	goto g
h:
	g = 20000
	goto i
}
func Fn53122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, c, T, U, V, W, q, X, g, r, s, t, w, Y, f, x i
	var d, h, y, k, z, l, Z, aa, ab, ac, A, C, D, ad, n, o i
	var E, F, G, H, K, L, N, O, ae, af, ag, P, Q, e i
	var R j
	S = m.G0
	c = S - 96
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 80
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = m.T0[W].(func(*base.Module, i, i, i) i)(m, l1, c+16, c+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if q != 0 {
		goto e
	}
	e = 1
a:
	m.G0 = c + 96
	return e
c:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(base.B2i32(P != Q))
	e = Q
	goto a
d:
	O = 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, l1, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 0 {
		e = O
		goto a
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if 1 < v(R) {
		e = O
		goto a
	}
	P = base.I32_wrap_i64(R)
	goto c
b:
	return 0
e:
	g = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, base.MemoryEA(m, 14840060, 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s != 0 {
		goto f
	}
	t = 0
	F = t
	G = t
g:
	if F != 0 {
		goto h
	}
	H = 0
i:
	K = H
j:
	L = -1
	N = K + L
	if L < N {
		P = N
		goto c
	}
	e = 1
	goto a
f:
	w = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = s
	x = w
	d = 1
	h = w
k:
	if g == 0 {
		D = f
		goto l
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 44, 4)))
	k = f
	z = g
	l = q
m:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+Z)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+ab)), 0, 1))))
	if aa != ac {
		n = x
		o = h
		goto n
	}
	A = 1
	C = z + -1
	if C != 0 {
		k = k + A
		z = C
		l = l + A
		goto m
	}
	D = f + g
l:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ad == 0 {
		K = d
		goto j
	}
	n = d
	o = h + 1
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r+d<<2)), 0, 4)))
	if E != 0 {
		f = E
		x = n
		d = d + 1
		h = o
		goto k
	}
	F = base.B2i32(o == 1)
	G = n
	goto g
h:
	H = G
	goto i
}
func Fn53373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, e, g, b, t, h, k, l, n, d, o, f, q, r, w i
	var x, y, z i
	var A j
	_, _ = t, y
	c = 0
	s = m.G0
	e = s - 16
	m.G0 = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	t = base.B2i32(b < c)
	if b < c {
		goto b
	}
	h = l1
c:
	k = *I(p.Add(a, v(u(l1))+4))
	if b < c {
		goto d
	}
	l = b
e:
	n = c
	d = l + 1
f:
	if d == 1 {
		goto g
	}
	o = n + 1
	f = d + -1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+d+-2)), 0, 1))))
	if q == 92 {
		goto h
	}
	if q != 47 {
		n = o
		d = f
		goto f
	}
h:
	if f != 0 {
		goto i
	}
g:
	if b < 0 {
		goto j
	}
	A = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = A
	r = 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4))) = w
a:
	m.G0 = e + 16
	return
b:
	h = g
	goto c
d:
	l = k
	goto e
i:
	y = Fn7955(m, l0, l1, f, o, e+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	goto a
j:
	Fn7948(m, l0, g, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
k:
	return
}
func Fn53393(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, d, e, g, b, q, r, h, j, s, f, c, t, k i
	var w, x, y, z, A, B i
	_ = w
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if l == 8 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(28), 4)))))
	if o != 0 {
		goto c
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	if e == g {
		f = d
		c = e
		goto d
	}
	b = e
e:
	Fn57691(m, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	h = b + 96
	if h != g {
		b = h
		goto e
	}
	j = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 76, 4)))
	f = j
	c = s
d:
	if c == 0 {
		k = f
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4))) = c
	Fn9058(m, c)
	a = m.M
	t = *I(p.Add(a, u(l0)))
	k = t
f:
	w = Fn58607(m, k+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	Fn9058(m, z)
	a = m.M
	A = *I(p.Add(a, u(l0)))
	Fn9058(m, A)
	a = m.M
	*I(p.Add(a, u(l0))) = 0
	return
c:
	Fn58989(m, 1466607, 512239, 3144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn53631(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, d, e, c, l, n, o, q, r, f, s, t, w i
	var g j
	h = m.G0
	b = h - 16
	m.G0 = b
	Fn53125(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d != e {
		goto b
	}
	c = Fn9055(m, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn53126(m, l0+24, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	Fn53127(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(a, v(u(b))+12))
		m.G0 = b + 16
		return r
	}
a:
	return 0
e:
	Fn58989(m, 1076697, 338596, 681)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = Fn9036(m, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if e-d != 4 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	goto d
}
func Fn53790(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, e, h, c, k, d, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, f i
	var E j
	_, _, _, _, _, _ = l, o, r, x, A, C
	g = m.G0
	b = g - 160
	m.G0 = b
	e = Fn7882(m, 0, l0, 3, 34, -1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != -1 {
		f = e
		goto c
	}
	c = Fn52838(m, b+8, 2, 12681)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150336
	d = c + 4
	l = Fn9639(m, d, 1475878, 24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn8123(m, d, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn9639(m, d, 1516146, 22)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = m.G4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = Fn8117(m, d, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	C = Fn59015(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = b + 160
	return f
a:
	return 0
b:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn59015(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn54313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, l, n, e, f, o, g, h, q, c, r i
	_ = k
	d = 0
b:
	if d == 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-6)), 0, 1))))
	if j&32 == 0 {
		goto d
	}
c:
	k = Fn54206(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = (n + -1) & e
	switch f + -99 {
	case 0, 2:
		goto e
	default:
	}
	if f&-5 != 112 {
		d = e
		goto b
	}
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	Fn9058(m, o)
	a = m.M
	g = 0
	*I(p.Add(a, v(u(l0))+140)) = g
	h = *I(p.Add(a, v(u(l0))+76))
	if h == g {
		goto f
	}
	Fn54401(m, h, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = 0
f:
	c = 0
	*I(p.Add(a, v(u(l0))+96)) = c
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+8)) = c
	*B(p.Add(a, v(u(l0))+92)) = b(c)
	*I(p.Add(a, v(u(l0))+136)) = c
	*I(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+88)) = 8
	return c
d:
	Fn54330(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return d
	}
a:
	return 0
}
func Fn54584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, d, t, e, f, b, g, w, h, j, c, l, x, n i
	var y, z, A, o, B i
	q = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if u(l1) < u(r) {
		goto d
	}
	Fn58989(m, 161110, 507107, 513)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4)))
	return B
a:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, k[19]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = *I(p.Add(a, u(d)))
	f = 2
	b = (t - e) >> (uint(f) % 32)
	g = i(u(b) >> 1)
	if u(b) < u(f) {
		h = 0
		goto f
	}
	w = base.I32_rem_u_s(l1, g)
	h = w
f:
	if l0 == 1 {
		goto g
	}
	j = 0
h:
	c = h + j
	if l2 == 0 {
		goto i
	}
	l = *I(p.Add(a, k[20]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, u(l)))
	if u(c) < u((x-n)>>2) {
		o = n
		goto c
	}
	Fn54624(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	j = g
	goto h
i:
	if u(c) < u(b) {
		o = e
		goto c
	}
	Fn54624(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	return 0
}
func Fn54628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O, P j
	_ = F
	g = 0
	w = m.G0
	b = w - 8224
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
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+32, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 32
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8224
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[6]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[21]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
}
func Fn54702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, c, d, e, o, f, q, r, s, t, g, h, w, j i
	var x, k i
	l = m.G0
	b = l - 32
	m.G0 = b
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))))
	if n&1023 != 0 {
		goto b
	}
	k = 9359917
c:
	m.G0 = b + 32
	return k
b:
	c = 9359917
	d = 0
	e = 4
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	f = Fn59053(m, l2, 47677, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 4)))
	Fn57829(m, l1, 1, f, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, u(b))) = c
	if t != 0 {
		goto e
	}
	g = 9359917
f:
	*I(p.Add(a, v(u(b))+4)) = g
	h = Fn59053(m, l2, 176155, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = d + 1
	x = *I(p.Add(a, v(u(l0))+36))
	if u(j) < u(x&1023) {
		c = h
		d = j
		e = e + 12
		goto d
	}
	k = h
	goto c
a:
	return 0
e:
	g = 1553880
	goto f
}
func Fn54800(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var o, d, q, c, r, s, t, w, x, y i
	var b, e, f, g, h, k, l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	if d == -1 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = q + d*20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if r != 8 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if s == 6 {
		t = *I(p.Add(a, u(c)))
		b = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		e = 56
		f = 65280
		g = 40
		h = 16711680
		k = 24
		l = 4278190080
		n = 8
		return b<<(uint(e)%64) | b&f<<(uint(g)%64) | (b&h<<(uint(k)%64) | b&l<<(uint(n)%64)) | (j(v(b)>>(uint(n)%64))&l | j(v(b)>>(uint(k)%64))&h | (j(v(b)>>(uint(g)%64))&f | j(v(b)>>(uint(e)%64))))
	}
	Fn58989(m, 774174, 505868, 5245)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1437789, 505868, 5244)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 983195, 505868, 5240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, d, e, q, r, f, s, t, g, w, x, h, y i
	var c, z, A, B, C, D, E i
	var F j
	_ = D
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 6374
	*I(p.Add(a, v(u(b))+8)) = 505868
	F = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = F
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, n, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	e = Fn53911(m, l0, 1, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn53890(m, e, 1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	s = Fn53925(m, e, l1, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 10 {
		h = f
		goto b
	}
	g = 0
	w = Fn53911(m, l1, 1, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
b:
	y = 0
	c = *I(p.Add(a, k[22]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(y))
	z = base.AtomicLoad32_8u(m, c, i(28))
	if z != 1 {
		goto c
	}
	A = 0
	base.AtomicStore32_8(m, c, i(28), A)
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = E + 1
c:
	m.G0 = b + 16
	return h
a:
	return 0
}
func Fn55697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, e, l, s, h, t, n, o, f, g, w, k, q, d i
	var r, x j
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		d = c
		goto a
	}
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = base.I32_wrap_i64(j(v(r) >> 8))
	l = base.I32_popcnt(a)
	if 1 < u(l) {
		goto d
	}
	h = (a + -1) & e
b:
	t = *I(p.Add(b, u(l0)))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(t+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	f = o
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto f
	}
	if 1 < u(l) {
		goto g
	}
	k = g & (a + -1)
c:
	if k != h {
		d = c
		goto a
	}
h:
	q = *I(p.Add(b, u(f)))
	if q != 0 {
		f = q
		goto e
	}
	d = c
a:
	return d
d:
	if u(e) < u(a) {
		h = e
		goto b
	}
	s = base.I32_rem_u_s(e, a)
	h = s
	goto b
f:
	x = *J(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 8)))
	if x != r {
		goto h
	}
	d = f
	goto a
g:
	if u(g) < u(a) {
		k = g
		goto c
	}
	w = base.I32_rem_u_s(g, a)
	k = w
	goto c
}
func Fn55856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, h, c, l, g, n, f, j, o i
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if k != 34 {
		goto a
	}
	d = 0
	e = l1
c:
	h = e + 1
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if 91 < c {
		goto d
	}
	if c == 34 {
		goto e
	}
	if c == 39 {
		goto a
	}
	if c != 44 {
		g = h
		goto b
	}
a:
	if l0 == 0 {
		goto f
	}
	f = 0
g:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))) = b(j)
	if j != 0 {
		f = f + 1
		goto g
	}
	return f + 0
e:
	if l0 == 0 {
		goto h
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))) = b(n)
h:
	return d
b:
	if l0 == 0 {
		goto i
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))) = b(c)
i:
	d = d + 1
	e = g
	goto c
d:
	if c != 92 {
		g = h
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if l != 92 {
		goto a
	}
	g = e + 2
	goto b
f:
	o = Fn9478(m, l1)
	a = m.M
	return o
}
func Fn55924(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, f, h, q, c, r, e, g, j, d, s, k, t, b, w i
	var l, x, y, z i
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if n != 1 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+40))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if f == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 280, 4)))
	if h == 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+280)) = h + -1
a:
	Fn55921(m, l0+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = c + r
	g = 0
	j = *I(p.Add(a, v(u(c))+20))
	if j == g {
		b = g
		goto d
	}
	d = j
g:
	if u(e) < u(d) {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if u(d+s) < u(e) {
		goto e
	}
	b = d
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if e == b+w {
		goto c
	}
	l = e - b
	*I(p.Add(a, v(u(b))+40)) = l
	if c == b {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if l != x {
		goto c
	}
	Fn59057(m, c, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	Fn59059(m, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 10
	}
b:
	return 0
f:
	b = g
	goto d
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if k != 0 {
		d = k
		goto g
	}
	goto f
	goto f
}
func Fn56647(m *base.Module, l0 int32) {
	a := m.M
	var n, b, o, d, q, r, s, t, e, f, g, w, c, x, h, k i
	var l i
	var y j
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 964
	*I(p.Add(a, v(u(b))+8)) = 340990
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	r = Fn54335(m, d, q, o, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	Fn58989(m, 93291, 340990, 966)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = f
	g = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(l0))+12)) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = g & (x + -1)
	h = 24
	k = 65280
	l = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c<<(uint(h)%32) | c&k<<(uint(l)%32) | (i(u(c)>>(uint(l)%32))&k | i(u(c)>>(uint(h)%32)))
	m.G0 = b + 16
	return
a:
	return
}
func Fn56669(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, s, a, t, w, g, c, d, h, k, l, n, x, o, q, e i
	var f, y, z i
	var A j
	_ = y
	r = 0
	s = m.G0
	a = s - 48
	m.G0 = a
	t = *I(p.Add(b, base.MemoryEA(m, 0, 14870640, 4)))
	w = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = (r - t) & w
	c = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 4, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 34, 4)))
	h = 24
	k = 65280
	l = 8
	n = d<<(uint(h)%32) | d&k<<(uint(l)%32) | (i(u(d)>>(uint(l)%32))&k | i(u(d)>>(uint(h)%32)))
	Fn53413(m, a+28, n, a+39)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 24
	q = 65280
	e = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = c<<(uint(o)%32) | c&q<<(uint(e)%32) | (i(u(c)>>(uint(e)%32))&q | i(u(c)>>(uint(o)%32)))
	*I(p.Add(b, v(u(a))+20)) = n
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = 1267
	*I(p.Add(b, v(u(a))+40)) = 518164
	A = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+8)) = A
	f = 0
	y = Fn53750(m, a+20, a+28, 2, f, f, a+e, l1, f)
	b = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn56946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, E, F, G, g, d, n, H, K i
	var h, k, o, e, c, q, f, r, s, t, w, x, y, z, l, L j
	var A, B j
	C = m.G0
	b = C - 48
	m.G0 = b
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn52871(m, b+24, D+16, b+47)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	o = 0
	e = 4294967295
	c = 32
	q = j(v(h) >> (uint(c) % 64))
	f = h&e*1048577 + q ^ 1653893711
	r = j(v(f) >> (uint(c) % 64))
	s = j(v(k) >> (uint(c) % 64))
	t = f & e
	w = k & e
	x = t * w
	y = j(v(x)>>(uint(c)%64)) + t*s
	z = y&e + r*w
	*J(p.Add(a, v(u(b))+8)) = o*k + o*f + r*s + j(v(y)>>(uint(c)%64)) + j(v(z)>>(uint(c)%64))
	*J(p.Add(a, u(b))) = z<<(uint(c)%64) | x&e
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	l = *J(p.Add(a, v(u(b))+24))
	L = *J(p.Add(a, v(u(b))+8))
	A = f - l*L
	if v(A) < v(l) {
		goto c
	}
	B = l
d:
	g = G + base.I32_wrap_i64(A-B)<<2
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if d == 0 {
		goto e
	}
	n = d + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if H != base.I32_wrap_i64(h) {
		g = n
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if K != base.I32_wrap_i64(q) {
		g = n
		goto a
	}
e:
	m.G0 = b + 48
	return base.B2i32(d != 0)
b:
	return 0
c:
	B = 0
	goto d
}
func Fn56975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A j
	_, _ = l, s
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 3008
	*I(p.Add(a, v(u(b))+12)) = 512797
	z = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = z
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
	Fn56961(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	s = Fn56872(m, c+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, w+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
b:
	k = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = Fn56872(m, c+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, o+64)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(A)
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
c:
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
func Fn56979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y, z j
	_, _ = k, r
	d = m.G0
	b = d - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 3103
	*I(p.Add(a, v(u(b))+12)) = 512797
	y = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = y
	c = Fn56901(m, b+20, b, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn56980(m, l0, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn56971(m, l0, l1, l2, l3)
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
func Fn57120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, l, n, o, q, r, s, t, w i
	var e, x, d, y, c, f, z j
	_ = t
	g = m.G0
	b = g - 16
	m.G0 = b
	e = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < e {
		d = e
		goto c
	}
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	d = x
c:
	y = base.I64_div_u_s(d, j(496))
	c = d + y<<4 + 12
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(c) <= v(f) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 611
	*I(p.Add(a, v(u(b))+8)) = 510257
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = z
	Fn52839(m, l0+2688, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
	Fn57116(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(2716))
	if o != 1 {
		goto b
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(2716), q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2692, 4)))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = w + 1
b:
	m.G0 = b + 16
	return base.B2i32(v(f) < v(c))
a:
	return 0
}
func Fn57300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, j, k, d, l, n, o, q, r, s, e, t, w, x, y i
	var f, g, z, A, B, c i
	_, _ = l, A
	h = m.G0
	b = h - 160
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if k < 0 {
		goto c
	}
	d = l0
d:
	l = Fn57587(m, d, 0, b+156)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	switch o + -3 {
	case 0:
		c = 1504
		goto b
	default:
	case 2:
		goto e
	}
	Fn58989(m, 935092, 510431, 901)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = j
	goto d
a:
	return 0
b:
	m.G0 = b + 160
	return c
e:
	r = *I(p.Add(a, u(l0)))
	s = i(*S(p.Add(a, v(u(l0))+11)))
	if s < 0 {
		goto f
	}
	e = l0
g:
	t = Fn57601(m, e, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = 10
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	y = i(*S(p.Add(a, v(u(l0))+11)))
	if y < 0 {
		goto h
	}
	f = l0
i:
	*I(p.Add(a, u(b))) = f
	g = Fn52841(m, b+4, 1, l1, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	A = Fn59015(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 11
	goto b
f:
	e = r
	goto g
h:
	f = x
	goto i
}
func Fn57329(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, j, k, l, c, n, o, q, r, d, s, t, w, x i
	var e, y, z, A, B, f, C, D, E i
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18514396, 4)))
	if b == g {
		goto b
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if h&-2 != 2 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1792, 4)))
	Fn57688(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18514408, 4)))
	if c == l {
		goto c
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if n&-2 != 2 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2816, 4)))
	Fn57688(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18514420, 4)))
	if d == r {
		goto d
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if s&-2 != 2 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1280, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18514432, 4)))
	if e == x {
		goto e
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if y&-2 != 2 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18514444, 4)))
	if f == B {
		goto f
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if C&-2 != 2 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1536, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	return
a:
	return
}
func Fn57402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, h, w, x, y, z, A, d, e, k, l, n, o, q, c, C i
	var D, r, s, f, E, g i
	var F j
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if t < 0 {
		goto b
	}
	F = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = F
	h = 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = w
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if d < 0 {
		goto d
	}
	e = d
e:
	if e == 0 {
		goto a
	}
	k = e
	l = i(u(d) >> 31)
f:
	n = *I(p.Add(a, u(l0)))
	o = l & 1
	if o != 0 {
		goto g
	}
	q = l0
h:
	c = k + -1
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 1))))
	if C != 47 {
		goto a
	}
	if o == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	r = n
j:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+c)), 0, 1))) = b(s)
	f = i(*S(p.Add(a, v(u(l0))+11)))
	E = *I(p.Add(a, v(u(l0))+4))
	if f < s {
		goto k
	}
	g = f
l:
	if g != 0 {
		k = g
		l = i(u(f) >> 31)
		goto f
	}
a:
	return
b:
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, x, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto c
	}
	return
d:
	e = A
	goto e
g:
	q = n
	goto h
i:
	D = c & 127
	*B(p.Add(a, v(u(l0))+11)) = b(D)
	r = l0
	goto j
k:
	g = E
	goto l
}
func Fn57544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, ae, af, J, K, L, N, ag, ah, O, P, Q, c, ai, y, g i
	var r, R, w, S, A, h, T, C, e, D, s, x, E, j, F, f i
	var U, V, W, X, l, G, aj, ak, al, am, an, Y, ao, ap, n, o i
	var d, aq, ar, as, at, au, Z, av, aw, q, ax, t, ay, aa, az, ab i
	var aA, H, aB, ac, aC, ad, aD i
	z = l1
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1089, 1))) = b(ae)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1100, 4)))
	J = -3
	if u(J) < u(af+J) {
		goto d
	}
	K = *I(p.Add(a, v(u(l2))+552))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 520, 4)))
	if u(L+30) < 513 {
		O = K
		P = L
		goto e
	}
	N = Fn53450(m, l2+544)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 520, 4)))
	O = N
	P = ah
e:
	Q = 30
	c = O + P
	ai = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = (ai - y) & l0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	R = 16
	w = i(*B(p.Add(a, v(u(g))+4)))
	S = 24
	A = r<<(uint(R)%32) | w<<(uint(S)%32)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	T = 8
	C = A | h<<(uint(T)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	D = C | e
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	x = i(*B(p.Add(a, v(u(g))+34)))
	E = s<<(uint(R)%32) | x<<(uint(S)%32)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	F = E | j<<(uint(T)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	U = F | f
	if U != 0 {
		goto f
	}
	if u(y) < 32769 {
		goto g
	}
	V = 4194304
h:
	if u(y) < 16385 {
		goto i
	}
	W = V
j:
	X = base.I32_div_u_s(W, y)
	if u(D) < u(X) {
		goto k
	}
	if u(D) < u(X*3) {
		t = c
		goto l
	}
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Q)
	G = c + 1
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(f)
	n = G
	o = 1
a:
	d = n + o
	if 127 < u(D) {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	q = 1
b:
	ax = *I(p.Add(a, v(u(l2))+1096))
	*I(p.Add(a, v(u(l2))+1096)) = ax + 1
	t = d + q
l:
	ay = *I(p.Add(a, k[23]))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))) = b(z)
	aa = 8
	az = i(u(z) >> (uint(aa) % 32))
	*B(p.Add(a, v(u(t))+2)) = b(az)
	ab = (ay + -1) & l0
	*B(p.Add(a, v(u(t))+1)) = b(ab)
	aA = i(u(ab) >> (uint(aa) % 32))
	*B(p.Add(a, u(t))) = b(aA)
	H = *I(p.Add(a, v(u(l2))+552))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 520, 4)))
	ac = t - H + 4
	*I(p.Add(a, v(u(H))+520)) = ac
	aC = *I(p.Add(a, v(u(l2))+560))
	ad = -16777217
	*I(p.Add(a, v(u(l2))+560)) = aC - aB&ad + ac&ad
	Fn57535(m, l2, l0, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
d:
	return
c:
	return
o:
	if 16383 < u(F) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	aj = j | 128
	*B(p.Add(a, v(u(c))+1)) = b(aj)
	n = l
	o = 2
	goto a
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Q)
	l = c + 1
	if 127 < u(U) {
		goto o
	}
	G = l
	goto m
g:
	V = 2097152
	goto h
i:
	W = 1048576
	goto j
p:
	if !(2097151 < u(E)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(j)
		ak = s | 192
		*B(p.Add(a, v(u(c))+1)) = b(ak)
		n = l
		o = 3
		goto a
	}
	if !(15 < u(x&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(j)
		*B(p.Add(a, v(u(c))+2)) = b(s)
		al = x | 224
		*B(p.Add(a, v(u(c))+1)) = b(al)
		n = l
		o = 4
		goto a
	}
	if !(u(F) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
		am = j & 251
		*B(p.Add(a, v(u(c))+1)) = b(am)
		n = l
		o = 2
		goto a
	}
	if !(u(E) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(j)
		an = s & 253
		*B(p.Add(a, v(u(c))+1)) = b(an)
		n = l
		o = 3
		goto a
	}
	Y = 255
	if x&Y == Y {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(j)
		*B(p.Add(a, v(u(c))+2)) = b(s)
		ao = 254
		*B(p.Add(a, v(u(c))+1)) = b(ao)
		n = l
		o = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(j)
	*B(p.Add(a, v(u(c))+3)) = b(s)
	*B(p.Add(a, v(u(c))+2)) = b(x)
	ap = 240
	*B(p.Add(a, v(u(c))+1)) = b(ap)
	n = l
	o = 5
	goto a
n:
	if !(16383 < u(C)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		aq = h | 128
		*B(p.Add(a, u(d))) = b(aq)
		q = 2
		goto b
	}
	if !(2097151 < u(A)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(h)
		ar = r | 192
		*B(p.Add(a, u(d))) = b(ar)
		q = 3
		goto b
	}
	if !(15 < u(w&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(h)
		*B(p.Add(a, v(u(d))+1)) = b(r)
		as = w | 224
		*B(p.Add(a, u(d))) = b(as)
		q = 4
		goto b
	}
	if !(u(C) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		at = h & 251
		*B(p.Add(a, u(d))) = b(at)
		q = 2
		goto b
	}
	if !(u(A) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(h)
		au = r & 253
		*B(p.Add(a, u(d))) = b(au)
		q = 3
		goto b
	}
	Z = 255
	if w&Z == Z {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(h)
		*B(p.Add(a, v(u(d))+1)) = b(r)
		av = 254
		*B(p.Add(a, u(d))) = b(av)
		q = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(e)
	*B(p.Add(a, v(u(d))+3)) = b(h)
	*B(p.Add(a, v(u(d))+2)) = b(r)
	*B(p.Add(a, v(u(d))+1)) = b(w)
	aw = 240
	*B(p.Add(a, u(d))) = b(aw)
	q = 5
	goto b
}
func Fn57752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, r, f, s, g, h, b, j, t, w, k, l, c, x, y i
	var z, A, n, o, d i
	e = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	f = i(u(r)>>(uint(e)%32)) & 15
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if f != 0 {
		goto b
	}
	g = s & 131071
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = g - i(u(h)>>9)&2046
	j = *I(p.Add(a, v(u(l0))+32))
	if j&4096 != 0 {
		c = 1
		goto d
	}
	if j&64 == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+36))
	l = i(u(t) >> 13)
f:
	c = l & 1023
d:
	if b < 122 {
		d = e
		goto a
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if u(x) < u(c) {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = Fn57932(m, l0, y, c, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	n = 121
	if n < b {
		goto i
	}
	o = n
j:
	if u(i(u(o+-122)>>1)) < u(z+1) {
		d = 1
		goto a
	}
g:
	d = 0
a:
	return d
b:
	g = i(512) << (uint(f) % 32) & 130048
	goto c
e:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if w&4 != 0 {
		goto k
	}
	k = 10
l:
	l = i(u(h) >> (uint(k) % 32))
	goto f
k:
	k = 20
	goto l
h:
	return 0
i:
	o = b
	goto j
}
func Fn58551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, c, q, d, r, e, f, s, t, w, x, y, g i
	var h, k, z, A, C, D, E, F i
	var G j
	_, _, _ = q, w, z
	l = m.G0
	b = Fn9646(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	q = base.B2i32(c < 0)
	if c < 0 {
		goto e
	}
	d = c
f:
	if u(d) < 2 {
		goto a
	}
	r = *I(p.Add(a, u(b)))
	if c < 0 {
		goto g
	}
	e = b
h:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if f == 34 {
		goto i
	}
	if f != 39 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+d+-1)), 0, 1))))
	if s == 39 {
		goto c
	}
a:
	return
b:
	return
e:
	d = o
	goto f
c:
	w = Fn16251(m, b, 0, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+4))
	g = i(*S(p.Add(a, v(u(b))+11)))
	if g < 0 {
		goto j
	}
	h = g
k:
	k = -1
	z = Fn16251(m, b, h+k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto a
i:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+d+-1)), 0, 1))))
	if t != 34 {
		goto a
	}
	goto c
g:
	e = r
	goto h
d:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto l
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
j:
	h = y
	goto k
}
func Fn58654(m *base.Module) {
	a := m.M
	var q, r, s, f, g, h, t, w, x, b, j, c, l, d, y, z i
	var A, e, n, B, o i
	_ = y
	Fn53150(m, 18515164)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn58603(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18515248, 4)))
	if f == s {
		goto b
	}
	Fn9058(m, f)
	a = m.M
b:
	g = 0
	*I(p.Add(a, k[24])) = g
	h = *I(p.Add(a, k[25]))
	if h == g {
		goto c
	}
	t = Fn58655(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9058(m, t)
	a = m.M
c:
	x = 0
	*I(p.Add(a, k[25])) = x
	b = *I(p.Add(a, k[26]))
	j = *I(p.Add(a, k[27]))
	if b == j {
		o = b
		goto d
	}
	c = b
	l = j
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		e = l
		goto f
	}
	y = Fn58656(m, d+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
	A = *I(p.Add(a, k[27]))
	e = A
f:
	n = c + 4
	if n != e {
		c = n
		l = e
		goto e
	}
	B = *I(p.Add(a, k[26]))
	o = B
d:
	*I(p.Add(a, k[27])) = o
	return
a:
	return
}
func Fn58675(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	_, _, _, _ = o, s, y, z
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if d != 0 {
		goto c
	}
	e = 0
	base.AtomicStore32_8(m, b, i(5), e)
c:
	f = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if g == f {
		goto d
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if h != -268435456 {
		goto e
	}
d:
	c = 536870912
	j = 0
	l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(c)))
	if l+c <= j {
		goto f
	}
	n = base.AtomicLoad32_8u(m, b, i(4))
	if n != 1 {
		goto a
	}
	o = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = t + 1
	return
f:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if w == -536870912 {
		goto g
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if x != -805306368 {
		goto h
	}
g:
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	return
b:
	return
h:
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn58839(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var y, c, z, q, d, r, s, o, b, e, f, t, g, h, k, l i
	var n, A, B, C, D, E, F, w, x, G, H i
	y = m.G0
	c = y - 16
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	z = Fn9478(m, l0)
	a = m.M
	if 511 < u(z) {
		goto b
	}
	q = c + 12
	d = 8
	r = c + d
	s = c + 4
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = 24
	f = 65280
	t = base.B2i32(b<<(uint(e)%32)|b&f<<(uint(d)%32)|(i(u(b)>>(uint(d)%32))&f|i(u(b)>>(uint(e)%32))) != 873422344)
	if b<<(uint(e)%32)|b&f<<(uint(d)%32)|(i(u(b)>>(uint(d)%32))&f|i(u(b)>>(uint(e)%32))) != 873422344 {
		goto c
	}
	*I(p.Add(a, u(q))) = l2 + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = 24
	k = 65280
	l = 8
	*I(p.Add(a, u(r))) = g<<(uint(h)%32) | g&k<<(uint(l)%32) | (i(u(g)>>(uint(l)%32))&k | i(u(g)>>(uint(h)%32)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, u(s))) = n<<(uint(h)%32) | n&k<<(uint(l)%32) | (i(u(n)>>(uint(l)%32))&k | i(u(n)>>(uint(h)%32)))
c:
	if t == 0 {
		goto d
	}
	Fn57541(m, l2, 873422344, 4, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	D = Fn9478(m, l0)
	a = m.M
	Fn57543(m, l2+12, l0, D+1, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	w = base.I32_wrap_i64(j(v(l1) >> 32))
	if t|base.B2i32(F != w) != 1 {
		goto g
	}
	x = 4
	Fn57541(m, l2+x, w, x, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	Fn57541(m, l2+8, base.I32_wrap_i64(l1), 4, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	C = Fn9471(m, B, l0)
	a = m.M
	if C == 0 {
		goto f
	}
	goto e
a:
	return
}
func Fn58846(m *base.Module) int32 {
	var o u
	a := m.M
	var q, b, r, s, g, c, h, e, d, t, w, f, l, n, x, y i
	var z, A, C, D, E i
	var F j
	_ = D
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 599
	*I(p.Add(a, v(u(b))+8)) = 338297
	F = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = F
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, r+440, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	c = *I(p.Add(a, k[28]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	if h == g {
		n = g
		goto b
	}
	e = 0
	d = h
c:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if t != 2 {
		f = e
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 1))))
	f = e + w
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	if l != 0 {
		e = f
		d = l
		goto c
	}
	n = f
b:
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(440), 4))), u(x))
	y = base.AtomicLoad32_8u(m, c, i(468))
	if y != 1 {
		goto e
	}
	z = 0
	base.AtomicStore32_8(m, c, i(468), z)
	A = *I(p.Add(a, v(u(c))+444))
	Fn57688(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, k[18]))
	*I(p.Add(a, k[18])) = E + 1
e:
	m.G0 = b + 16
	return n
a:
	return 0
}
func Fn59041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, d, w, n, o, q, b, x, e, r, s, f, t, g, y, z i
	var h, k, c i
	var A j
	if l0 != 0 {
		goto c
	}
	b = 0
d:
	x = Fn9478(m, l2)
	a = m.M
	e = x + 1
	r = e + b
	s = (r + 7) & -8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	A = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(s)+base.I64_extend_i32_u(t)) <= v(A) {
		h = f
		k = t
		goto a
	}
	g = Fn59052(m, l3, r)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	c = 0
g:
	if b == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l0, b)
b:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, c+b, l2, e)
h:
	return c
c:
	if l1 == 0 {
		q = l0
		goto i
	}
	l = l1
	d = l0
j:
	w = Fn9478(m, d)
	a = m.M
	n = d + w + 1
	o = l + -1
	if o != 0 {
		l = o
		d = n
		goto j
	}
	q = n
i:
	b = q - l0
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = k + s
	c = h + k
	goto g
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = g
	k = z
	goto a
e:
	return 0
}
func Fn59383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, h, k, c, l, n, o, q, r, e, s i
	var t j
	_, _ = g, q
	d = 0
	f = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+68)) = b(d)
	*I(p.Add(a, v(u(l0))+64)) = 8
	*J(p.Add(a, v(u(l0))+52)) = 0
	*I(p.Add(a, v(u(l0))+60)) = l0 + 72
	g = Fn60052(m, l0, 24479, 24480, 24358, 4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < k {
		goto b
	}
	c = Fn60392(m, 56)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(n)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = c + 9
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = e
	s = *I(p.Add(a, u(c)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+52)) = c
	return l0
b:
	return l0
c:
	*I(p.Add(a, u(l1))) = 7
	*I(p.Add(a, v(u(l0))+52)) = 0
	goto b
a:
	o = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	q = Fn59424(m, l0+56)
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
	return 0
}
func Fn59672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, q, J, K, r, e, b, L, N, f, O, s, P, t, w i
	var j, x, y, Q, k, z, A, R, C, S, D, E, U, g, h, V i
	var F, c, G, W, X, Y, Z, l, n i
	if l1 == l2 {
		return 1
	}
	o = l2 + -2
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if d&63488 == 55296 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(J+i(u(d)>>5)&2046)), 0, 2))))
	g = d&63 + K
	h = q
a:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	F = 1
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+g<<(uint(F)%32))), 0, 2))))
	G = 0
	if c&F == G {
		l = G
		goto b
	}
	if c != 1 {
		goto f
	}
	n = 1
d:
	return n
e:
	if o == l1 {
		goto c
	}
	if d&1024 == 0 {
		goto c
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+-4)), 0, 2))))
	if r&64512 != 55296 {
		goto c
	}
	e = d + r<<10 + -56613888
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if e < L {
		goto g
	}
	N = *I(p.Add(a, v(u(b))+12))
	g = N + -2
	h = b
	goto a
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	g = U + -1
	h = E
	goto a
g:
	f = *I(p.Add(a, u(b)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 1))))
	if O != 0 {
		goto h
	}
	s = 2040
i:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+e>>14<<1+s)), 0, 2))))
	t = i(*T(p.Add(a, base.MemoryEA(m, v(u(f+i(u(e)>>8)&62+P<<1)), 0, 2))))
	w = t & 65535
	j = i(u(e) >> 4)
	x = j & 31
	if t < 0 {
		goto j
	}
	y = 1
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+x<<(uint(y)%32)+w<<(uint(y)%32))), 0, 2))))
	D = Q
k:
	g = D + e&15
	h = b
	goto a
h:
	s = 128
	goto i
j:
	k = 1
	z = 2
	A = f + w&32767<<(uint(k)%32) + j&24<<(uint(k)%32) + i(u(x)>>(uint(z)%32))&6
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	C = j & 7 << (uint(k) % 32)
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+C)), 2, 2))))
	D = R<<(uint(C+z)%32)&196608 | S
	goto k
b:
	n = l
	goto d
f:
	if l3 == 0 {
		l = 1
		goto b
	}
	W = i(*H(p.Add(a, v(u(l0))+22)))
	if u(c) < u(W) {
		goto l
	}
	X = i(*H(p.Add(a, v(u(l0))+26)))
	if !(u(X&65535) <= u(c)) {
		n = base.B2i32(u(c&6) < 3)
		goto d
	}
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y+c&65534)), 0, 2))))
	l = base.B2i32(u(Z) < 512)
	goto b
}
func Fn60102(m *base.Module, l0 int32) {
	a := m.M
	var d, c, h, e, j, l, n, b, o, f, q, r, s, g, t, w i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 11206224 {
		b = d
		goto d
	}
	h = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if e == h {
		goto e
	}
	j = *I(p.Add(a, k[29]))
	m.T0[e].(func(*base.Module, i, i))(m, j, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
f:
	n = *I(p.Add(a, v(u(l0))+4))
	b = n
d:
	if b == 11206224 {
		goto b
	}
	o = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if f == o {
		goto g
	}
	q = *I(p.Add(a, k[29]))
	m.T0[f].(func(*base.Module, i, i))(m, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	if l0 == 11206224 {
		goto c
	}
	s = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == s {
		goto h
	}
	t = *I(p.Add(a, k[29]))
	m.T0[g].(func(*base.Module, i, i))(m, t, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
e:
	Fn9058(m, c)
	a = m.M
	goto f
a:
	return
g:
	Fn9058(m, b)
	a = m.M
	goto b
c:
	return
h:
	Fn9058(m, l0)
	a = m.M
	goto c
}
func Fn60134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, s, a, t, d, e, c, f, k, w, x, y, g, h, l, n i
	var o, q, z, A, C, r i
	j = 0
	s = m.G0
	a = s - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = j
	if -1 < l2 {
		d = l2
		goto d
	}
	t = Fn9478(m, l1)
	b = m.M
	d = t
d:
	if d < 1 {
		o = l1
		q = j
		goto a
	}
	e = l1
	c = l1
	f = 0
	k = d + 1
e:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 1))))
	if w != 45 {
		goto f
	}
	x = m.T0[l0].(func(*base.Module, i, i, i) i)(m, a+12, e, f)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto g
	}
	r = 0
h:
	m.G0 = a + 16
	return r
a:
	z = m.T0[l0].(func(*base.Module, i, i, i) i)(m, a+12, o, q)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(b, v(u(a))+12))
	r = z & base.B2i32(-1 < C)
	goto h
i:
	o = g
	q = h
	goto a
c:
	l = 1
	n = k + -1
	if l < n {
		e = g
		c = c + l
		f = h
		k = n
		goto e
	}
	goto i
f:
	g = e
	h = f + 1
	goto c
g:
	g = c + 1
	h = 0
	goto c
b:
	return 0
}
func Fn60170(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, c, e, o, q, f, r, g, s, t, w, x, h, y, l i
	var d j
	_, _ = s, w
	b = l0
	n = m.G0
	c = n - 16
	m.G0 = c
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4)))))
	if e != 0 {
		l = e
		goto b
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526272), 4)))))
	if o == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 24833
	*I(p.Add(a, v(u(c))+8)) = c + 12
	Fn7918(m, 18526272, c+8, 22516)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18526260, 4)))
	Fn8039(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4)))))
	if g != 0 {
		h = g
		goto d
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = d
	s = 24
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4))), u(b))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4)))))
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18526264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = x
	*I(p.Add(a, k[30])) = b
	h = t
d:
	Fn8040(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = h
b:
	m.G0 = c + 16
	return l
a:
	return 0
}
func Fn60302(m *base.Module, l0 int32) {
	a := m.M
	var q, b, f, r, g, c, h, s, j, d, k, t, l, e, n, w i
	var o i
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 1))))
	if q == 0 {
		e = 0
		for {
			n = l0 + 648 + e
			w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			*I(p.Add(a, u(n))) = w & -536879105
			o = e + 4
			if o != 128 {
				e = o
				continue
			}
			break
			break
		}
	} else {
		b = 0
		for {
			f = l0 + 264 + b
			r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			*I(p.Add(a, u(f))) = r | 3
			g = b + 4
			if g != 256 {
				b = g
				continue
			}
			break
			break
		}
		c = 0
		for {
			h = l0 + 520 + c
			s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			*I(p.Add(a, u(h))) = s | 1
			j = c + 4
			if j != 128 {
				c = j
				continue
			}
			break
			break
		}
		d = 0
		for {
			k = l0 + 648 + d
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, u(k))) = t&-536879105 | 8192
			l = d + 4
			if l != 128 {
				d = l
				continue
			}
			break
			break
		}
	}
	return
}
func Fn60379(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, t, c, b, w, n, o, q, d, x, y, g, r, z i
	var A, C, D, s, f, E, e i
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if j&17 != 0 {
		e = 0
		goto a
	}
	k = l0 + 6
	l = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = base.I32_extend16_s(j)
	if c < l {
		goto d
	}
	b = c >> 5
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = c & 2
	if n != 0 {
		goto f
	}
	o = w
g:
	if o <= b {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if n != 0 {
		goto i
	}
	d = q
j:
	if c&8 == 0 {
		goto k
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+b<<1)), 0, 2))))
	if x != 0 {
		goto b
	}
	e = d
a:
	return e
c:
	E = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(f+b<<1)), 0, 2))) = h(E)
	e = f
	goto a
b:
	g = 0
	r = 1
	z = Fn60343(m, l0, b+r, -1, r, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto l
	}
	if z == 0 {
		e = g
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	D = i(*B(p.Add(a, v(u(l0))+4)))
	if D&2 != 0 {
		goto m
	}
	s = C
n:
	f = s
	goto c
h:
	if b == 2147483647 {
		e = l
		goto a
	}
	goto b
d:
	b = t
	goto e
f:
	o = 29
	goto g
i:
	d = k
	goto j
k:
	if c&4 == 0 {
		f = d
		goto c
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+-4, i(0), 4)))))
	if y != 1 {
		goto b
	}
	f = d
	goto c
l:
	return 0
m:
	s = k
	goto n
}
func Fn60582(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, n, o, q, r, s, d, e, h, b, t, w, x, y, z, A i
	var f, k, l, c i
	var B, C j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if 0 < g {
		d = g
		goto b
	}
	B = *J(p.Add(a, v(u(l0))+32))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = m.T0[o].(func(*base.Module, i, j, i) i)(m, l0, B, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto d
	}
	return -1
b:
	e = d + -1
	*I(p.Add(a, v(u(l0))+40)) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+e<<1)), 0, 2))))
	if b&64512 != 56320 {
		c = b
		goto a
	}
	if 1 < d {
		f = e
		k = h
		goto e
	}
	C = *J(p.Add(a, v(u(l0))+32))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	x = m.T0[w].(func(*base.Module, i, j, i) i)(m, l0, C, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		c = b
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+40))
	A = *I(p.Add(a, v(u(l0))+48))
	f = z
	k = A
e:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+f<<1+-2)), 0, 2))))
	if l&64512 != 55296 {
		c = b
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = f + -1
	c = b + l<<10 + -56613888
a:
	return c
d:
	s = *I(p.Add(a, v(u(l0))+40))
	d = s
	goto b
c:
	return 0
}
func Fn60584(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, f, b, g, h, k, l, n, o, q, r, d, s, t, w, x i
	var y, z i
	var A, B, C, D, E, e j
	_, _ = q, y
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c < 1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = c + -1
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+b<<1)), 0, 2))))
	if g&64512 == 56320 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+28))
	if h < b {
		goto d
	}
	A = *J(p.Add(a, v(u(l0))+32))
	return A + base.I64_extend_i32_u(b)
a:
	q = Fn60582(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+40))
	s = *I(p.Add(a, v(u(l0))+28))
	if s < d {
		goto e
	}
	D = *J(p.Add(a, v(u(l0))+32))
	e = D + base.I64_extend_i32_s(d)
f:
	y = Fn60581(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return e
c:
	if c != 0 {
		goto a
	}
	C = *J(p.Add(a, v(u(l0))+32))
	if base.B2i32(C == 0) == 0 {
		goto a
	}
	return 0
d:
	*I(p.Add(a, v(u(l0))+40)) = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	B = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, v(u(l0))+40))
		*I(p.Add(a, v(u(l0))+40)) = o + 1
		return B
	}
b:
	return 0
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	E = m.T0[w].(func(*base.Module, i) j)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = E
	goto f
}
func Fn60590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, k, b, l, n, e, o, d, q, f, c i
	_ = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < g {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if h&1 == 0 {
		goto a
	}
	j = Fn60591(m, l0, 0, 0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 1
	return l0
a:
	b = Fn60588(m, l0, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, u(l2)))
	if 0 < n {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = l1
	*I(p.Add(a, v(u(b))+52)) = 11534536
	*I(p.Add(a, v(u(b))+8)) = 4
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if e&17 != 0 {
		d = 0
		goto c
	}
	if e&2 == 0 {
		goto e
	}
	d = l1 + 6
c:
	*I(p.Add(a, v(u(b))+48)) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = i(*T(p.Add(a, v(u(l1))+4)))
	*J(p.Add(a, v(u(b))+32)) = 0
	if f < 0 {
		goto f
	}
	c = f >> 5
g:
	*I(p.Add(a, v(u(b))+44)) = c
	*I(p.Add(a, v(u(b))+28)) = c
	*J(p.Add(a, v(u(b))+16)) = base.I64_extend_i32_s(c)
d:
	return b
b:
	return 0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = o
	goto c
f:
	c = q
	goto g
}
func Fn60787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d j
	var l, n, c, e, b, f, o, g, q, r, h, s, k i
	switch l1 + -5 {
	case 0:
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		*I(p.Add(a, v(u(l0))+32)) = l & -5
	case 1:
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		*I(p.Add(a, v(u(l0))+32)) = n | 4
	default:
		if u(l1+-30) < 2 {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
			if e == 0 {
			} else {
				b = 0
				f = e
				for {
					switch l1 + -30 {
					case 0:
						o = *I(p.Add(a, v(u(c))+80))
						g = o + b
						q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						*I(p.Add(a, u(g))) = q | 1
					case 1:
						r = *I(p.Add(a, v(u(c))+80))
						h = r + b
						s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						*I(p.Add(a, u(h))) = s & -2
					default:
					}
					k = f + -1
					if k != 0 {
						b = b + 480
						f = k
						continue
					}
					break
					break
				}
			}
		} else {
			if l1 != 24 {
			} else {
				d = -4294967296
				*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
				*J(p.Add(a, v(u(l0))+8)) = d
			}
		}
	}
	return 0
}
func Fn60827(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, c, l, r, g, s, n, t, w, x, y, z, d, A, C i
	var h, e, D, E, F, G, H, J, j, k, f, K, L i
	_, _ = w, L
	o = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(o)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 332, 4)))
	if r != 0 {
		goto a
	}
	g = l + 72
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s&15 != 0 {
		goto e
	}
	n = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if t == n {
		goto a
	}
e:
	w = Fn9547(m, g, 0)
	a = m.M
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	y = Fn61015(m, x, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+472)) = 0
	d = *I(p.Add(a, v(u(l0))+4))
	A = i(*B(p.Add(a, v(u(c))+15)))
	if A != 1 {
		f = d
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 332, 4)))
	if C != 0 {
		f = d
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+460))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
		j = d
		k = h
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if D == 0 {
		j = d
		k = h
		goto d
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+460))
	j = H
	k = J
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	f = j
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 332, 4)))
	if K != 0 {
		goto f
	}
	L = Fn9550(m, f+72)
	a = m.M
f:
	m.G0 = c + 16
	return y
b:
	return 0
}
func Fn60934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, j, c, t, k, l, w, x, y, z, A, n, d, b, e i
	var f, g, B, C, o, q, D, E, F, G, H, r, J i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = 1
	c = s + j
	*I(p.Add(a, v(u(l0))+8)) = c
	t = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = i(u(c) >> (uint(j) % 32))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+l<<2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, t, l1+k, w+k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+20))
	if y*A <= -1 {
		goto b
	}
	r = c
c:
	J = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J+r<<2)), 0, 4))) = l1
	return
b:
	d = c
	e = l
	n = d
	b = e
d:
	f = *I(p.Add(a, u(l0)))
	g = 2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f+b<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+n<<(uint(g)%32))), 0, 4))) = B
	C = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l0))+16))
	q = i(u(b) >> 1)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+q<<(uint(g)%32))), 0, 4)))
	E = *I(p.Add(a, v(u(l0))+24))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, C, l1+o, D+o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+20))
	if F*H < 0 {
		d = b
		e = q
		n = d
		b = e
		goto d
	}
	r = b
	goto c
a:
	return
}
func Fn61135(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var h, c, e, k, l, f, n, o, q, r, s, t, w, g, x, y i
	var z, A i
	var d, C, D, E, F, G, K, L j
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 2))))
	f = k + l<<3
	d = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = l2
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 1))))
	o = n | 32
	*B(p.Add(a, v(u(e))+200)) = b(o)
	C = j(v(d) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(C)
	D = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+10)) = b(D)
	E = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+9)) = b(E)
	F = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+8)) = b(F)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(d)
	G = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+14)) = b(G)
	K = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+13)) = b(K)
	L = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+12)) = b(L)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 464, 4)))
	r = Fn60877(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 556, 4)))
	g = 8
	x = i(*H(p.Add(a, v(u(l1))+10)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	z = Fn52112(m, q, r, w, l2, l3, c+g, g, x, base.B2i32(y != 2))
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		return z
	}
a:
	return 0
}
func Fn61165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, f, t, c, d, g, w, h, b, j, x, y, k, l, z i
	var e, n, A, o, q, C i
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if r&40 == 0 {
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 2))))
		return s
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))))
	if t != 0 {
		goto b
	}
	o = f
	q = l1
c:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 2))))
	return q - l1 + C
b:
	c = f
	d = l1
d:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))))
	if g&16 != 0 {
		goto e
	}
	b = d
f:
	if g&41 == 0 {
		goto g
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if j == 255 {
		goto h
	}
	k = j
	l = 1
i:
	e = b + l + k
a:
	n = c + 28
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))))
	if A != 0 {
		c = n
		d = e
		goto d
	}
	o = n
	q = e
	goto c
e:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = d + 1
	if w == 0 {
		e = h
		goto a
	}
	b = h
	goto f
g:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	e = b + z
	goto a
h:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	k = x<<8 | y
	l = 3
	goto i
}
func Fn61682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, t, g, f, w, x, y, z, h, j, c, k, A, l, C i
	var n, D, o, q, r, s i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(t) {
		s = -1
	} else {
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
		f = *I(p.Add(a, v(u(l0))+20))
		w = *I(p.Add(a, u(e)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		if x == g {
			c = f
			k = d
		} else {
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if y == 0 {
			} else {
				z = 1
				*B(p.Add(a, u(l2))) = b(z)
			}
			h = d + -1
			*I(p.Add(a, v(u(l0))+24)) = h
			j = f + 1
			*I(p.Add(a, v(u(l0))+20)) = j
			c = j
			k = h
		}
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		C = i(*B(p.Add(a, v(u(c))+1)))
		n = k + -3
		*I(p.Add(a, v(u(l0))+24)) = n
		*I(p.Add(a, v(u(l0))+20)) = c + 3
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = D + 1
		o = A | l&255<<16 | C<<8
		if l < 0 {
			q = o | -16777216
		} else {
			q = o
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
		if n != 0 {
			r = 0
		} else {
			r = l1
		}
		s = r
	}
	return s
}
func Fn61817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = x + n<<6
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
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
func Fn61858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = x + n<<9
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
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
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
func Fn61862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, k, l, n, o, q, r, s, t, w i
	var x, A, B, C, D, y, E, z, e j
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if g == f {
	} else {
		d = f
		for {
			b = l0 + d
			x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if x == 0 {
			} else {
				c = l1 + d
				A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
				*J(p.Add(a, u(c))) = A + x
				h = 8
				k = c + h
				B = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
				l = b + h
				C = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				*J(p.Add(a, u(k))) = B + C
				n = 16
				o = c + n
				D = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
				q = b + n
				y = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				if v(D) <= v(y) {
				} else {
					*J(p.Add(a, u(o))) = y
				}
				r = 24
				s = c + r
				E = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				t = b + r
				z = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
				if v(z) <= v(E) {
				} else {
					*J(p.Add(a, u(s))) = z
				}
				e = 0
				*J(p.Add(a, u(b))) = e
				*J(p.Add(a, u(l))) = e
				*J(p.Add(a, u(q))) = -1
				*J(p.Add(a, u(t))) = e
			}
			w = d + 32
			if u(l0+w) < u(l0+g<<5) {
				d = w
				continue
			}
			break
			break
		}
	}
	return
}
func Fn61864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, k, l, n, o, q, r, s, t, w i
	var x, A, B, C, D, y, E, z, e j
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if g == f {
	} else {
		d = f
		for {
			b = l0 + d
			x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if x == 0 {
			} else {
				c = l1 + d
				A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
				*J(p.Add(a, u(c))) = A + x
				h = 8
				k = c + h
				B = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
				l = b + h
				C = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				*J(p.Add(a, u(k))) = B + C
				n = 16
				o = c + n
				D = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
				q = b + n
				y = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				if v(D) <= v(y) {
				} else {
					*J(p.Add(a, u(o))) = y
				}
				r = 24
				s = c + r
				E = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				t = b + r
				z = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
				if v(z) <= v(E) {
				} else {
					*J(p.Add(a, u(s))) = z
				}
				e = 0
				*J(p.Add(a, u(b))) = e
				*J(p.Add(a, u(l))) = e
				*J(p.Add(a, u(q))) = -1
				*J(p.Add(a, u(t))) = e
			}
			w = d + 32
			if u(l0+w) < u(l0+g<<5) {
				d = w
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 1048575 < u(f) {
		goto a
	}
	h = f & 1023
	b = i(u(f) >> 10)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 72
	k = h * j
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B*j
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(72))
	o = D + b<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = E
	w = 0
	goto f
b:
	s = b + 1
	if s != 1024 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 72
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn62242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var o, q, r, s, D, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 65535 < u(f) {
		goto a
	}
	h = f & 255
	b = i(u(f) >> 8)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 6
	k = h << (uint(j) % 32)
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B<<(uint(j)%32)
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	o = g>>6 + b<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = D
	w = 0
	goto f
b:
	s = b + 1
	if s != 256 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 64
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn62244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 16777215 < u(f) {
		goto a
	}
	h = f & 4095
	b = i(u(f) >> 12)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 704
	k = h * j
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B*j
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(704))
	o = D + b<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = E
	w = 0
	goto f
b:
	s = b + 1
	if s != 4096 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 704
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn62246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 65535 < u(f) {
		goto a
	}
	h = f & 255
	b = i(u(f) >> 8)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 224
	k = h * j
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B*j
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(224))
	o = D + b<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = E
	w = 0
	goto f
b:
	s = b + 1
	if s != 256 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 224
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn62382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 1048575 < u(f) {
		goto a
	}
	h = f & 1023
	b = i(u(f) >> 10)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 72
	k = h * j
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B*j
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(72))
	o = D + b<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = E
	w = 0
	goto f
b:
	s = b + 1
	if s != 1024 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 72
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn63106(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c i
	var d, e j
	a = Fn9012(m, 1008)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 976, 4))) = c
	d = 0
	*J(p.Add(b, v(u(a))+968)) = d
	*I(p.Add(b, v(u(a))+960)) = c
	*I(p.Add(b, v(u(a))+880)) = c
	*I(p.Add(b, v(u(a))+812)) = c
	*I(p.Add(b, v(u(a))+296)) = c
	*J(p.Add(b, v(u(a))+60)) = d
	*I(p.Add(b, v(u(a))+16)) = c
	*I(p.Add(b, v(u(a))+4)) = 15046372
	*J(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, v(u(a))+8)) = a + 984
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = d
	base.MemoryFill(m, a+72, i(0), i(33))
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 984, 8))) = e
	*I(p.Add(b, u(a))) = 11558200
	*I(p.Add(b, v(u(a))+12)) = 18715096
	*J(p.Add(b, base.MemoryEA(m, v(u(a+992)), 0, 8))) = e
	*I(p.Add(b, base.MemoryEA(m, v(u(a+1000)), 0, 4))) = 0
	return a
}
func Fn63109(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c i
	var d, e j
	a = Fn9012(m, 1008)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 976, 4))) = c
	d = 0
	*J(p.Add(b, v(u(a))+968)) = d
	*I(p.Add(b, v(u(a))+960)) = c
	*I(p.Add(b, v(u(a))+880)) = c
	*I(p.Add(b, v(u(a))+812)) = c
	*I(p.Add(b, v(u(a))+296)) = c
	*J(p.Add(b, v(u(a))+60)) = d
	*I(p.Add(b, v(u(a))+16)) = c
	*I(p.Add(b, v(u(a))+4)) = 15046476
	*J(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, v(u(a))+8)) = a + 984
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = d
	base.MemoryFill(m, a+72, i(0), i(33))
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 984, 8))) = e
	*I(p.Add(b, u(a))) = 11558276
	*I(p.Add(b, v(u(a))+12)) = 18715096
	*J(p.Add(b, base.MemoryEA(m, v(u(a+992)), 0, 8))) = e
	*I(p.Add(b, base.MemoryEA(m, v(u(a+1000)), 0, 4))) = 0
	return a
}
func Fn63310(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, d, n, f, o, q, g, r, s, t i
	var e, h j
	c = Fn9013(m, 297232, 9685386)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if c == 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
		*I(p.Add(a, v(u(c))+4)) = 15047860
		*I(p.Add(a, u(c))) = 11561232
		*I(p.Add(a, v(u(c))+8)) = c + 297216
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
		*B(p.Add(a, v(u(d))+v(k[31]))) = b(f)
		*B(p.Add(a, v(u(d))+v(k[32]))) = b(n)
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 214452, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296064, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 8))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 4))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 8))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[36]))), 0, 4))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 8))) = e
		o = m.G1
		q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
		*I(p.Add(a, v(u(d))+12)) = q
		g = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296104, 4))) = g
		*I(p.Add(a, u(d))) = 11543960
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296180, 4))) = g
		r = *I(p.Add(a, v(u(c))+36))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 297208, 8))) = h
		*B(p.Add(a, v(u(c))+v(k[38]))) = b(g)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[39]))), 0, 8))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4))) = g
		*B(p.Add(a, v(u(c))+v(k[41]))) = b(base.B2i32(t == 16))
	}
	return c
}
func Fn63395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, g, b, h, F, j, s, G, H, J, t, K, w, x, l, L i
	var N, y, O, z, A, n, f, P, C, o, q, D, Q, R, d, r i
	var c, e i
	E = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(b) < u(g) {
		e = E
		goto b
	}
	h = 0
	F = *I(p.Add(a, k[42]))
	if u(g+F<<8) <= u(b) {
		e = h
		goto b
	}
	if b == 0 {
		e = h
		goto b
	}
	if (b-g)&255 != 0 {
		e = h
		goto b
	}
	j = b + 24
	s = 128
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if G != 0 {
		goto e
	}
	n = s
	f = j
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j+n)), 0, 4)))
	C = l0 + 13
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	q = i(*B(p.Add(a, v(u(l0))+12)))
	D = *I(p.Add(a, v(u(l0))+8))
	if D != 0 {
		goto f
	}
	if q != 0 {
		r = 0 & q
		goto c
	}
	if o == P {
		goto g
	}
	c = 0
a:
	e = c
b:
	return e
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	J = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(J+384)), 0, 4)))
	if t != 0 {
		goto h
	}
	w = 0
i:
	x = *I(p.Add(a, v(u(b))+156))
	if u(w+-1) < u(H) {
		goto j
	}
	l = j
k:
	if x == 0 {
		n = s
		f = l
		goto d
	}
	L = *I(p.Add(a, v(u(b))+164))
	N = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if y != 0 {
		goto l
	}
	z = 0
m:
	if u(z+-1) < u(L) {
		goto n
	}
	A = 128
o:
	n = A
	f = l
	goto d
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = K
	goto i
j:
	l = x
	goto k
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1968, 4)))
	z = O
	goto m
n:
	A = 136
	goto o
c:
	c = r
	goto a
f:
	if q == 0 {
		goto p
	}
	d = 1
q:
	switch D + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		r = 0
		goto c
	}
g:
	Q = Fn9479(m, f, C, o)
	a = m.M
	c = base.B2i32(Q == 0)
	goto a
p:
	R = Fn9479(m, f, C, o)
	a = m.M
	d = R
	goto q
t:
	r = base.B2i32(0 < d)
	goto c
u:
	c = i(u(d) >> 31)
	goto a
s:
	c = base.B2i32(d < 1)
	goto a
r:
	c = base.B2i32(-1 < d)
	goto a
}
func Fn63396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, g, b, h, F, j, s, G, H, J, t, K, w, x, l, L i
	var N, y, O, z, A, n, f, P, C, o, q, D, Q, R, d, r i
	var c, e i
	E = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(b) < u(g) {
		e = E
		goto b
	}
	h = 0
	F = *I(p.Add(a, k[43]))
	if u(g+F<<8) <= u(b) {
		e = h
		goto b
	}
	if b == 0 {
		e = h
		goto b
	}
	if (b-g)&255 != 0 {
		e = h
		goto b
	}
	j = b + 24
	s = 128
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if G != 0 {
		goto e
	}
	n = s
	f = j
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j+n)), 0, 4)))
	C = l0 + 13
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	q = i(*B(p.Add(a, v(u(l0))+12)))
	D = *I(p.Add(a, v(u(l0))+8))
	if D != 0 {
		goto f
	}
	if q != 0 {
		r = 0 & q
		goto c
	}
	if o == P {
		goto g
	}
	c = 0
a:
	e = c
b:
	return e
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	J = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(J+384)), 0, 4)))
	if t != 0 {
		goto h
	}
	w = 0
i:
	x = *I(p.Add(a, v(u(b))+156))
	if u(w+-1) < u(H) {
		goto j
	}
	l = j
k:
	if x == 0 {
		n = s
		f = l
		goto d
	}
	L = *I(p.Add(a, v(u(b))+164))
	N = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if y != 0 {
		goto l
	}
	z = 0
m:
	if u(z+-1) < u(L) {
		goto n
	}
	A = 128
o:
	n = A
	f = l
	goto d
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = K
	goto i
j:
	l = x
	goto k
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1968, 4)))
	z = O
	goto m
n:
	A = 136
	goto o
c:
	c = r
	goto a
f:
	if q == 0 {
		goto p
	}
	d = 1
q:
	switch D + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		r = 0
		goto c
	}
g:
	Q = Fn9479(m, f, C, o)
	a = m.M
	c = base.B2i32(Q == 0)
	goto a
p:
	R = Fn9479(m, f, C, o)
	a = m.M
	d = R
	goto q
t:
	r = base.B2i32(0 < d)
	goto c
u:
	c = i(u(d) >> 31)
	goto a
s:
	c = base.B2i32(d < 1)
	goto a
r:
	c = base.B2i32(-1 < d)
	goto a
}
func Fn63397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, g, b, h, F, j, s, G, H, J, t, K, w, x, l, L i
	var N, y, O, z, A, n, f, P, C, o, q, D, Q, R, d, r i
	var c, e i
	E = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(b) < u(g) {
		e = E
		goto b
	}
	h = 0
	F = *I(p.Add(a, k[44]))
	if u(g+F<<8) <= u(b) {
		e = h
		goto b
	}
	if b == 0 {
		e = h
		goto b
	}
	if (b-g)&255 != 0 {
		e = h
		goto b
	}
	j = b + 24
	s = 128
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if G != 0 {
		goto e
	}
	n = s
	f = j
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j+n)), 0, 4)))
	C = l0 + 13
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	q = i(*B(p.Add(a, v(u(l0))+12)))
	D = *I(p.Add(a, v(u(l0))+8))
	if D != 0 {
		goto f
	}
	if q != 0 {
		r = 0 & q
		goto c
	}
	if o == P {
		goto g
	}
	c = 0
a:
	e = c
b:
	return e
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	J = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(J+384)), 0, 4)))
	if t != 0 {
		goto h
	}
	w = 0
i:
	x = *I(p.Add(a, v(u(b))+156))
	if u(w+-1) < u(H) {
		goto j
	}
	l = j
k:
	if x == 0 {
		n = s
		f = l
		goto d
	}
	L = *I(p.Add(a, v(u(b))+164))
	N = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if y != 0 {
		goto l
	}
	z = 0
m:
	if u(z+-1) < u(L) {
		goto n
	}
	A = 128
o:
	n = A
	f = l
	goto d
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = K
	goto i
j:
	l = x
	goto k
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1968, 4)))
	z = O
	goto m
n:
	A = 136
	goto o
c:
	c = r
	goto a
f:
	if q == 0 {
		goto p
	}
	d = 1
q:
	switch D + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		r = 0
		goto c
	}
g:
	Q = Fn9479(m, f, C, o)
	a = m.M
	c = base.B2i32(Q == 0)
	goto a
p:
	R = Fn9479(m, f, C, o)
	a = m.M
	d = R
	goto q
t:
	r = base.B2i32(0 < d)
	goto c
u:
	c = i(u(d) >> 31)
	goto a
s:
	c = base.B2i32(d < 1)
	goto a
r:
	c = base.B2i32(-1 < d)
	goto a
}
func Fn63556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, j, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto c
	}
	c = g
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = l
f:
	j = h & 65535
	switch j {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63377(m, l0+128, j+-2, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		c = k
		d = d + 4
		goto d
	}
c:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(e)>>3))), 0, 1))))
	if i(u(q)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, c, s, t, 16044356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
g:
	Fn63353(m, c, l0+20)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn64248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 16777215 < u(f) {
		goto a
	}
	h = f & 4095
	b = i(u(f) >> 12)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 704
	k = h * j
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B*j
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(704))
	o = D + b<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = E
	w = 0
	goto f
b:
	s = b + 1
	if s != 4096 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 704
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn64338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, h, c, l, e, n, t, o, q, w, d, x, r, f i
	var y j
	g = 134
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4584, 1))))
	if s != 1 {
		f = g
	} else {
		h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003360, 8))) = y
		c = *I(p.Add(a, v(u(l2))+68))
		l = 64
		if u(c) < u(l) {
			e = c
		} else {
			e = l
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003436, 4))) = e
		n = l0 + 1003368
		if c == 0 {
			o = e
		} else {
			if c == 0 {
			} else {
				base.MemoryCopy(m, n, l2, c)
			}
			t = *I(p.Add(a, v(u(l0))+v(k[45])))
			o = t
		}
		q = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 1))) = b(q)
		w = *I(p.Add(a, v(u(l2))+1112))
		d = *I(p.Add(a, v(u(l2))+1100))
		if d == q {
		} else {
			if d == 0 {
			} else {
				base.MemoryCopy(m, l0+1003440, l2+72, d)
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004468, 4))) = w
		*I(p.Add(a, v(u(l0))+v(k[46]))) = d
		if h&3 != 2 {
			f = g
		} else {
			x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
			if h == x {
				r = 0
			} else {
				r = 134
			}
			f = r
		}
	}
	return f
}
func Fn65476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, c, d, e, g, O, P, Q, o, R, q, r, s, S, h, t i
	var w, x, y, z, T, A, C, D, E, F, U, G, V, n, W, f i
	var X, Y, H, Z, K, k, L i
	var l, aa, ab j
	N = m.G0
	c = N - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l3
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, v(u(c))+8)) = c + 20
	if l1 == l2 {
		V = 1
		*B(p.Add(a, v(u(c))+16)) = b(V)
	} else {
		d = l1
		e = l3
		for {
			g = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
			l = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = l
			O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			*I(p.Add(a, v(u(e))+4)) = O
			aa = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
			*J(p.Add(a, v(u(e))+8)) = aa
			*I(p.Add(a, v(u(d))+4)) = g
			*J(p.Add(a, v(u(d))+8)) = l
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = l
			P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			*I(p.Add(a, v(u(e))+16)) = P
			ab = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8)))
			*J(p.Add(a, v(u(e))+20)) = ab
			Q = *I(p.Add(a, u(d)))
			*I(p.Add(a, u(e))) = Q
			*I(p.Add(a, v(u(d))+16)) = g
			*J(p.Add(a, v(u(d))+20)) = l
			o = 28
			base.MemoryCopy(m, e+o, d+o, i(56))
			R = *I(p.Add(a, v(u(c))+24))
			q = 84
			r = R + q
			*I(p.Add(a, v(u(c))+24)) = r
			s = d + q
			if s != l2 {
				d = s
				e = r
				continue
			}
			break
			break
		}
		S = 1
		*B(p.Add(a, v(u(c))+16)) = b(S)
		h = l1
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = h + 16
			t = c + 28
			w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
			if x == 0 {
			} else {
				Fn65470(m, w, x)
				a = m.M
				y = *I(p.Add(a, u(t)))
				z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
				Fn9018(m, z, T-z)
				a = m.M
			}
			*I(p.Add(a, v(u(c))+28)) = h + 4
			A = c + 28
			C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
			if D == 0 {
			} else {
				Fn65470(m, C, D)
				a = m.M
				E = *I(p.Add(a, u(A)))
				F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
				U = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
				Fn9018(m, F, U-F)
				a = m.M
			}
			G = h + 84
			if G != l2 {
				h = G
				continue
			}
			break
			break
		}
	}
	n = c + 4
	W = m.G0
	f = W - 16
	m.G0 = f
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if X != 0 {
	} else {
		Y = *I(p.Add(a, v(u(n))+8))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
		Z = *I(p.Add(a, v(u(n))+4))
		K = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
		if H == K {
		} else {
			k = H
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = k + -68
				Fn65430(m, f+8)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = k + -80
				Fn65430(m, f+12)
				a = m.M
				L = k + -84
				if L != K {
					k = L
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = f + 16
	m.G0 = c + 32
	return
}
func Fn65653(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var w, x, h, e, k, l, n, o, f, y, a, q, z i
	var r, s, g, c, t j
	w = m.G0
	if -1 < l2 {
		goto b
	}
	if u(l2+1) < 4294967261 {
		goto a
	}
	if -1 < l0 {
		r = l0
		h = l1
		goto c
	}
	x = 45
	*B(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(x)
	r = 0 - l0
	h = l1 + 1
c:
	s = r
	e = h
	k = 0 - l2
d:
	if l3 != 0 {
		goto e
	}
	l = 14720633
f:
	g = base.I64_extend_i32_u(k)
	c = s
	n = 0
	o = w - 80 + 65
g:
	f = o + -1
	t = base.I64_div_u_s(c, g)
	y = i(*B(p.Add(d, base.MemoryEA(m, v(u(l+base.I32_wrap_i64(c-t*g))), 0, 1))))
	*B(p.Add(d, base.MemoryEA(m, v(u(f)), 0, 1))) = b(y)
	a = n + 1
	if v(g) <= v(c) {
		c = t
		n = a
		o = f
		goto g
	}
	if a == 0 {
		goto h
	}
	base.MemoryCopy(m, e, f, a)
h:
	q = e + a
	z = 0
	*B(p.Add(d, base.MemoryEA(m, v(u(q)), 0, 1))) = b(z)
	return q
a:
	return 0
b:
	if u(l2+-37) < 4294967261 {
		goto a
	}
	s = l0
	e = l1
	k = l2
	goto d
e:
	l = 14720596
	goto f
}
func Fn65984(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, f, g, w, h, l, x, c, d, n, y, z, A, B i
	var o, C, e, q, r j
	_ = z
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30108, 4)))
	if t == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30124, 4)))
	g = *I(p.Add(a, v(u(l0))+v(k[47])))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = w + -1
	o = 2870177450012600265
	l = b + 12
	if l == 0 {
		e = o
		goto b
	}
	C = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
	e = base.I64_rotl(C*-7046029288634856825^o, j(23))*-4417276706812531889 + 1609587929392839161
b:
	q = (j(v(e)>>33) ^ e) * -4417276706812531889
	r = (j(v(q)>>29) ^ q) * 1609587929392839161
	x = *I(p.Add(a, u(f)))
	c = h & base.I32_wrap_i64(j(v(r)>>32)^r)
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x+c<<2)), 0, 4)))
	if d == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 27304, 4)))
	if n == g {
		goto d
	}
	if n != 0 {
		c = c&h + 1
		goto c
	}
d:
	y = *I(p.Add(a, v(u(l0))+v(k[48])))
	z = Fn65988(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+v(k[48]))) = 0
	*I(p.Add(a, v(u(l0))+v(k[49]))) = -1
	*I(p.Add(a, v(u(l0))+v(k[50]))) = d
	B = *I(p.Add(a, v(u(l0))+v(k[47])))
	*I(p.Add(a, v(u(l0))+v(k[51]))) = B
a:
	m.G0 = b + 16
	return
e:
	return
}
func Fn65986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, o, q, r, s, f, g, h, t, b, w, x, j, l, d, y i
	var z, n, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 29956, 4)))
	o = base.B2i32(c == 7)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30188, 4)))
	if q != 0 {
		goto d
	}
	if c != 7 {
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+v(k[54])))
	g = r
	h = 0
f:
	t = *I(p.Add(a, v(u(l0))+v(k[55])))
	b = Fn65983(m, l0, t+g, h, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 4294967176 < u(b) {
		e = b
		goto b
	}
	if b|o == 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+v(k[54])))
	*I(p.Add(a, v(u(l0))+v(k[56]))) = x + b
	n = 4
g:
	*I(p.Add(a, v(u(l0))+v(k[52]))) = n
	e = 0
b:
	return e
c:
	n = 2
	goto g
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 7 {
		goto h
	}
	l = l2 - j
i:
	d = Fn65983(m, l0, j, l, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 4294967176 < u(d) {
		e = d
		goto b
	}
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = z + d
	goto c
e:
	s = *I(p.Add(a, v(u(l0))+v(k[53])))
	f = *I(p.Add(a, v(u(l0))+v(k[54])))
	g = f
	h = s - f
	goto f
a:
	return 0
h:
	l = 0
	goto i
}
func Fn66091(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, q, r, e, s, c, t, w, f, g, h, x, y i
	var d j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k < 1 {
		goto c
	}
	Fn66034(m, l0+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if n < 1 {
		goto d
	}
	Fn66058(m, l0+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if q < 1 {
		goto e
	}
	Fn45323(m, l0+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	e = *I(p.Add(a, v(u(l0))+8))
	if e&1 == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = s & -4
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto f
	}
	w = *I(p.Add(a, u(c)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(f)
	*I(p.Add(a, v(u(c))+4)) = f
b:
	if e&14 == 0 {
		goto g
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = d
g:
	h = 0
	*I(p.Add(a, v(u(l0))+8)) = h
	x = i(*B(p.Add(a, v(u(l0))+4)))
	if x&1 == h {
		goto h
	}
	Fn66280(m, l0+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	return
a:
	return
f:
	g = 0
	*B(p.Add(a, v(u(c))+11)) = b(g)
	*B(p.Add(a, u(c))) = b(g)
	goto b
}
func Fn66214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, s, h, d, k, e, l, n, b, t, w, x, y, c, z, A i
	var B, o, C, f, q, D, r, E i
	var F, G j
	g = 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = l0 + g
	d = *I(p.Add(a, v(u(l0))+4))
	if d != 0 {
		goto d
	}
	k = h
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l2 < 8 {
		b = g
		goto a
	}
	if d <= 1073741819 {
		goto f
	}
	b = 2147483647
a:
	if e != 0 {
		goto g
	}
	t = Fn9012(m, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	c = t
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	z = *I(p.Add(a, v(u(l0))+4))
	if z < 1 {
		goto b
	}
	if l1 < 1 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	base.MemoryCopy(m, c+8, A, l1)
c:
	B = *I(p.Add(a, v(u(l0))+4))
	o = B + 8
	C = *I(p.Add(a, v(u(l0))+8))
	f = C + -8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q != 0 {
		goto j
	}
	Fn9018(m, f, o)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, v(u(l0))+8)) = c + 8
	return
d:
	k = s + -8
	goto e
f:
	l = d<<1 + 8
	if l2 < l {
		goto k
	}
	n = l2
l:
	b = n
	goto a
k:
	n = l
	goto l
g:
	x = Fn66127(m, e, (b+15)&-8)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto i
	}
h:
	return
j:
	D = m.G1
	r = D + 576
	F = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if F != G {
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	Fn66209(m, E, f, o)
	a = m.M
m:
	goto b
}
func Fn66321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, z, e, k, l, c, f, A, n, o, g, q, r, d, h i
	var C, s, t, w, j, D, E, F, G i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(l3) < u(x) {
		e = l3
		goto a
	}
	y = Fn66231(m, l4, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = y
a:
	k = l0 << 3
	l = k | 2
	if 128 <= u(k) {
		goto c
	}
	g = e
	q = l
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	r = g + 1
	if 128 <= u(l2) {
		goto e
	}
	w = l2
	j = r
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(w)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, l1, j+1, l4)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return F
	}
b:
	return 0
c:
	c = l
	f = e
g:
	A = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(A)
	n = f + 1
	o = i(u(c) >> 7)
	if 16383 < u(c) {
		c = o
		f = n
		goto g
	}
	g = n
	q = o
	goto d
e:
	d = l2
	h = r
h:
	C = d | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(C)
	s = h + 1
	t = i(u(d) >> 7)
	if 16383 < u(d) {
		d = t
		h = s
		goto h
	}
	w = t
	j = s
	goto f
}
func Fn66370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, k, e, l, n, f, o, q, r, g i
	var s j
	h = m.G0
	c = h - 16
	m.G0 = c
	if 4087 < u(l1) {
		goto c
	}
	d = Fn66244(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l1
	if l1 == 0 {
		g = d
		goto b
	}
	base.MemoryCopy(m, d+9, l0, l1)
	g = d
b:
	m.G0 = c + 16
	return g
c:
	e = Fn9012(m, 4096)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 122
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(n)
	*J(p.Add(a, u(e))) = 17179873271
	base.MemoryCopy(m, e+9, l0, i(4087))
	f = Fn9012(m, 36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = e
	*I(p.Add(a, v(u(f))+8)) = 16777219
	*J(p.Add(a, u(f))) = 17179873271
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1 + -4087
	*I(p.Add(a, v(u(c))+8)) = l0 + 4087
	s = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = s
	q = Fn66386(m, f, c, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		g = q
		goto b
	}
a:
	return 0
}
func Fn66488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g i
	var n, h, d, k, o, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == -1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c != -1 {
		goto b
	}
	n = *J(p.Add(a, u(l1)))
	h = n >> 63
	*U(p.Add(a, u(l0))) = u(h)
	*I(p.Add(a, v(u(l0))+4)) = base.I32_wrap_i64(h) ^ -2147483648
c:
	*I(p.Add(a, v(u(l0))+8)) = -1
a:
	return l0
b:
	d = *J(p.Add(a, u(l0)))
	k = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = d - k
	if u(c) <= u(b) {
		e = b
		goto d
	}
	o = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = o + -1
	e = b + -294967296
d:
	*I(p.Add(a, v(u(l0))+8)) = e - c
	l = *J(p.Add(a, u(l0)))
	if -1 < k {
		goto e
	}
	if d <= l {
		goto a
	}
	f = -1
	g = 2147483647
f:
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = f
	goto c
e:
	if l <= d {
		goto a
	}
	f = 0
	g = -2147483648
	goto f
}
