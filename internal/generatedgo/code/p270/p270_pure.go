package p270

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p269"
	"sync/atomic"
	p "unsafe"
)

func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, q, r, s, j, t, w, b, x, c, d, e, g, k, y i
	var l, z, A, n, B, C, h i
	_ = A
	f = 0
	if l1 == f {
		h = f
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 584, 4)))
	if o == 0 {
		h = f
		goto a
	}
	if l2 == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	r = Fn9564(m, q)
	a = m.M
	if base.B2i32(r == 0) == 0 {
		h = f
		goto a
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = Fn3458(m, s, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j != 0 {
		goto f
	}
	l = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 656, 4))) = 1
	if l2 != 0 {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
		A = Fn9562(m, z)
		a = m.M
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if n == 0 {
		goto h
	}
	m.T0[n].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
h:
	if j != 0 {
		goto i
	}
	return 0
a:
	return h
f:
	w = *I(p.Add(a, v(u(l0))+24))
	b = Fn3457(m, w, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 784, 4)))
	if c == 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(b))+780))
	if d == 0 {
		goto d
	}
	e = l0 + 32
	g = l0 + 36
	if c != g {
		goto j
	}
	if d != e {
		goto k
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
c:
	*I(p.Add(a, v(u(b))+784)) = 0
	*J(p.Add(a, v(u(b))+776)) = 0
d:
	l = b
	goto g
b:
	return 0
j:
	if d != e {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	goto c
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 784, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = d
	goto c
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4))) = d
	y = *I(p.Add(a, v(u(b))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 784, 4))) = c
	goto c
i:
	Fn456(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	h = 1
	goto a
}
func Fn470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, A, B, b, C, D, g, d, h, k, q, c, r, E, F i
	var G, l i
	var e, s, t, w, n, H, K, L, x, y, z j
	_ = G
	f = 0
	if l0 == f {
		l = f
		goto b
	}
	if l1 < 0 {
		l = f
		goto b
	}
	e = base.I64_extend_i32_s(l1) * 1000000000
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 776, 4)))
	if o == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 492, 4)))
	B = Fn9564(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	return 0
b:
	return l
c:
	l = 1
	goto b
e:
	*J(p.Add(a, v(u(l0))+680)) = e
	x = *J(p.Add(a, v(u(l0))+688))
	y = x + e
	if v(y) < v(x) {
		goto g
	}
	z = y
h:
	*J(p.Add(a, v(u(l0))+696)) = z
	goto c
f:
	*J(p.Add(a, v(u(l0))+680)) = e
	s = *J(p.Add(a, v(u(l0))+688))
	t = s + e
	if v(t) < v(s) {
		goto i
	}
	w = t
j:
	*J(p.Add(a, v(u(l0))+696)) = w
	b = *I(p.Add(a, v(u(l0))+776))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 4)))
	if C == 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+780))
	if D == 0 {
		goto d
	}
	Fn463(m, b, l0)
	a = m.M
d:
	g = b + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if d != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	*I(p.Add(a, v(u(b))+32)) = l0
	*I(p.Add(a, v(u(l0))+780)) = g
	*I(p.Add(a, v(u(l0))+784)) = b + 36
a:
	*I(p.Add(a, v(u(l0))+776)) = b
	E = *I(p.Add(a, v(u(l0))+776))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 492, 4)))
	G = Fn9562(m, F)
	a = m.M
	goto c
i:
	w = -1
	goto j
k:
	n = *J(p.Add(a, v(u(l0))+696))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 696, 8)))
	if !(v(n) < v(H)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 780, 4))) = l0
		*I(p.Add(a, v(u(l0))+784)) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l0
		*I(p.Add(a, v(u(l0))+780)) = g
		goto a
	}
	h = b + 36
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 696, 8)))
	if !(v(K) <= v(n)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 784, 4))) = l0
		*I(p.Add(a, v(u(l0))+780)) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l0
		*I(p.Add(a, v(u(l0))+784)) = h
		goto a
	}
	q = d
l:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 784, 4)))
	if c == h {
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 8)))
	if v(n) < v(L) {
		q = c
		goto l
	}
	*I(p.Add(a, v(u(l0))+784)) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4)))
	*I(p.Add(a, v(u(l0))+780)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 784, 4))) = l0
	*I(p.Add(a, v(u(c))+780)) = l0
	goto a
g:
	z = -1
	goto h
}
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, h, c, e, A, B, s, C, t, D, w, E, F, d, G, b i
	var o, q, j, J, K, L, f, r, N, O, x, k, l, P, Q, y i
	var n, R, S, T, U, g, V i
	z = m.G0
	h = z - 16
	m.G0 = h
	c = h + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1768, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 18, 2))))
	switch A & 3 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	}
	B = *I(p.Add(a, v(u(l1))+60))
	if B != 1 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if s == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = s
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	d = C
a:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b = 11
	o = d
	q = G
h:
	if o == 0 {
		goto i
	}
	j = *I(p.Add(a, v(u(l1))+4))
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 828, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 836, 4)))
	f = L
	r = K
j:
	if r != 0 {
		goto k
	}
	k = 0
l:
	if k == 0 {
		g = b
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 860, 4)))
	if u(P+9) <= u(l) {
		y = 0
		goto d
	}
	if u(l) < 9 {
		goto m
	}
	Q = *I(p.Add(a, v(u(j))+220))
	n = Q + l<<3 + -72
n:
	if n == 0 {
		g = b
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if R&b == 0 {
		g = b
		goto b
	}
	S = Fn521(m, l1, l2, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto o
	}
	if S == 0 {
		g = b
		goto b
	}
	U = *I(p.Add(a, v(u(n))+4))
	g = b & (U ^ -1)
b:
	b = g
	o = o + -1
	q = q + 2
	goto h
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370524
	d = 1
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370522
	d = 1
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370522
	d = 2
	goto a
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if t != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
		D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
		d = D
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = E
	F = *I(p.Add(a, v(u(w))+832))
	d = F
	goto a
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = V | b
	m.G0 = h + 16
	return
k:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 2))))
	if N != J {
		goto p
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 4)))
	if O != 0 {
		goto q
	}
	x = 0
r:
	k = x
	goto l
p:
	f = f + 60
	r = r + -1
	goto j
q:
	x = f
	goto r
d:
	n = y
	goto n
m:
	y = l<<3 + 9361680
	goto d
o:
	return
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, g, e, a, h, j, f, k, l, n, o, q, c i
	d = 0
	g = m.G0
	e = 128
	a = g - e
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = l0
	*I(p.Add(b, v(u(a))+16)) = d
	h = Fn1588(m, l2, 58, 1, e, a+16)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	f = *I(p.Add(b, v(u(a))+16))
	if f != 0 {
		goto c
	}
	Fn2571(m)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531720, 3830, 62888)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, u(a))) = l2
	Fn2574(m, 20, 524550, 1487169, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = d
b:
	m.G0 = a + 128
	return c
a:
	return 0
c:
	if l1 == 0 {
		c = 1
		goto b
	}
	o = Fn550(m, l1, a+20, f, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
	goto b
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, j, k, l, d, n, o, q, r, s, t, w, e, x i
	var f i
	b = l1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 920, 2))) = h(b)
	*H(p.Add(a, v(u(l0))+914)) = h(b)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 716, 4))) = b
	c = Fn172(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+916)) = c
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 523925, 630, 239463)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 314, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = Fn569(m, c, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 < r {
		f = 1
		goto c
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 523925, 637, 239463)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 47, 306, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
c:
	return f
}
func Fn1260(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, j, k, l, b, f, n, o, g, h, q, r, s, t, d i
	_, _ = j, q
	if l0 == 0 {
		return 0
	}
	c = 1
	e = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(52), 4))), base.Ui32(c)))
	if e != c {
		goto d
	}
	j = base.AtomicFence(m)
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k != 0 {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto g
	}
f:
	b = 0
	f = 1
	n = Fn1261(m, l0, f, b, b, b, b, f, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 1 {
		d = b
		goto b
	}
g:
	g = *I(p.Add(a, v(u(l0))+4))
	if g == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if h == 0 {
		goto c
	}
	q = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	Fn3576(m, 12, l0, l0+72)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn3734(m, l0, 531277, 147)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 1
b:
	return d
d:
	if 1 < e {
		d = c
		goto b
	}
	goto e
a:
	return 0
}
func Fn1327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, j, d, c, k, l, n, o, q, e, r, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = *I(p.Add(a, v(u(l0))+28))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(h^-1)>>7)&4)), 0, 4)))
	j = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = j & -16
	if l2 < 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if u(d) < u(l2) {
		c = d
		goto d
	}
c:
	c = l2
d:
	if l1 == 0 {
		goto a
	}
	if c < 1 {
		goto a
	}
	if c == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	base.MemoryCopy(m, l1, k, c)
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = l - c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = n - c
	o = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = o + c
	return c
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q != 0 {
		f = c
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+36))
	if e != 0 {
		goto f
	}
	return 0
b:
	return f
f:
	r = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = r | 9
	f = e
	goto b
}
func Fn1358(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, l, Q, t, w, x, n, b, q, r, y, R, s, S, c, T i
	var z, A, d, U, C, e, V, D, f, W, E, F, G, H, X, g i
	var Y, J, K, h, Z, L, j, aa, N, k, ab, O, P i
	_, _, _, _, _, _, _, _, _ = R, T, U, V, W, Y, Z, aa, ab
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = o + -1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if Q&4 == 0 {
		if o != 0 {
			X = *I(p.Add(a, u(l0)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(X+l<<2)), 0, 4)))
			Y = base.B2i32(65535 < u(g))
			if 65535 < u(g) {
				J = 16
			} else {
				J = 0
			}
			K = 0
			if 65535 < u(g) {
				h = i(u(g) >> 16)
			} else {
				h = g
			}
			Z = base.B2i32(255 < u(h))
			if 255 < u(h) {
				L = 8
			} else {
				L = K
			}
			if 255 < u(h) {
				j = i(u(h) >> 8)
			} else {
				j = h
			}
			aa = base.B2i32(15 < u(j))
			if 15 < u(j) {
				N = 4
			} else {
				N = 0
			}
			if 15 < u(j) {
				k = i(u(j) >> 4)
			} else {
				k = j
			}
			ab = base.B2i32(3 < u(k))
			if 3 < u(k) {
				O = 2
			} else {
				O = 0
			}
			if 3 < u(k) {
				P = i(u(k) >> 2)
			} else {
				P = k
			}
			return J | base.B2i32(g != K) | L | N | O + base.B2i32(1 < u(P)) + l<<5
		}
		return 0
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = 0
	if w < t {
		x = t
	} else {
		x = w
	}
	n = 0
	b = n
	q = n
	r = n
	y = n
	for {
		if x == b {
			break
		}
		R = base.B2i32(l == b)
		if l == b {
			s = -1
		} else {
			s = y
		}
		S = *I(p.Add(a, u(l0)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(S+q)), 0, 4)))
		T = base.B2i32(65535 < u(c))
		if 65535 < u(c) {
			z = 16
		} else {
			z = 0
		}
		A = 0
		if 65535 < u(c) {
			d = i(u(c) >> 16)
		} else {
			d = c
		}
		U = base.B2i32(255 < u(d))
		if 255 < u(d) {
			C = 8
		} else {
			C = A
		}
		if 255 < u(d) {
			e = i(u(d) >> 8)
		} else {
			e = d
		}
		V = base.B2i32(15 < u(e))
		if 15 < u(e) {
			D = 4
		} else {
			D = 0
		}
		if 15 < u(e) {
			f = i(u(e) >> 4)
		} else {
			f = e
		}
		W = base.B2i32(3 < u(f))
		if 3 < u(f) {
			E = 2
		} else {
			E = 0
		}
		if 3 < u(f) {
			F = i(u(f) >> 2)
		} else {
			F = f
		}
		if l == b {
			G = z | base.B2i32(c != A) | C | D | E + base.B2i32(1 < u(F))
		} else {
			G = 0
		}
		b = b + 1
		q = q + 4
		r = (s^-1)&32 + r + G
		y = s
		continue
		break
	}
	if o != 0 {
		H = r
	} else {
		H = 0
	}
	return H
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, d, b, j, k, l, e, n, o, q, r, s, t, w, x i
	var f, y, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	if l0 != 0 {
		goto b
	}
	d = c + 12
c:
	b = Fn1566(m, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14758192, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l&2 != 0 {
		goto e
	}
	e = k
f:
	n = *I(p.Add(a, v(u(b))+12))
	o = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, v(u(b))+8))
	r = Fn1547(m, d, l1, l2, l3, e&n, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
g:
	if 1 <= f {
		goto h
	}
	g = 0
i:
	m.G0 = c + 16
	return g
b:
	d = l0
	goto c
d:
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14758192, 4)))
	w = Fn1546(m, d, l1, l2, l3, t&10246)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = w
		goto g
	}
a:
	return 0
e:
	e = -1
	goto f
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = y
	goto i
}
func Fn1916(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, b, d, h, e, q, r, j, s, t, w, k, x, l, y i
	var f, z, A, n, B, g i
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	d = b + 12
	h = b + 8
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
e:
	j = *I(p.Add(a, v(u(b))+12))
	if j == 16 {
		goto f
	}
	if j != 6 {
		g = c
		goto b
	}
	s = *I(p.Add(a, v(u(b))+8))
	t = Fn4149(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	g = base.B2i32(t == 1172)
b:
	m.G0 = b + 16
	return g
a:
	goto e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = q
	if h == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	goto a
f:
	k = *I(p.Add(a, v(u(b))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = x
	l = 0
	y = *I(p.Add(a, u(k)))
	f = Fn1885(m, l, b+4, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if f == 0 {
		n = l
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	n = base.B2i32(A == 1172)
g:
	Fn2032(m, f)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		g = n
		goto b
	}
c:
	return 0
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var d, b i
	if l2 == 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 526315, 294, 144607)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786690, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = Fn1369(m, h, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	return 0
a:
	return 0
e:
	l = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = Fn1369(m, n, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		b = 0
		goto b
	}
	r = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	t = Fn1369(m, s, 9391864)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		b = 0
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = 0
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = d
	b = d
b:
	return b
}
func Fn2037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, j, d, k, l, e, f, n, o, g, q, r, s i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531602, 780, 23388)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 786689, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != l {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == 0 {
		goto b
	}
	if f == e {
		goto b
	}
d:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531602, 787, 23388)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 101, g, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
b:
	if l0 == l1 {
		return 1
	}
	r = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
}
func Fn2264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, e, f, l, n, o, q, r, g, s, c, t, h, w, x i
	var y, d, j, z, A, B, C i
	k = m.G0
	b = k - 16
	m.G0 = b
	e = b + 12
	f = b + 4
	if e == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn1078(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = n
	o = *I(p.Add(a, v(u(l0))+8))
	q = Fn1077(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = q
b:
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = r
c:
	g = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = Fn1143(m, g, b+12, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	d = h
	j = g
e:
	*I(p.Add(a, v(u(b))+8)) = d
	z = *I(p.Add(a, v(u(b))+4))
	A = Fn2263(m, z, j, d, 0, 1, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn1146(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.G0 = b + 16
	return A
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(b))+12))
	d = x
	j = y
	goto e
a:
	return 0
}
func Fn2949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, j, d, k, e, l, n, f, o, q, r, s, t, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	if l3 == 0 {
		c = b
		goto b
	}
	if l4 == 0 {
		c = b
		goto b
	}
	if l1|l2 == 0 {
		c = b
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 8192 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 525735, 273, 375950)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 6, 151, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return -1
b:
	return c
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 525735, 278, 375950)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 150, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return -2
	}
a:
	return 0
d:
	q = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i, i) i)(m, e, l1, l2, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
}
func Fn3230(m *base.Module) int32 {
	a := m.M
	var b, f, g, c, h, j, k, d, l, n, e, o, q, r, s i
	b = Fn3731(m, 88, 531237, 1502)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	g = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(28), 4))), u(g))
	c = Fn4025(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = c
	if c != 0 {
		goto b
	}
	d = 1515
c:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531237, d, 41811)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 524303, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+32))
	Fn4029(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn3734(m, b, 531237, 1531)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 1
	j = Fn3573(m, 17, b, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		return b
	}
	d = 1522
	goto c
}
func Fn3307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, j, k, l, f, n, o, q, r, s, c, d, t, w, x i
	var y, g, z, A, B, C, D, E, e i
	_ = x
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	j = *I(p.Add(a, v(u(l0))+72))
	if j != 0 {
		goto e
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527149, 378, 295717)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 5, 107, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	d = 0
	if c == d {
		e = d
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+64))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = Fn3238(m, l1, w, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+72))
	if g == 0 {
		goto f
	}
	z = Fn3222(m, l1, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = d
		goto d
	}
f:
	B = Fn3253(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1710(m, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
d:
	return e
g:
	r = Fn1719(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto c
b:
	o = Fn1701(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
	goto c
e:
	if b == 0 {
		goto g
	}
	goto b
a:
	return 0
}
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, l, n, e, o, f, b, q, r, s, t, g, w, x i
	var y, z, A, h, B, C, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	j = *I(p.Add(a, v(u(l0))+72))
	if j != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 527170, 443, 295754)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 139, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	f = 0
	b = Fn1985(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		c = f
		goto b
	}
	r = Fn3238(m, l1, 408, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	Fn1987(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
b:
	return c
d:
	g = *I(p.Add(a, v(u(l0))+72))
	if g == 0 {
		goto e
	}
	w = Fn3222(m, l1, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
f:
	if h == 0 {
		c = f
		goto b
	}
	B = Fn1990(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = Fn2006(m, b, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
	goto f
}
func Fn3623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, c, d, b, j, k, h, l, n, o i
	e = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	if g != 0 {
		goto b
	}
	c = l1
	d = l2
	b = l3
c:
	if u(b) < 1073741824 {
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+100))
	k = *I(p.Add(a, v(u(l0))+8))
	Fn3610(m, d, c, 1073741824, j, e, k)
	a = m.M
	h = 1073741824
	c = c + h
	d = d + h
	b = b + -1073741824
	goto c
a:
	return 1
b:
	m.T0[g].(func(*base.Module, i, i, i, i, i))(m, l2, l1, l3, f, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	goto a
d:
	if b == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+100))
	n = *I(p.Add(a, v(u(l0))+8))
	Fn3610(m, d, c, b, l, e, n)
	a = m.M
	goto a
e:
	return 0
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, d, b, g, h, j, k, f, l, n, o, q i
	e = l0 + 32
	c = l1
	d = l2
	b = l3
	for {
		if u(b) < 1073741824 {
			break
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		h = *I(p.Add(a, v(u(l0))+100))
		j = *I(p.Add(a, v(u(l0))+100))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn3655(m, d, c, 1073741824, g, e, h+128, j+136, k)
		a = m.M
		f = 1073741824
		c = c + f
		d = d + f
		b = b + -1073741824
		continue
		break
	}
	if b == 0 {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		n = *I(p.Add(a, v(u(l0))+100))
		o = *I(p.Add(a, v(u(l0))+100))
		q = *I(p.Add(a, v(u(l0))+8))
		Fn3655(m, d, c, b, l, e, n+128, o+136, q)
		a = m.M
	}
	return 1
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, l, g, n, o, q, d, e, f, r, h, j, s i
	c = l1 - l3
	if 1 < c {
		goto b
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 532440, 56, 1073653)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 4, 110, g, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return -1
b:
	if c != 2 {
		goto c
	}
	o = 106
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(o)
	h = l0
d:
	j = h + 1
	if l3 == 0 {
		goto e
	}
	base.MemoryCopy(m, j, l2, l3)
e:
	s = 204
	*B(p.Add(a, base.MemoryEA(m, v(u(j+l3)), 0, 1))) = b(s)
	return 1
a:
	return 0
c:
	q = 107
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(q)
	d = l0 + 1
	if u(c) < 4 {
		f = d
		goto f
	}
	e = c + -3
	if e == 0 {
		goto g
	}
	base.MemoryFill(m, d, i(187), e)
g:
	f = d + e
f:
	r = 186
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(r)
	h = f
	goto d
}
func Fn4892(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, e, j, c, k, l, n, o, q, f, r, s, d, t, w i
	var g i
	b = Fn3731(m, 44, 531401, 606)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	e = Fn3747(m, l0, 531401, 607)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = 0
	if e == c {
		d = c
		goto b
	}
	k = Fn3573(m, 14, b, b+36)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		g = b
		goto d
	}
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		d = c
		goto b
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 531401, 617, 443793)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 40, 524303, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(b)))
	d = s
b:
	Fn3734(m, d, 531401, 618)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	Fn3734(m, b, 531401, 620)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
d:
	return g
a:
	return 0
}
func Fn4915(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, j, d, k, l, n, e, f, o, q, g, r, s i
	b = Fn3730(m, 12, 524181, 110)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	c = Fn1489(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	if c != 0 {
		goto b
	}
	e = 116
	f = 524291
c:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 524181, e, 214907)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 11, f, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn3734(m, b, 524181, 130)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = b
	return 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	d = Fn4025(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	if d != 0 {
		goto d
	}
	l = *I(p.Add(a, u(b)))
	Fn1490(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 123
	f = 524303
	goto c
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, h, j, k, f, l, b, n, o, g, q, r, s, t, w i
	var c i
	if l0 == 0 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		b = d
		goto c
	}
e:
	e = Fn5593(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 532078, 201, 886632)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 11, 524301, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
c:
	n = Fn5439(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	if l2 != 0 {
		goto f
	}
	g = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	q = Fn5440(m, b, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	if l0 == 0 {
		c = b
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if s != 0 {
		c = b
		goto b
	}
	*I(p.Add(a, u(l0))) = b
	return b
a:
	return 0
b:
	return c
d:
	if l0 == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == t {
		goto i
	}
h:
	Fn5594(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	c = 0
	goto b
f:
	g = 255
	goto g
}
func Fn5465(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b, c, j, k, l, n, o, q, r, s, t i
	var w, x, y i
	if l0 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn4778(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn4796(m, f, 1644)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+8))
	b = h
	c = 0
c:
	j = *I(p.Add(a, v(u(l0))+12))
	if j <= c {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn5659(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	Fn4796(m, n, 1645)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	Fn5454(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = b + 16
	c = c + 1
	goto c
b:
	return
a:
	return
d:
	s = *I(p.Add(a, v(u(l0))+16))
	Fn4796(m, s, 1642)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn3734(m, w, 529844, 646)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn3734(m, l0, 529844, 647)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, k, d, l, e, f, n, o, g, q, r, s, t, h i
	b = Fn3731(m, 20, 529626, 92)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	c = Fn4780(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	if c != 0 {
		goto b
	}
	e = 97
	f = 524303
c:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 529626, e, 41597)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 13, f, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(b)))
	Fn4778(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn3734(m, b, 529626, 111)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	h = 1
	*I(p.Add(a, v(u(b))+4)) = h
	return h
b:
	d = Fn1489(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	if d != 0 {
		goto d
	}
	e = 101
	f = 524295
	goto c
}
func Fn5711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, j, k, l, n, o, d, e, q, r, f, s, t, w, x i
	var y, z, h, b i
	_, _ = n, y
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	c = Fn3819(m, l0, 155499)
	a = m.M
	if c == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if j != 4 {
		b = g
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, u(l1))) = k
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = Fn2430(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = 0
	*I(p.Add(a, u(l2))) = d
	e = Fn3819(m, l0, 396023)
	a = m.M
	if e != 0 {
		goto d
	}
	return 1
a:
	return b
b:
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if q != 4 {
		b = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = Fn2461(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = f
	if f == 0 {
		b = d
		goto a
	}
	t = Fn2429(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, u(l2)))
	y = Fn2435(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if t != 0 {
		b = 1
		goto a
	}
	h = 0
	*I(p.Add(a, u(l2))) = h
	b = h
	goto a
}
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, n, j, k, o, q, r, s, t, e, c, w, d, l, x, f i
	var g i
	h = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	j = 20
	if n&j != j {
		g = h
		goto a
	}
	k = l0 + 53
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, k, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		g = h
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if u(l2+-1) < u(e) {
		goto c
	}
	c = e
d:
	if c == 0 {
		goto e
	}
	base.MemoryCopy(m, l1, k+e-c, c)
e:
	w = *I(p.Add(a, v(u(l0))+8))
	d = 52
f:
	l = l0 + w + d
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	f = x + 1
	*B(p.Add(a, u(l))) = b(f)
	if u(d+-44) < 2 {
		goto g
	}
	if f&255 != f {
		d = d + -1
		goto f
	}
g:
	*I(p.Add(a, v(u(l0))+48)) = 2
	g = 1
a:
	return g
b:
	return 0
c:
	c = l2
	goto d
}
func Fn7139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, d, l, e, n, o, q, f, g, r, h, s, t, w, j i
	var x, y, z, A, B, b i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	switch k + -2 {
	case 0:
		goto e
	default:
		e = 0
	case 2:
		d = 9400592
		goto c
	case 4:
		goto f
	}
g:
	if e == 0 {
		goto h
	}
	n = Fn3814(m, l1, l2, 99345, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = c
		goto a
	}
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = q & 24576
	if f != 0 {
		goto i
	}
	g = 9400560
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = r
j:
	if h == 0 {
		goto k
	}
	s = Fn3814(m, l1, l2, 321156, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = c
		goto a
	}
k:
	w = *I(p.Add(a, v(u(l0))+24))
	if w&2 == 0 {
		goto l
	}
	j = 0
	x = Fn3812(m, l1, l2, 499850, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = j
		goto a
	}
l:
	z = *I(p.Add(a, v(u(l0))+36))
	A = Fn3812(m, l1, l2, 356188, i(u(z)>>12)&1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = A
a:
	return b
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = l
	goto g
f:
	d = 9400608
	goto c
e:
	d = 9400600
	goto c
b:
	return 0
i:
	if f == 16384 {
		goto m
	}
	if f != 8192 {
		h = 0
		goto j
	}
	g = 9400568
	goto d
m:
	g = 9400576
	goto d
}
func Fn7155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, q, w, c, x, y, l, d, r, z, e, A, B, n, f i
	var s, C, g, D, E, o, h, t, F, j, G, H, J, K, L, N i
	k = 0
	if l1 == k {
		c = k
		goto c
	}
	b = l1
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		c = k
		goto c
	}
	w = Fn9471(m, 112312, q)
	a = m.M
	if w != 0 {
		goto i
	}
	c = b
c:
	if c == 0 {
		goto j
	}
	x = Fn3825(m, c, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
j:
	l = 0
	if l1 == l {
		e = l
		goto d
	}
	d = l1
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		e = l
		goto d
	}
	z = Fn9471(m, 112143, r)
	a = m.M
	if z != 0 {
		goto l
	}
	e = d
d:
	if e == 0 {
		goto m
	}
	A = Fn3825(m, e, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
m:
	n = 0
	if l1 == n {
		g = n
		goto e
	}
	f = l1
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = n
		goto e
	}
	C = Fn9471(m, 365876, s)
	a = m.M
	if C != 0 {
		goto o
	}
	g = f
e:
	if g == 0 {
		goto p
	}
	D = Fn3825(m, g, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
p:
	o = 0
	if l1 == o {
		j = o
		goto f
	}
	h = l1
q:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == 0 {
		j = o
		goto f
	}
	F = Fn9471(m, 28007, t)
	a = m.M
	if F != 0 {
		goto r
	}
	j = h
f:
	if j == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if 1 < u(G) {
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+72))
	J = Fn3861(m, j, l0+9, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
g:
	L = Fn7167(m, l0, 0, l1, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
b:
	return 0
i:
	b = b + 20
	goto h
a:
	return 0
l:
	d = d + 20
	goto k
o:
	f = f + 20
	goto n
r:
	h = h + 20
	goto q
}
func Fn7373(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, d, h, s, t, w, l, n, o, q, j, e, k, x i
	var y, z, r i
	if l1 == 0 {
	} else {
		if l2 == 0 {
		} else {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			if u(l2) < u(c) {
				f = l2
			} else {
				f = c
			}
			if 32 < u(f) {
			} else {
				g = f
				d = l0 + 28
				h = l1
				for {
					if g == 0 {
						break
					}
					s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
					t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
					w = s ^ t
					*B(p.Add(a, u(d))) = b(w)
					l = 1
					g = g + -1
					d = d + l
					h = h + l
					continue
					break
				}
				if u(l2) <= u(c) {
				} else {
					n = l2 - c
					o = 16
					if u(n) < u(o) {
						q = n
					} else {
						q = o
					}
					j = q
					e = l0 + 60
					k = l1 + c
					for {
						if j == 0 {
							break
						}
						x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
						y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
						z = x ^ y
						*B(p.Add(a, u(e))) = b(z)
						r = 1
						j = j + -1
						e = e + r
						k = k + r
						continue
						break
					}
				}
			}
		}
	}
	return
}
func Fn7428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, g, h, j, d, k, l, n, o, q, r, e, s, t, w, c i
	var x, f, y i
	b = Fn4504(m, l2, 1, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 530645, 191, 484584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 524324, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	l = Fn7451(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn4515(m, b, l6, l7)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	s = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	f = r
d:
	Fn4505(m, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return f
	}
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 530645, 203, 484584)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 186, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = c
	goto d
}
func Fn7491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, n, e, o, q, f, d, g, r, s, t, w, x i
	var h, b i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l1 == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j == 0 {
		goto b
	}
	k = Fn7478(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n != 32768 {
		goto b
	}
	e = Fn3819(m, l1, 385107)
	a = m.M
	if e == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	Fn3734(m, o, 528368, 967)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = 0
	f = 0
	d = l0 + 344
	g = l0 + 348
	r = Fn3858(m, e, d, f, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		b = f
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		b = 1
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn3734(m, w, 528368, 975)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	h = 0
	*I(p.Add(a, u(d))) = h
	b = h
a:
	return b
b:
	return 1
c:
	return 0
}
func Fn7562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, n, e, o, q, f, d, g, r, s, t, w, x i
	var h, b i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l1 == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j == 0 {
		goto b
	}
	k = Fn7549(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n != 32768 {
		goto b
	}
	e = Fn3819(m, l1, 385107)
	a = m.M
	if e == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	Fn3734(m, o, 528320, 985)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = 0
	f = 0
	d = l0 + 344
	g = l0 + 348
	r = Fn3858(m, e, d, f, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		b = f
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		b = 1
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn3734(m, w, 528320, 993)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	h = 0
	*I(p.Add(a, u(d))) = h
	b = h
a:
	return b
b:
	return 1
c:
	return 0
}
func Fn7965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, t, ap, w, aq, x, D, P, f, Q, d, j, y, R, ar, k i
	var T, l, as, n, U, V, o, at, q, W, X, Y, r, au, Z, e i
	var b, c, av, z, E, aw, aa, ab, ac, F, G, A, g, h, C, ad i
	var ax, ae, s, H, J, K, af, ag, ah, ai, aj, L, ak, al, N, am i
	var an, O i
	_ = ap
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	ap = base.B2i32(t < 0)
	if t < 0 {
		goto i
	}
	w = t
j:
	if u(w) < u(l2) {
		an = -1
		goto d
	}
	if l3 != 0 {
		goto k
	}
	return l2
d:
	return an
i:
	w = ao
	goto j
k:
	aq = *I(p.Add(a, u(l0)))
	if t < 0 {
		goto l
	}
	x = l0
m:
	D = x + w
	P = w - l2
	if P < l3 {
		goto e
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	Q = P
	d = x + l2
n:
	j = Q - l3
	y = j + 1
	R = 0
	if d&3 == R {
		goto f
	}
	if y == 0 {
		goto f
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ar != f&255 {
		goto o
	}
	g = d
	h = y
b:
	C = g
	ad = h
p:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if ax != f&255 {
		goto q
	}
	s = C
r:
	if s == 0 {
		goto e
	}
	H = 0
	if l3 == H {
		L = H
		goto g
	}
	J = s
	K = l1
	af = l3
s:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ag != ah {
		goto t
	}
	ai = 1
	aj = af + -1
	if aj != 0 {
		J = J + ai
		K = K + ai
		af = aj
		goto s
	}
	L = H
g:
	if L == 0 {
		N = s
		goto u
	}
	ak = s + 1
	al = D - ak
	if l3 <= al {
		Q = al
		d = ak
		goto n
	}
e:
	N = D
u:
	if N == D {
		goto v
	}
	am = N - x
w:
	an = am
	goto d
l:
	x = aq
	goto m
c:
	s = 0
	goto r
a:
	if e == 0 {
		goto c
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if av == f&255 {
		G = b
		A = c
		goto h
	}
	if u(c) < 4 {
		G = b
		A = c
		goto h
	}
	z = b
	E = c
x:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aa = aw ^ f&255*16843009
	ab = -2139062144
	if (16843008-aa|aa)&ab != ab {
		g = z
		h = E
		goto b
	}
	ac = z + 4
	F = E + -4
	if 3 < u(F) {
		z = ac
		E = F
		goto x
	}
	G = ac
	A = F
h:
	if A == 0 {
		goto c
	}
	g = G
	h = A
	goto b
f:
	e = base.B2i32(y != R)
	b = d
	c = y
	goto a
o:
	O = 0
	k = j + O
	T = base.B2i32(k != O)
	l = d + 1
	if l&3 == O {
		e = T
		b = l
		c = k
		goto a
	}
	if k == 0 {
		e = T
		b = l
		c = k
		goto a
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if as == f&255 {
		g = l
		h = k
		goto b
	}
	n = j + -1
	U = 0
	V = base.B2i32(n != U)
	o = d + 2
	if o&3 == U {
		e = V
		b = o
		c = n
		goto a
	}
	if n == 0 {
		e = V
		b = o
		c = n
		goto a
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if at == f&255 {
		g = o
		h = n
		goto b
	}
	q = j + -2
	W = 0
	X = base.B2i32(q != W)
	Y = 3
	r = d + Y
	if r&Y == W {
		e = X
		b = r
		c = q
		goto a
	}
	if q == 0 {
		e = X
		b = r
		c = q
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if au == f&255 {
		g = r
		h = q
		goto b
	}
	Z = j + -3
	e = base.B2i32(Z != 0)
	b = d + 4
	c = Z
	goto a
q:
	ae = ad + -1
	if ae != 0 {
		C = C + 1
		ad = ae
		goto p
	}
	goto c
t:
	L = ag - ah
	goto g
v:
	am = -1
	goto w
}
func Fn8023(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, h, e, j, k, l, n, o, q, r, s, t i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(g)
	d = l0 + 12
	*I(p.Add(a, v(u(c))+8)) = d
	Fn8039(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if e&4 != 0 {
		goto c
	}
	if e&8 != 0 {
		goto d
	}
e:
	Fn8007(m, l0+36, c+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+84)))
	if k&4 == 0 {
		goto e
	}
	l = i(*B(p.Add(a, v(u(c))+12)))
	if l != 1 {
		goto b
	}
c:
	n = *I(p.Add(a, v(u(c))+8))
	Fn8040(m, n)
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
d:
	*I(p.Add(a, v(u(l0))+84)) = e & -13
	Fn8040(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	m.T0[s].(func(*base.Module, i))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, k, d, l j
	var n, e, c, o, q, r, s, b, t i
	_ = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, v(u(l0))+4)) = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = n
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = g
	e = 28
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = c
	if c == 17640232 {
	} else {
		o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = h
	k = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(l0))+40)) = k
	d = 0
	*J(p.Add(a, v(u(l1))+48)) = d
	*J(p.Add(a, v(u(l1))+40)) = d
	l = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(l0))+32)) = l
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = s
	b = 0
	*I(p.Add(a, v(u(l1))+32)) = b
	*I(p.Add(a, v(u(l1))+36)) = b
	*I(p.Add(a, v(u(l1))+56)) = b
	*I(p.Add(a, v(u(l1))+60)) = b
	*I(p.Add(a, v(u(l1))+64)) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = t
	*I(p.Add(a, v(u(l1))+68)) = b
	return
}
func Fn8089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, d, e, j, r, s, t, w, x, k, l, n, b, y, o i
	var q, f, g i
	h = 0
	if l2 < 1 {
		g = h
		goto a
	}
	c = l1
	d = h
b:
	e = *I(p.Add(a, base.MemoryEA32(m, u(l0), 24, 28)))
	j = *I(p.Add(a, base.MemoryEA32(m, u(l0), 28, 32)))
	if u(e) < u(j) {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA32(m, u(c), 0, 1))))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA32(m, u(s), 52, 56)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w == -1 {
		g = d
		goto a
	}
	k = 1
	q = c + k
	f = d + k
e:
	if f < l2 {
		c = q
		d = f
		goto b
	}
	g = f
a:
	return g
c:
	l = l2 - d
	n = j - e
	if l < n {
		goto f
	}
	b = n
g:
	if b == 0 {
		o = e
		goto h
	}
	if b == 0 {
		goto i
	}
	base.MemoryCopy(m, e, c, b)
i:
	y = *I(p.Add(a, v(u(l0))+24))
	o = y
h:
	*I(p.Add(a, v(u(l0))+24)) = o + b
	q = c + b
	f = b + d
	goto e
d:
	return 0
f:
	b = l
	goto g
}
func Fn8645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, b, c, j, e, l, f, n, g, h, o, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != k {
		h = d
		goto d
	}
	b = *I(p.Add(a, u(l0)))
	c = d - b
	j = c << 1
	if b != l0+12 {
		goto e
	}
	e = Fn9055(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if d == b {
		goto c
	}
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, e, b, c)
c:
	*I(p.Add(a, u(l0))) = e
	g = e
f:
	*I(p.Add(a, v(u(l0))+8)) = g + c>>1<<2
	h = g + c
d:
	*I(p.Add(a, v(u(l0))+4)) = h + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = o
	return
b:
	Fn9185(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = Fn9061(m, b, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = f
	if f == 0 {
		goto b
	}
	g = f
	goto f
a:
	return
}
func Fn8655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, c, r, l, f, g, n, d, s, t, w, o, q, x, y i
	var z i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4072) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	n = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + n
	d = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = s
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 1))) = b(t)
	w = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(w)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9705548
	q = d + 13
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	y = x&61440 | 1344
	*H(p.Add(a, u(q))) = h(y)
	return o
d:
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[0]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, b, c, j, e, l, f, n, g, h, o, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != k {
		h = d
		goto d
	}
	b = *I(p.Add(a, u(l0)))
	c = d - b
	j = c << 1
	if b != l0+12 {
		goto e
	}
	e = Fn9055(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if d == b {
		goto c
	}
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, e, b, c)
c:
	*I(p.Add(a, u(l0))) = e
	g = e
f:
	*I(p.Add(a, v(u(l0))+8)) = g + c>>1<<2
	h = g + c
d:
	*I(p.Add(a, v(u(l0))+4)) = h + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = o
	return
b:
	Fn9185(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = Fn9061(m, b, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = f
	if f == 0 {
		goto b
	}
	g = f
	goto f
a:
	return
}
func Fn9369(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, w, e, g, b, h, x, j, k, l, c, n, y, d, o i
	var z, A, B, C, q, D, E, F, G, r, f i
	_, _, _ = A, C, E
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+376)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if s&-1073741825 == e {
		return 0
	}
	g = 1
	b = l0 + 72
	h = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(h), base.Ui32(e)))
	if x == h {
		f = g
		goto b
	}
	j = 0
	k = e | 1073741824
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(j), base.Ui32(k)))
	if l == j {
		f = g
		goto b
	}
	c = l
c:
	if c&1073741824 == 0 {
		goto d
	}
	d = c
e:
	o = -100
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if z != d {
		goto a
	}
	A = base.AtomicFence(m)
	B = *I(p.Add(a, u(b)))
	if B != d {
		goto a
	}
	C = base.AtomicFence(m)
	q = o + 2
	if q != 0 {
		o = q
		goto f
	}
	D = *I(p.Add(a, u(b)))
	if D != d {
		goto a
	}
g:
	E = Fn9367(m, b, 0, d, -1)
	a = m.M
	F = *I(p.Add(a, u(b)))
	if F == d {
		goto g
	}
a:
	G = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(G), base.Ui32(k)))
	if r != 0 {
		c = r
		goto c
	}
	f = 1
b:
	return f
d:
	n = c | 1073741824
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(c), base.Ui32(n)))
	if y != c {
		goto a
	}
	d = n
	goto e
}
func Fn9419(m *base.Module, l0 int32) int32 {
	var A u
	a := m.M
	var C, D, E, F, G, e, l, d, n, H, o, q, r, c, s, J i
	var t, K, w, f, x, y, L, N, O, P, g, Q, R, S, T, V i
	var h, z, j, W, X, Y i
	_, _ = P, Y
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14762216, 4)))
	if C <= D {
		goto f
	}
	y = 1
g:
	L = Fn9391(m, l0, 14762144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto h
	}
	h = -1
b:
	if y != 0 {
		goto c
	}
	z = 14762216
i:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, 14762216, 0, 4)))
	W = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(j), base.Ui32(W)))
	if j != X {
		goto i
	}
	if j&1073741824 == 0 {
		goto c
	}
	Y = Fn9368(m, z, 1)
	a = m.M
c:
	return h
f:
	E = *I(p.Add(a, base.MemoryEA(m, 14762144, 72, 4)))
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+376)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if E&-1073741825 != e {
		goto j
	}
	x = 0
k:
	y = base.B2i32(x == 0)
	goto g
j:
	l = 1
	d = 14762216
	n = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(n), base.Ui32(e)))
	if H == n {
		f = l
		goto d
	}
	o = 0
	q = e | 1073741824
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(o), base.Ui32(q)))
	if r == o {
		f = l
		goto d
	}
	c = r
l:
	if c&1073741824 == 0 {
		goto m
	}
	t = c
n:
	Fn9503(m, d, 0, t, 1)
	a = m.M
o:
	K = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(K), base.Ui32(q)))
	if w != 0 {
		c = w
		goto l
	}
	f = 1
d:
	x = f
	goto k
m:
	s = c | 1073741824
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(s)))
	if J != c {
		goto o
	}
	t = s
	goto n
h:
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14762220, 4)))
	if O == 10 {
		goto e
	}
	P = 0
	g = *I(p.Add(a, k[1]))
	Q = *I(p.Add(a, k[2]))
	if g == Q {
		goto e
	}
	R = 0
	*I(p.Add(a, k[1])) = g + 1
	S = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(S)
	h = R
	goto b
a:
	return 0
e:
	T = Fn9388(m, 14762144, 10)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = T >> 31
	goto b
}
func Fn9449(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, c, b, g, h, x, j, k, l, n, d, o, q, r, s, y i
	var t, e, w i
	a = l0
a:
	c = i(*S(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 1))))
	b = a + 1
	g = c & 255
	if g == 32 {
		a = b
		goto a
	}
	if 4294967290 < u(c+-14) {
		a = b
		goto a
	}
	switch g + -43 {
	case 0:
		h = 1
		goto b
	default:
	case 2:
		goto c
	}
	j = c
	k = a + 0
	l = 1
d:
	n = j + -48
	if 9 < u(n) {
		e = 0
		goto e
	}
	d = k + 1
	o = n
	q = 0
f:
	r = 10
	s = q*r - o
	y = i(*S(p.Add(f, base.MemoryEA(m, v(u(d)), 0, 1))))
	t = y + -48
	if u(t) < u(r) {
		d = d + 1
		o = t
		q = s
		goto f
	}
	e = s
e:
	if l != 0 {
		goto g
	}
	w = e
h:
	return w
b:
	x = i(*S(p.Add(f, base.MemoryEA(m, v(u(b)), 0, 1))))
	j = x
	k = b
	l = h
	goto d
c:
	h = 0
	goto b
g:
	w = 0 - e
	goto h
}
func Fn9450(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, c, b, g, h, x, j, k, l, n, d, o, q, r, s, y i
	var t, e, w i
	a = l0
a:
	c = i(*S(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 1))))
	b = a + 1
	g = c & 255
	if g == 32 {
		a = b
		goto a
	}
	if 4294967290 < u(c+-14) {
		a = b
		goto a
	}
	switch g + -43 {
	case 0:
		h = 1
		goto b
	default:
	case 2:
		goto c
	}
	j = c
	k = a + 0
	l = 1
d:
	n = j + -48
	if 9 < u(n) {
		e = 0
		goto e
	}
	d = k + 1
	o = n
	q = 0
f:
	r = 10
	s = q*r - o
	y = i(*S(p.Add(f, base.MemoryEA(m, v(u(d)), 0, 1))))
	t = y + -48
	if u(t) < u(r) {
		d = d + 1
		o = t
		q = s
		goto f
	}
	e = s
e:
	if l != 0 {
		goto g
	}
	w = e
h:
	return w
b:
	x = i(*S(p.Add(f, base.MemoryEA(m, v(u(b)), 0, 1))))
	j = x
	k = b
	l = h
	goto d
c:
	h = 0
	goto b
g:
	w = 0 - e
	goto h
}
func Fn9553(m *base.Module, l0 int32, l1 int32) int32 {
	var k u
	a := m.M
	var l, d, n, o, f, q, r, g, s, t, w, e, x, y, c, h i
	var z, A, C, D, j, E, F, G i
	_, _, _, _ = y, A, D, F
	l = m.G0
	d = l - 16
	m.G0 = d
c:
	n = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(n), base.Ui32(i(1))))
	switch o {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto a
	case 3:
	default:
		goto c
	}
g:
	c = 3
	h = -100
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z != c {
		goto b
	}
	A = base.AtomicFence(m)
	C = *I(p.Add(a, u(l0)))
	if C != c {
		goto b
	}
	D = base.AtomicFence(m)
	j = h + 2
	if j != 0 {
		h = j
		goto h
	}
	E = *I(p.Add(a, u(l0)))
	if E != c {
		goto b
	}
i:
	F = Fn9367(m, l0, 0, c, -1)
	a = m.M
	G = *I(p.Add(a, u(l0)))
	if G == c {
		goto i
	}
b:
	goto c
f:
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1)), base.Ui32(i(3))))
	goto g
a:
	m.G0 = d + 16
	return 0
e:
	f = d + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l0
	*I(p.Add(a, u(f))) = 4191
	Fn9530(m, f)
	a = m.M
	m.T0[l1].(func(*base.Module))(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	Fn9552(m, d+4, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
j:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(g), base.Ui32(i(2))))
	if g != s {
		goto j
	}
	if g != 3 {
		goto a
	}
	t = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(t)
	x = Fn9159(m, l0, e+15)
	a = m.M
	if x != 0 {
	}
k:
	m.G0 = e + 16
	goto a
d:
	return 0
	goto k
}
func Fn9590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, c, d, y, z, A, l, n, C, D, E, F, o, e, f i
	var q, r, s, t, g i
	var G j
	_ = w
	w = 0
	x = m.G0
	c = x - 400
	m.G0 = c
	d = c + 10
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 323152, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(y)
	z = *I(p.Add(a, k[3]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	G = *J(p.Add(a, base.MemoryEA(m, 0, 333770, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 65, 8))) = G
	A = i(*H(p.Add(a, base.MemoryEA(m, 0, 333778, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+83)), 0, 2))) = h(A)
	l = *I(p.Add(a, base.MemoryEA(m, 0, 1081504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 130, 4))) = l
	n = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081508, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 2))) = h(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 195, 4))) = l
	*H(p.Add(a, base.MemoryEA(m, v(u(c+209)), 0, 2))) = h(n)
	C = *I(p.Add(a, k[4]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+273)), 0, 4))) = C
	D = *I(p.Add(a, k[5]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, 0, 1431546, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+338)), 0, 4))) = E
	F = *I(p.Add(a, k[6]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 325, 4))) = F
	if l1 != 0 {
		goto b
	}
	g = 0
a:
	m.G0 = c + 400
	return g
b:
	o = 65
	if u(l1) < u(o) {
		goto c
	}
	e = o
d:
	f = 0
e:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+75+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))) = b(q)
	if q == 0 {
		s = f
		goto f
	}
	r = f + 1
	if e != r {
		f = r
		goto e
	}
	s = e
f:
	if s == e {
		goto g
	}
	g = 0
	goto a
c:
	e = l1
	goto d
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e+-1)), 0, 1))) = b(t)
	g = t
	goto a
}
func Fn9625(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 67, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+56))
		d = *I(p.Add(a, v(u(l0))+64))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+44))
		g = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+32))
		k = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, v(u(l0))+12))
		o = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	q = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, u(l0)))
		s = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, r, s&2147483647)
		a = m.M
	}
	return l0
}
func Fn9656(m *base.Module) {
	a := m.M
	var F, G, g, J, h, j, l, K, b, d, c, n, o, L, q, r i
	var s, t, e, w, x, y, z, N, A, f, C, O, P, D, Q, E i
	_ = P
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17707648, 4)))
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 17707659, 1))))
	if G&1 != 0 {
		goto a
	}
	*I(p.Add(a, k[8])) = 3306
	g = Fn9305(m, 305464, 251276)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 2))))
	j = 8
	*I(p.Add(a, k[8])) = (h<<(uint(j)%32) | i(u(h)>>(uint(j)%32))) & 65535
e:
	l = Fn9252(m, 770511)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	b = l
c:
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = b + 1
	n = d & 255
	if n == 32 {
		b = c
		goto c
	}
	if 4294967290 < u(d+-14) {
		b = c
		goto c
	}
	switch n + -43 {
	case 0:
		o = 1
		goto d
	default:
	case 2:
		goto f
	}
	q = d
	r = b + 0
	s = 1
g:
	t = q + -48
	if 9 < u(t) {
		f = 0
		goto h
	}
	e = r + 1
	w = t
	x = 0
i:
	y = 10
	z = x*y - w
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	A = N + -48
	if u(A) < u(y) {
		e = e + 1
		w = A
		x = z
		goto i
	}
	f = z
h:
	if s != 0 {
		goto j
	}
	C = f
k:
	*I(p.Add(a, k[8])) = C
a:
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17707664, 4)))
	if O != 0 {
		goto l
	}
	P = 0
	*I(p.Add(a, k[7])) = 317222
	D = Fn9252(m, 770449)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if D != 0 {
		goto m
	}
	E = 317222
n:
	*I(p.Add(a, k[7])) = E
l:
	return
b:
	return
d:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = L
	r = c
	s = o
	goto g
f:
	o = 0
	goto d
j:
	C = 0 - f
	goto k
m:
	E = D
	goto n
}
func Fn9758(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+60))
		d = *I(p.Add(a, v(u(l0))+68))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+59)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+48))
		g = *I(p.Add(a, v(u(l0))+56))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+28))
		k = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, v(u(l0))+16))
		o = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	q = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, u(l0)))
		s = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, r, s&2147483647)
		a = m.M
	}
	return
}
func Fn9977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, j, k, l, n, o, q, r, s, t, e i
	var w, x, y, z i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	if l2 == c {
		goto a
	}
	f = m.G1
	b = l1
	d = l2
b:
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	m.T0[k].(func(*base.Module, i, i, i))(m, l0, g, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	if q != 3 {
		goto d
	}
	return 1
a:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	m.T0[x].(func(*base.Module, i))(m, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *I(p.Add(a, v(u(l0))+8))
		return base.B2i32(u(z) < u(l2))
	}
c:
	return 0
d:
	r = *I(p.Add(a, u(b)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	if s != 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = t + 1
e:
	e = d + -1
	if e != 0 {
		b = b + 4
		d = e
		goto b
	}
	goto a
	goto a
}
func Fn10041(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 64 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 64
	b = d
b:
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, b+4, i(0), i(60))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b + 28
	*I(p.Add(a, v(u(b))+16)) = 9
	*I(p.Add(a, u(b))) = 9751260
	*I(p.Add(a, v(u(b))+8)) = 1
c:
	return b
a:
	j = Fn52150(m, c, 64)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn10082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, c, l, d, b, e, f, n, o, q, r, g, s, t, w i
	var x, y, z, A, B, C, h, D, E i
	_, _, _, _, _ = j, n, w, y, D
	j = Fn9813(m, l2, 40)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if c == d {
		goto b
	}
	b = c
	e = 1
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e&1 != 0 {
		goto d
	}
	n = Fn9813(m, l2, 32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 664, 4)))
	g = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9478(m, g)
	a = m.M
	w = Fn28764(m, l2, g, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9813(m, l2, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 220, 4)))
	m.T0[B].(func(*base.Module, i, i, i, i))(m, f, l1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *I(p.Add(a, u(b)))
	if h != d {
		b = h
		e = 0
		goto c
	}
b:
	D = Fn9813(m, l2, 41)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
}
func Fn10109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, j, k, l, n, o, c, q, r, s, t, w i
	var x, y, d, z, A, B, C, D i
	_, _, _, _ = e, l, w, C
	e = Fn9813(m, l2, 40)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 220, 4)))
	m.T0[j].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn28764(m, l2, 1525210, 6)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(t) < 3 {
		goto b
	}
	w = Fn28764(m, l2, 1522069, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 220, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = Fn9813(m, l2, 41)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
}
func Fn10591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, e, f, s, t, c, w, g, d, h, k, x, l, n i
	var o, y i
	var z, A j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(q) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 4
	if u(r-e) < u(f) {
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
	s = Fn52150(m, b, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	k = c + d
	x = *I(p.Add(a, v(u(l0))+4))
	l = x + d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = z
	n = 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 8))) = A
	o = h + 1
	y = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(y) {
		d = d + 16
		h = o
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn10797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x i
	_, _ = g, q
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = e + 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(c) < u(f) {
		goto b
	}
	g = Fn28750(m, l1, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 412, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+96))
	q = Fn28756(m, l1, 14721136, o, 15078284)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return l1
a:
	return 0
c:
	s = *I(p.Add(a, u(l1)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	w = Fn65685(m, b+8, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	*I(p.Add(a, v(u(l1))+4)) = w
	goto d
}
func Fn10906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, e, j, f, k, l, c, n, g, d, o, q, r, s, t i
	var w, x, y, z, A i
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, v(u(l0))+96))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	l = base.I32_div_u_s(f, k)
	c = Fn28777(m, e, j, f, l3, l1, l2, l, b+12, b+8, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+96))
	if u(g) <= u(c) {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+144))
	o = *I(p.Add(a, v(u(l0))+4))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	m.T0[s].(func(*base.Module, i, i, i, i))(m, d, o+c, g-c, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	x = *I(p.Add(a, v(u(b))+8))
	y = *I(p.Add(a, v(u(b))+4))
	z = Fn10904(m, l0, w, x, y, l1+l2, 0, l3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 16
		return z
	}
a:
	return 0
}
func Fn11660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, n, b, o, q, r, s, t, w i
	var c, x, y, z, A, C i
	_, _, _, _, _ = e, h, k, s, A
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if d != 1 {
		goto c
	}
	e = Fn28764(m, l2, 1475835, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, v(u(l0))+116))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 220, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9813(m, l2, 44)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 220, 4)))
	m.T0[y].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9813(m, l2, 41)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if g < 1 {
		goto d
	}
	h = Fn28764(m, l2, 1475998, 8)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	k = Fn28764(m, l2, 1476007, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12091(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, c, j, y, k, z, A, l, n, o, C, D, E, F i
	var G, q, H, J, K, L, d, r, s, N, t, O, e, w, x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 107, 1))))
	c = *I(p.Add(a, u(f)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if y == 2 {
		goto b
	}
	k = h & j
c:
	*B(p.Add(a, v(u(l0))+107)) = b(k)
	z = i(*B(p.Add(a, v(u(g))+104)))
	A = i(*B(p.Add(a, v(u(c))+104)))
	l = z + A
	n = 30
	if u(l) < u(n) {
		goto d
	}
	o = n
e:
	*B(p.Add(a, v(u(l0))+104)) = b(o)
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 208, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 208, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = E + K
	r = 65
	if u(d) < u(r) {
		goto f
	}
	s = r
g:
	N = i(*B(p.Add(a, v(u(l0))+104)))
	t = 0
	O = i(*B(p.Add(a, v(u(l0))+107)))
	e = 1
	w = s + base.B2i32(N != t) + base.B2i32(d != t)&(O^e)
	if u(e) < u(w) {
		goto h
	}
	x = e
i:
	*I(p.Add(a, v(u(l0))+80)) = x
	return
b:
	k = h | j
	goto c
d:
	o = l
	goto e
a:
	return
f:
	s = d
	goto g
h:
	x = w
	goto i
}
func Fn12150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, bc, j, bd, aj, be, bf, l, bg, bh, bi, bj, ak, bk, al, am i
	var r, O, g, c, bl, an, bm, ao, o, d, ap, y, s, e, P, Q i
	var f, aq, ar, R, as, S, at, T, bn, bo, au, av, aw, ax, ay, bp i
	var h, az, n, aA, D, aB, U, bq, aC, aD, br, V, bs, aE, t, aF i
	var aG, W, E, bt, q, aH, X, aI, aJ, aK, aL, aM, aN, aO, Y, w i
	var F, bu, aP, aQ, aR, bv, Z, aS, aT, aU, aV, aa, z, aW, bw, ab i
	var ac, G, aX, ad, aY, ae, af, bx, H, aZ, ag, a0, a1, a2, a3, a4 i
	var a5, ah, A, C, x, a6, a7, by, bz, a8, a9, K, L, N, ba, bA i
	var bB, bC, bb i
	_, _ = bu, bv
	ai = 0
	bc = m.G0
	j = bc - 64
	m.G0 = j
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4))) = ai
	*I(p.Add(a, v(u(j))+16)) = 9
	*B(p.Add(a, v(u(j))+20)) = b(ai)
	*J(p.Add(a, v(u(j))+8)) = 1
	*I(p.Add(a, v(u(j))+24)) = j + 28
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 152, 4)))
	l = m.T0[bf].(func(*base.Module, i, i) i)(m, aj, j+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto i
	}
	bh = *I(p.Add(a, v(u(l0))+116))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 106, 1))))
	if bj != 0 {
		goto o
	}
	ak = base.I32_div_s(i(1), i(9))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	al = 8
	am = 9
	r = base.I32_div_s(bk+al, am)
	O = *I(p.Add(a, u(l)))
	g = base.I32_div_s(O+al, am)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	switch i(3) {
	case 0:
		goto p
	case 1, 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
		o = 0
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ap = c - g
	y = g + ak
	s = base.B2i32(c < y)
	if c < y {
		goto t
	}
	e = 0
u:
	if -1 < e+O {
		goto v
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = P
	*B(p.Add(a, v(u(l1))+12)) = b(P)
	*J(p.Add(a, u(l1))) = 1
	N = P
e:
	ba = Fn28811(m, l, 30, N)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto i
	}
	bB = base.B2i32(1 < ba)
	*B(p.Add(a, v(u(l0))+106)) = b(bB)
	if 1 < ba {
		goto j
	}
	bb = l1
w:
	m.G0 = j + 64
	return bb
i:
	return 0
j:
	bb = 0
	goto w
o:
	bC = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bC)
	goto j
p:
	o = 10
	goto c
s:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bm != 0 {
		goto x
	}
	ao = 10
y:
	o = ao
	goto c
r:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bl != 0 {
		goto z
	}
	an = 0
A:
	o = an
	goto c
q:
	o = 5
	goto c
z:
	an = 10
	goto A
x:
	ao = 0
	goto y
v:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if c < y {
		goto B
	}
	f = ak
C:
	if l1 == l {
		av = Q
		goto D
	}
	if f < r {
		goto E
	}
	aq = f
F:
	ar = 2
	R = aq<<(uint(ar)%32) + g<<(uint(ar)%32)
	if R < 1 {
		goto G
	}
	as = R + Q
	S = R + d + -4
H:
	at = -4
	T = as + at
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bn
	if u(Q) < u(T) {
		as = T
		S = S + at
		goto H
	}
G:
	bo = i(*B(p.Add(a, v(u(l))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(bo)
	if c < g {
		goto I
	}
	au = g
J:
	*I(p.Add(a, u(l1))) = au * 9
	av = d
D:
	if f <= r {
		goto K
	}
	if c < y {
		goto L
	}
	aw = y
M:
	ax = (aw - (g + r)) << 2
	if ax == 0 {
		K = s
		L = e
		goto f
	}
	ay = 2
	base.MemoryFill(m, d+g<<(uint(ay)%32)+r<<(uint(ay)%32), i(0), ax)
	K = s
	L = e
f:
	*I(p.Add(a, v(u(l1))+4)) = L
	N = K
	goto e
t:
	e = ap * 9
	goto u
B:
	f = ap
	goto C
E:
	aq = r
	goto F
I:
	au = c
	goto J
K:
	bp = *I(p.Add(a, v(u(l))+4))
	if bp <= e {
		K = s
		L = e
		goto f
	}
	h = f + g
	az = h<<2 + -4
	n = d + az
	aA = f * 9
	if e != aA {
		goto N
	}
	D = av + az
	if o == 5 {
		goto O
	}
	if o != 0 {
		goto a
	}
	aB = r - f
	if aB < 1 {
		goto a
	}
	U = D + aB<<2
P:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if bq != 0 {
		goto k
	}
	aC = U + -4
	if u(aC) <= u(D) {
		goto a
	}
	U = aC
	goto P
L:
	aw = c
	goto M
d:
	if r <= f {
		goto g
	}
	if u(O+16) < 17 {
		goto Q
	}
	aH = h
R:
	if e != 0 {
		goto S
	}
	X = aH
T:
	if c <= X {
		goto g
	}
	aI = 2
	aJ = X << (uint(aI) % 32)
	aK = d + aJ
	aL = aK + 4
	aM = c<<(uint(aI)%32) + d
	if u(aM) < u(aL) {
		goto U
	}
	aN = aM
V:
	aO = (d^-1-aJ+aN)&-4 + 4
	if aO == 0 {
		goto g
	}
	base.MemoryFill(m, aK, i(0), aO)
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if 999999999 < Y {
		goto W
	}
	if Y != 0 {
		A = q
		C = s
		x = e
		goto b
	}
	ae = q
X:
	if ae == d {
		goto Y
	}
	af = ae + -4
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bx != 0 {
		A = af
		C = s
		x = e
		goto b
	}
	ae = af
	goto X
l:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = bt + 1
	q = n
	goto d
k:
	if 1 <= h {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 1000000000
	q = n + 4
	goto d
N:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u((aA+(e^-1))<<2+i(k[9]))), 0, 4)))
	t = base.I32_div_s(bs, aE)
	aF = 10
	aG = base.I32_div_s(t, aF)
	W = t - aG*aF
	if o < W {
		goto Z
	}
	if o != 5 {
		E = t
		goto h
	}
	if W != 5 {
		E = t
		goto h
	}
	if aG&1 == 0 {
		E = t
		goto h
	}
Z:
	E = t + 10
h:
	*I(p.Add(a, u(n))) = (E - W) * aE
	q = n
	goto d
a:
	if f != 0-g {
		q = n
		goto d
	}
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = V
	*B(p.Add(a, v(u(l1))+12)) = b(V)
	*J(p.Add(a, u(l1))) = 1
	N = V
	goto e
O:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if 599999999 < aD {
		goto k
	}
	if 99999999 < u(aD+-500000000) {
		goto a
	}
	if h < 1 {
		goto a
	}
	br = i(*B(p.Add(a, u(D))))
	if br&1 != 0 {
		goto l
	}
	goto a
Q:
	aH = 1
	goto R
S:
	X = h
	goto T
U:
	aN = aL
	goto V
b:
	a6 = *I(p.Add(a, u(l1)))
	a7 = base.I32_rem_s(a6, i(9))
	if a7 == 0 {
		goto m
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(a7<<2+i(k[9]))), 0, 4)))
	if by < bz {
		goto m
	}
	*I(p.Add(a, u(l1))) = a6 + 1
m:
	a8 = 0
	if a8 < x {
		goto aa
	}
	a9 = a8
ab:
	K = C
	L = a9
	goto f
W:
	*I(p.Add(a, u(q))) = Y + -1000000000
	w = q + -4
ac:
	if u(w) < u(d) {
		goto ad
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bu = base.B2i32(999999998 < F)
	if 999999998 < F {
		goto ae
	}
	aP = 1
af:
	*I(p.Add(a, u(w))) = aP + F
	if 999999998 < F {
		w = w + -4
		goto ac
	}
	A = w + 0
	C = s
	x = e
	goto b
ad:
	aQ = g << 2
	aR = f + -1
	bv = base.B2i32(h < c)
	if h < c {
		goto ag
	}
	Z = aR
ah:
	aS = 0
	if aS < Z {
		goto ai
	}
	aT = aS
aj:
	aU = aT << 2
	aV = d + aQ + aU
	if h < c {
		goto ak
	}
	aa = 1
al:
	if 1 <= aU+aQ {
		goto am
	}
	G = aV
	aX = aa
an:
	if h < c {
		goto ao
	}
	ad = aR * 9
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 1
	aY = *I(p.Add(a, u(l1)))
	if aY < c*9 {
		goto aq
	}
	A = G
	C = 2
	x = ad
	goto b
ae:
	aP = -999999999
	goto af
ag:
	Z = f
	goto ah
ai:
	aT = Z
	goto aj
ak:
	aa = s
	goto al
am:
	z = aV
	aW = aa
ar:
	if u(d+c<<2) <= u(z) {
		ab = 2
		goto as
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(z+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = bw
	ab = aW
as:
	ac = z + -4
	if u(d) < u(ac) {
		z = ac
		aW = ab
		goto ar
	}
	G = ac
	aX = ab
	goto an
ao:
	ad = e
	goto ap
aq:
	*I(p.Add(a, u(l1))) = aY + 1
	A = G
	C = aX
	x = ad
	goto b
Y:
	H = 0
	*B(p.Add(a, v(u(l1))+12)) = b(H)
	*I(p.Add(a, u(l1))) = 1
	if H < e {
		goto at
	}
	aZ = H
au:
	*I(p.Add(a, v(u(l1))+4)) = aZ
	if f < 0 {
		ah = H
		goto n
	}
	ag = 0
	a0 = 2
	a1 = h << (uint(a0) % 32)
	a2 = g << (uint(a0) % 32)
	a3 = a1 - a2
	if u(d-a2+a1) < u(a3) {
		goto av
	}
	a4 = a3
aw:
	a5 = a4 + 4
	if a5 == 0 {
		ah = ag
		goto n
	}
	base.MemoryFill(m, d, i(0), a5)
	ah = ag
n:
	N = ah
	goto e
at:
	aZ = e
	goto au
av:
	a4 = ag
	goto aw
aa:
	a9 = x
	goto ab
}
func Fn12153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, bc, j, bd, aj, be, bf, l, bg, bh, bi, bj, ak, bk, al, am i
	var r, O, g, c, bl, an, bm, ao, o, d, ap, y, s, e, P, Q i
	var f, aq, ar, R, as, S, at, T, bn, bo, au, av, aw, ax, ay, bp i
	var h, az, n, aA, D, aB, U, bq, aC, aD, br, V, bs, aE, t, aF i
	var aG, W, E, bt, q, aH, X, aI, aJ, aK, aL, aM, aN, aO, Y, w i
	var F, bu, aP, aQ, aR, bv, Z, aS, aT, aU, aV, aa, z, aW, bw, ab i
	var ac, G, aX, ad, aY, ae, af, bx, H, aZ, ag, a0, a1, a2, a3, a4 i
	var a5, ah, A, C, x, a6, a7, by, bz, a8, a9, K, L, N, ba, bA i
	var bB, bC, bb i
	_, _ = bu, bv
	ai = 0
	bc = m.G0
	j = bc - 64
	m.G0 = j
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4))) = ai
	*I(p.Add(a, v(u(j))+16)) = 9
	*B(p.Add(a, v(u(j))+20)) = b(ai)
	*J(p.Add(a, v(u(j))+8)) = 1
	*I(p.Add(a, v(u(j))+24)) = j + 28
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 152, 4)))
	l = m.T0[bf].(func(*base.Module, i, i) i)(m, aj, j+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto i
	}
	bh = *I(p.Add(a, v(u(l0))+116))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 106, 1))))
	if bj != 0 {
		goto o
	}
	ak = base.I32_div_s(i(1), i(9))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	al = 8
	am = 9
	r = base.I32_div_s(bk+al, am)
	O = *I(p.Add(a, u(l)))
	g = base.I32_div_s(O+al, am)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	switch i(4) {
	case 0:
		goto p
	case 1, 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
		o = 0
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ap = c - g
	y = g + ak
	s = base.B2i32(c < y)
	if c < y {
		goto t
	}
	e = 0
u:
	if -1 < e+O {
		goto v
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = P
	*B(p.Add(a, v(u(l1))+12)) = b(P)
	*J(p.Add(a, u(l1))) = 1
	N = P
e:
	ba = Fn28811(m, l, 30, N)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto i
	}
	bB = base.B2i32(1 < ba)
	*B(p.Add(a, v(u(l0))+106)) = b(bB)
	if 1 < ba {
		goto j
	}
	bb = l1
w:
	m.G0 = j + 64
	return bb
i:
	return 0
j:
	bb = 0
	goto w
o:
	bC = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bC)
	goto j
p:
	o = 10
	goto c
s:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bm != 0 {
		goto x
	}
	ao = 10
y:
	o = ao
	goto c
r:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bl != 0 {
		goto z
	}
	an = 0
A:
	o = an
	goto c
q:
	o = 5
	goto c
z:
	an = 10
	goto A
x:
	ao = 0
	goto y
v:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if c < y {
		goto B
	}
	f = ak
C:
	if l1 == l {
		av = Q
		goto D
	}
	if f < r {
		goto E
	}
	aq = f
F:
	ar = 2
	R = aq<<(uint(ar)%32) + g<<(uint(ar)%32)
	if R < 1 {
		goto G
	}
	as = R + Q
	S = R + d + -4
H:
	at = -4
	T = as + at
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bn
	if u(Q) < u(T) {
		as = T
		S = S + at
		goto H
	}
G:
	bo = i(*B(p.Add(a, v(u(l))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(bo)
	if c < g {
		goto I
	}
	au = g
J:
	*I(p.Add(a, u(l1))) = au * 9
	av = d
D:
	if f <= r {
		goto K
	}
	if c < y {
		goto L
	}
	aw = y
M:
	ax = (aw - (g + r)) << 2
	if ax == 0 {
		K = s
		L = e
		goto f
	}
	ay = 2
	base.MemoryFill(m, d+g<<(uint(ay)%32)+r<<(uint(ay)%32), i(0), ax)
	K = s
	L = e
f:
	*I(p.Add(a, v(u(l1))+4)) = L
	N = K
	goto e
t:
	e = ap * 9
	goto u
B:
	f = ap
	goto C
E:
	aq = r
	goto F
I:
	au = c
	goto J
K:
	bp = *I(p.Add(a, v(u(l))+4))
	if bp <= e {
		K = s
		L = e
		goto f
	}
	h = f + g
	az = h<<2 + -4
	n = d + az
	aA = f * 9
	if e != aA {
		goto N
	}
	D = av + az
	if o == 5 {
		goto O
	}
	if o != 0 {
		goto a
	}
	aB = r - f
	if aB < 1 {
		goto a
	}
	U = D + aB<<2
P:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if bq != 0 {
		goto k
	}
	aC = U + -4
	if u(aC) <= u(D) {
		goto a
	}
	U = aC
	goto P
L:
	aw = c
	goto M
d:
	if r <= f {
		goto g
	}
	if u(O+16) < 17 {
		goto Q
	}
	aH = h
R:
	if e != 0 {
		goto S
	}
	X = aH
T:
	if c <= X {
		goto g
	}
	aI = 2
	aJ = X << (uint(aI) % 32)
	aK = d + aJ
	aL = aK + 4
	aM = c<<(uint(aI)%32) + d
	if u(aM) < u(aL) {
		goto U
	}
	aN = aM
V:
	aO = (d^-1-aJ+aN)&-4 + 4
	if aO == 0 {
		goto g
	}
	base.MemoryFill(m, aK, i(0), aO)
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if 999999999 < Y {
		goto W
	}
	if Y != 0 {
		A = q
		C = s
		x = e
		goto b
	}
	ae = q
X:
	if ae == d {
		goto Y
	}
	af = ae + -4
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bx != 0 {
		A = af
		C = s
		x = e
		goto b
	}
	ae = af
	goto X
l:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = bt + 1
	q = n
	goto d
k:
	if 1 <= h {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 1000000000
	q = n + 4
	goto d
N:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u((aA+(e^-1))<<2+i(k[9]))), 0, 4)))
	t = base.I32_div_s(bs, aE)
	aF = 10
	aG = base.I32_div_s(t, aF)
	W = t - aG*aF
	if o < W {
		goto Z
	}
	if o != 5 {
		E = t
		goto h
	}
	if W != 5 {
		E = t
		goto h
	}
	if aG&1 == 0 {
		E = t
		goto h
	}
Z:
	E = t + 10
h:
	*I(p.Add(a, u(n))) = (E - W) * aE
	q = n
	goto d
a:
	if f != 0-g {
		q = n
		goto d
	}
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = V
	*B(p.Add(a, v(u(l1))+12)) = b(V)
	*J(p.Add(a, u(l1))) = 1
	N = V
	goto e
O:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if 599999999 < aD {
		goto k
	}
	if 99999999 < u(aD+-500000000) {
		goto a
	}
	if h < 1 {
		goto a
	}
	br = i(*B(p.Add(a, u(D))))
	if br&1 != 0 {
		goto l
	}
	goto a
Q:
	aH = 1
	goto R
S:
	X = h
	goto T
U:
	aN = aL
	goto V
b:
	a6 = *I(p.Add(a, u(l1)))
	a7 = base.I32_rem_s(a6, i(9))
	if a7 == 0 {
		goto m
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(a7<<2+i(k[9]))), 0, 4)))
	if by < bz {
		goto m
	}
	*I(p.Add(a, u(l1))) = a6 + 1
m:
	a8 = 0
	if a8 < x {
		goto aa
	}
	a9 = a8
ab:
	K = C
	L = a9
	goto f
W:
	*I(p.Add(a, u(q))) = Y + -1000000000
	w = q + -4
ac:
	if u(w) < u(d) {
		goto ad
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bu = base.B2i32(999999998 < F)
	if 999999998 < F {
		goto ae
	}
	aP = 1
af:
	*I(p.Add(a, u(w))) = aP + F
	if 999999998 < F {
		w = w + -4
		goto ac
	}
	A = w + 0
	C = s
	x = e
	goto b
ad:
	aQ = g << 2
	aR = f + -1
	bv = base.B2i32(h < c)
	if h < c {
		goto ag
	}
	Z = aR
ah:
	aS = 0
	if aS < Z {
		goto ai
	}
	aT = aS
aj:
	aU = aT << 2
	aV = d + aQ + aU
	if h < c {
		goto ak
	}
	aa = 1
al:
	if 1 <= aU+aQ {
		goto am
	}
	G = aV
	aX = aa
an:
	if h < c {
		goto ao
	}
	ad = aR * 9
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 1
	aY = *I(p.Add(a, u(l1)))
	if aY < c*9 {
		goto aq
	}
	A = G
	C = 2
	x = ad
	goto b
ae:
	aP = -999999999
	goto af
ag:
	Z = f
	goto ah
ai:
	aT = Z
	goto aj
ak:
	aa = s
	goto al
am:
	z = aV
	aW = aa
ar:
	if u(d+c<<2) <= u(z) {
		ab = 2
		goto as
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(z+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = bw
	ab = aW
as:
	ac = z + -4
	if u(d) < u(ac) {
		z = ac
		aW = ab
		goto ar
	}
	G = ac
	aX = ab
	goto an
ao:
	ad = e
	goto ap
aq:
	*I(p.Add(a, u(l1))) = aY + 1
	A = G
	C = aX
	x = ad
	goto b
Y:
	H = 0
	*B(p.Add(a, v(u(l1))+12)) = b(H)
	*I(p.Add(a, u(l1))) = 1
	if H < e {
		goto at
	}
	aZ = H
au:
	*I(p.Add(a, v(u(l1))+4)) = aZ
	if f < 0 {
		ah = H
		goto n
	}
	ag = 0
	a0 = 2
	a1 = h << (uint(a0) % 32)
	a2 = g << (uint(a0) % 32)
	a3 = a1 - a2
	if u(d-a2+a1) < u(a3) {
		goto av
	}
	a4 = a3
aw:
	a5 = a4 + 4
	if a5 == 0 {
		ah = ag
		goto n
	}
	base.MemoryFill(m, d, i(0), a5)
	ah = ag
n:
	N = ah
	goto e
at:
	aZ = e
	goto au
av:
	a4 = ag
	goto aw
aa:
	a9 = x
	goto ab
}
func Fn12279(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, k, l, n, c d
	var o, f, e, q, r, s, t, w, x, y, z i
	var h j
	_ = t
	g = d(0)
	o = m.G0
	f = o - 16
	m.G0 = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = base.B2i32(e == 0)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(q)
	if e == 0 {
		c = g
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch r {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		c = g
	case 4:
		goto f
	}
a:
	m.G0 = f + 16
	return c
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	y = *I(p.Add(a, v(u(l0))+4))
	n = Fn13009(m, x, e, e+y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = n
	goto a
f:
	t = Fn52025(m, e, f+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	c = l
	goto a
e:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if s != 1 {
		goto g
	}
	c = base.F64_convert_i64_u(h)
	goto a
d:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	c = k
	goto a
g:
	c = base.F64_convert_i64_s(h)
	goto a
b:
	return d(0)
}
func Fn13330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, d, c, o, g, h, f, q, k, r, s, t, w, l, x i
	var y j
	e = 0
	n = m.G0
	d = 9359917
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = 0
	*I(p.Add(a, v(u(c))+140)) = l3
	*I(p.Add(a, v(u(c))+136)) = d
	*I(p.Add(a, v(u(c))+132)) = d
	*I(p.Add(a, v(u(c))+128)) = l1
	*B(p.Add(a, v(u(c))+124)) = b(e)
	*I(p.Add(a, v(u(c))+120)) = l3
	*I(p.Add(a, v(u(c))+116)) = d
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, u(c))) = 9927408
	if l3 == e {
		g = e
		goto a
	}
	o = Fn9478(m, l3)
	a = m.M
	g = o
a:
	*I(p.Add(a, v(u(c))+60)) = g
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = l2
	h = 0
	*I(p.Add(a, v(u(c))+156)) = h
	*B(p.Add(a, v(u(c))+152)) = b(h)
	*I(p.Add(a, u(c))) = 9924648
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	k = 1
	*I(p.Add(a, v(u(f))+92)) = q + k
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 103, 1))))
	if r != k {
		goto b
	}
	Fn13246(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	return c
c:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if w != 1 {
		goto d
	}
	l = 0
	*I(p.Add(a, v(u(c))+36)) = l
	*B(p.Add(a, v(u(c))+40)) = b(l)
	x = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, x)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn13435(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, b, j, k, l, n, o, q, r, c, f, s, t, w, x, y i
	var g, z, e d
	h = m.G0
	b = h - 16
	m.G0 = b
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if j != 0 {
		goto d
	}
	g = d(0)
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 672, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		e = g
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+106)))
	if q&1 != 0 {
		e = g
		goto a
	}
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if c == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 92, 4)))
	z = m.T0[x].(func(*base.Module, i, i, i, i, i) d)(m, f, s, t, b+8, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = z
a:
	m.G0 = b + 16
	return e
c:
	e = d(0)
	goto a
d:
	r = i(*B(p.Add(a, v(u(l0))+106)))
	if r != 0 {
		goto c
	}
	goto e
b:
	return d(0)
}
func Fn13909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, e, f, s, t, c, w, g, d, h, k, x, l, n i
	var o, y i
	var z, A j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(q) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 4
	if u(r-e) < u(f) {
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
	s = Fn52150(m, b, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	k = c + d
	x = *I(p.Add(a, v(u(l0))+4))
	l = x + d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = z
	n = 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 8))) = A
	o = h + 1
	y = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(y) {
		d = d + 16
		h = o
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn14801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, e, D, E, F, f, g, h, k, l, n, c, o, q, G, r i
	var K, s, L, t, w, N, x, O, P, y, Q, R, S, z, T, U i
	var V, W, X, Y, Z, d, A, aa, ab, ac, ad, ae, af i
	var ag, ah j
	C = l3
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))) = b(C)
	e = 0
	if l2 == e {
		goto b
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(l0))+224)) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = l0 + 224
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 160, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E+F*112)), 52, 4)))
	*I(p.Add(a, v(u(l0))+252)) = f
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if h == 3 {
		goto c
	}
	k = g
d:
	if h == 4 {
		goto e
	}
	l = k
f:
	*I(p.Add(a, v(u(l0))+244)) = l
	n = *I(p.Add(a, v(u(l2))+4))
	if n == 0 {
		w = g
		goto g
	}
	c = f
	o = 0
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	r = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 1))))
	s = base.B2i32(G == r) | K
	if s&1 == r {
		goto i
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))))
	t = o + L
	if u(t) < u(n) {
		c = c + 24
		o = t
		goto h
	}
i:
	w = s ^ 1
g:
	N = w & 1
	*B(p.Add(a, v(u(l0))+264)) = b(N)
j:
	x = *I(p.Add(a, v(u(l0))+220))
	if x == 0 {
		goto k
	}
	O = 1
	*B(p.Add(a, v(u(l0))+257)) = b(O)
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 1))) = b(P)
k:
	*I(p.Add(a, v(u(l0))+240)) = e
	y = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 160, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R*112)), 52, 4)))
	*I(p.Add(a, v(u(l0))+252)) = S
	z = *I(p.Add(a, v(u(y))+56))
	if l1 != 0 {
		goto l
	}
	T = Fn14716(m, l0, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
m:
	if d == 0 {
		goto n
	}
	if d == 120 {
		goto o
	}
	A = d
p:
	return A
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 0
	goto j
c:
	k = -1
	goto d
e:
	l = 1
	goto f
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Y = Fn14719(m, l0, z, V, W, X)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		d = Y
		goto m
	}
a:
	return 0
n:
	aa = *I(p.Add(a, v(u(l0))+260))
	ab = Fn14803(m, l0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 1 <= ab {
		goto q
	}
	return 0
o:
	A = 137
	goto p
q:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 288, 4)))
	m.T0[ae].(func(*base.Module, i))(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 137
}
func Fn15705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, s, t, d, e, f, w, g, h, j, k, l, x, y, n i
	var z, b, A, o, C, q, D, E i
	_ = A
	c = l0 + 52
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))))
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	d = *I(p.Add(a, v(u(l0))+52))
	e = i(*S(p.Add(a, v(u(l0))+63)))
	if r != 1 {
		g = 0
		if e < g {
			h = d
		} else {
			h = c
		}
		j = g
		k = h
	} else {
		f = *I(p.Add(a, v(u(l0))+112))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
		j = f
		k = w
	}
	if e < 0 {
		l = d
	} else {
		l = c
	}
	x = *I(p.Add(a, v(u(l0))+40))
	y = i(*S(p.Add(a, v(u(l0))+51)))
	if y < 0 {
		n = x
	} else {
		n = l0 + 40
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	A = base.B2i32(b < 0)
	if b < 0 {
		o = z
	} else {
		o = l1
	}
	C = *I(p.Add(a, v(u(l1))+4))
	if b < 0 {
		q = C
	} else {
		q = b
	}
	D = Fn15651(m, t, j, l, k, n, o, q, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return 0
	}
	return D
}
func Fn15804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, q, h, r, s, t, w, e, b, x, y, k, l, f i
	var n, z, o i
	var A, B j
	_ = y
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	h = q
d:
	if d != h {
		e = g
		b = c
		goto e
	}
	r = Fn15896(m, l0, d<<1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	if r != 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, v(u(l0))+4))
	e = t
	b = w
e:
	x = *I(p.Add(a, v(u(l0))+8))
	y = base.B2i32(b < 0)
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
	f = k + l*20
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = A
	n = 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4))) = z
	o = 8
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 8))) = B
g:
	return
a:
	d = g
	goto b
c:
	h = 10
	goto d
f:
	return
h:
	k = x
	goto i
j:
	l = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn15994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, e, f, w, n, o, q, b, r, h, s, t, k, x, g i
	var y, z, A, C, D, c j
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l == d {
		g = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	*I(p.Add(a, u(l0))) = e + 1
	w = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = w + -1
	return 17822452
a:
	return g
c:
	if f == 253 {
		goto d
	}
	n = 9
e:
	if f == 252 {
		goto f
	}
	o = n
g:
	if u(f) < 252 {
		goto h
	}
	q = o
i:
	if u(l) < u(q) {
		g = d
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(r) {
		goto j
	}
	*I(p.Add(a, u(l0))) = b + 1
	y = j(*B(p.Add(a, u(b))))
	c = y
b:
	h = base.I32_wrap_i64(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, u(l0)))
	k = t - e
	if u(s-k) < u(h) {
		g = d
		goto a
	}
	*I(p.Add(a, u(l1))) = s - (k + h)
	x = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l0))) = t + x
	g = e + k
	goto a
d:
	n = 4
	goto e
f:
	o = 3
	goto g
h:
	q = 1
	goto i
j:
	switch r + -251 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	*I(p.Add(a, u(l0))) = b + 9
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 8)))
	c = D
	goto b
m:
	*I(p.Add(a, u(l0))) = b + 4
	A = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	C = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	c = A | C<<16
	goto b
l:
	*I(p.Add(a, u(l0))) = b + 3
	z = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	c = z
	goto b
k:
	*I(p.Add(a, u(l0))) = b + 1
	c = 4294967295
	goto b
}
func Fn16052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) {
	a := m.M
	var o, c, d, q, r, s, b, t, e, w, x, f, y, g, z, A i
	var C, h, D, E, F, G, H, l, J, K, L, n, N, O, P i
	_, _, _, _, _, _, _, _, _, _ = r, x, z, A, C, F, K, N, O, P
	o = m.G0
	c = o - 144
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l2
	r = Fn9423(m, c+16, 128, q, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = l1 + 3128
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if t&15 != 0 {
		goto b
	}
	e = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if w == e {
		goto c
	}
b:
	x = Fn9547(m, b, 0)
	a = m.M
c:
	f = l0 + 20
	y = *I(p.Add(a, v(u(l1))+v(k[10])))
	if f == y {
		goto d
	}
	g = l1 + 3240
	z = Fn9546(m, g)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[10]))) = f
	A = Fn9550(m, g)
	a = m.M
d:
	C = Fn9550(m, b)
	a = m.M
	h = c + 16
	D = Fn9478(m, h)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 916, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i, i, j, j) i)(m, l1, h, D, 1, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, u(b))))
	if H&15 != 0 {
		goto e
	}
	l = 0
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if J == l {
		goto f
	}
e:
	K = Fn9547(m, b, 0)
	a = m.M
f:
	L = *I(p.Add(a, v(u(l1))+v(k[10])))
	if d == L {
		goto g
	}
	n = l1 + 3240
	N = Fn9546(m, n)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[10]))) = d
	O = Fn9550(m, n)
	a = m.M
g:
	P = Fn9550(m, b)
	a = m.M
	m.G0 = c + 144
	return
a:
	return
}
func Fn16372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, f, c, g, d, h i
	e = l4
	f = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = l2
	*I(p.Add(a, v(u(l0))+28)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l7
	c = 0
	*I(p.Add(a, v(u(l0))+68)) = c
	*I(p.Add(a, v(u(l0))+60)) = 15060140
	*I(p.Add(a, v(u(l0))+44)) = c
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	if 15 < l1 {
		goto c
	}
	switch l1 + -4 {
	case 0, 1:
		goto b
	case 2, 3, 4, 5:
		goto a
	case 6:
		goto d
	default:
	}
	if l1 != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+32)) = l3
a:
	d = 0
	*I(p.Add(a, v(u(l0))+96)) = d
	h = 1
	*B(p.Add(a, v(u(l0))+92)) = b(h)
	*I(p.Add(a, v(u(l0))+88)) = d
	*I(p.Add(a, v(u(l0))+84)) = l6
	*B(p.Add(a, v(u(l0))+82)) = b(f)
	*B(p.Add(a, v(u(l0))+81)) = b(d)
	*B(p.Add(a, v(u(l0))+80)) = b(e)
	return
d:
	*I(p.Add(a, v(u(l0))+28)) = 14
	goto a
c:
	if l1 == 246 {
		goto b
	}
	if l1 != 16 {
		goto a
	}
	g = 1
	*B(p.Add(a, v(u(l0))+83)) = b(g)
	goto a
}
func Fn16392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1042, 1))))
	if d != 1 {
		goto b
	}
	if 1450 < l2 {
		goto d
	}
	if 1215 < l2 {
		goto e
	}
	if l2 == 1022 {
		goto a
	}
	if l2 == 1048 {
		goto a
	}
	if l2 == 1062 {
		goto a
	}
b:
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	goto b
c:
	if l2 != 1369 {
		goto b
	}
	goto a
d:
	if 1590 < l2 {
		goto f
	}
	if u(l2+-1451) < 2 {
		goto a
	}
	if l2 == 1526 {
		goto a
	}
	if l2 == 1586 {
		goto a
	}
	goto b
e:
	b = l2 + -1216
	if 26 < u(b) {
		goto c
	}
	if i(1)<<(uint(b)%32)&67108867 == 0 {
		goto c
	}
	goto a
f:
	if l2 == 1591 {
		goto a
	}
	if l2 == 3819 {
		goto a
	}
	if l2 != 1748 {
		goto b
	}
	goto a
	goto a
}
func Fn16393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, n, c, o, q, d, g, b, h, k, l, r, e i
	var s j
	f = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == 24 {
		e = f
		goto b
	}
	d = 1356
	if 1304 < l2 {
		goto d
	}
	g = l2 + -1142
	if 4 < u(g) {
		goto c
	}
	if i(1)<<(uint(g)%32)&19 == 0 {
		goto c
	}
	b = d
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 192, 4)))
	if k != 0 {
		goto e
	}
	l = h
f:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = s
	Fn52178(m, b, 0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	e = 1
b:
	m.G0 = c + 16
	return e
c:
	if l2 != 1054 {
		e = f
		goto b
	}
	b = d
	goto a
d:
	if l2 == 1305 {
		b = d
		goto a
	}
	if l2 == 1370 {
		b = d
		goto a
	}
	if l2 != 1364 {
		e = f
		goto b
	}
	b = 1423
	goto a
e:
	l = k
	goto f
g:
	return 0
}
func Fn16754(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, c, k, f, l, n, o, q, r, s, e, t, w i
	var x, y, z, A, C d
	var E, F j
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	x = m.T0[n].(func(*base.Module, i) d)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	if s != 0 {
		goto b
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = z
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	e = 0
	t = Fn16751(m, l0, b+16, b+8, e, b+24, x, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	A = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, u(c))) = A
	C = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(c))+8)) = C
	F = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(c))+16)) = F
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn16784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, d, g i
	var h, k, l, n j
	c = Fn16665(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 252, 4)))
	h = *J(p.Add(a, v(u(l2))+224))
	k = *J(p.Add(a, v(u(l2))+216))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 1))) = b(d)
	*I(p.Add(a, u(c))) = 9992936
	*B(p.Add(a, v(u(c))+248)) = b(d)
	*I(p.Add(a, v(u(c))+244)) = d
	*I(p.Add(a, v(u(c))+240)) = 15060140
	*I(p.Add(a, v(u(c))+236)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 8))) = 0
	*J(p.Add(a, v(u(c))+216)) = k
	*J(p.Add(a, v(u(c))+224)) = h
	*I(p.Add(a, v(u(c))+232)) = c + 256
	*I(p.Add(a, v(u(c))+252)) = f
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 8)))
	*J(p.Add(a, v(u(c))+264)) = l
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 288, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(g)
	n = *J(p.Add(a, v(u(l2))+272))
	*J(p.Add(a, v(u(c))+272)) = n
	return c
}
func Fn16904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, d, t, w i
	var x, y, z, A, C i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if e != 0 {
		goto c
	}
	f = i(*B(p.Add(a, v(u(c))+272)))
	if f != 1 {
		goto b
	}
	g = i(*B(p.Add(a, v(u(c))+57)))
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 776, 4)))
	m.T0[j].(func(*base.Module, i))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = Fn16899(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8964, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	return base.B2i32(s == 3)
c:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	return 0
a:
	return 0
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+220))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	return x
}
func Fn16920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, d, t, w i
	var x, y, z, A, C i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if e != 0 {
		goto c
	}
	f = i(*B(p.Add(a, v(u(c))+272)))
	if f != 1 {
		goto b
	}
	g = i(*B(p.Add(a, v(u(c))+57)))
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 776, 4)))
	m.T0[j].(func(*base.Module, i))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = Fn16913(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8964, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	return base.B2i32(s == 3)
c:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	return 0
a:
	return 0
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+236))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	return x
}
func Fn17281(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, c, t, d, w, j, e, k, f, x, y, z, l, b, n i
	var o, q, A, g, r, B, C i
	_ = t
	h = l0 + 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	t = base.B2i32(c < 0)
	if c < 0 {
		d = s
	} else {
		d = c
	}
	if d == 0 {
	} else {
		w = *I(p.Add(a, v(u(l0))+8))
		if c < 0 {
			j = w
		} else {
			j = h
		}
		e = j
		k = d << 2
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			x = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 31, 1))))
			if -1 < x {
			} else {
				y = *I(p.Add(a, v(u(f))+20))
				z = *I(p.Add(a, v(u(f))+28))
				Fn9018(m, y, z&2147483647)
				a = m.M
			}
			l = k + -4
			if l != 0 {
				e = e + 4
				k = l
				continue
			}
			break
			break
		}
	}
	b = l0 + 40
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n == 0 {
	} else {
		o = 0
		*I(p.Add(a, u(b))) = o
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = o
		q = 18399584
		*I(p.Add(a, v(u(b))+8)) = q
		*I(p.Add(a, v(u(b))+4)) = q
		A = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = A
		g = n
		for {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			Fn9058(m, g)
			a = m.M
			if r != 0 {
				g = r
				continue
			}
			break
			break
		}
	}
	B = *I(p.Add(a, v(u(l0))+4))
	if -1 < B {
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		Fn9058(m, C)
		a = m.M
	}
	return l0
}
func Fn17351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, o, e, q, r, g, s, t, w, f, h, x, k, y, z i
	var A, l, C, D, d i
	var E j
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(c)
	n = Fn12006(m, l0, l1, 0, c, c, 245)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = c
		goto b
	}
	e = 1
	q = Fn12006(m, l0, l1, e, -1, 2, 15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = e
		goto b
	}
	g = 2
	s = Fn12006(m, l0, l1, g, -1, g, 245)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		d = e
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(w) < 3 {
		goto c
	}
	f = 8
	h = 2
d:
	x = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x+f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 60, 4)))
	m.T0[z].(func(*base.Module, i))(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = h + 2
	C = *I(p.Add(a, v(u(l0))+128))
	if u(l) < u(C) {
		f = f + 8
		h = l
		goto d
	}
c:
	E = Fn17352(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = E
	d = 0
b:
	return d
a:
	return 0
}
func Fn17821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, j, f, b, c, k, l, n, g, d, q, r, h, s i
	if l1 == l2 {
		h = l1
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e != 48 {
		goto e
	}
	Fn17829(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return l1 + 1
c:
	Fn17832(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return h
e:
	if 8 < u((e+-49)&255) {
		h = l1
		goto a
	}
	j = (e + -48) & 255
	f = l1 + 1
	if f == l2 {
		g = f
		d = j
		goto d
	}
	b = f
	c = j
f:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 9 < u((k+-48)&255) {
		g = b
		d = c
		goto d
	}
	if 429496729 <= u(c) {
		goto c
	}
	l = c*10 + k + -48
	n = b + 1
	if n != l2 {
		b = n
		c = l
		goto f
	}
	g = l2
	d = l
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(q) <= u(d+-1) {
		goto c
	}
	Fn17831(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		h = g
		goto a
	}
b:
	return 0
}
func Fn18137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, d, q, r, s, t, e, w, x, y, z i
	var g, A, h, f i
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 13, 1))))
	if l&32 != 0 {
		goto d
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 148, 4)))
	d = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = r
	f = d
c:
	m.G0 = c + 16
	return f
b:
	f = 0
	goto c
d:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 148, 4)))
	e = m.T0[t].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	z = *I(p.Add(a, v(u(l0))+44))
	g = Fn28755(m, l2, x, y, 15078284, z, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(g)
	if g != 0 {
		goto e
	}
	h = l2
f:
	f = h
	goto c
a:
	return 0
e:
	h = 0
	goto f
}
func Fn18158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, j, c, k, l, d, n, o, q, r, s, t, w, g, x i
	var y, z, e, A, C, D, E i
	f = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if l == 5 {
		goto d
	}
	d = k
e:
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		g = d
		goto f
	}
	s = *I(p.Add(a, v(u(c))+44))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	w = base.I32_div_u_s(d, t)
	g = w
f:
	x = 31
	*B(p.Add(a, v(u(l0))+104)) = b(x)
	y = *I(p.Add(a, v(u(l0))+44))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 88, 4)))
	e = z * g
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto g
	}
	A = 15
	*B(p.Add(a, v(u(l0))+98)) = b(A)
b:
	E = 1
	*B(p.Add(a, v(u(l0))+105)) = b(E)
c:
	return f
a:
	return 0
d:
	d = 22
	goto e
g:
	if !(16777215 < u(e)) {
		C = 250
		*B(p.Add(a, v(u(l0))+98)) = b(C)
		goto b
	}
	D = 251
	*B(p.Add(a, v(u(l0))+98)) = b(D)
	goto b
}
func Fn18254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, j, k, l, e, n, c, o, q, r, s, t, w, x i
	var y, f i
	d = 1
	g = Fn12006(m, l0, l1, 0, -1, d, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		f = d
		goto c
	}
	j = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(j)
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = n * 65
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		goto d
	}
	o = 15
	*B(p.Add(a, v(u(l0))+98)) = b(o)
b:
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	w = *I(p.Add(a, v(u(l0))+116))
	x = Fn12049(m, t, w, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
c:
	return f
a:
	return 0
d:
	if !(16777215 < u(c)) {
		q = 250
		*B(p.Add(a, v(u(l0))+98)) = b(q)
		goto b
	}
	r = 251
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	goto b
}
func Fn18270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, d, B, C, D, E, F, G, b i
	if l0 == l1 {
		return 1
	}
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
	if l != 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 664, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn9471(m, 348596, r)
	a = m.M
	if t != 0 {
		b = c
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	if w != x {
		b = c
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+180))
	z = *I(p.Add(a, v(u(l1))+180))
	if y != z {
		b = c
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	B = *I(p.Add(a, v(u(l1))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 80, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, d, C, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = F
a:
	return b
b:
	return 0
}
func Fn18277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, d, A, B, C, D, E, F, b i
	var G, H j
	if l0 == l1 {
		return 1
	}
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
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 672, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 48 {
		b = c
		goto a
	}
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 664, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn9471(m, 238318, s)
	a = m.M
	if w != 0 {
		b = c
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	if G != H {
		b = c
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+164))
	y = *I(p.Add(a, v(u(l1))+164))
	if x != y {
		b = c
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, v(u(l1))+116))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, d, B, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = E
a:
	return b
b:
	return 0
}
func Fn18804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, e, f, s, t, c, w, g, d, h, k, x, l, n i
	var o, y i
	var z, A j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(q) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 4
	if u(r-e) < u(f) {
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
	s = Fn52150(m, b, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	k = c + d
	x = *I(p.Add(a, v(u(l0))+4))
	l = x + d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = z
	n = 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 8))) = A
	o = h + 1
	y = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(y) {
		d = d + 16
		h = o
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn18834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, e, f, s, t, c, w, g, d, h, k, x, l, n i
	var o, y i
	var z, A j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(q) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 4
	if u(r-e) < u(f) {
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
	s = Fn52150(m, b, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	k = c + d
	x = *I(p.Add(a, v(u(l0))+4))
	l = x + d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = z
	n = 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 8))) = A
	o = h + 1
	y = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(y) {
		d = d + 16
		h = o
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn18848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, e, f, s, t, c, w, g, d, h, k, x, l, n i
	var o, y i
	var z, A j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(q) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 4
	if u(r-e) < u(f) {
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
	s = Fn52150(m, b, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	k = c + d
	x = *I(p.Add(a, v(u(l0))+4))
	l = x + d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = z
	n = 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 8))) = A
	o = h + 1
	y = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(y) {
		d = d + 16
		h = o
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn19089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, e, c, d, o, q, f, r, g, h, s, t, k, w, x i
	var l i
	var y j
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 304, 4)))
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	f = m.T0[q].(func(*base.Module, i, i, i) i)(m, e, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+164)) = f
	if f != 0 {
		goto b
	}
	l = 0
c:
	m.G0 = b + 16
	return l
a:
	return 0
b:
	g = 1
	h = l0 + d>>(uint(g)%32)
	if d&g == 0 {
		k = c
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+c)), 0, 4)))
	k = t
d:
	w = m.T0[k].(func(*base.Module, i, i) i)(m, h, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = w
	goto c
}
func Fn19118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, c, l, n, o, q, r, s, t, w i
	var x, y, z, A, C i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if d != 0 {
		goto a
	}
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 684, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 160, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return r
a:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 680, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = m.G1
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8964, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
		return base.B2i32(C == 3)
	}
b:
	return 0
}
func Fn19137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, g, n, o, e, q, d, h, r, s, t, w, x, y, k, z i
	var c, A, C, D, E, f i
	var F, G j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = 6
	l = *I(p.Add(a, v(u(l0))+120))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	e = m.T0[o].(func(*base.Module, i) i)(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 352, 4)))
	if d == 0 {
		goto c
	}
	h = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 188, 4)))
	F = m.T0[s].(func(*base.Module, i) j)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if F != 0 {
		f = h
		goto b
	}
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	G = m.T0[x].(func(*base.Module, i) j)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if G == 0 {
		f = h
		goto b
	}
c:
	k = Fn9798(m, 128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	*I(p.Add(a, v(u(e))+352)) = 0
	return 1
b:
	return f
a:
	return 0
d:
	c = Fn12990(m, k)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = base.I64_extend_i32_s(i(1))
	*I(p.Add(a, u(c))) = 9948728
	A = 8
	*B(p.Add(a, v(u(c))+98)) = b(A)
	*I(p.Add(a, v(u(c))+80)) = 11
	C = i(*B(p.Add(a, v(u(c))+107)))
	if C&1 != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+80)) = 12
e:
	D = 1
	*B(p.Add(a, v(u(c))+103)) = b(D)
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 499, 1))) = b(E)
	*I(p.Add(a, v(u(e))+352)) = c
	f = 0
	goto b
}
func Fn19340(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, e, d, j, k, l, f, n, o, q, g, r, s, t, b i
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != 4 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1484, 4)))
	d = *I(p.Add(a, v(u(l0))+32))
	if d == 0 {
		goto d
	}
	if 1 < u(e) {
		b = c
		goto a
	}
d:
	j = *I(p.Add(a, v(u(l0))+1416))
	if j == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+1424))
	if k != -1 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+4))
	f = 0
	n = Fn19331(m, l, l0+1408, f, l0+40, l0+1240, base.B2i32(d != f), base.B2i32(u(e+-1) < 2), l0+1456)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto e
	}
b:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 1))))
	if q != 1 {
		b = c
		goto a
	}
	g = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 1))))
	s = Fn18648(m, l0+1496, l0+1456, (base.B2i32(d != g)|r)&1, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		b = g
		goto a
	}
e:
	b = 1
a:
	return b
c:
	return 0
}
func Fn19596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, k, l, n, e, o, q, c, r, f, s, d i
	var g j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if l-n == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	e = 0
	Fn52178(m, 1582, e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 32
	return d
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 944, q, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		d = c
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	f = Fn17305(m, c, l1, b+8, b+28)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 940, 4))) = 0
		*I(p.Add(a, u(f))) = 10010364
		d = c
		goto b
	}
a:
	return 0
}
func Fn20144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, e, q, r, s, c, f, t, w, x, y, g i
	var h j
	k = m.G0
	l = Fn12002(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		g = 1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(o-e) < 16 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = e + 16
	c = e
d:
	if c == 0 {
		goto e
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = h
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	*I(p.Add(a, v(u(l0))+160)) = c
	if f == 0 {
		goto f
	}
	Fn20145(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	w = 1
	*B(p.Add(a, v(u(l0))+103)) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	g = base.B2i32(y == 3)
b:
	return g
a:
	return 0
c:
	q = Fn52150(m, d, 16)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto d
	}
	m.ExcPending = 0
	m.G0 = k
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
func Fn20880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, j, f, k, l, g, n, o, q, e, r, d i
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 135
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4)))
	if j == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 850176
	f = 0
	Fn52178(m, 1235, f, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = f
a:
	m.G0 = b + 32
	return d
c:
	l = i(*B(p.Add(a, v(u(c))+96)))
	if l != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 850214
	g = 0
	Fn52178(m, 1235, g, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = g
		goto a
	}
b:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if q != 1 {
		goto e
	}
	e = 0
	Fn52178(m, 6009, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = e
	goto a
e:
	d = l0 + 20
	goto a
}
func Fn21343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, h, s, t, w, x, y, z, A, d, e, c, j, f, C i
	var l, D, n, o, E, F, q, g i
	r = m.G0
	b = r - 32
	m.G0 = b
	h = Fn14657(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = t
	g = 0
b:
	m.G0 = b + 32
	return g
e:
	if l3 != 0 {
		goto f
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1435, 1))))
	if w&64 == 0 {
		goto g
	}
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	Fn52178(m, 1286, 0, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		g = 1
		goto b
	}
a:
	return 0
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	d = 1286
	e = 0
	c = -40
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	if d < f {
		goto c
	}
	if j+f <= d {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	l = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+(d-f)<<(uint(l)%32)+e<<(uint(l)%32))), 0, 4)))
	o = D
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = E
	Fn25222(m, l0, 1, 1286, o, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = q
	g = q
	goto b
d:
	o = 433701
	goto i
c:
	n = c + 4
	if n != 0 {
		e = j + e
		c = n
		goto h
	}
	goto d
	goto d
}
func Fn21435(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, j, k, l, n, o, q, f, r, s, t, w, x, y i
	var z, A, B, C, g, D, E, F, G, H, h, J, K, L, N, c i
	d = 0
	b = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, e, b, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = b
		goto b
	}
	o = Fn21436(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = b
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = b
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	B = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 568, 4)))
	g = *I(p.Add(a, v(u(l0))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn21437(m, l0, C, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, v(u(l0))+20))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 24, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, h, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = L
b:
	return c
a:
	return 0
}
func Fn21489(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, o, q, r, h, f, j, s, t, w, x, k, b, l i
	var y, z, g, A, B, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d != 0 {
		goto c
	}
	e = 5
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 14776208, 4)))
	if 9 < u(d) {
		b = c
		goto a
	}
	if i(1)<<(uint(d)%32)&536 == 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 524, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	if h == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 4)))
	if f == 0 {
		b = c
		goto a
	}
	if e == 3 {
		goto e
	}
	j = 21084
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto g
	}
	k = j
h:
	b = k
a:
	l = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	g = m.T0[z].(func(*base.Module, i) i)(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = Fn9478(m, b)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4))) = B
	*I(p.Add(a, v(u(g))+44)) = b
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4))) = n
	return n
c:
	e = d
	goto d
e:
	j = 21161
	goto f
b:
	return 0
g:
	k = c
	goto h
}
func Fn21490(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, g, l, n, o, q, e, h, j, r, s, k, t, w i
	var x, y, z, A, B, C, c i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == b {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if g == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	n = *I(p.Add(a, v(u(d))+48))
	o = Fn21464(m, l0, l, n, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return o
a:
	return c
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if 10 < u(e) {
		c = b
		goto a
	}
	h = i(1) << (uint(e) % 32)
	if h&384 != 0 {
		goto e
	}
	if h&528 != 0 {
		goto f
	}
	if i(1)<<(uint(e)%32)&1088 != 0 {
		goto c
	}
	c = b
	goto a
b:
	return 0
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	B = Fn21463(m, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = B
	goto a
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if z == 0 {
		c = b
		goto a
	}
	goto c
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	r = *I(p.Add(a, v(u(l0))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 160, 4)))
	k = s + j*112
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	x = Fn21464(m, l0, j, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return x
}
func Fn21934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, j, e, k, l, n, c, o, f, q, r, s, g, t, w i
	var x, y i
	h = m.G0
	d = h - 16
	m.G0 = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, j, 20000, d+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	l = Fn22698(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l1))+4))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 73, 1))))
	if o != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 4))) = 1
a:
	m.G0 = d + 16
	return e
b:
	return 0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1084, 4)))
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = *I(p.Add(a, v(u(f))+68))
	if r == s {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 4))) = 2
	goto a
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l0))+28))
	base.MemoryCopy(m, c+1084, t, g)
f:
	w = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, v(u(l0))+32))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+x)), 1084, 1))) = b(y)
	goto a
}
func Fn22079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, d, n, o, y, z, A, q, C, D, g, E, F, G, h i
	var j, e, r, l, H, s, J, t, w, K, L, N, O, f i
	x = m.G0
	c = x - 16
	m.G0 = c
	d = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1040, 1))) = b(d)
	y = Fn16390(m, n, 20000, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = d
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = l0 + 20
	C = Fn10068(m, A, l1, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		f = d
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+4))
	E = i(*B(p.Add(a, v(u(o))+1040)))
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1756, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	h = 1486
	j = 0
	e = -40
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 4)))
	if h < l {
		goto c
	}
	if r+l <= h {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	s = 2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+(h-l)<<(uint(s)%32)+j<<(uint(s)%32))), 0, 4)))
	w = J
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	Fn24162(m, g, l0+4, 202486, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
b:
	m.G0 = c + 16
	return f
a:
	return 0
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = Fn22153(m, l1+48, g, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto b
d:
	w = 433701
	goto g
c:
	t = e + 4
	if t != 0 {
		j = r + j
		e = t
		goto f
	}
	goto d
	goto d
}
func Fn22088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, c, l, y, d, z, A, C, n, D, o, E, F, f, g i
	var e, q, h, G, r, H, s, t, J, K, L, N, O, P, Q, j i
	w = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	l = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(l)
	*B(p.Add(a, v(u(d))+936)) = b(w)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = Fn10068(m, z, l0, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		j = l
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(d))+936)) = b(n)
	D = i(*B(p.Add(a, v(u(d))+1040)))
	if D != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1756, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	f = 1486
	g = 0
	e = -40
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 4)))
	if f < h {
		goto c
	}
	if q+h <= f {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	r = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(f-h)<<(uint(r)%32)+g<<(uint(r)%32))), 0, 4)))
	t = H
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
	Fn24162(m, o, l1, 202486, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = n
b:
	m.G0 = c + 16
	return j
a:
	return 0
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = Fn22144(m, K, L, N, O, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = P
	goto b
d:
	t = 433701
	goto g
c:
	s = e + 4
	if s != 0 {
		g = q + g
		e = s
		goto f
	}
	goto d
	goto d
}
func Fn22155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, c, l, n, d, o, e, f, q, C, r, D, g, s, t i
	var h, j, w, k, x, E, y, b i
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 302, 1))))
	if z != 1 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if A&1 != 0 {
		goto b
	}
	c = 0
	l = *I(p.Add(a, v(u(l0))+68))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == c {
		b = c
		goto a
	}
	d = l
	o = n
	e = l1
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if q == 0 {
		b = c
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	if C != o {
		e = f
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if r != 0 {
		d = d + 4
		o = r
		e = f
		goto c
	}
b:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 303, 1))))
	if D != 1 {
		goto e
	}
	g = 0
	s = *I(p.Add(a, v(u(l0))+72))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == g {
		b = g
		goto a
	}
	h = l1
	j = s
	w = t
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if x == 0 {
		b = g
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if E != w {
		h = k
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if y != 0 {
		h = k
		j = j + 4
		w = y
		goto d
	}
e:
	b = 1
a:
	return b
}
func Fn22224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, aj, f, y, ak, d, z, g, A, h, k, C, l, n, D, o i
	var E, q, F, G, K, L, N, al, am, O, r, s, P, t, Q, w i
	var R, S, x, an, ao, ap, c, T, aq, ar, as, U, V, W, X, Y i
	var Z, e, aa, ab, at, ac, au, ad, av, ae, af, aw, ag, ax, ay, az i
	var aA, aB, aC, aD, ah, aE, aF, aG, aH i
	var aI, aJ, aK, aL j
	ai = l4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = aj + 132
	y = 0
	ak = m.G0
	d = ak - 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if u(g) <= u(z) {
		N = y
		goto b
	}
	A = 0
	h = z
	k = -1
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = C
	l = 0
	n = d + 8
g:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if D == 0 {
		goto h
	}
	o = 0
	E = k - l
i:
	q = 1
	F = E + q
	if i(u(D)>>(uint(o)%32))&q == 0 {
		o = o + q
		E = F
		goto i
	}
	x = F
c:
	if x == -1 {
		return 137
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))) = b(ai)
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	m.T0[ao].(func(*base.Module, i, i))(m, l0, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	T = 0
	if l2 == T {
		goto j
	}
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = c + 224
	aq = *I(p.Add(a, v(u(c))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 160, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(ar+as*112)), 52, 4)))
	*I(p.Add(a, v(u(c))+252)) = U
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if W == 3 {
		goto k
	}
	X = V
l:
	if W == 4 {
		goto m
	}
	Y = X
n:
	*I(p.Add(a, v(u(c))+244)) = Y
	Z = *I(p.Add(a, v(u(l2))+4))
	if Z == 0 {
		af = V
		goto o
	}
	e = U
	aa = 0
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 132, 4)))
	ac = 0
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 136, 1))))
	ad = base.B2i32(at == ac) | au
	if ad&1 == ac {
		goto q
	}
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+14)), 0, 2))))
	ae = aa + av
	if u(ae) < u(Z) {
		e = e + 24
		aa = ae
		goto p
	}
q:
	af = ad ^ 1
o:
	aw = af & 1
	*B(p.Add(a, v(u(c))+264)) = b(aw)
r:
	ag = *I(p.Add(a, v(u(c))+220))
	if ag == 0 {
		goto s
	}
	ax = 1
	*B(p.Add(a, v(u(c))+257)) = b(ax)
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 28, 1))) = b(ay)
s:
	*I(p.Add(a, v(u(c))+240)) = T
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 36, 4)))
	m.T0[aC].(func(*base.Module, i, i))(m, l0, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ah = l0 + 48
	if l1 == 0 {
		goto t
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = aL
u:
	*I(p.Add(a, v(u(l0))+64)) = 6
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 56, 4)))
	aG = Fn22208(m, l0, aF, base.B2i32(l1 != 0))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return aG
d:
	x = -1
	goto c
b:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	am = *I(p.Add(a, v(u(f))+8))
	O = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = al & (am ^ O)
	r = y
	s = N + O
v:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+r)), 0, 1))))
	if P == 0 {
		goto w
	}
	t = 0
	Q = s
x:
	w = 1
	R = Q + w
	if i(u(P)>>(uint(t)%32))&w == 0 {
		t = t + w
		Q = R
		goto x
	}
	x = R
	goto c
y:
	N = K << 5
	goto b
f:
	K = A + 1
	L = h + 4
	if u(L) < u(g) {
		A = K
		h = L
		k = k + 32
		goto e
	}
	goto y
h:
	G = l + -8
	if G != -32 {
		l = G
		n = n + 1
		goto g
	}
	goto d
w:
	S = r + 1
	if S != 4 {
		r = S
		s = s + 8
		goto v
	}
	goto d
a:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = 0
	goto r
k:
	X = -1
	goto l
m:
	Y = 1
	goto n
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 0
	goto u
}
func Fn22286(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+60))
		d = *I(p.Add(a, v(u(l0))+68))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+59)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+48))
		g = *I(p.Add(a, v(u(l0))+56))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+28))
		k = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, v(u(l0))+16))
		o = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	q = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, u(l0)))
		s = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, r, s&2147483647)
		a = m.M
	}
	return l0
}
func Fn22564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, x, g, y, z, c, d, h, A, k, l, n, e, o, B, q i
	var b, f, r, s, t j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	x = *I(p.Add(a, v(u(l0))+20))
	g = w | x
	if g == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	c = y
	d = z
	b = base.I64_extend_i32_u(g)
b:
	f = base.I64_ctz(b)
	h = l1 + base.I32_wrap_i64(f)*24
	A = i(*H(p.Add(a, v(u(l0))+12)))
	r = j(1) << (uint(f) % 64)
	k = *I(p.Add(a, v(u(l0))+20))
	s = 0
	l = A | base.B2i32(r&base.I64_extend_i32_u(k) == s)
	n = *I(p.Add(a, v(u(l0))+24))
	if r&base.I64_extend_i32_u(n) == s {
		goto c
	}
	e = l
d:
	if (j(-2)<<(uint(f)%64)+65536)&base.I64_extend_i32_u(n|k) == 0 {
		goto e
	}
	o = e & 65523
f:
	Fn22561(m, l2, h, c, d, o&65535)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 14, 2))))
	t = (b + -1) & b
	if base.B2i32(t == 0) == 0 {
		c = c + q
		d = d + q
		b = t
		goto b
	}
a:
	return
c:
	e = l | 2
	goto d
e:
	o = e
	goto f
g:
	return
}
func Fn22571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto c
	}
	e = Fn22576(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if l1 == g {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	h = Fn22577(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if l1 != k {
		goto d
	}
a:
	m.G0 = b + 16
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
}
func Fn22965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, f, c, d, s, e, n, t, w, o, x, g, j, k, y, q i
	var z, l, A, C, D i
	_, _, _ = s, y, A
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = l1 + -1
	if u(f) < u(c) {
		goto a
	}
	d = c
b:
	s = Fn9466(m, l0, r, d)
	a = m.M
	e = l0 + d
	if u(c) < u(f) {
		goto c
	}
	n = c - d
	if 2 < u(n) {
		goto d
	}
c:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(t)
	l = e
e:
	A = 0
	C = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l+-3)), 0, 2))) = h(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-1)), 0, 1))) = b(D)
f:
	return
a:
	d = f
	goto b
d:
	w = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(w)
	o = e + 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	j = n + -1
	if u(g) < u(j) {
		goto g
	}
	k = j
h:
	y = Fn9466(m, o, x, k)
	a = m.M
	q = o + k
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(z)
	if u(g) <= u(j) {
		goto f
	}
	l = q
	goto e
g:
	k = g
	goto h
}
func Fn22986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, b, k, e, l, n, o, q, r, s, t, f, w i
	var x, y i
	var z j
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 != 0 {
		d = l1
		goto c
	}
	h = Fn9478(m, l0)
	a = m.M
	d = h
c:
	b = Fn9782(m, c+4, l0, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn22976(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 0 {
		f = e
		goto d
	}
	n = Fn22972(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = n
d:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = c + 16
	return f
b:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn23228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, u(b))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if o != l0+8 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+12)) = b
d:
	*I(p.Add(a, v(u(l0))+8)) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = q + 1
c:
	return
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn23857(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 124
	Fn20794(m, b+12)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+104)) = 0
	}
	f = *I(p.Add(a, v(u(l0))+88))
	if f == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+88)) = 0
	}
	g = *I(p.Add(a, v(u(l0))+72))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+72)) = 0
	}
	h = *I(p.Add(a, v(u(l0))+56))
	if h == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+56)) = 0
	}
	j = *I(p.Add(a, v(u(l0))+40))
	if j == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+40)) = 0
	}
	k = *I(p.Add(a, v(u(l0))+24))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+24)) = 0
	}
	l = *I(p.Add(a, v(u(l0))+8))
	if l == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	m.G0 = b + 16
	return l0
}
func Fn23901(m *base.Module) {
	var c u
	a := m.M
	var y, b, z, A, g, h, j, B, d, l, C, n, D, E, F, G i
	var o, e, H, q, f, J, r, K, s, t, w, x, L i
	_, _, _, _ = C, E, K, L
	y = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	if b == y {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn23902(m, b, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	g = *I(p.Add(a, u(b)))
	h = 0
	*I(p.Add(a, u(b))) = h
	if g == h {
		goto d
	}
	Fn9058(m, g)
	a = m.M
d:
	Fn9018(m, b, 28)
	a = m.M
	j = 0
	*I(p.Add(a, k[13])) = j
	B = *I(p.Add(a, k[14]))
	if B == j {
		goto e
	}
	d = 18362016
	l = 0
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = l + 1
	D = *I(p.Add(a, k[14]))
	if u(n) < u(D) {
		d = d + 56
		l = n
		goto f
	}
e:
	E = 17902524
	F = *I(p.Add(a, base.MemoryEA(m, 17902524, 0, 4)))
	if F == 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, 17902524, 12, 4)))
	if G == 0 {
		goto a
	}
	o = 17902536
g:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, 17902536, 0, 4)))
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(e), base.Ui32(e|-2147483648)))
	if e != H {
		goto g
	}
	q = 17902532
h:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, 17902532, 0, 4)))
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != J {
		goto h
	}
	r = 2147483647
	K = Fn9368(m, q, r)
	a = m.M
	s = *I(p.Add(a, k[15]))
	if s&r == 0 {
		goto a
	}
	t = s
i:
	w = 0
	Fn9503(m, o, w, t, w)
	a = m.M
	x = *I(p.Add(a, k[15]))
	if x&2147483647 != 0 {
		t = x
		goto i
	}
a:
	L = *I(p.Add(a, base.MemoryEA(m, 17903192, 0, 4)))
b:
	return
c:
	return
}
func Fn24291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o != l0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = b
d:
	*I(p.Add(a, u(l0))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
c:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn25116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, j, l, n, o, q, b, r, d, s, t, e, f, g, w i
	var x, y i
	_, _, _, _ = h, o, t, x
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c != 0 {
		goto c
	}
	h = Fn24114(m, l0, 10739800)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6092, 4))) = l3
	*I(p.Add(a, v(u(l0))+1748)) = l3
	y = *I(p.Add(a, v(u(l0))+v(k[10])))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 828, 4))) = l2
	return
c:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14840796, 4)))
	n = Fn9471(m, c, l)
	a = m.M
	if n != 0 {
		goto d
	}
	o = Fn24114(m, l0, 14840796)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	return
d:
	b = l0 + 3128
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if r&15 != 0 {
		goto e
	}
	d = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if s == d {
		goto f
	}
e:
	t = Fn9547(m, b, 0)
	a = m.M
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4)))
	if e == 0 {
		goto g
	}
	Fn9058(m, e)
	a = m.M
g:
	f = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(l0))+1072)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1076, 4))) = g
	Fn61439(m, f, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9550(m, b)
	a = m.M
	goto b
}
func Fn25308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, c, n, e, o, f, q, r, s, g, t, w, x, h, y i
	var l i
	var z, A j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4)))
	if k == 0 {
	} else {
		d = k
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))))
			if n != 0 {
			} else {
				z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				A = *J(p.Add(a, v(u(d))+48))
				*J(p.Add(a, u(l1))) = z | A
				e = *I(p.Add(a, u(c)))
				o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1695, 1))))
				if o != 1 {
					g = e
				} else {
					f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 356, 4)))
					if f == 0 {
						g = e
					} else {
						if f == 0 {
						} else {
							q = *I(p.Add(a, v(u(c))+240))
							r = *I(p.Add(a, v(u(c))+236))
							base.MemoryCopy(m, q, r, f)
						}
						s = *I(p.Add(a, u(c)))
						g = s
					}
				}
				t = 1
				*B(p.Add(a, v(u(c))+1690)) = b(t)
				w = i(*B(p.Add(a, v(u(c))+1689)))
				x = w | 32
				*B(p.Add(a, v(u(c))+1689)) = b(x)
				h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 356, 4)))
				if h == 0 {
				} else {
					if h == 0 {
					} else {
						y = *I(p.Add(a, v(u(c))+236))
						base.MemoryFill(m, y, i(255), h)
					}
				}
			}
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 4)))
			if l != 0 {
				d = l
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn25358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, h, j, k, l, n, o, q, r, s, t, w, x, d i
	var y, z, A, C, e i
	_, _, _ = j, w, A
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 332, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = Fn13846(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+100))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1700, 1))) = b(n)
	Fn23918(m, l0, l1+100)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 644, 4)))
	Fn15025(m, l0+776, 2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 644, 4))) = e
	*I(p.Add(a, v(u(l1))+100)) = e
	return
a:
	return
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 8))) = 0
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1700, 1))) = b(s)
	t = *I(p.Add(a, v(u(c))+4))
	w = Fn14819(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 260, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, d, 45)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1716, 4))) = 11
	goto b
}
func Fn25392(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, x, j, e, k, l, n, o, d, q, y, z, A, B, C i
	var f, b, g, r, D, s, t, w, E i
	_, _ = x, D
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	x = base.B2i32(c < 0)
	if c < 0 {
		j = h
	} else {
		j = c
	}
	if j == 0 {
		w = c
	} else {
		e = l0 + 8
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if c < 0 {
			l = k
		} else {
			l = e
		}
		n = h
		o = c
		d = l
		q = k
		for {
			y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
			if -1 < y {
				f = n
				b = o
				g = q
			} else {
				z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				Fn9058(m, z)
				a = m.M
				A = *I(p.Add(a, v(u(l0))+12))
				B = *I(p.Add(a, v(u(l0))+8))
				C = *I(p.Add(a, v(u(l0))+4))
				f = A
				b = C
				g = B
			}
			r = d + 16
			D = base.B2i32(b < 0)
			if b < 0 {
				s = g
			} else {
				s = e
			}
			if b < 0 {
				t = f
			} else {
				t = b
			}
			if r != s+t<<4 {
				n = f
				o = b
				d = r
				q = g
				continue
			}
			break
			break
		}
		w = b
	}
	if w < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		E = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, E)
		a = m.M
		return l0
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return l0
}
func Fn25461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o != l0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = b
d:
	*I(p.Add(a, u(l0))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
c:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn25554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, j, o, w, e, q, r, k, s, x, y, c, z, g, A i
	var h, C, l, n, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
	} else {
		f = l0 + 8
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = j
		o = d + 4
		if j == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = f
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if w != o {
		} else {
			*I(p.Add(a, v(u(l0))+16)) = f
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
		r = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(base.B2i32(q != r))
		if q == r {
		} else {
			k = *I(p.Add(a, u(d)))
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 268, 4))) = k
			*I(p.Add(a, v(u(e))+264)) = k
			*I(p.Add(a, v(u(e))+132)) = k
			s = 0
			*I(p.Add(a, u(d))) = s
			x = *I(p.Add(a, v(u(e))+128))
			*I(p.Add(a, v(u(e))+128)) = x + -1
			y = *I(p.Add(a, v(u(l0))+68))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
			if c == s {
			} else {
				z = *I(p.Add(a, v(u(l0))+8))
				if z == c {
				} else {
					g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
					A = *I(p.Add(a, v(u(l0))+12))
					h = c + 4
					if A != h {
					} else {
						*I(p.Add(a, v(u(l0))+12)) = g
					}
					C = *I(p.Add(a, v(u(l0))+16))
					if C != h {
					} else {
						*I(p.Add(a, v(u(l0))+16)) = g
					}
					l = l0 + 8
					n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = n
					if n == 0 {
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = g
					}
					t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = h
					*I(p.Add(a, v(u(c))+4)) = t
					*I(p.Add(a, u(l))) = c
					*I(p.Add(a, v(u(c))+8)) = l
				}
			}
		}
	}
	return d
}
func Fn25590(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, e, A, C, f, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 0
	g = *I(p.Add(a, v(u(l0))+28))
	b = g + 1
	*I(p.Add(a, v(u(l0))+44)) = b
	*I(p.Add(a, v(u(l0))+28)) = b
	*I(p.Add(a, v(u(l0))+40)) = b
	d = 1038
	h = *I(p.Add(a, v(u(l0))+24))
	if u(h) <= u(b) {
		c = d
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+16))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+k)), 0, 1))))
	switch l + -2 {
	case 0:
		goto c
	default:
		c = d
	case 2, 6, 7:
		goto d
	case 4:
		goto e
	}
a:
	return c
e:
	A = Fn25589(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 1033 {
		goto f
	}
	f = 1038
g:
	c = f
	goto a
c:
	y = Fn25588(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 1033 {
		goto h
	}
	e = 1038
i:
	return e
d:
	n = Fn25586(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 1033 {
		c = d
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = *I(p.Add(a, v(u(l0))+44))
	t = *I(p.Add(a, v(u(l0))+48))
	w = Fn52155(m, r, s, t)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*I(p.Add(a, v(u(l0))+44)) = w
		return 1034
	}
b:
	return 0
h:
	e = 1034
	goto i
f:
	f = 1034
	goto g
}
func Fn25615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	return
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	return
}
func Fn25699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, k, w, c, f, l, x, y, n, z, o, g, A, C, D i
	var E, q, r i
	var s, F, t j
	if l1 == l3 {
		r = l2
		goto a
	}
	d = l1
	e = l2
c:
	k = Fn9798(m, 184)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k != 0 {
		goto d
	}
	return 0
a:
	return r
e:
	r = c
	goto a
d:
	s = 0
	c = Fn12990(m, k)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = s
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = e
	x = 8
	*B(p.Add(a, v(u(c))+98)) = b(x)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(l)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(y)
	F = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = F * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(t)
g:
	*I(p.Add(a, v(u(c))+80)) = n
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(o)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	g = 1
	*I(p.Add(a, v(u(c))+80)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = g
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = l0
	*I(p.Add(a, v(u(c))+164)) = o
	*I(p.Add(a, u(c))) = 9759024
	*H(p.Add(a, v(u(c))+103)) = h(g)
	Fn10366(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+d<<2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4)))
	if q != l3 {
		d = q
		e = c
		goto c
	}
	goto e
b:
	return 0
f:
	n = -1
	goto g
}
func Fn25747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	return
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	return
}
func Fn25931(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.M
	var d, e, a, f, g, c, h, k, l, n i
	var o, q j
	d = 0
	e = m.G0
	a = e - 64
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l2
	*J(p.Add(b, v(u(a))+24)) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = a + 43
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+52)) = 14895
	*I(p.Add(b, v(u(a))+48)) = d
	*I(p.Add(b, v(u(a))+44)) = 14896
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 308, 4)))
	o = *J(p.Add(b, v(u(a))+44))
	*J(p.Add(b, v(u(a))+8)) = o
	q = *J(p.Add(b, v(u(a))+52))
	*J(p.Add(b, v(u(a))+16)) = q
	c = m.T0[g].(func(*base.Module, i, i, i, i, i) i)(m, l0, a+16, a+60, a+8, a+24)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 224, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 64
		return c
	}
a:
	return 0
}
func Fn25957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, d, r, s, t, w, x i
	var c i
	var y, z j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 2 {
		c = l0
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 672, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 19 {
		c = l0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = b + 4
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = 14814388
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	Fn25961(m, l0, y, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+4))
	if s != 14814388 {
		goto c
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Fn25961(m, l0, z, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = Fn25244(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn25974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, e, f, s, t, c, w, g, d, h, k, x, l, n i
	var o, y i
	var z, A j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(q) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 4
	if u(r-e) < u(f) {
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
	s = Fn52150(m, b, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	k = c + d
	x = *I(p.Add(a, v(u(l0))+4))
	l = x + d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = z
	n = 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 8))) = A
	o = h + 1
	y = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(y) {
		d = d + 16
		h = o
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn26096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, f, l, w, n, x, c, y, d, o, g, q, r, z, A, s i
	var C, D, E, k i
	var e j
	t = m.G0
	f = t - 16
	m.G0 = f
	l = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = Fn9693(m, 296, w, 9685386)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n == 0 {
		k = l
		goto b
	}
	c = Fn10571(m, n, l1, l2)
	a = m.M
	y = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(y)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	o = 1
	*I(p.Add(a, v(u(c))+80)) = o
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
	*B(p.Add(a, v(u(c))+216)) = b(o)
	q = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = q + 4
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = r
	*I(p.Add(a, v(u(c))+136)) = r
	*I(p.Add(a, u(c))) = 9757524
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c
	z = Fn12002(m, c, l0, f+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		k = l
		goto b
	}
	s = *I(p.Add(a, v(u(f))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	if D == 3 {
		goto c
	}
	Fn24138(m, l0, l3, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = s
	k = 0
b:
	m.G0 = f + 16
	return k
a:
	return 0
}
func Fn26292(m *base.Module, l0 int32, l1 int32, l2 int64) float64 {
	a := m.M
	var t, h, c, w, x, l i
	var b, y, z, n, o, k j
	var e, q, r, g, s d
	var A f
	if l1 != 0 {
		goto c
	}
	s = d(1)
d:
	return s
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	h = l1 * 176
	b = l2
	e = d(1)
e:
	c = t + h
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c+-176)), 0, 8)))
	A = *F(p.Add(a, base.MemoryEA(m, v(u(c+-160)), 0, 4)))
	r = base.F64_mul(q, base.F64_promote_f32(A))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+-136)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8)))
	if y&b == 0 {
		goto f
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c+-128)), 0, 8)))
	n = z | b
	if base.F64_gt(q, d(2.220446049250313e-16)) != 0 {
		o = n
		goto a
	}
	k = n
	g = e
b:
	l = h + -176
	if l != 0 {
		h = l
		b = k
		e = g
		goto e
	}
	s = g
	goto d
a:
	k = o
	g = base.F64_mul(e, r)
	goto b
f:
	if base.F64_lt(r, d(1)) == 0 {
		k = b
		g = e
		goto b
	}
	o = b
	goto a
}
func Fn26401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, f, j, k, l, g, n, o, d, q, r, s, t, b, w i
	var c, x, y, z, A, C, D i
	_, _ = k, w
	e = 17820852
	h = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if h&15 != 0 {
		goto c
	}
	f = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if j == f {
		goto d
	}
c:
	k = Fn9547(m, e, 0)
	a = m.M
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	g = Fn26397(m, l0, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l2))+4))
	if o == 0 {
		goto e
	}
	b = l2 + 16
b:
	w = Fn9550(m, 17820852)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if x&32895 != 32773 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = Fn26387(m, l1, c, g, y)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return z
	}
a:
	return 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if q&1 != 0 {
		r = *I(p.Add(a, base.MemoryEA(m, 0, 17709732, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
		b = r + s
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	b = t
	goto b
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[C].(func(*base.Module, i, i, i, i))(m, l1, c, g, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
}
func Fn26561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, j, k, l, f, n, c, o, d, q, g, r i
	_ = j
	h = m.G0
	b = h - 128
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = e + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	j = Fn9423(m, b+16, 100, 493356, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = b + 16
	n = Fn9478(m, f)
	a = m.M
	c = Fn52155(m, l, f, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if d != 0 {
		goto c
	}
	g = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4))) = g
	*I(p.Add(a, v(u(l1))+68)) = d
	r = Fn9478(m, c)
	a = m.M
	*I(p.Add(a, v(u(l1))+60)) = r
	*I(p.Add(a, v(u(l1))+56)) = c
b:
	m.G0 = b + 128
	return base.B2i32(c == 0)
a:
	return 0
c:
	q = Fn9478(m, d)
	a = m.M
	g = q
	goto d
}
func Fn26895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, b, f, g, c, h, o, q, r, s, j, k, l, t, w i
	var x, d i
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14839120, 4)))
	if f == e {
		goto a
	}
	g = f
	c = 14839120
d:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, h, g, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto e
	}
	d = c
c:
	m.G0 = b + 16
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+8)) = 15115
	l = 8
	t = Fn26360(m, l0, b+l, 4, l, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		d = e
		goto c
	}
	x = *I(p.Add(a, v(u(b))+4))
	d = x
	goto c
e:
	j = c + 24
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if k != 0 {
		g = k
		c = j
		goto d
	}
	goto a
b:
	return 0
}
func Fn27002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, k, l, c, n, o, q, r, s, t, w, x i
	var d i
	var y, z, A j
	e = m.G0
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto a
	}
	y = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	b = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = g
b:
	c = l0 + 12
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if n < 0 {
		goto c
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	d = 20
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = o
	return l0
a:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	Fn16351(m, l0, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
d:
	return 0
c:
	q = *I(p.Add(a, v(u(l1))+12))
	r = *I(p.Add(a, v(u(l1))+16))
	Fn16351(m, c, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return l0
	}
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	Fn9058(m, x)
	a = m.M
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto d
}
func Fn27016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, C i
	_, _ = n, x
	c = l0 + 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1072, 4)))
	if e == 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	g = Fn9471(m, d, e)
	a = m.M
	if g != 0 {
		goto b
	}
	if f&1 == 0 {
		goto c
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 480, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1736, 4)))
	Fn26823(m, b, c, d, h, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28764(m, c, 1409169, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 484, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1736, 4)))
	Fn26823(m, b, c, q, r, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn28764(m, c, 1409934, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l1))+12))
	Fn43759(m, z, A)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
a:
	return
}
func Fn27115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var e, a, d, f, g, h, k, l, n, o, q, r, s, t, c i
	var w j
	e = m.G0
	a = e - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 0
	d = 1
	f = Fn27078(m, l0, l1, l2, l6, 10, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = d
		goto b
	}
	h = Fn27078(m, l0, l4, l5, l6, 10, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		c = d
		goto b
	}
	l = Fn26996(m, l0, l3, l6, 10, a+8, l7)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	o = Fn27116(m, l0, l1, l2, l3, l6, l4, l5, a+8)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = d
		goto b
	}
	r = *I(p.Add(b, v(u(a))+12))
	if r == 0 {
		goto c
	}
	w = j(*U(p.Add(b, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	s = Fn15020(m, l0+776, a+8, w)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto b
	}
c:
	c = 0
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn27221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, e, l, n, d, o, q, f, r, g, s, t i
	_, _ = n, t
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l1
	c = l1 + 3128
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j&15 != 0 {
		goto a
	}
	e = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if l == e {
		goto b
	}
a:
	n = Fn9547(m, c, 0)
	a = m.M
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6296, 4)))
	*I(p.Add(a, v(u(l0))+8)) = d
	if d == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = o
d:
	*I(p.Add(a, v(u(l1))+v(k[16]))) = l0
	*I(p.Add(a, v(u(l0))+12)) = f
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4))), u(r))
	g = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 760, 4)))
	*I(p.Add(a, v(u(g))+760)) = s & -7
	t = Fn9550(m, c)
	a = m.M
	return l0
c:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	f = q
	goto d
}
func Fn27337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, k, l, n, o, q, r, s, t, w, f i
	var x j
	_, _ = n, x
	g = m.G0
	b = g - 400
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(c))+188))
	base.MemoryCopy(m, b, h, d)
b:
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	Fn23900(m, l0, b, d, b, b+k+1, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn23836(m, l0+6388, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l5 == 0 {
		goto c
	}
	x = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(17902208), 8))), base.Ui64(j(1))))
c:
	if l4 == 0 {
		f = e
		goto d
	}
	Fn43759(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	t = Fn26993(m, l0, 1, r, s, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = base.B2i32(t != 0)
d:
	m.G0 = b + 400
	return f
a:
	return 0
}
func Fn27388(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, c, q, r, f, g, s, d, t, w, x, y i
	var e, z, A, B, C, h, D, E, F, G, H, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		e = b
		goto b
	}
	c = b
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	f = 2
	g = *I(p.Add(a, v(u(c))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(f)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+g&255<<(uint(f)%32))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 1 {
		c = d
		goto c
	}
	e = d
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 2 < u(B+-2) {
		j = 0
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+16))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 140, 4)))
	j = base.B2i32(H == 0)
d:
	return j
a:
	return 0
}
func Fn27714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, l, n i
	var c, d, b, e j
	_ = f
	if 2 < u(l2+-2) {
		b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
		e = b & 524544
		if e == 0 {
			*J(p.Add(a, v(u(l1))+1440)) = b | 524288
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 4))) = 0
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 4)))
			*I(p.Add(a, v(u(l1))+v(k[17]))) = n & -3
		} else {
			if e != 524544 {
			} else {
				*J(p.Add(a, v(u(l1))+1440)) = b & -1572865
				g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 4))) = 0
				h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 4)))
				*I(p.Add(a, v(u(l1))+v(k[17]))) = h | 2
			}
		}
	} else {
		f = 0
		c = *J(p.Add(a, base.MemoryEA(m, 0, 17709832, 8)))
		d = 524288
		*J(p.Add(a, k[18])) = c<<11&d | c&-524289 ^ d
	}
	return 0
}
func Fn28579(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, d, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, D, c, E, b, e, F, f, G i
	_, _, _ = o, w, B
	g = m.G0
	Fn28580(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	if d == j {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, k[19]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	z = *I(p.Add(a, k[19]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn9018(m, c, E-c)
	a = m.M
c:
	b = l0 + 16
	e = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn15369(m, b, F)
	a = m.M
	f = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = e
	if f == e {
		goto d
	}
	G = *I(p.Add(a, v(u(b))+4))
	Fn9018(m, f, G<<2)
	a = m.M
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn28654(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, t, e, h, j, k, f, l, n, o, q, w, r, s, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4)))
	if g&67108896 == 0 {
		goto a
	}
	t = 1
	*B(p.Add(a, v(u(c))+78)) = b(t)
	e = g & 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 844, 4)))
	if h == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	if j != 0 {
		f = j
		goto c
	}
b:
	if e != 0 {
		goto d
	}
	k = 3
e:
	f = k
c:
	if e != 0 {
		goto f
	}
	l = 3
g:
	n = *I(p.Add(a, v(u(c))+604))
	if n != 0 {
		d = n
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 896, 4)))
	if o != 0 {
		r = o
		goto i
	}
	q = Fn28607(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+896)) = q
	r = q
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	*I(p.Add(a, v(u(c))+604)) = s
	d = s
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = l
	if e == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = f
a:
	return 3
d:
	k = 6
	goto e
f:
	l = 2
	goto g
j:
	return 0
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = f
	goto a
}
func Fn28686(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, j, l, n, c, o, q, r, s, t, w, x, d i
	_, _ = g, j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if e != 0 {
		*I(p.Add(a, v(u(l0))+80)) = 2014
		f = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
		g = Fn9465(m, l0+85, f)
		a = m.M
		j = 0
		l = i(*H(p.Add(a, k[20])))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(l)
		n = *I(p.Add(a, k[21]))
		*I(p.Add(a, v(u(l0))+597)) = n
		return 1
	}
	c = 0
	*B(p.Add(a, v(u(l0))+85)) = b(c)
	*I(p.Add(a, v(u(l0))+80)) = c
	*J(p.Add(a, v(u(l0))+656)) = -1
	o = *I(p.Add(a, base.MemoryEA(m, 0, 1081420, 4)))
	*I(p.Add(a, v(u(l0))+597)) = o
	q = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081424, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(q)
	r = i(*B(p.Add(a, v(u(l0))+708)))
	if r&8 == c {
		d = -1
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
a:
	return d
b:
	return 0
}
func Fn28855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, q, l, g, n, h, j, r, d, c, o, k, s, t i
	var w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l0 + 12
	if e == f {
		c = e
		goto a
	}
	b = e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if q == l1 {
		c = b
		goto a
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto e
	}
	g = l
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if n != 0 {
		g = n
		goto f
	}
	d = g
g:
	if d != f {
		b = d
		goto d
	}
	c = d
a:
	if c == f {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = l0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = l2
	if o != 0 {
		k = o
		goto b
	}
c:
	return
e:
	h = b
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != r {
		h = j
		goto i
	}
	d = j
	goto g
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	goto c
h:
	if l2 == 0 {
		goto c
	}
	k = l2
	goto b
j:
	return
}
func Fn29074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, e, j, k, d, l, f, n, g, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	h = *I(p.Add(a, u(l1)))
	e = Fn52206(m, c+1, 16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		*I(p.Add(a, u(l0))) = 0
		return 1
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, e, h, c)
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 1))) = b(k)
	*I(p.Add(a, u(l0))) = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	l = *I(p.Add(a, u(l2)))
	f = Fn52206(m, d+1, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l, d)
d:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+d)), 0, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+8)) = f
	return g
a:
	return 0
c:
	*I(p.Add(a, v(u(l0))+8)) = 0
	o = *I(p.Add(a, u(l0)))
	Fn9058(m, o)
	a = m.M
	return 1
}
func Fn29561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn29562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn29810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, e, d, f, g, h, k, n, o, q i
	var r, s j
	_ = o
	l = m.G0
	c = l - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = l1
	d = l3
	for {
		if e == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		f = 8
		r = *J(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8))) = r
		g = 16
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = s
		*I(p.Add(a, u(d))) = 10841320
		h = 24
		k = d + h
		*I(p.Add(a, v(u(c))+28)) = k
		e = e + h
		d = k
		continue
		break
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	o = Fn29811(m, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = c + 32
	return d
}
func Fn29946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, b, q, r, g, s, t, h, w, j, c, x, k, y, l i
	var z, A, n, C, e i
	var E, F, G, H d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if r != 0 {
		g = f
	} else {
		g = 8
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(q+g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if t != 0 {
		h = 0
	} else {
		h = 8
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(s+h)), 0, 8)))
	*D(p.Add(a, u(b))) = F
	w = m.G0
	j = 16
	c = w - j
	m.G0 = c
	x = Fn29441(m, b+8, b, c+15)
	a = m.M
	m.G0 = c + j
	k = i(*B(p.Add(a, v(u(l0))+4)))
	if x != 0 {
		if k&1 == 0 {
			e = f
		} else {
			C = i(*B(p.Add(a, v(u(l1))+4)))
			e = C ^ 1
		}
	} else {
		y = *I(p.Add(a, u(l0)))
		if k&1 != 0 {
			l = 0
		} else {
			l = 8
		}
		G = *D(p.Add(a, base.MemoryEA(m, v(u(y+l)), 0, 8)))
		z = *I(p.Add(a, u(l1)))
		A = i(*B(p.Add(a, v(u(l1))+4)))
		if A != 0 {
			n = 0
		} else {
			n = 8
		}
		H = *D(p.Add(a, base.MemoryEA(m, v(u(z+n)), 0, 8)))
		e = base.F64_lt(G, H)
	}
	m.G0 = b + 16
	return e & 1
}
func Fn29949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, c, e, y, f, z, U, g, V, W, A, X, Y, C, Z, E i
	var aa, F, ab, ac, G, ad, o, q, r, s, t, h, w, ae, H, af i
	var K, n, L, k, N, ag, l, ah, ai, O, aj, ak, P, al, Q, am i
	var R, an, ao, S, ap, x, aq, ar i
	var as, at, au, av, aw, ax, ay, az d
	var aA j
	T = m.G0
	c = T - 16
	m.G0 = c
	if l3 < 2 {
		goto a
	}
	e = l1 + -8
	y = i(u(l3+-2) >> 1)
	f = l0 + y<<3
	z = 0
	U = m.G0
	g = U - 16
	m.G0 = g
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if W != 0 {
		goto d
	}
	A = 8
e:
	as = *D(p.Add(a, base.MemoryEA(m, v(u(V+A)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = as
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if Y != 0 {
		goto f
	}
	C = 8
g:
	at = *D(p.Add(a, base.MemoryEA(m, v(u(X+C)), 0, 8)))
	*D(p.Add(a, u(g))) = at
	Z = Fn29370(m, g+8, g)
	a = m.M
	E = i(*B(p.Add(a, v(u(e))+4)))
	if Z != 0 {
		goto h
	}
	aa = *I(p.Add(a, u(e)))
	if E&1 != 0 {
		goto i
	}
	F = 8
j:
	au = *D(p.Add(a, base.MemoryEA(m, v(u(aa+F)), 0, 8)))
	ab = *I(p.Add(a, u(f)))
	ac = i(*B(p.Add(a, v(u(f))+4)))
	if ac != 0 {
		goto k
	}
	G = 8
l:
	av = *D(p.Add(a, base.MemoryEA(m, v(u(ab+G)), 0, 8)))
	o = base.F64_lt(au, av)
b:
	m.G0 = g + 16
	if o&1 == 0 {
		goto a
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aA
	r = e
	t = y
	w = f
	q = r
	s = t
	h = w
m:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = ae
	H = 4
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+H)), 0, 1))) = b(af)
	if s == 0 {
		goto n
	}
	K = 8
	n = c + K
	L = i(u(s+-1) >> 1)
	k = l0 + L<<3
	N = 0
	ag = m.G0
	l = ag - 16
	m.G0 = l
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	if ai != 0 {
		goto o
	}
	O = K
p:
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(ah+O)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = aw
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	if ak != 0 {
		goto q
	}
	P = 8
r:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(aj+P)), 0, 8)))
	*D(p.Add(a, u(l))) = ax
	al = Fn29370(m, l+8, l)
	a = m.M
	Q = i(*B(p.Add(a, v(u(n))+4)))
	if al != 0 {
		goto s
	}
	am = *I(p.Add(a, u(n)))
	if Q&1 != 0 {
		goto t
	}
	R = 8
u:
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(am+R)), 0, 8)))
	an = *I(p.Add(a, u(k)))
	ao = i(*B(p.Add(a, v(u(k))+4)))
	if ao != 0 {
		goto v
	}
	S = 8
w:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(an+S)), 0, 8)))
	x = base.F64_lt(ay, az)
c:
	m.G0 = l + 16
	if x&1 != 0 {
		r = h
		t = L
		w = k
		q = r
		s = t
		h = w
		goto m
	}
n:
	aq = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, u(h))) = aq
	ar = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 1))) = b(ar)
a:
	m.G0 = c + 16
	return
d:
	A = z
	goto e
f:
	C = 0
	goto g
h:
	if E&1 == 0 {
		o = z
		goto b
	}
	ad = i(*B(p.Add(a, v(u(f))+4)))
	o = ad ^ 1
	goto b
i:
	F = 0
	goto j
k:
	G = 0
	goto l
o:
	O = N
	goto p
q:
	P = 0
	goto r
s:
	if Q&1 == 0 {
		x = N
		goto c
	}
	ap = i(*B(p.Add(a, v(u(k))+4)))
	x = ap ^ 1
	goto c
t:
	R = 0
	goto u
v:
	S = 0
	goto w
}
func Fn30042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn30043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn30281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = l
	c = 128
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+120)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn30282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+120)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn30389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, e, d, f, g, h, k, n, o, q i
	var r, s j
	_ = o
	l = m.G0
	c = l - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = l1
	d = l3
	for {
		if e == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		f = 8
		r = *J(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8))) = r
		g = 16
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = s
		*I(p.Add(a, u(d))) = 10841392
		h = 24
		k = d + h
		*I(p.Add(a, v(u(c))+28)) = k
		e = e + h
		d = k
		continue
		break
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	o = Fn30390(m, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = c + 32
	return d
}
func Fn30451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var h, k, a, d, e, l, n, o, q, r, s, t, w, f, g i
	var x j
	_, _ = o, s
	h = 0
	k = m.G0
	a = k - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*B(p.Add(c, v(u(a))+20)) = b(h)
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	d = l1
	e = l3
b:
	if d == l2 {
		goto c
	}
	Fn30452(m, l0, e, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	w = *I(p.Add(c, v(u(a))+28))
	f = 44
	g = w + f
	*I(p.Add(c, v(u(a))+28)) = g
	d = d + f
	e = g
	goto b
c:
	r = 1
	*B(p.Add(c, v(u(a))+20)) = b(r)
	s = Fn30453(m, a+8)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return e
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn30453(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn30470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, e, d, f, g, h, k, n, o, q i
	var r, s j
	_ = o
	l = m.G0
	c = l - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = l1
	d = l3
	for {
		if e == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		f = 8
		r = *J(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8))) = r
		g = 16
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = s
		*I(p.Add(a, u(d))) = 10841320
		h = 24
		k = d + h
		*I(p.Add(a, v(u(c))+28)) = k
		e = e + h
		d = k
		continue
		break
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	o = Fn30471(m, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = c + 32
	return d
}
func Fn30483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var h, k, a, d, e, l, n, o, q, r, s, t, w, f, g i
	var x j
	_, _ = o, s
	h = 0
	k = m.G0
	a = k - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*B(p.Add(c, v(u(a))+20)) = b(h)
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	d = l1
	e = l3
b:
	if d == l2 {
		goto c
	}
	Fn30484(m, l0, e, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	w = *I(p.Add(c, v(u(a))+28))
	f = 24
	g = w + f
	*I(p.Add(c, v(u(a))+28)) = g
	d = d + f
	e = g
	goto b
c:
	r = 1
	*B(p.Add(c, v(u(a))+20)) = b(r)
	s = Fn30485(m, a+8)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return e
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn30485(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn30504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var h, k, a, d, e, l, n, o, q, r, s, t, w, f, g i
	var x j
	_, _ = o, s
	h = 0
	k = m.G0
	a = k - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*B(p.Add(c, v(u(a))+20)) = b(h)
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	d = l1
	e = l3
b:
	if d == l2 {
		goto c
	}
	Fn30505(m, l0, e, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	w = *I(p.Add(c, v(u(a))+28))
	f = 44
	g = w + f
	*I(p.Add(c, v(u(a))+28)) = g
	d = d + f
	e = g
	goto b
c:
	r = 1
	*B(p.Add(c, v(u(a))+20)) = b(r)
	s = Fn30506(m, a+8)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return e
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn30506(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn30523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, e, d, f, g, h, k, n, o, q i
	var r, s j
	_ = o
	l = m.G0
	c = l - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = l1
	d = l3
	for {
		if e == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		f = 8
		r = *J(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8))) = r
		g = 16
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = s
		*I(p.Add(a, u(d))) = 10841392
		h = 24
		k = d + h
		*I(p.Add(a, v(u(c))+28)) = k
		e = e + h
		d = k
		continue
		break
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	o = Fn30524(m, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = c + 32
	return d
}
func Fn30536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var h, k, a, d, e, l, n, o, q, r, s, t, w, f, g i
	var x j
	_, _ = o, s
	h = 0
	k = m.G0
	a = k - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*B(p.Add(c, v(u(a))+20)) = b(h)
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	d = l1
	e = l3
b:
	if d == l2 {
		goto c
	}
	Fn30537(m, l0, e, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	w = *I(p.Add(c, v(u(a))+28))
	f = 24
	g = w + f
	*I(p.Add(c, v(u(a))+28)) = g
	d = d + f
	e = g
	goto b
c:
	r = 1
	*B(p.Add(c, v(u(a))+20)) = b(r)
	s = Fn30538(m, a+8)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return e
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn30538(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn30737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn30738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn30924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	*J(p.Add(a, v(u(l1))+64)) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = l
	c = 144
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn30925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = g
	c = 72
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn31039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn31040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn31086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, d, k, t, f, g, w, x, e, y, c, z, A, C, l i
	var D, n, E, F, G, o, H, h, j, J, q i
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	k = d + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = l3 + 4
	g = Fn31453(m, l3, k, t, f)
	a = m.M
	if g == f {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if x <= w {
		e = g
		goto c
	}
b:
	e = f
c:
	if e == l3+4 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	c = y
d:
	if c == e+24 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(l)>>2)&1073741820)), 0, 4)))
	n = D + l&15*248
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if E == 3 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if F != 3 {
		goto f
	}
e:
	G = 1
	*B(p.Add(a, u(l0))) = b(G)
f:
	o = *I(p.Add(a, v(u(c))+4))
	if o == 0 {
		goto g
	}
	H = Fn31424(m, o)
	a = m.M
	q = H
h:
	c = q
	goto d
a:
	m.G0 = d + 16
	return
g:
	h = c
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != J {
		h = j
		goto i
	}
	q = j
	goto h
}
func Fn31196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = g
	c = 72
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+176)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn31402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, g, d, e, h, o, k, l, q, f, r, s, t i
	var w, x j
	_, _ = r, s
	n = m.G0
	c = n - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	g = l3
	d = l1
	for {
		if d == l2 {
			break
		}
		e = Fn31398(m, g, d)
		a = m.M
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 10842776
		w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = w
		h = 32
		x = *J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 8))) = x
		*I(p.Add(a, v(u(e))+16)) = 10841320
		o = *I(p.Add(a, v(u(c))+28))
		k = 40
		l = o + k
		*I(p.Add(a, v(u(c))+28)) = l
		g = l
		d = d + k
		continue
		break
	}
	q = 1
	*B(p.Add(a, v(u(c))+20)) = b(q)
	f = l1
	for {
		if f == l2 {
			break
		}
		r = Fn31349(m, f)
		a = m.M
		f = f + 40
		continue
		break
	}
	s = Fn31405(m, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	m.G0 = c + 32
	return
}
func Fn31631(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, e, t, h, w, k, l, f, b, x, y, z, A, B, C, D i
	var d, E, n, o, g, c, F, G, H, K, L, N i
	var q, r, O j
	_, _ = H, L
	s = m.G0
	e = s - 32
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	w = base.I32_div_s(t-h, i(24))
	if u(w) < u(l1) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = l1 * 24
	f = l
	b = k
d:
	if f != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = k + l
f:
	m.G0 = e + 32
	return
c:
	x = *I(p.Add(a, u(l0)))
	y = base.I32_div_s(h-x, i(24))
	z = Fn30746(m, l0, y+l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(B-C, i(24))
	d = Fn31633(m, e+12, z, D, l0+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	o = l1 * 24
	g = o
	c = n
g:
	if g == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = r
	*J(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, u(c))) = 10841320
	g = g + -24
	c = c + 24
	goto g
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	q = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	*J(p.Add(a, v(u(b))+8)) = q
	*I(p.Add(a, u(b))) = 10841320
	f = f + -24
	b = b + 24
	goto d
i:
	L = Fn31636(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
j:
	G = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	H = Fn31636(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
k:
	Fn31635(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	goto i
h:
	*I(p.Add(a, v(u(d))+8)) = n + o
	goto k
}
func Fn31770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	*J(p.Add(a, v(u(l1))+64)) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = h
	c = 128
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn31771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = g
	c = 72
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn31898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, e, r, h, s, k, l, t, f, b, w, x, y, z, A, B i
	var C, d, D, n, o, E, g, c, F, G, H, K, L, N i
	var O j
	_, _ = H, L
	q = m.G0
	e = q - 32
	m.G0 = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	s = base.I32_div_s(r-h, i(24))
	if u(s) < u(l1) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = l1 * 24
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	f = l
	b = k
d:
	if f != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = k + l
f:
	m.G0 = e + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = base.I32_div_s(h-w, i(24))
	y = Fn31900(m, l0, x+l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, u(l0)))
	C = base.I32_div_s(A-B, i(24))
	d = Fn31901(m, e+12, y, C, l0+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	o = l1 * 24
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	g = o
	c = n
g:
	if g == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 10843264
	*I(p.Add(a, u(c))) = 10843180
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = 0
	g = g + -24
	c = c + 24
	goto g
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10843264
	*I(p.Add(a, u(b))) = 10843180
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
	f = f + -24
	b = b + 24
	goto d
i:
	L = Fn31904(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
j:
	G = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	H = Fn31904(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
k:
	Fn31903(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	goto i
h:
	*I(p.Add(a, v(u(d))+8)) = n + o
	goto k
}
func Fn31905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var k, a, e, d, f, l, g, h, n, o, q, r, s, t, w i
	var x j
	_, _ = r, t
	k = m.G0
	a = k - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	e = l3
	d = l1
b:
	if d != l2 {
		f = Fn31909(m, e, d)
		c = m.M
		*I(p.Add(c, base.MemoryEA(m, v(u(f)), 20, 4))) = 10843264
		*I(p.Add(c, u(f))) = 10843180
		l = *I(p.Add(c, v(u(a))+28))
		g = 24
		h = l + g
		*I(p.Add(c, v(u(a))+28)) = h
		e = h
		d = d + g
		goto b
	}
	n = 1
	*B(p.Add(c, v(u(a))+20)) = b(n)
	Fn31908(m, l0, l1, l2)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn30485(m, a+8)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 32
	return
c:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn30485(m, a+8)
	c = m.M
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
}
func Fn32338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var h, k, a, d, e, l, n, o, q, r, s, t, w, f, g i
	var x j
	_, _ = o, s
	h = 0
	k = m.G0
	a = k - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*B(p.Add(c, v(u(a))+20)) = b(h)
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	d = l1
	e = l3
b:
	if d == l2 {
		goto c
	}
	Fn32339(m, l0, e, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	w = *I(p.Add(c, v(u(a))+28))
	f = 20
	g = w + f
	*I(p.Add(c, v(u(a))+28)) = g
	d = d + f
	e = g
	goto b
c:
	r = 1
	*B(p.Add(c, v(u(a))+20)) = b(r)
	s = Fn32340(m, a+8)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return e
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn32340(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn32368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn32369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn32396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn32397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn32776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn32777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn32974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	*J(p.Add(a, v(u(l1))+64)) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = l
	c = 144
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn32975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = g
	c = 72
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn33072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn33073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn33118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, d, k, t, f, g, w, x, e, y, c, z, A, C, l i
	var D, n, E, F, G, o, H, h, j, J, q i
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	k = d + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = l3 + 4
	g = Fn31453(m, l3, k, t, f)
	a = m.M
	if g == f {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if x <= w {
		e = g
		goto c
	}
b:
	e = f
c:
	if e == l3+4 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	c = y
d:
	if c == e+24 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(l)>>2)&1073741820)), 0, 4)))
	n = D + l&15*248
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if E == 3 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if F != 3 {
		goto f
	}
e:
	G = 1
	*B(p.Add(a, u(l0))) = b(G)
f:
	o = *I(p.Add(a, v(u(c))+4))
	if o == 0 {
		goto g
	}
	H = Fn31424(m, o)
	a = m.M
	q = H
h:
	c = q
	goto d
a:
	m.G0 = d + 16
	return
g:
	h = c
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != J {
		h = j
		goto i
	}
	q = j
	goto h
}
func Fn33223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = g
	c = 72
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+176)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn33385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, g, d, e, h, o, k, l, q, f, r, s, t i
	var w, x j
	_, _ = r, s
	n = m.G0
	c = n - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	g = l3
	d = l1
	for {
		if d == l2 {
			break
		}
		e = Fn31398(m, g, d)
		a = m.M
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 10842776
		w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = w
		h = 32
		x = *J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 8))) = x
		*I(p.Add(a, v(u(e))+16)) = 10841392
		o = *I(p.Add(a, v(u(c))+28))
		k = 40
		l = o + k
		*I(p.Add(a, v(u(c))+28)) = l
		g = l
		d = d + k
		continue
		break
	}
	q = 1
	*B(p.Add(a, v(u(c))+20)) = b(q)
	f = l1
	for {
		if f == l2 {
			break
		}
		r = Fn31349(m, f)
		a = m.M
		f = f + 40
		continue
		break
	}
	s = Fn33388(m, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	m.G0 = c + 32
	return
}
func Fn33566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, e, t, h, w, k, l, f, b, x, y, z, A, B, C, D i
	var d, E, n, o, g, c, F, G, H, K, L, N i
	var q, r, O j
	_, _ = H, L
	s = m.G0
	e = s - 32
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	w = base.I32_div_s(t-h, i(24))
	if u(w) < u(l1) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = l1 * 24
	f = l
	b = k
d:
	if f != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = k + l
f:
	m.G0 = e + 32
	return
c:
	x = *I(p.Add(a, u(l0)))
	y = base.I32_div_s(h-x, i(24))
	z = Fn32783(m, l0, y+l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, u(l0)))
	D = base.I32_div_s(B-C, i(24))
	d = Fn33568(m, e+12, z, D, l0+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	o = l1 * 24
	g = o
	c = n
g:
	if g == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = r
	*J(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, u(c))) = 10841392
	g = g + -24
	c = c + 24
	goto g
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	q = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	*J(p.Add(a, v(u(b))+8)) = q
	*I(p.Add(a, u(b))) = 10841392
	f = f + -24
	b = b + 24
	goto d
i:
	L = Fn33571(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
j:
	G = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	H = Fn33571(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
k:
	Fn33570(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	goto i
h:
	*I(p.Add(a, v(u(d))+8)) = n + o
	goto k
}
func Fn33695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	*J(p.Add(a, v(u(l1))+64)) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = h
	c = 128
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn33696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l1))+8)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = g
	c = 72
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn33859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, e, r, h, s, k, l, t, f, b, w, x, y, z, A, B i
	var C, d, D, n, o, E, g, c, F, G, H, K, L, N i
	var O j
	_, _ = H, L
	q = m.G0
	e = q - 32
	m.G0 = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	s = base.I32_div_s(r-h, i(24))
	if u(s) < u(l1) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = l1 * 24
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	f = l
	b = k
d:
	if f != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = k + l
f:
	m.G0 = e + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = base.I32_div_s(h-w, i(24))
	y = Fn33861(m, l0, x+l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, u(l0)))
	C = base.I32_div_s(A-B, i(24))
	d = Fn33862(m, e+12, y, C, l0+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	o = l1 * 24
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	g = o
	c = n
g:
	if g == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 10843528
	*I(p.Add(a, u(c))) = 10843444
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = 0
	g = g + -24
	c = c + 24
	goto g
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10843528
	*I(p.Add(a, u(b))) = 10843444
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
	f = f + -24
	b = b + 24
	goto d
i:
	L = Fn33865(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
j:
	G = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	H = Fn33865(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
k:
	Fn33864(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	goto i
h:
	*I(p.Add(a, v(u(d))+8)) = n + o
	goto k
}
func Fn33866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var k, a, e, d, f, l, g, h, n, o, q, r, s, t, w i
	var x j
	_, _ = r, t
	k = m.G0
	a = k - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	e = l3
	d = l1
b:
	if d != l2 {
		f = Fn33870(m, e, d)
		c = m.M
		*I(p.Add(c, base.MemoryEA(m, v(u(f)), 20, 4))) = 10843528
		*I(p.Add(c, u(f))) = 10843444
		l = *I(p.Add(c, v(u(a))+28))
		g = 24
		h = l + g
		*I(p.Add(c, v(u(a))+28)) = h
		e = h
		d = d + g
		goto b
	}
	n = 1
	*B(p.Add(c, v(u(a))+20)) = b(n)
	Fn33869(m, l0, l1, l2)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn30538(m, a+8)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 32
	return
c:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn30538(m, a+8)
	c = m.M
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
}
func Fn34326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var h, k, a, d, e, l, n, o, q, r, s, t, w, f, g i
	var x j
	_, _ = o, s
	h = 0
	k = m.G0
	a = k - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*B(p.Add(c, v(u(a))+20)) = b(h)
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	d = l1
	e = l3
b:
	if d == l2 {
		goto c
	}
	Fn34327(m, l0, e, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	w = *I(p.Add(c, v(u(a))+28))
	f = 20
	g = w + f
	*I(p.Add(c, v(u(a))+28)) = g
	d = d + f
	e = g
	goto b
c:
	r = 1
	*B(p.Add(c, v(u(a))+20)) = b(r)
	s = Fn34328(m, a+8)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return e
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn34328(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn34356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn34357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn34384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn34385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn35358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	var h, k, l, n, o, q, r, s j
	b = l0 + 1
	if 2 < u(b) {
		d = 3
	} else {
		c = b << 2
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10845136, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = f
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10845148, 4)))
		d = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = n
	e = 72
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = s
	return 1
}
func Fn35601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	var h, k, l, n, o, q, r, s j
	b = l0 + 1
	if 2 < u(b) {
		d = 3
	} else {
		c = b << 2
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10845136, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = f
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10845148, 4)))
		d = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = n
	e = 72
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+120)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = s
	return 1
}
func Fn35757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	var h, k, l, n, o, q, r, s j
	b = l0 + 1
	if 2 < u(b) {
		d = 3
	} else {
		c = b << 2
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10845136, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = f
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10845148, 4)))
		d = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = n
	e = 72
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = s
	return 1
}
func Fn35940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	var h, k, l, n, o, q, r, s j
	b = l0 + 1
	if 2 < u(b) {
		d = 3
	} else {
		c = b << 2
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10845136, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = f
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10845148, 4)))
		d = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = n
	e = 72
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+120)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = s
	return 1
}
func Fn36699(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64) float64 {
	t := m.M
	var f, w, x, c, l, n, b, o, q, r d
	var g, h, s i
	var k, a, e j
	if base.F64_eq(l1, d(0)) != 0 {
		r = l0
		goto a
	}
	f = l1
	g = 0
	k = 0
g:
	if base.F64_le(f, d(0.1)) == 0 {
		goto b
	}
	if 16 <= u(g) {
		goto b
	}
	f = base.F64_mul(f, d(10))
	g = g + 1
	k = k + 1
	goto g
a:
	return r
b:
	a = k
h:
	h = base.B2i32(-1 < a) | 0
	if h != 0 {
		goto i
	}
	if v(a) < 18446744073709551308 {
		n = d(0)
		goto c
	}
i:
	if h != 0 {
		goto j
	}
	e = 0 - a
k:
	if 308 < v(e) {
		goto l
	}
	w = *D(p.Add(t, base.MemoryEA(m, v(u(base.I32_wrap_i64(e)<<3)), 9722720, 8)))
	c = w
m:
	l = base.F64_mul(l0, c)
	if h&base.B2i32(9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807) == 0 {
		goto n
	}
	b = l0
d:
	s = base.F64_gt(l2, b)
	if s != 0 {
		goto o
	}
	if 14 < v(a) {
		goto e
	}
	if base.F64_gt(b, l3) != 0 {
		goto f
	}
e:
	if base.F64_gt(b, l3) != 0 {
		goto p
	}
	o = b
q:
	if s != 0 {
		goto r
	}
	q = o
s:
	r = base.F64_add(q, d(0))
	goto a
f:
	a = a + 1
	goto h
o:
	if 14 < v(a) {
		goto e
	}
	goto f
c:
	b = n
	goto d
l:
	x = Fn9793(m, d(10), base.F64_convert_i64_u(e))
	t = m.M
	c = x
	goto m
j:
	e = a
	goto k
n:
	if !(-1 < a) {
		b = base.F64_mul(c, base.F64_nearest(base.F64_div(l0, c)))
		goto d
	}
	n = base.F64_div(base.F64_nearest(l), c)
	goto c
p:
	o = l0
	goto q
r:
	q = l0
	goto s
}
func Fn36759(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, e, K, f, L, t, w, c, N, x, g, h, O, k, l i
	var y, n, P, o, Q, z, A, d, B, C, D, q, E, R, r, F i
	var G, S, s i
	var T, U, V, W j
	H = m.G0
	b = H - 16
	m.G0 = b
	e = Fn36671(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = T | 2199023255552
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if f == 0 {
		t = -1
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	t = L
c:
	if f != 0 {
		goto d
	}
	w = -1
e:
	if base.B2i32(t == w) == 0 {
		s = 0
		goto b
	}
	c = Fn36670(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = U | 2199023255552
	x = -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if g != 0 {
		goto f
	}
	h = x
g:
	if g == 0 {
		k = x
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	k = O
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = h
	l = h
i:
	y = base.B2i32(l == k)
	if l == k {
		s = y
		goto b
	}
	n = Fn36726(m, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*J(p.Add(a, v(u(n))+16)) = V | 2199023255552
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if o == 0 {
		z = -1
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	z = Q
j:
	if o != 0 {
		goto k
	}
	A = -1
l:
	if base.B2i32(z == A) == 0 {
		s = y
		goto b
	}
	d = b + 8
	B = -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if C < B {
		G = B
		goto m
	}
	D = C + 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	*J(p.Add(a, v(u(q))+16)) = W | 2199023255552
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	if E != 0 {
		goto n
	}
	r = 0
o:
	if D < r {
		goto p
	}
	F = r
q:
	G = F
m:
	*I(p.Add(a, u(d))) = G
	S = *I(p.Add(a, u(d)))
	l = S
	goto i
b:
	m.G0 = b + 16
	return s
a:
	return 0
d:
	w = 0
	goto e
f:
	h = 0
	goto g
k:
	A = 0
	goto l
n:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	r = R
	goto o
p:
	F = D
	goto q
}
func Fn37226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = l
	c = 128
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+120)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn37227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+120)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, g, h, e, j, c, d, o, q, r, f i
	if l0 == l1 {
		f = l1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(a, v(u(l0))+104))
	n = *I(p.Add(a, v(u(l0))+96))
	if n != 4 {
		goto c
	}
	g = 0
d:
	h = l0
	e = g
b:
	switch e {
	case 0:
		goto e
	default:
	}
	c = h
f:
	d = c + 168
	if d == l1 {
		f = l1
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 4)))
	if l != o {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 4)))
	if k == q {
		goto h
	}
	return d
a:
	return f
c:
	g = 1
	goto d
e:
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(j)
	e = j
	goto b
i:
	h = d
	e = 0
	goto b
g:
	f = c + 168
	goto a
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 4)))
	if r == 4 {
		goto i
	}
	c = d
	goto f
}
func Fn38106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, g, h, e, j, c, d, o, q, r, f i
	if l0 == l1 {
		f = l1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(a, v(u(l0))+104))
	n = *I(p.Add(a, v(u(l0))+96))
	if n != 4 {
		goto c
	}
	g = 0
d:
	h = l0
	e = g
b:
	switch e {
	case 0:
		goto e
	default:
	}
	c = h
f:
	d = c + 168
	if d == l1 {
		f = l1
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 4)))
	if l != o {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 4)))
	if k == q {
		goto h
	}
	return d
a:
	return f
c:
	g = 1
	goto d
e:
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(j)
	e = j
	goto b
i:
	h = d
	e = 0
	goto b
g:
	f = c + 168
	goto a
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 4)))
	if r == 4 {
		goto i
	}
	c = d
	goto f
}
func Fn38413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, g, h, e, j, c, d, o, q, r, f i
	if l0 == l1 {
		f = l1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(a, v(u(l0))+104))
	n = *I(p.Add(a, v(u(l0))+96))
	if n != 4 {
		goto c
	}
	g = 0
d:
	h = l0
	e = g
b:
	switch e {
	case 0:
		goto e
	default:
	}
	c = h
f:
	d = c + 168
	if d == l1 {
		f = l1
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 4)))
	if l != o {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 4)))
	if k == q {
		goto h
	}
	return d
a:
	return f
c:
	g = 1
	goto d
e:
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(j)
	e = j
	goto b
i:
	h = d
	e = 0
	goto b
g:
	f = c + 168
	goto a
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 4)))
	if r == 4 {
		goto i
	}
	c = d
	goto f
}
func Fn38700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, g, h, e, j, c, d, o, q, r, f i
	if l0 == l1 {
		f = l1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(a, v(u(l0))+104))
	n = *I(p.Add(a, v(u(l0))+96))
	if n != 4 {
		goto c
	}
	g = 0
d:
	h = l0
	e = g
b:
	switch e {
	case 0:
		goto e
	default:
	}
	c = h
f:
	d = c + 168
	if d == l1 {
		f = l1
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 4)))
	if l != o {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 4)))
	if k == q {
		goto h
	}
	return d
a:
	return f
c:
	g = 1
	goto d
e:
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(j)
	e = j
	goto b
i:
	h = d
	e = 0
	goto b
g:
	f = c + 168
	goto a
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 4)))
	if r == 4 {
		goto i
	}
	c = d
	goto f
}
func Fn38943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn38944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn39061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f, g, h, k, l, n, o, q j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		e = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = 3
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, u(l1))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	*J(p.Add(a, v(u(l1))+56)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = n
	c = 128
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = o
	d = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = q
	e = 1
c:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn39062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f, g, h, k, l, n, o j
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		d = 0
		goto c
	case 2:
		b = 2
		goto a
	default:
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(l1))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = h
	c = 72
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = o
	d = 1
c:
	return d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = b
	goto d
b:
	b = 1
	goto a
}
func Fn39281(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, g, c, s, h, t, j, d, w, k, l, e, f, n, o, q i
	var b i
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if r != 0 {
		b = 0
		goto a
	}
	g = i(*B(p.Add(a, u(l0))))
	c = 255
	s = i(*B(p.Add(a, v(u(l0))+2)))
	h = 70
	t = i(*B(p.Add(a, v(u(l0))+5)))
	if (base.B2i32(g == 84)|base.B2i32(u((g+-48)&c) < 10))&base.B2i32(s&c == h)&base.B2i32(t&c == h) != 0 {
		b = 1
		goto a
	}
	j = i(*B(p.Add(a, v(u(l0))+1)))
	d = 255
	w = i(*B(p.Add(a, v(u(l0))+2)))
	k = w & d
	l = 70
	e = i(*B(p.Add(a, v(u(l0))+5)))
	f = (base.B2i32(j == 84) | base.B2i32(u((j+-48)&d) < 10)) & base.B2i32(k == l) & base.B2i32(e&d == l)
	if f != 0 {
		b = f
		goto a
	}
	if k != 70 {
		b = f
		goto a
	}
	n = i(*B(p.Add(a, v(u(l0))+3)))
	if base.B2i32(n != 84)&base.B2i32(9 < u((n+-48)&255)) != 0 {
		goto b
	}
	if e&255 == 70 {
		b = 1
		goto a
	}
b:
	o = i(*B(p.Add(a, v(u(l0))+4)))
	q = 255
	b = (base.B2i32(o == 84) | base.B2i32(u((o+-48)&q) < 10)) & base.B2i32(e&q == 70)
a:
	return b
}
func Fn40346(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var q, b, r, h, s, t, w, x, e, f, k, y, l i
	var z, A j
	var c, B, C, E, F, g, n, o d
	q = m.G0
	b = q - 16
	m.G0 = b
	Fn40345(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = A
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	c = d(0)
	f = 0
	k = 1
b:
	if e != 0 {
		goto c
	}
	m.G0 = b + 16
	return c
a:
	return d(0)
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = y + f
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	g = Fn40216(m, B, C, E, F, b)
	a = m.M
	if base.F64_lt(g, c) != 0 {
		goto d
	}
	n = c
e:
	if k&1 != 0 {
		goto f
	}
	o = n
g:
	e = e + -1
	c = o
	f = f + 24
	k = 0
	goto b
d:
	n = g
	goto e
f:
	o = g
	goto g
}
func Fn40502(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, j, k, l, n, o, q, r, s, t, w, d, e, f i
	var x, y, z, A, C, D i
	_ = n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = g
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == h {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	if u(t) < 2 {
		goto d
	}
	e = -24
e:
	if j != q+e {
		goto f
	}
	f = d + 24
	*I(p.Add(a, u(l0))) = f
	c = f
	goto c
a:
	return
f:
	x = *I(p.Add(a, v(u(l0))+4))
	if d == x {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	z = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = y
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(base.B2i32(u(C) < 2))
		goto a
	}
b:
	return
d:
	e = 0
	goto e
}
func Fn40755(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, j, k, l, n, o, q, r, s, t, w, d, e, f i
	var x, y, z, A, C, D i
	_ = n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = g
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == h {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	if u(t) < 2 {
		goto d
	}
	e = -24
e:
	if j != q+e {
		goto f
	}
	f = d + 24
	*I(p.Add(a, u(l0))) = f
	c = f
	goto c
a:
	return
f:
	x = *I(p.Add(a, v(u(l0))+4))
	if d == x {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	z = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = y
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(base.B2i32(u(C) < 2))
		goto a
	}
b:
	return
d:
	e = 0
	goto e
}
func Fn40836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, f, h, k, d, e, l, n, o i
	var q, r j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = l3 + 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	Fn40840(m, l0+4, l1, l2, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = k
	e = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != l {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
c:
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = n
	r = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(b))) = r
	Fn40840(m, d, l1, l2, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = e
	d = d + 24
	e = e + 1
	goto b
}
func Fn41863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, D, e, E, f, F, g, G, n, b, H, h, t, k, o, J i
	var q, c, l, r, w, s, K, x, y, L, z, A, N, O, P, B i
	var Q, C i
	var R j
	_, _ = F, K
	d = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	F = base.B2i32(f < d)
	if f < d {
		goto e
	}
	g = l0
f:
	G = *I(p.Add(a, v(u(l0))+4))
	if f < d {
		goto g
	}
	n = f
h:
	b = Fn41882(m, e+4, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = d
i:
	if n != h {
		goto j
	}
	A = g + n
k:
	Fn41866(m, l0, g, A)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto l
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(Q) < 9 {
		goto b
	}
	C = *I(p.Add(a, u(b)))
	if C == 0 {
		goto b
	}
	Fn9019(m, C)
	a = m.M
b:
	m.G0 = e + 16
	return
e:
	g = E
	goto f
g:
	n = G
	goto h
a:
	return
j:
	t = g + h
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	J = *I(p.Add(a, u(b)))
	if u(o) < 9 {
		goto m
	}
	q = J
n:
	c = q
	l = o
o:
	if l == 0 {
		goto p
	}
	r = i(u(l) >> 1)
	w = c + r
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	K = base.B2i32(s < k)
	if s < k {
		goto q
	}
	x = r
r:
	if s < k {
		goto s
	}
	y = c
t:
	c = y
	l = x
	goto o
c:
	if z == 0 {
		A = t
		goto k
	}
	h = h + 1
	goto i
m:
	q = b
	goto n
p:
	if c != q+o {
		goto u
	}
	z = 0
	goto c
q:
	x = l + (r ^ -1)
	goto r
s:
	y = w + 1
	goto t
u:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	z = base.B2i32(L <= k)
	goto c
l:
	O = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(P) < 9 {
		goto d
	}
	B = *I(p.Add(a, u(b)))
	if B == 0 {
		goto d
	}
	Fn9019(m, B)
	a = m.M
d:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn41884(m *base.Module, l0 int32) {
	a := m.M
	var j, c, d, h, k, l, n, o, q, r, f, e, g, s, t, w i
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = *I(p.Add(a, u(l0)))
	if h != 0 {
		goto b
	}
	f = d
	e = d
	g = d
c:
	if g != e {
		goto a
	}
	if f != e {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+20))
	if s != e {
		goto a
	}
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(t)
a:
	*I(p.Add(a, v(u(l0))+20)) = g
	w = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = f
	*I(p.Add(a, v(u(l0))+16)) = w
	m.G0 = c + 16
	return
b:
	k = *I(p.Add(a, v(u(l0))+24))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h&-2)), 4, 4)))
	m.T0[l].(func(*base.Module, i, i, i, i))(m, c+8, l0+4, k, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, v(u(l0))+28))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		r = *I(p.Add(a, v(u(c))+8))
		f = q
		e = o
		g = r
		goto c
	}
	return
}
func Fn43582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, h, j, b, k, d, l, c, n, o, q, r, s, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		e = 1
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = b
	if 19 <= u(b) {
		goto c
	}
	d = 2
d:
	l = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = d
	return 1
b:
	return e
a:
	return 0
e:
	c = Fn52206(m, b+1, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	o = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 4
	return 1
c:
	k = *I(p.Add(a, v(u(l0))+32))
	if u(b) <= u(k) {
		goto e
	}
	d = 7
	goto d
f:
	q = Fn43987(m, l0, c, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		Fn9058(m, c)
		a = m.M
		return 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	s = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = s
	e = 0
	goto b
}
func Fn43620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, l, e, q, r, d, f, s, t, w i
	var n, g, o, k j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	c = l0 + 16
	l = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = n
	*I(p.Add(a, u(c))) = 10997092
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 11000340
	*I(p.Add(a, v(u(c))+44)) = l
	*I(p.Add(a, v(u(c))+40)) = 11000376
	*I(p.Add(a, v(u(c))+36)) = l0
	*J(p.Add(a, v(u(c))+24)) = 1095216660480
	*J(p.Add(a, v(u(c))+16)) = n
	*I(p.Add(a, v(u(c))+4)) = l0 + 24
	base.MemoryFill(m, l0+72, i(0), i(56))
	base.MemoryFill(m, l0+152, i(0), i(52))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = e
	*B(p.Add(a, v(u(c))+196)) = b(e)
	*J(p.Add(a, v(u(c))+188)) = 4294967295
	g = 0
	*J(p.Add(a, v(u(c))+200)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+224)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 1))) = b(e)
	*J(p.Add(a, v(u(c))+220)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+244)), 0, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 4))) = l2
	*I(p.Add(a, v(u(c))+252)) = l1
	*I(p.Add(a, v(u(c))+248)) = e
	*J(p.Add(a, v(u(c))+240)) = g
	q = i(*H(p.Add(a, v(u(c))+32)))
	r = q&65534 | l
	*H(p.Add(a, v(u(c))+32)) = h(r)
	*I(p.Add(a, u(c))) = 10997004
	d = l0 + 280
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = o
	*I(p.Add(a, u(d))) = 10997092
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 11000340
	*I(p.Add(a, v(u(d))+44)) = 0
	*I(p.Add(a, v(u(d))+40)) = 11000376
	*I(p.Add(a, v(u(d))+36)) = l0
	*J(p.Add(a, v(u(d))+24)) = 1095216660480
	*J(p.Add(a, v(u(d))+16)) = o
	*I(p.Add(a, v(u(d))+4)) = l0 + 288
	base.MemoryFill(m, l0+336, i(0), i(56))
	base.MemoryFill(m, l0+416, i(0), i(52))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4))) = f
	*B(p.Add(a, v(u(d))+196)) = b(f)
	*J(p.Add(a, v(u(d))+188)) = 4294967295
	k = 0
	*J(p.Add(a, v(u(d))+200)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 8))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 1))) = b(f)
	*J(p.Add(a, v(u(d))+220)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+508)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 256, 4))) = l4
	*I(p.Add(a, v(u(d))+252)) = l3
	*I(p.Add(a, v(u(d))+248)) = f
	*J(p.Add(a, v(u(d))+240)) = k
	s = i(*H(p.Add(a, v(u(d))+32)))
	t = s&65534 | 1
	*H(p.Add(a, v(u(d))+32)) = h(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = -1
	w = 0
	*B(p.Add(a, v(u(l0))+540)) = b(w)
	*I(p.Add(a, u(d))) = 10997112
	return l0
}
func Fn43628(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, c, A, d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+168))
	if f != 2 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+120))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, v(u(l0))+72))
	l = *I(p.Add(a, v(u(l0))+100))
	c = base.I64_extend_i32_s(h + k - l)
d:
	if c == 0 {
		goto e
	}
b:
	Fn43641(m, l0+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if o != 0 {
		goto f
	}
	q = *I(p.Add(a, v(u(l0))+432))
	if q != 2 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+384))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, v(u(l0))+336))
	w = *I(p.Add(a, v(u(l0))+364))
	d = base.I64_extend_i32_s(s + t - w)
h:
	if d == 0 {
		goto i
	}
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = -1
	x = 0
	*B(p.Add(a, v(u(l0))+540)) = b(x)
	Fn43641(m, l0+280)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	return
c:
	z = *J(p.Add(a, v(u(l0))+80))
	c = z
	goto d
a:
	return
g:
	A = *J(p.Add(a, v(u(l0))+344))
	d = A
	goto h
}
func Fn43646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, z, A, C, D, E, F, G, g, K, L, N, O, k, l, d i
	var n, P, b, o, q, Q, R, r, S, s, T, t, U, w, V, W i
	var X, Y, Z, x, aa, ab i
	var y, c, f, ac j
	_, _ = N, P
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if e == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	m.T0[A].(func(*base.Module, i))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+248)) = 0
	if l2 != 0 {
		goto e
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if D&24 != 0 {
		goto f
	}
e:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5188, 4))) = 0
	return
a:
	return
f:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8)))
	if y == -1 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+44))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, j) i)(m, g, y)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = *J(p.Add(a, v(u(l0))+264))
	if c == 0 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if k == 0 {
		goto b
	}
	l = l0 + 8
	d = k
	n = l
h:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	P = base.B2i32(v(f) < v(c))
	if v(f) < v(c) {
		goto i
	}
	b = d
j:
	if v(f) < v(c) {
		goto k
	}
	o = 0
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
	if q != 0 {
		d = q
		n = b
		goto h
	}
	if b == l {
		goto b
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if v(c) < v(ac) {
		goto b
	}
	Q = i(*H(p.Add(a, v(u(l0))+32)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 25, 1))))
	r = Q&-33 | R<<5&32
	*H(p.Add(a, v(u(l0))+32)) = h(r)
	S = i(*B(p.Add(a, v(u(b))+24)))
	s = r&-17 | S<<4&16
	*H(p.Add(a, v(u(l0))+32)) = h(s)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 26, 1))))
	t = s&-65 | T<<6&64
	*H(p.Add(a, v(u(l0))+32)) = h(t)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	w = t&-129 | U<<7&128
	*H(p.Add(a, v(u(l0))+32)) = h(w)
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	W = w&65279 | V<<8
	*H(p.Add(a, v(u(l0))+32)) = h(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	x = X
m:
	*I(p.Add(a, v(u(l0))+16)) = x
b:
	*J(p.Add(a, v(u(l0))+264)) = -1
	aa = i(*H(p.Add(a, v(u(l0))+32)))
	ab = aa & 65527
	*H(p.Add(a, v(u(l0))+32)) = h(ab)
	goto c
g:
	Y = i(*H(p.Add(a, v(u(l0))+32)))
	Z = Y & 65039
	*H(p.Add(a, v(u(l0))+32)) = h(Z)
	x = 0
	goto m
i:
	b = n
	goto j
k:
	o = 4
	goto l
}
func Fn43659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, l, h, n, j, e, k, o, f, q, r, s, t, w, x, c i
	var d i
	if l2 != 0 {
		goto b
	}
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3176, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if h != 0 {
		goto c
	}
	c = g
	d = 0
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(d)
	*B(p.Add(a, u(l0))) = b(c)
	return
b:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3180, 4))) = e
	k = 1
	o = *I(p.Add(a, v(u(l1))+744))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if f == e {
		c = e
		d = k
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == 0 {
		c = e
		d = k
		goto a
	}
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 6280, 4))) = 3
	c = 1
	d = 0
	goto a
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3180, 4)))
	j = n + 1
	*I(p.Add(a, v(u(l1))+3180)) = j
	if u(j) < u(h) {
		c = g
		d = 0
		goto a
	}
	goto b
d:
	return
}
func Fn43840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, k, l i
	var n, o, q, r, s, t j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10998040
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(16), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = o
	q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(24), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(32), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = r
	b = Fn9012(m, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn43841(m, b, l1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = b
	c = Fn9012(m, 40)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn43841(m, c, l1, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	return l0
b:
	g = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, b, 40)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 40)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn44184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, n, ab, c, ac, y, z, ad, ae, af, d, ag, o, ah, A i
	var ai, C, f, aj, ak, D, E, g, al, q, F, am, G, H, h, an i
	var r, K, ao, w, L, k, ap, s, N, aq, O, P, l, ar, t, Q i
	var as, R, S, at, T, U, V, W, au, av, e, X, aw, x, ax, ay i
	var az, Y, aA, aB, aC, aD, aE j
	_ = ac
	Z = Fn52688(m, l0+168, l1, l2, 18)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	n = Fn44048(m, l0, 11002104, l0, l0, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = n + 148
	ac = 11002112
	y = *I(p.Add(a, base.MemoryEA(m, 11002112, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	z = -12
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, 11002112, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ad)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	af = *I(p.Add(a, u(c)))
	d = af + z
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = c + ag
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 82, 1))))
	if ah != 1 {
		goto e
	}
	az = *J(p.Add(a, v(u(o))+24))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 157, 1))))
	if v(base.I64_extend_i32_u(A)) < v(az) {
		goto f
	}
	*I(p.Add(a, v(u(o))+32)) = 163862
g:
	C = *I(p.Add(a, u(d)))
	f = c + C
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if aj != 0 {
		e = C
		goto a
	}
	ak = *I(p.Add(a, v(u(f))+12))
	D = *I(p.Add(a, v(u(f))+8))
	Y = base.I64_extend_i32_s(ak-D) + 13
	aA = *J(p.Add(a, v(u(f))+24))
	if v(Y) < v(aA) {
		goto h
	}
	*I(p.Add(a, v(u(f))+32)) = 163862
i:
	E = *I(p.Add(a, u(d)))
	g = c + E
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if al != 0 {
		e = E
		goto a
	}
	q = *I(p.Add(a, v(u(g))+12))
	F = *I(p.Add(a, v(u(g))+8))
	if u(q) < u(F) {
		goto j
	}
	aB = *J(p.Add(a, v(u(g))+24))
	if 3 < v(aB-base.I64_extend_i32_s(q-F)) {
		goto k
	}
j:
	*I(p.Add(a, v(u(g))+32)) = 163899
	G = 0
l:
	*I(p.Add(a, v(u(c))+4)) = G
	H = *I(p.Add(a, u(d)))
	h = c + H
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if an != 0 {
		e = H
		goto a
	}
	r = *I(p.Add(a, v(u(h))+12))
	K = *I(p.Add(a, v(u(h))+8))
	if u(r) < u(K) {
		goto m
	}
	aC = *J(p.Add(a, v(u(h))+24))
	if 3 < v(aC-base.I64_extend_i32_s(r-K)) {
		goto n
	}
m:
	*I(p.Add(a, v(u(h))+32)) = 163899
	w = 0
o:
	*I(p.Add(a, v(u(c))+8)) = w
	L = *I(p.Add(a, u(d)))
	k = c + L
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	if ap != 0 {
		e = L
		goto a
	}
	s = *I(p.Add(a, v(u(k))+12))
	N = *I(p.Add(a, v(u(k))+8))
	if u(s) < u(N) {
		goto p
	}
	aD = *J(p.Add(a, v(u(k))+24))
	if 3 < v(aD-base.I64_extend_i32_s(s-N)) {
		goto q
	}
p:
	*I(p.Add(a, v(u(k))+32)) = 163899
	O = 0
r:
	*I(p.Add(a, v(u(c))+12)) = O
	P = *I(p.Add(a, u(d)))
	l = c + P
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if ar != 0 {
		e = P
		goto a
	}
	t = *I(p.Add(a, v(u(l))+12))
	Q = *I(p.Add(a, v(u(l))+8))
	if u(t) < u(Q) {
		goto s
	}
	aE = *J(p.Add(a, v(u(l))+24))
	if aE != base.I64_extend_i32_s(t-Q) {
		goto t
	}
s:
	*I(p.Add(a, v(u(l))+32)) = 163899
	R = 0
u:
	S = *I(p.Add(a, u(d)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c+S)), 32, 4)))
	if at != 0 {
		e = S
		goto a
	}
	T = R & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = T
	U = *I(p.Add(a, u(d)))
	V = c + U
	if 2 < u(T) {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 144, 4)))
	if u(W) < u(w) {
		goto c
	}
	au = *I(p.Add(a, v(u(c))+12))
	if u(au) <= u(W) {
		e = U
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4))) = 1121038
	av = *I(p.Add(a, u(d)))
	e = av
a:
	X = c + e
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 82, 1))) = b(base.B2i32(aw == 0))
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 11002092
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11001968
	*I(p.Add(a, u(c))) = 11002072
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if x == 0 {
		goto d
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 42, 1))))
	if ax != 1 {
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 4)))
	*B(p.Add(a, v(u(x))+42)) = b(base.B2i32(ay != 0))
d:
	return n
b:
	return 0
f:
	ai = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, v(u(o))+12)) = ai + A
	goto g
h:
	*I(p.Add(a, v(u(f))+12)) = D + base.I32_wrap_i64(Y)
	goto i
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(g))+12)) = q + 4
	G = am
	goto l
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(h))+12)) = r + 4
	w = ao
	goto o
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(k))+12)) = s + 4
	O = aq
	goto r
t:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*I(p.Add(a, v(u(l))+12)) = t + 1
	R = as
	goto u
}
func Fn44266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, t, w, x, o, y, q i
	var z, A, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = o
	*I(p.Add(a, v(u(d))+16)) = x
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	y = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if q == o {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	z = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, z, d)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = A + 1
	r = d
	s = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(k) <= u(j) {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(k) < u(j)) {
		r = c
		s = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn44803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, A, d, C, e, D, h, E, o, l, q, F, r, G, s i
	var H, K, L, N, t, w, O, P, n, Q, R, f, S, g, T, U i
	var x i
	var W, X, Y, Z, aa, ab, y j
	_ = D
	z = m.G0
	c = z - 16
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	x = 0
c:
	m.G0 = c + 16
	return x
b:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 1))))
	if A != 1 {
		goto d
	}
	d = l0 + 336
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	h = e
f:
	if h == 0 {
		s = e
		goto g
	}
	E = *I(p.Add(a, v(u(d))+8))
	if e < 0 {
		goto h
	}
	o = l0 + 344
i:
	l = o
	q = h << 2
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, F)
	a = m.M
	r = q + -4
	if r != 0 {
		l = l + 4
		q = r
		goto j
	}
	G = *I(p.Add(a, v(u(d))+4))
	s = G
g:
	if s < 0 {
		goto k
	}
	*I(p.Add(a, v(u(d))+4)) = 0
l:
	Fn44765(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 18781
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	W = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = W
	K = Fn44798(m, l0, l1, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+348))
	t = *I(p.Add(a, v(u(l0))+340))
	if t < 0 {
		goto m
	}
	w = t
n:
	if w != 0 {
		goto o
	}
	Fn44765(m, l0+336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	*B(p.Add(a, v(u(l0))+484)) = b(P)
o:
	n = l0 + 56
	X = 0
	Q = m.G0
	R = 16
	f = Q - R
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l2
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, n, i(16), 8))), v(X))
	S = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	if g != 0 {
		goto p
	}
q:
	T = Fn9091(m, f, 0)
	a = m.M
	if T != 0 {
		goto q
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	y = Y*1000000 + Z
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = y
	m.G0 = f + 16
	x = K
	goto c
e:
	h = C
	goto f
h:
	o = E
	goto i
k:
	*I(p.Add(a, v(u(d))+12)) = 0
	goto l
a:
	return 0
m:
	w = N
	goto n
p:
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6326, 1))) = b(U)
	aa = *J(p.Add(a, v(u(g))+v(k[22])))
	ab = *J(p.Add(a, v(u(g))+v(k[23])))
	y = aa*1000000 + ab
	goto r
}
func Fn44861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, k, d, c, e, f, l, n, o, q, r, s, t, g i
	var w j
	_ = s
	h = m.G0
	a = h - 16
	m.G0 = a
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(b, v(u(l0))+8))
	if d < 0 {
		goto b
	}
	c = d
c:
	if l1 <= c {
		goto d
	}
	e = l1 - c
e:
	f = Fn9012(m, 28)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, 0, 17901564, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = n
	o = Fn44862(m, f, 10, a+15, a+14, a+8)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*I(p.Add(b, v(u(a))+4)) = o
	s = Fn44863(m, l0+4, a+4)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = e + -1
	if g != 0 {
		e = g
		goto e
	}
d:
	m.G0 = a + 16
	return 0
b:
	c = k
	goto c
a:
	return 0
f:
	r = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn9018(m, f, 28)
	b = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn45302(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, n, o, e, f, q, g, r, b, h, k, s, t i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if !(n <= d) {
		*I(p.Add(a, v(u(l0))+4)) = d + 1
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c+d<<2+4)), 0, 4)))
		return o
	}
b:
	e = *I(p.Add(a, u(l0)))
	if e != 0 {
		goto c
	}
	f = Fn9012(m, 28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 0
	b = f
d:
	h = b + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	*I(p.Add(a, u(b))) = 14733900
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	k = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = k
	*I(p.Add(a, u(h))) = k
	s = Fn66310(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
c:
	g = Fn66126(m, e, 32)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = e
		b = g
		goto d
	}
a:
	return 0
}
func Fn45311(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, j, k, f, g, l, h, n, b, c, o, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if !(j <= e) {
		*I(p.Add(a, v(u(l0))+4)) = e + 1
		k = *I(p.Add(a, base.MemoryEA(m, v(u(d+e<<2+4)), 0, 4)))
		return k
	}
b:
	f = *I(p.Add(a, u(l0)))
	if f != 0 {
		goto c
	}
	g = Fn9012(m, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	b = g
d:
	c = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = 0
	*I(p.Add(a, u(b))) = 14733780
	o = Fn66310(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
c:
	h = Fn66126(m, f, 32)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = f
		b = h
		goto d
	}
a:
	return 0
}
func Fn45649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, x, y, z, A, C, D, E, F, G, H, K, f, g, L i
	var h, l, N, n, O, o, c, P, Q, q, R, d, r, S, s, T i
	var U, t i
	var V j
	_, _, _ = y, A, H
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 69, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if x != 3 {
		goto b
	}
	y = Fn28317(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	D = *I(p.Add(a, v(u(l1))+v(k[24])))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 69, 1))) = b(E)
	Fn23920(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, v(u(l1))+v(k[25]))))
	if G != 1 {
		goto d
	}
	H = Fn28315(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = l1 + 776
	g = 0
	Fn15023(m, f, g, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = f
e:
	Fn15023(m, n, 1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8152, 4)))
	if o == 0 {
		goto g
	}
	c = o
h:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1196, 1))))
	if P != 1 {
		d = c
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1224, 4)))
	Fn9058(m, Q)
	a = m.M
	q = *I(p.Add(a, v(u(l0))+v(k[26])))
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1196, 1))) = b(R)
	d = q
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1240, 4)))
	if r == 0 {
		s = d
		goto j
	}
	Fn28101(m, r)
	a = m.M
	S = *I(p.Add(a, v(u(l0))+v(k[26])))
	s = S
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[26]))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8156, 4)))
	*I(p.Add(a, v(u(l0))+v(k[27]))) = U + -1
	Fn9058(m, c)
	a = m.M
	t = *I(p.Add(a, v(u(l0))+v(k[26])))
	if t != 0 {
		c = t
		goto h
	}
g:
	return
b:
	A = Fn28316(m, l1, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return
d:
	V = *J(p.Add(a, v(u(l1))+1440))
	h = l1 + 776
	l = 0
	Fn15023(m, h, l, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if V&1572864 != 0 {
		goto f
	}
	n = h
	goto e
}
func Fn45884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, e, h, b, j, d, k, l, n, o, q, r, s, t i
	var w i
	_, _ = o, s
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if g != 64 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+1184))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 14180, 4)))
	if h == 0 {
		goto b
	}
	b = Fn8999(m, e, 11017748, 11017924, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 14180, 4)))
	if l1 != 0 {
		goto d
	}
	k = base.AtomicLoad32_8u(m, b, i(16104))
	if k != 1 {
		goto e
	}
d:
	Fn45740(m, c+8, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if n != 1 {
		goto b
	}
	o = Fn45878(m, d, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 1
	base.AtomicStore32_8(m, d, i(0), r)
c:
	Fn45881(m, d, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
e:
	s = Fn45878(m, d, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn46518(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, l, e, n, o, f, q, r, s, g, h, t, w, x, c, y i
	var d i
	switch l0 + -1 {
	case 0, 2:
		goto c
	default:
	}
d:
	o = 0
	f = *I(p.Add(a, base.MemoryEA32(m, 0, 17901400, 17901404)))
	if f != 0 {
		goto e
	}
	Fn20576(m, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 0
	s = i(*B(p.Add(a, k[29])))
	*B(p.Add(a, k[29])) = b(r)
	g = l0 + -1
	if 4 < u(g) {
		c = o
		goto f
	}
	h = 0
	t = *I(p.Add(a, base.MemoryEA32(m, u(g<<2), 11021616, 11021620)))
	w = Fn20523(m, h, h, t, 512)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
f:
	*B(p.Add(a, k[29])) = b(s)
	if f != 0 {
		d = c
		goto b
	}
	Fn20577(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = c
b:
	return d
c:
	j = 0
	l = *I(p.Add(a, base.MemoryEA32(m, 0, 18385280, 18385284)))
	if l != 0 {
		d = j
		goto b
	}
	e = Fn9012(m, 4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*I(p.Add(a, k[28])) = e
		*I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4))) = 11021496
		goto d
	}
a:
	return 0
}
func Fn46581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, k, l, c, n, o, q, r, s, t, w, x i
	var d i
	var y, z, A j
	e = m.G0
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto a
	}
	y = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	b = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = g
b:
	c = l0 + 12
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if n < 0 {
		goto c
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	d = 20
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = o
	return l0
a:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	Fn16351(m, l0, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
d:
	return 0
c:
	q = *I(p.Add(a, v(u(l1))+12))
	r = *I(p.Add(a, v(u(l1))+16))
	Fn16351(m, c, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return l0
	}
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	Fn9058(m, x)
	a = m.M
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto d
}
func Fn47307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, F, c, o, d, b, e, q, Z, r, aa, G, ab, s, ac, H i
	var ad, f, ae, g, K, L, N, t, O, w, af, x, ag, P, ah, y i
	var ai, Q, aj, h, ak, k, R, T, U, z, V, W, X, Y, l, n i
	var B, C, al, am, D, E j
	_, _, _, _ = aa, ac, ag, ai
	A = l0 + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if F != 0 {
		goto f
	}
	l = A
	n = A
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return n
f:
	c = l2 + 12
	d = A
	e = F
	o = d
	b = e
b:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if v(B) < v(C) {
		goto c
	}
	if v(C) < v(B) {
		D = B
		E = C
		goto g
	}
	q = b + 28
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aa = base.B2i32(r < 0)
	if r < 0 {
		goto h
	}
	G = c
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	ac = base.B2i32(s < 0)
	if s < 0 {
		goto j
	}
	H = q
k:
	ad = *I(p.Add(a, v(u(q))+4))
	if s < 0 {
		goto l
	}
	f = s
m:
	ae = *I(p.Add(a, v(u(c))+4))
	if r < 0 {
		goto n
	}
	g = r
o:
	if u(f) < u(g) {
		goto p
	}
	K = g
q:
	L = Fn9463(m, G, H, K)
	a = m.M
	if L != 0 {
		t = L
		goto d
	}
	if g == f {
		t = 0
		goto d
	}
	if u(g) < u(f) {
		goto r
	}
	N = 1
s:
	t = N
d:
	O = 0
	if base.I32_extend8_s(base.B2i32(O < t)-base.B2i32(t < O)) < 0 {
		goto c
	}
	al = *J(p.Add(a, v(u(l2))+32))
	am = *J(p.Add(a, v(u(b))+48))
	D = al
	E = am
g:
	if v(E) < v(D) {
		goto t
	}
	if v(D) < v(E) {
		l = b
		n = o
		goto a
	}
	w = b + 28
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	ag = base.B2i32(x < 0)
	if x < 0 {
		goto u
	}
	P = w
v:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ai = base.B2i32(y < 0)
	if y < 0 {
		goto w
	}
	Q = c
x:
	aj = *I(p.Add(a, v(u(c))+4))
	if y < 0 {
		goto y
	}
	h = y
z:
	ak = *I(p.Add(a, v(u(w))+4))
	if x < 0 {
		goto A
	}
	k = x
B:
	if u(h) < u(k) {
		goto C
	}
	R = k
D:
	T = Fn9463(m, P, Q, R)
	a = m.M
	if T != 0 {
		z = T
		goto e
	}
	if k == h {
		z = 0
		goto e
	}
	if u(k) < u(h) {
		goto E
	}
	U = 1
F:
	z = U
e:
	V = 0
	if -1 < base.I32_extend8_s(base.B2i32(V < z)-base.B2i32(z < V)) {
		l = b
		n = o
		goto a
	}
t:
	W = b + 4
	X = *I(p.Add(a, v(u(b))+4))
	if X != 0 {
		d = W
		e = X
		o = d
		b = e
		goto b
	}
	l = b
	n = W
	goto a
G:
	l = b
	n = b
	goto a
c:
	Y = *I(p.Add(a, u(b)))
	if Y != 0 {
		d = b
		e = Y
		o = d
		b = e
		goto b
	}
	goto G
h:
	G = Z
	goto i
j:
	H = ab
	goto k
l:
	f = ad
	goto m
n:
	g = ae
	goto o
p:
	K = f
	goto q
r:
	N = -1
	goto s
u:
	P = af
	goto v
w:
	Q = ah
	goto x
y:
	h = aj
	goto z
A:
	k = ak
	goto B
C:
	R = h
	goto D
E:
	U = -1
	goto F
}
func Fn47837(m *base.Module) {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G i
	_, _, _, _, _, _, _, _, _ = d, g, k, o, s, v, y, B, E
	a = Fn47833(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn47499(m, a)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn47833(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47564(m, 18386464)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn47833(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47588(m, 18386704)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn47833(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn47537(m, 18386224)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn47833(m)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47615(m, 18386944)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn47833(m)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn47642(m, 18387424)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn47833(m)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47672(m, 18387664)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn47833(m)
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn47699(m, 18387904)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn47833(m)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn47724(m, 18388144)
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn47833(m)
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn47753(m, 18387184)
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
}
func Fn49209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r i
	_, _ = d, q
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
	Fn48764(m, l2, l0+76, 404931, 11)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn48764(m, l2, l0+88, 404565, 10)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn48764(m, l2, l0+100, 404069, 11)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	Fn49030(m, l2, b+12, 482561, 27)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = o + -8
	q = Fn48911(m, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn49237(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, b, d, e, f, r, c, g, h, s, t i
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < j {
	} else {
		k = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, k)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+67)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, v(u(l0))+56))
		Fn9058(m, n)
		a = m.M
	}
	o = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, q)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11065520
	b = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
	} else {
		e = 0
		*I(p.Add(a, u(b))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
		f = 18399584
		*I(p.Add(a, v(u(b))+8)) = f
		*I(p.Add(a, v(u(b))+4)) = f
		r = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = r
		c = d
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if g != 0 {
				c = g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 11065328
	h = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11065200
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < s {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, t)
		a = m.M
	}
	return h
}
func Fn50551(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, l, n, o, q, h, d, r, s, j, c, t, w, x i
	var y, k, e, z, A, B, C i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 11021644
	*I(p.Add(a, u(l0))) = 11081984
	f = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11081748
	g = l0 + 76
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, g, l)
		a = m.M
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, g, n)
		a = m.M
		o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < o {
		} else {
			q = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, q)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	h = l0 + 64
	d = *I(p.Add(a, v(u(l0))+68))
	if d == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46564(m, h, r)
		a = m.M
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46564(m, h, s)
		a = m.M
		Fn46582(m, d+16)
		a = m.M
		Fn9018(m, d, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+28)) = 11021644
	j = l0 + 44
	c = *I(p.Add(a, v(u(l0))+48))
	if c == 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46572(m, j, t)
		a = m.M
		w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46572(m, j, w)
		a = m.M
		x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < x {
		} else {
			y = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, y)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	k = l0 + 32
	e = *I(p.Add(a, v(u(l0))+36))
	if e == 0 {
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn46564(m, k, z)
		a = m.M
		A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn46564(m, k, A)
		a = m.M
		Fn46582(m, e+16)
		a = m.M
		Fn9018(m, e, 40)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11082344
	*I(p.Add(a, u(f))) = 11082216
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < B {
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, C)
		a = m.M
	}
	Fn9058(m, f)
	a = m.M
	return
}
func Fn51645(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11106768
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 11107032
	b = i(*S(p.Add(a, v(u(l0))+111)))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+100))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+99)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+88))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+87)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+76))
		Fn9058(m, g)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+75)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+64))
		Fn9058(m, j)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11107400
	*I(p.Add(a, v(u(l0))+144)) = 11107272
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, l)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn52027(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var h, k, b, c, d, r, e, l, n, o i
	var f, s, g, q, t j
	if base.B2i32(l0 == 0) == 0 {
		h = 0
		f = l0
		for {
			k = h + 1
			s = base.I64_div_u_s(f, j(1000000000))
			if 999999999 < v(f) {
				h = k
				f = s
				continue
			}
			break
			break
		}
		b = k
	} else {
		b = 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b < c {
		d = b
	} else {
		d = c
	}
	*I(p.Add(a, u(l1))) = d * 9
	if c == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		g = l0
		e = d<<2 + r + -4
		l = d
		for {
			q = base.I64_div_u_s(g, j(1000000000))
			t = q*3294967296 + g
			*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = u(t)
			n = l + -1
			if n != 0 {
				g = q
				e = e + -4
				l = n
				continue
			}
			break
			break
		}
	}
	if c < b {
		o = 2
	} else {
		o = 0
	}
	return o
}
func Fn52113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var n u
	a := m.M
	var o, c, q, j, r, s, t, w, e, x, y, k, f, z, b, A i
	var C, D, g, h, E, F, G, d, H, l i
	_, _, _, _ = s, C, F, H
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if o != 1 {
		l = 0
		goto b
	}
	c = l0 + 112
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q&15 != 0 {
		goto c
	}
	j = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(j), base.Ui32(i(10))))
	if r == j {
		goto d
	}
c:
	s = Fn9547(m, c, 0)
	a = m.M
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if 1 <= t {
		goto e
	}
	d = 0
a:
	H = Fn9550(m, c)
	a = m.M
	l = d
b:
	return l
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = w + 1
	e = Fn52098(m, l0, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	y = *I(p.Add(a, v(u(l0))+72))
	k = y + -1
	*I(p.Add(a, v(u(l0))+72)) = k
	if k != 0 {
		d = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if f == 0 {
		d = e
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	b = z
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if A != 0 {
		goto h
	}
	C = Fn9521(m, b, 1)
	a = m.M
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	*I(p.Add(a, v(u(b))+52)) = 0
	if b != f {
		b = G
		goto g
	}
	*I(p.Add(a, v(u(l0))+144)) = 0
	d = e
	goto a
f:
	return 0
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if D == 0 {
		goto j
	}
	g = b + 8
k:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(h), base.Ui32(h+1)))
	if h != E {
		goto k
	}
	F = Fn9368(m, g, 1)
	a = m.M
j:
	goto i
}
func Fn52229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, l, c, x, n, o, d, e, y, z, f, g, A, C i
	var q, r, s, t, w i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = j + l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) < u(l) {
		f = h
		g = j
		goto a
	}
	c = 1
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18399620, 4)))
	n = i(u(l*3) >> (uint(c) % 32))
	o = k + c
	if u(o) < u(n) {
		goto b
	}
	d = o
c:
	e = Fn52207(m, x, h, d, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if e == 0 {
		w = c
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, u(l0))) = e
	z = *I(p.Add(a, v(u(l0))+4))
	f = e
	g = z
a:
	if l2 == 0 {
		q = f
		r = g
		goto f
	}
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, f+g, l1, l2)
g:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+4))
	q = A
	r = C
f:
	s = r + l2
	*I(p.Add(a, v(u(l0))+4)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+s)), 0, 1))) = b(t)
	w = t
e:
	return w
b:
	d = n
	goto c
d:
	return 0
}
func Fn52345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, g, h, d, n, o, q, e, f, r, s, t, w, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	g = l + 1
	h = l1 + l2 + -2
a:
	d = h + 1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 1))))
	if o&8 != 0 {
		h = d
		goto a
	}
	q = Fn9478(m, d)
	a = m.M
	e = d + q
b:
	f = e + -1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 1))))
	if s&8 != 0 {
		e = f
		goto b
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(t)
	if u(d) < u(f) {
		j = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l4
	*I(p.Add(a, v(u(c))+4)) = l3
	*I(p.Add(a, u(c))) = l0
	Fn52183(m, 1, 49, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	j = 0
c:
	m.G0 = c + 16
	return j
d:
	return 0
}
func Fn52352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, j, l, c, n, o, q, r, s, e, t, w, x, y i
	var d, z, A, B, C, D, E, F, G, f, H, J, K i
	_, _, _, _, _, _, _ = h, n, r, z, C, F, J
	Fn52351(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	h = Fn9391(m, 1028183, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l == 0 {
		goto c
	}
	c = l1
d:
	n = Fn9389(m, 32, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = Fn9391(m, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = c + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t != 0 {
		c = e
		goto d
	}
c:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18401548, 4)))
	if x == w {
		goto b
	}
	y = *I(p.Add(a, u(l1)))
	if y == 0 {
		goto b
	}
	d = l1
e:
	z = Fn9389(m, 32, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = Fn9391(m, B, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, k[30]))
	F = Fn9391(m, E, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = d + 4
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if H != 0 {
		d = f
		goto e
	}
b:
	J = Fn9419(m, 1281770)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
a:
	return
}
func Fn52807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, l, e, n, o, q, r, f, s, t, w, x, g, y, z i
	var A, C, c, h i
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if j == 0 {
		c = d
		goto a
	}
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, e, l0, 393115)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		c = l
		goto a
	}
	f = *I(p.Add(a, k[31]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, f, l0, 533567)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
	c = 1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(c)
	h = 10
d:
	return h
b:
	return 0
c:
	g = *I(p.Add(a, k[31]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, g, l0, 1050693)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		h = 48
		goto d
	}
	c = 2
	goto a
}
func Fn53090(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var t, v, w, g, h, j, a, l, n, b, x, y, c, o, q, r i
	var d, e, s i
	t = 0
	v = i(*H(p.Add(f, base.MemoryEA(m, 0, 18514672, 2))))
	w = i(*B(p.Add(f, base.MemoryEA(m, 0, 18514674, 1))))
	g = v | w<<16
	h = g & 131071
	if h == 16384 {
		b = t
	} else {
		j = 0
		a = 10
		for {
			l = j + 64
			n = 1
			if u(n<<(uint(a)%32)) < u(h) {
				j = l
				a = a + n
				continue
			}
			break
			break
		}
		b = l
	}
	if g&131072 == 0 {
		d = b
	} else {
		x = 0
		y = *I(p.Add(f, k[32]))
		c = 10
		o = x
		for {
			q = o + 2
			r = 1
			if u(r<<(uint(c)%32)) < u(y&131071) {
				c = c + r
				o = q
				continue
			}
			break
			break
		}
		d = q | b
	}
	if l0 != 0 {
		e = d | 2048
	} else {
		e = d
	}
	if l1 != 0 {
		s = e | 4096
	} else {
		s = e
	}
	return s
}
func Fn53158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	return
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = q + 1
	return
}
func Fn53186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn53206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, t, C, D, E, F, G, H, K i
	var L, N j
	_ = D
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
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = L
	A = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(A+-1) {
		goto d
	}
	t = b + 16
	C = Fn9478(m, t)
	a = m.M
	D = Fn7953(m, l0, t, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	F = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < G {
		goto j
	}
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn53208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, t, C, D, E, F, G, H, K i
	var L, N j
	_ = D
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
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = L
	A = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(A+-1) {
		goto d
	}
	t = b + 16
	C = Fn9478(m, t)
	a = m.M
	D = Fn7953(m, l0, t, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	F = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < G {
		goto j
	}
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn53230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn53252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn53379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, r, c, s, e, f, h, j, t, k, l, n, o, g, w i
	var q, x, y i
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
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
				t = *I(p.Add(a, v(u(c))+4))
				k = base.B2i32(j != t)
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
			s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			g = s + b&63<<2
		}
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = r + b&3<<2 + 256
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = Fn53377(m, w, l0, l1, l2, l3, l2, l4, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	if q != 0 {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
		return y
	}
	return 0
}
func Fn53543(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+48))
		d = *I(p.Add(a, v(u(l0))+56))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+36))
		g = *I(p.Add(a, v(u(l0))+44))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+24))
		k = *I(p.Add(a, v(u(l0))+32))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, v(u(l0))+12))
		o = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	q = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, u(l0)))
		s = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, r, s&2147483647)
		a = m.M
	}
	return l0
}
func Fn53625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn53628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn53632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn53647(m *base.Module) int32 {
	var t u
	a := m.M
	var j, l, w, n, d, e, f, x, y, b, z, A, C, o, q, r i
	var D, E, F, c, g, s, h i
	_, _ = z, D
	j = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if l == j {
		h = j
		goto a
	}
	w = *I(p.Add(a, k[34]))
	n = l
	d = w
	e = 9016
	f = 1
b:
	t++
	if t&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	y = i(*B(p.Add(a, k[35])))
	if y == x {
		goto c
	}
	c = 0
	g = n
	s = d
d:
	if u(g) <= u(f) {
		h = c
		goto a
	}
	if c == 0 {
		n = g
		d = s
		e = e + 9120
		f = f + 1
		goto b
	}
	h = c
a:
	return h
c:
	b = d + e
	z = 0
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+-64, i(0), 4)))))
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[36]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[37]))), 0, 4)))
	if u(o) < u(q) {
		goto e
	}
	r = q
f:
	D = 0
	E = *I(p.Add(a, k[38]))
	F = *I(p.Add(a, k[34]))
	c = base.B2i32(u(A+C) < u(i(u(r)>>2)))
	g = E
	s = F
	goto d
e:
	r = o
	goto f
}
func Fn53806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn54267(m *base.Module) int32 {
	a := m.M
	var h, b, q, k, d, r, s, t, e, l, n, w, x, f, g, c i
	var o, y j
	h = 0
	b = Fn59055(m, h, 100, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	k = b + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	d = b + 24
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	*I(p.Add(a, u(k))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	t = s + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(t))
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	y = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(l)+56) <= v(y) {
		f = l
		g = e
		goto c
	}
	n = Fn59052(m, b, 56)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	f = x
	g = n
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = f + 56
	c = g + f
	base.MemoryFill(m, c+4, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	*I(p.Add(a, u(c))) = b
	return c
a:
	return 0
}
func Fn54602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t i
	var w j
	_ = s
	c = m.G0
	b = c - 16
	m.G0 = b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 583
	*I(p.Add(a, v(u(b))+8)) = 507107
	w = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = w
	Fn52839(m, l0+8, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if e == 0 {
		goto c
	}
	f = Fn54586(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
c:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(h))
	l = base.AtomicLoad32_8u(m, l0, i(36))
	if l != 1 {
		goto d
	}
	n = 0
	base.AtomicStore32_8(m, l0, i(36), n)
	o = *I(p.Add(a, v(u(l0))+12))
	Fn57688(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = t + 1
d:
	m.G0 = b + 16
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
}
func Fn54674(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, q, l, d, r, s, t, e, n, f, w, x, g, h, c i
	var o, y j
	k = 0
	b = Fn59055(m, k, 40, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	l = b + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	d = b + 24
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	*I(p.Add(a, u(l))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	t = s + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(t))
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	y = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(n)+16) <= v(y) {
		g = n
		h = e
		goto b
	}
	f = Fn59052(m, b, 12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	c = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, v(u(c))+4)) = 0
	return c
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = g + 16
	c = h + g
	goto e
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	g = x
	h = f
	goto b
}
func Fn54724(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, j, k, d, e, l, b, n, f, o, q, r, s, t i
	var w, x, y i
	_, _, _, _ = o, r, t, x
	g = m.G0
	c = g - 160
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 2))))
	d = k & 32767
	e = Fn52007(m, d, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	b = Fn52838(m, c, 1, 12286)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 295
	*I(p.Add(a, v(u(b))+152)) = 505868
	*I(p.Add(a, u(b))) = 11200404
	f = b + 4
	o = Fn9639(m, f, 1516771, 33)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn8119(m, f, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	x = Fn59017(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 160
	return e
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = c
	t = Fn59017(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, j, c, d, k, e, l, n, f, o, q i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if h == 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+4))
	if j == 0 {
		goto b
	}
	c = 0
e:
	d = Fn54778(m, l0, l2, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	e = d + c
	l = *I(p.Add(a, v(u(l0))+4))
	if u(l) <= u(e) {
		goto b
	}
	c = e
	goto e
c:
	Fn58989(m, 131341, 505868, 4890)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	if l2 != 0 {
		goto g
	}
	f = l0
h:
	*I(p.Add(a, v(u(b))+8)) = f
	Fn54779(m, l0, l3, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	Fn58989(m, 1084261, 505868, 4904)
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
g:
	f = l2
	goto h
}
func Fn54910(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, c, l, n, o, q, r, s, t, w, x i
	var y, z, d i
	var A j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn11138(m, b, 459957)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn46405(m, h, c, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	Fn9058(m, w)
	a = m.M
d:
	if n != 0 {
		d = 1
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	y = Fn54909(m, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = y
e:
	m.G0 = b + 16
	return d
c:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	Fn9058(m, s)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
b:
	return 0
a:
	goto b
}
func Fn54913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn54964(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, q, r, e, s, t, d, w, f, x, y, z, g, A, C i
	var h, k, D, l, n, E i
	var F j
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	q = Fn8053(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	t = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t+376)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	f = w + s<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if x == e {
		goto c
	}
	*I(p.Add(a, u(f))) = e
	y = i(*B(p.Add(a, v(u(d))+38)))
	z = y | 1
	*B(p.Add(a, v(u(d))+38)) = b(z)
c:
	g = *I(p.Add(a, v(u(c))+12))
	Fn54966(m, g+4, g+28)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	n = 0
	*I(p.Add(a, v(u(c))+12)) = n
	if l == n {
		goto d
	}
	Fn54965(m, c+12, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	m.G0 = c + 16
	return 0
a:
	C = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = 0
	*I(p.Add(a, v(u(c))+12)) = k
	if h == k {
		goto e
	}
	Fn54965(m, c+12, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
e:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn55064(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, c, o, q, r, f, h, s, k, g, l i
	var d, t j
	e = 0
	n = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 11159736
	d = 0
	*J(p.Add(a, v(u(l0))+56)) = d
	*J(p.Add(a, v(u(l0))+40)) = 9223372036854775807
	*I(p.Add(a, v(u(l0))+32)) = e
	*B(p.Add(a, v(u(l0))+28)) = b(e)
	*I(p.Add(a, v(u(l0))+24)) = e
	*J(p.Add(a, u(l0))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = d
	c = l0 + 48
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+48)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+13)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = d
	Fn53123(m, l0, 47, 339915, 1327)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		q = i(m.ExcTag)
		t = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		if r == 0 {
		} else {
			*I(p.Add(a, v(u(c))+8)) = 0
			f = *I(p.Add(a, v(u(c))+4))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			s = *I(p.Add(a, u(c)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = k
			*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = h
			if f == c {
			} else {
				g = f
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
					Fn9058(m, g)
					a = m.M
					if l != c {
						g = l
						continue
					}
					break
					break
				}
			}
		}
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(t)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn55172(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	a := m.M
	var e, f, c, d, g, h, k i
	var l j
	e = 0
	f = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+16)) = l2
	*J(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = l3
	if l1 == e {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1468, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	d = *I(p.Add(a, v(u(l1))+1464))
	*I(p.Add(a, v(u(l0))+8)) = d
	if 1 < u(d) {
		goto c
	}
	if u(c) < 2 {
		goto d
	}
c:
	l = Fn52810(m, l2, 1, base.I64_extend_i32_u(d), base.I64_extend_i32_u(c), l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	*J(p.Add(a, v(u(l0))+16)) = l
	return l0
b:
	return l0
d:
	if l2 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+16)) = 1
	return l0
a:
	k = 1
	*B(p.Add(a, v(u(l0))+24)) = b(k)
	goto b
e:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn55308(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, e, b, j, k, l, n, h, o, c, f, q i
	_ = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11160628
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if d == g {
		c = d
		goto a
	}
	e = d
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	Fn9058(m, b)
	a = m.M
c:
	h = e + 4
	if h != g {
		e = h
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+40))
	c = o
a:
	if c == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+44)) = c
	Fn9058(m, c)
	a = m.M
e:
	f = *I(p.Add(a, v(u(l0))+20))
	if f == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+24)) = f
	Fn9058(m, f)
	a = m.M
f:
	*I(p.Add(a, u(l0))) = 11160656
	Fn54065(m, l0+16, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return l0
	}
d:
	return 0
}
func Fn55333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, b, d, q, r, s, t, w i
	var e, x, y j
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c != -1 {
		goto b
	}
	Fn58989(m, 1467718, 339645, 176)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	l = Fn54048(m, c, k, base.I32_wrap_i64(e), x)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 10 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = 10
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(i(63))))
	if q != d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+o<<2)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = s
e:
	t = *I(p.Add(a, v(u(l0))+8))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4)))))
	return w
c:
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
d:
	y = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l1))+8)) = y + e
	return 10
}
func Fn55405(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, n, b, d, e, o, q, f, g, h, r, s, t i
	var w, x, y, z, A i
	j = m.G0
	c = Fn55400(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 10 {
		b = c
		goto b
	}
	l = Fn55404(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if e == 0 {
		g = d
		goto c
	}
	o = Fn55213(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9058(m, o)
	a = m.M
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = 0
	g = f
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	*I(p.Add(a, v(u(h))+48)) = r & -2049
	if b == 10 {
		goto d
	}
	if b != 123 {
		goto e
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 264, 4)))
	Fn52877(m, w, 2, 1467, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
e:
	z = *I(p.Add(a, u(l0)))
	Fn55204(m, z, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	return b
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = j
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
func Fn55613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, l, n, e, d, o, q, r, s, t, w, x i
	var y j
	_ = w
	f = l2
	g = m.G0
	c = g - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 210
	*I(p.Add(a, v(u(c))+8)) = 504916
	y = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = y
	Fn52839(m, l0+20, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 != l {
		d = 0
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if n != 0 {
		d = 0
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 1))) = b(f)
	e = 1
	*I(p.Add(a, v(u(l0))+60)) = e
	d = e
b:
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(o))
	q = base.AtomicLoad32_8u(m, l0, i(48))
	if q != 1 {
		goto c
	}
	r = 0
	base.AtomicStore32_8(m, l0, i(48), r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = x + 1
c:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn55755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var n u
	a := m.M
	var c, f, g, h, b, d, j, k, e, l, o, q, r, s i
	_ = q
	if u(l3) <= u(l2) {
	} else {
		c = l3*12 + l0 + 9036
		f = l3
		g = i(1024) << (uint(l3) % 32)
		for {
			n++
			if n&8191 == 0 {
				base.SpinRelax()
			}
			h = i(u(g) >> 1)
			b = l1 + h
			d = f + -1
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 4))) = -251658241
			j = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = j
			k = c + -8
			e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = e
			if e == j {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4))) = b
			}
			*I(p.Add(a, u(k))) = b
			l = c + -4
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			if o != 0 {
			} else {
				*I(p.Add(a, u(l))) = b
			}
			q = 0
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
			s = r + 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(s))
			if u(l2) < u(d) {
				c = c + -12
				f = d
				g = h
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 4))) = -1
	return l1
}
func Fn56253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, g, h, o, q, c, r, s, t, k, w, x, y, z, A i
	var C, D, e, f, E, F, G, H, K, l, L, N i
	var O, P j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 4))) = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l1 << 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n+g)), 0, 4)))
	if h != 0 {
		c = *I(p.Add(a, v(u(l0))+504))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r+g)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = s
		t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
		k = 3
		O = *J(p.Add(a, base.MemoryEA(m, v(u(t+l1<<(uint(k)%32))), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = O
		w = *I(p.Add(a, v(u(d))+12))
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(u(l1)>>(uint(k)%32)))), 0, 1))))
		y = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+16)) = i(u(x)>>(uint(l1&7)%32))&1 | y&-2
		z = *I(p.Add(a, v(u(l0))+8))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 4)))
		C = Fn52899(m, l0, A)
		a = m.M
		D = m.ExcPending
		if D != 0 {
			return 0
		}
		e = *I(p.Add(a, v(u(l0))+728))
		f = *I(p.Add(a, v(u(l0))+504))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(E+l1<<2)), 0, 4))) = F
		G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
		P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(G+l1<<3)), 0, 8))) = P
		H = i(*B(p.Add(a, v(u(f))+16)))
		if H&1 != 0 {
		} else {
			K = *I(p.Add(a, v(u(e))+12))
			l = K + i(u(l1)>>3)
			L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			N = L & base.I32_rotl(i(-2), l1&7)
			*B(p.Add(a, u(l))) = b(N)
		}
		return C
	}
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	*I(p.Add(a, v(u(l0))+580)) = q
	return 186
}
func Fn56297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, n, e, f, o, q, g, w, x, k, l, b, r, s, t i
	var y j
	c = l1
	d = l2
	n = (d + c) * 20
	e = n + 28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	q = (n + 35) & 131064
	y = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(o)+base.I64_extend_i32_u(q)) <= v(y) {
		k = f
		l = o
		goto a
	}
	g = Fn59052(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	b = 0
d:
	if e == 0 {
		goto e
	}
	base.MemoryFill(m, b, i(0), e)
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(d)
	*H(p.Add(a, v(u(b))+2)) = h(c)
	r = 0
	*H(p.Add(a, u(b))) = h(r)
	s = b + 28
	*I(p.Add(a, v(u(b))+8)) = s
	*H(p.Add(a, v(u(b))+4)) = h(c)
	if d != 0 {
		goto f
	}
	t = r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = t
	return b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = l + q
	b = k + l
	goto d
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	k = g
	l = x
	goto a
b:
	return 0
f:
	t = s + c*20
	goto g
}
func Fn56678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, J, K, L, N, O, P, h, l, n, o, Q, R, S, T i
	var b, U, V, W, X, Y, Z, e, q, aa, r, ab, s, ac, ad, t i
	var w, ae, af, ag, ah, c, ai, aj, ak, al, am, an, f, x, ao, y i
	var ap, z, aq, ar, A, C, as, at, au, av, d, aw, ax, ay, az, aA i
	var aB, g, j, aC, aD, D, k, aE, aF, E, F, aG, aH i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, G+12, J, 4, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 184, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 53, 4)))
	l = 24
	n = 65280
	o = 8
	Q = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, N+16, h<<(uint(l)%32)|h&n<<(uint(o)%32)|(i(u(h)>>(uint(o)%32))&n|i(u(h)>>(uint(l)%32))), 2, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, u(l1)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 184, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 54, 1))))
	V = i(*B(p.Add(a, v(u(b))+53)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	if U|V|W|X != 0 {
		goto b
	}
	w = 0
c:
	ae = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, S+18, w, 2, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 184, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))))
	aj = i(*B(p.Add(a, v(u(c))+45)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if ai|aj|ak|al != 0 {
		goto d
	}
	C = 0
e:
	as = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, ag+20, C, 2, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 184, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 1))))
	ax = i(*B(p.Add(a, v(u(d))+45)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))))
	if aw|ax|ay|az != 0 {
		goto f
	}
	F = 0
g:
	aG = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, au+22, F, 2, aG)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		return
	}
a:
	return
b:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 57, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 58, 1))))
	e = b + Y<<8 + Z
	q = 0
h:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	r = 8
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	s = q + (aa<<(uint(r)%32) | ab) + -8
	ac = i(*B(p.Add(a, v(u(e))+2)))
	ad = i(*B(p.Add(a, v(u(e))+3)))
	t = ac<<(uint(r)%32) | ad
	if t != 0 {
		e = b + t
		q = s
		goto h
	}
	w = s
	goto c
d:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 1))))
	f = c + am<<8 + an
	x = 0
i:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	y = 8
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))))
	z = x + (ao<<(uint(y)%32) | ap) + -8
	aq = i(*B(p.Add(a, v(u(f))+2)))
	ar = i(*B(p.Add(a, v(u(f))+3)))
	A = aq<<(uint(y)%32) | ar
	if A != 0 {
		f = c + A
		x = z
		goto i
	}
	C = z
	goto e
f:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 50, 1))))
	g = d + aA<<8 + aB
	j = 0
j:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	D = aC<<8 | aD
	if u(j) < u(D) {
		goto k
	}
	k = j
l:
	aE = i(*B(p.Add(a, v(u(g))+2)))
	aF = i(*B(p.Add(a, v(u(g))+3)))
	E = aE<<8 | aF
	if E != 0 {
		g = d + E
		j = k
		goto j
	}
	F = k
	goto g
k:
	k = D
	goto l
}
func Fn56696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, q, r, d, s, e, f, g, h, j, c, k, t, w i
	var x, y, z, A, B, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	d = i(u(r)>>1) & 15
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if d != 0 {
		goto b
	}
	e = s & 131071
c:
	f = e + -47
	if u(f) < 24 {
		goto d
	}
	g = base.I32_div_u_s(f, i(24))
	h = 1
	if u(h) < u(g) {
		goto e
	}
	j = h
f:
	c = 39
	k = j
g:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = w + c
	x = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = x
	Fn56675(m, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(b))+8))
	A = *I(p.Add(a, v(u(b))+12))
	Fn54500(m, l1, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = k + -1
	if l != 0 {
		c = c + 24
		k = l
		goto g
	}
d:
	m.G0 = b + 16
	return
b:
	e = i(512) << (uint(d) % 32) & 130048
	goto c
e:
	j = g
	goto f
a:
	return
}
func Fn56901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, r i
	var c, s j
	_ = k
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	f = Fn56865(m, e+64, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(h+516)), 0, 4))) = f
	k = Fn56871(m, l0+4, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, o+64)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(s)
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
func Fn56951(m *base.Module, l0 int32) {
	a := m.M
	var b, h, e, c, k, f, d, l, n, o, q, g i
	var r j
	_ = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if h&240 != 32 {
		f = 0
		*I(p.Add(a, v(u(l0))+4)) = f
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 4)))
		*I(p.Add(a, v(u(l0))+8)) = d
		if d == f {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
		}
		*I(p.Add(a, v(u(b))+176)) = l0
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 180, 4)))
		if l != 0 {
		} else {
			*I(p.Add(a, v(u(b))+180)) = l0
		}
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+8)) = e
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 180, 4)))
		*I(p.Add(a, v(u(l0))+4)) = c
		if c == e {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
		}
		*I(p.Add(a, v(u(b))+180)) = l0
		k = *I(p.Add(a, v(u(b))+176))
		if k != 0 {
		} else {
			*I(p.Add(a, v(u(b))+176)) = l0
		}
	}
	n = 184
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(184), 4)))))
	q = o + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(184), 4))), u(q))
	g = *I(p.Add(a, u(l0)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 8)))
	*J(p.Add(a, v(u(g))+104)) = r + 1
	return
}
func Fn57023(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, h, j, k, b, l, n, o, q, f, r, s, t, g i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c&240 != 16 {
		goto e
	}
	d = *I(p.Add(a, v(u(l0))+28))
	e = *I(p.Add(a, v(u(l0))+20))
	Fn56998(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if c&14 != 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 364, 4)))
	if j != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 368, 4)))
	if k == 0 {
		goto c
	}
d:
	b = d
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 49, 1))))
	if l&1 == 0 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, u(b)))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(112), 4)))))
	if n != q {
		goto b
	}
	f = Fn57024(m, b, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	Fn57025(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, v(u(b))+28))
	if g != 0 {
		b = g
		goto f
	}
c:
	return
e:
	Fn58989(m, 939070, 512797, 3738)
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
g:
	Fn57026(m, b, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn57117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, H, K, d i
	var L, g, N, e, h, f, n, c, l, o, q, r, s, t, w, O j
	_ = G
	x = m.G0
	b = x - 16
	m.G0 = b
	Fn57118(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 583
	*I(p.Add(a, v(u(b))+8)) = 510257
	L = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = L
	Fn52839(m, l0+2688, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2720, 8)))
	Fn57116(m, l0, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(B))
	C = base.AtomicLoad32_8u(m, l0, i(2716))
	if C != 1 {
		goto b
	}
	D = 0
	base.AtomicStore32_8(m, l0, i(2716), D)
	E = *I(p.Add(a, v(u(l0))+2692))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = H + 1
b:
	if l1 == 0 {
		goto c
	}
	K = m.G0
	d = K - 16
	m.G0 = d
	N = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(g) <= v(N) {
		goto d
	}
	e = 100
	h = 1
	f = 4
e:
	if h != f {
		c = e
		l = f
		goto f
	}
	n = f + 4
	if 50001 <= e {
		goto g
	}
	c = e << 1
	l = n
f:
	if c < 1 {
		t = c
		w = l
		goto h
	}
	if v(c) < 9223372036000000 {
		goto i
	}
	o = 9223372036854775807
j:
	q = c
	r = l
	s = o
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = s
	Fn8052(m, d+8)
	a = m.M
	t = q
	w = r
h:
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(O) < v(g) {
		e = t
		h = h + 1
		f = w
		goto e
	}
d:
	m.G0 = d + 16
c:
	m.G0 = b + 16
	return
a:
	return
g:
	q = 100000
	r = n
	s = 100000000
	goto k
i:
	o = c * 1000
	goto j
}
func Fn57136(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var g, b, c, h, k, l i
	var e, n, d, o, f j
	g = m.G0
	b = g - 16
	m.G0 = b
	if v(l1) < 8192 {
		goto b
	}
	if u(base.I32_wrap_i64(l1)&508+-508) <= 4294966799 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	e = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(64), 8)))))
	if -1 < e {
		d = e
		goto c
	}
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(72), 8)))))
	d = n
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l1
	o = base.I64_div_u_s(d, j(496))
	f = d + o<<4 + 12
	*J(p.Add(a, u(b))) = f
	if v(f) < v(l1) {
		goto d
	}
	Fn57116(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = b + 16
	return
d:
	Fn57137(m, b+8, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1426842, 508444, 71)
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
func Fn57140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, o, q, r, d, h, k, s i
	var l, t, n, w, e, x, y j
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 9223372036854775807
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2492, 4)))
	if f != 0 {
		goto b
	}
	k = 0
c:
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < n {
		e = n
		goto d
	}
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	e = w
d:
	x = *J(p.Add(a, u(l1)))
	y = base.I64_div_u_s(e, j(496))
	if v(x) <= v(e+y<<4+12) {
		goto e
	}
	Fn58989(m, 260172, 508444, 108)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = f
	g = 0
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	l = m.T0[q].(func(*base.Module, i) j)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	t = *J(p.Add(a, u(l1)))
	if v(t) <= v(l) {
		d = g
		goto g
	}
	*J(p.Add(a, u(l1))) = l
	d = c
g:
	h = *I(p.Add(a, u(b)))
	if h != 0 {
		b = h
		g = d
		goto f
	}
	k = d
	goto c
a:
	return 0
e:
	return k
}
func Fn57264(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z j
	_ = s
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2037
	*I(p.Add(a, v(u(b))+8)) = 507661
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	Fn52839(m, l0+1856, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1888, 4)))
	z = Fn57690(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+1792))
	Fn57688(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1856), 4))), u(l))
	n = base.AtomicLoad32_8u(m, l0, i(1884))
	if n != 1 {
		goto b
	}
	o = 0
	base.AtomicStore32_8(m, l0, i(1884), o)
	q = *I(p.Add(a, v(u(l0))+1860))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = t + 1
b:
	w = *I(p.Add(a, v(u(l0))+1888))
	Fn57679(m, w, z)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn57387(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h, l, n, o, q, r, s, t, w i
	var x j
	_ = s
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn57388(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 260
	*I(p.Add(a, v(u(b))+8)) = 518255
	x = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = x
	c = l0 + 20
	Fn52839(m, c, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn57691(m, l0+56)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn57691(m, l0+52)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = 0
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(l))
	n = base.AtomicLoad32_8u(m, l0, i(48))
	if n != 1 {
		goto b
	}
	o = 0
	base.AtomicStore32_8(m, l0, i(48), o)
	q = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = t + 1
b:
	Fn53150(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn57621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, j, k, e i
	_ = j
	f = m.G0
	b = f - 96
	m.G0 = b
	g = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4))) = 58
	h = m.G4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c != 44 {
		goto a
	}
b:
	e = 1504
c:
	m.G0 = b + 96
	return e
a:
	if c == 54 {
		goto b
	}
	d = 0
	j = Fn57589(m, l0, 140831, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = 1000
		goto c
	}
	return 0
}
func Fn57694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N j
	_ = E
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[33]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
}
func Fn57754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, h, o, t, q, r, e, c, f, s, w, x, y, l, g, z i
	var A, d, L, C, D, N, O, P, E, Q, R, F, G i
	var H, S, T, U, V, n j
	_ = N
	K = m.G0
	h = K - 16
	m.G0 = h
	o = 18425188
	t = *I(p.Add(a, base.MemoryEA(m, 18425184, 4, 4)))
	if t != 0 {
		goto d
	}
	l = o
	g = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z != 0 {
		F = z
		G = 0
		goto e
	}
	A = 1
	d = Fn56524(m, 18425184, A, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = V
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = n
	D = 0
	*I(p.Add(a, v(u(d))+40)) = D
	*J(p.Add(a, v(u(d))+32)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = n
	N = 18425184
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = n
	*I(p.Add(a, v(u(d))+8)) = O
	*I(p.Add(a, u(g))) = d
	P = *I(p.Add(a, k[40]))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if E == D {
		goto g
	}
	*I(p.Add(a, k[40])) = E
g:
	Q = *I(p.Add(a, k[41]))
	Fn13373(m, Q, d)
	a = m.M
	R = *I(p.Add(a, base.MemoryEA(m, 18425184, 8, 4)))
	*I(p.Add(a, k[42])) = R + 1
	F = d
	G = A
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(G)
	*I(p.Add(a, u(l0))) = F
	m.G0 = h + 16
	return
d:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	q = *I(p.Add(a, u(l1)))
	e = o
	f = t
	r = e
	c = f
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(q) < u(s) {
		goto h
	}
	if q != s {
		goto c
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(S) <= v(H) {
		goto c
	}
h:
	w = *I(p.Add(a, u(c)))
	if w != 0 {
		e = c
		f = w
		r = e
		c = f
		goto b
	}
	l = c
	g = c
	goto a
i:
	l = c
	g = x
	goto a
c:
	if u(s) < u(q) {
		goto j
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(H) <= v(T) {
		l = c
		g = r
		goto a
	}
j:
	x = c + 4
	y = *I(p.Add(a, v(u(c))+4))
	if y != 0 {
		e = x
		f = y
		r = e
		c = f
		goto b
	}
	goto i
f:
	return
}
func Fn57841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, g, c, d, o, h, q, r, j, s, e, f, k, l, b i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch n + -14 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	Fn58989(m, 868912, 504821, 110)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 1
a:
	return b
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if r != 96 {
		goto c
	}
	if l2 != 0 {
		goto f
	}
	return 0
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g == 0 {
		goto c
	}
	c = g
g:
	d = Fn57841(m, c, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d == 0 {
		b = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h == 0 {
		b = d
		goto a
	}
	c = h
	goto g
b:
	return 0
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	e = s
	f = l2 + -1
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = base.B2i32(j == k)
	if j == k {
		b = l
		goto a
	}
	if f != 0 {
		e = e + 424
		f = f + -1
		goto h
	}
	b = l
	goto a
}
func Fn57849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, f, r, g, h, s, t, c, d, j, e, l, b, v, n, w i
	var o i
	_, _ = t, v
	q = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18425456, 4)))
	if f == q {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18425464, 4)))
	c = f
	d = r
b:
	j = *I(p.Add(a, k[44]))
	e = j + l1
	if u(e) <= u(d) {
		o = c
		goto c
	}
	l = d
d:
	b = l << 1
	if u(b) < u(e) {
		l = b
		goto d
	}
	v = 0
	*I(p.Add(a, k[45])) = b
	n = Fn9061(m, c, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	*I(p.Add(a, k[43])) = n
	o = n
c:
	if l1 == 0 {
		goto f
	}
	base.MemoryCopy(m, o+j, l0, l1)
f:
	*I(p.Add(a, k[44])) = e
	return
a:
	g = 1
	h = Fn9055(m, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		*I(p.Add(a, base.MemoryEA(m, 0, 18425464, 4))) = 1
		*I(p.Add(a, k[43])) = h
		c = h
		d = g
		goto b
	}
e:
	return
}
func Fn57992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, e, g, c, o, q, j, k, r, s, l, t, n, b i
	d = 0
	f = l0 + 38
	if u(l1) < u(f) {
		b = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(e) < 2 {
		b = d
		goto a
	}
	g = l0 + e + -8
	if u(g) < u(l1+1) {
		b = d
		goto a
	}
	c = 0
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if o < c {
		goto b
	}
	q = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(q)
	j = i(*B(p.Add(a, u(l1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(j)
	return base.B2i32(j != 0)
a:
	return b
b:
	k = l1 + -1
	if u(k) < u(f) {
		b = c
		goto a
	}
	if u(e) < 3 {
		b = c
		goto a
	}
	if u(g) < u(l1+1) {
		b = c
		goto a
	}
	r = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(r)
	s = i(*B(p.Add(a, u(l1))))
	l = s & 127 << 8
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(l)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	n = l | t
	*H(p.Add(a, u(l2))) = h(n)
	b = base.B2i32(u(n+-1) < 1022)
	goto a
}
func Fn58060(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, j, q, r, k, s, t, w, x, y, z, l, A, C, D i
	var f, g, n, h, E, F, o, G, H, J, d i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == c {
		d = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(q) <= u(j) {
		d = c
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	t = i(*B(p.Add(a, v(u(l0))+8)))
	if t != 1 {
		f = e
		g = j
		n = k
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if y == A {
		d = c
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, v(u(l0))+16))
	f = l
	g = D
	n = C
b:
	h = s + r*20
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))) = b(E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	o = g << 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = G
	H = *I(p.Add(a, u(f)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+o)), 0, 4)))
	*I(p.Add(a, u(h))) = J
	*I(p.Add(a, v(u(l0))+16)) = g + 1
	d = n
a:
	return d
c:
	return 0
}
func Fn58099(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, o, e, q, f, b, r, g, c, s, t, w, x, y, z i
	var A, B, C, h, D, k, E i
	var l j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if d != 0 {
		k = d
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l0))+24))
	e = Fn58097(m, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = e
	f = 0
	b = Fn59055(m, f, 128, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	g = b + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	c = b + 24
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = s
	*I(p.Add(a, u(g))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	w = t + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(w))
c:
	x = *I(p.Add(a, v(u(l0))+52))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = b
	z = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, v(u(l0))+24))
	B = Fn57815(m, e, z, A, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4))) = 1
	D = *I(p.Add(a, v(u(l0))+52))
	k = D
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 4)))
	return E
a:
	return 0
}
func Fn58165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, n, e, f, o, q, g, w, x, k, l, b, r, s, t i
	var y j
	c = l1
	d = l2
	n = (d + c) * 20
	e = n + 28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	q = (n + 35) & 262136
	y = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(o)+base.I64_extend_i32_u(q)) <= v(y) {
		k = f
		l = o
		goto a
	}
	g = Fn59052(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	b = 0
d:
	if e == 0 {
		goto e
	}
	base.MemoryFill(m, b, i(0), e)
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(d)
	*H(p.Add(a, v(u(b))+2)) = h(c)
	r = 0
	*H(p.Add(a, u(b))) = h(r)
	s = b + 28
	*I(p.Add(a, v(u(b))+8)) = s
	*H(p.Add(a, v(u(b))+4)) = h(c)
	if d != 0 {
		goto f
	}
	t = r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = t
	return b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = l + q
	b = k + l
	goto d
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	k = g
	l = x
	goto a
b:
	return 0
f:
	t = s + c*20
	goto g
}
func Fn59005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, k, c, e, f, l, n, o, q, r, s, b, g, h, t i
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 4294967296
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	if d == k {
		return 1
	}
	c = d
a:
	*I(p.Add(a, u(l1))) = c
	e = c + 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+16))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, f, l2, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	b = n
d:
	*I(p.Add(a, v(u(l1))+4)) = b
	if b <= 0 {
		goto e
	}
	g = 8
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4)))
	t = *I(p.Add(a, u(l0)))
	if h != t {
		c = h
		goto a
	}
	return b
b:
	q = *I(p.Add(a, v(u(l0))+12))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l2, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto d
	}
c:
	return 0
e:
	if !(b <= -1) {
		return 0
	}
	g = 4
	goto f
}
func Fn59136(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, q, c, r, s, t, g, h, j, w, e, k, x, y i
	var l, n, o i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	f = l0 + 260
	q = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 100, 4)))
	if c < d {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c <= r {
		h = d
		j = c
		goto a
	}
c:
	s = Fn60656(m, b, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s != 0 {
		goto e
	}
	e = 0
f:
	k = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if k < x {
		o = k
		goto g
	}
	y = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 100, 4)))
	if l < 3 {
		goto b
	}
	n = l<<3 + -16
	if n == 0 {
		goto b
	}
	base.MemoryFill(m, e+16, i(255), n)
b:
	o = e
g:
	return o
a:
	*I(p.Add(a, v(u(b))+4)) = j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = w + h<<3
	goto f
e:
	g = *I(p.Add(a, v(u(b))+4))
	h = g
	j = g + c
	goto a
d:
	return 0
}
func Fn59282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C j
	_, _, _ = r, y, A
	d = m.G0
	b = d - 208
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = 0
	*I(p.Add(a, v(u(b))+36)) = b + 40
	*I(p.Add(a, v(u(b))+4)) = 11206688
	k = Fn59366(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = Fn59367(m, b+4, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = Fn59264(m, c, g, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	A = Fn59370(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 208
		return t
	}
a:
	return 0
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = Fn59370(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
}
func Fn59359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, b, h, k, l, d, c, n, o, q, r, s, t, w i
	var x j
	_, _ = h, t
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < f {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if g != 0 {
		goto d
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto e
	}
	h = Fn59114(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn60393(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	*I(p.Add(a, u(l1))) = 0
	return
f:
	*I(p.Add(a, u(l1))) = o
	return
g:
	*I(p.Add(a, u(l2))) = 7
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 0 {
		goto h
	}
	c = Fn60392(m, 56)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	o = Fn59361(m, c, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	goto f
a:
	return
h:
	t = Fn59299(m, d, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
i:
	r = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn60393(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn59481(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, l, c, n, o, q, d, r, e, s, f, t i
	Fn60173(m, 18526348)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526144, 4))) = 24504
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(18526372), 4)))))
	Fn8040(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn60392(m, 56)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(o)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = c + 9
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = d
	r = *I(p.Add(a, u(c)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(d)
	*I(p.Add(a, k[46])) = c
	e = Fn9252(m, 823287)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	f = 9359917
d:
	Fn59482(m, f, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 7
	q = 0
	*I(p.Add(a, k[46])) = q
	return
c:
	f = e
	goto d
}
func Fn59553(m *base.Module, l0 float32) float32 {
	var k, d, Y, C, D, Z, a, J, aa, w, ab, ac, ad, r, ae, af f
	var K, ag, ah, ai, L, l, e, aj, E, F, ak, b, M, al, x, am f
	var an, ao, s, ap, aq, N, ar, as, at, O, h, g, au, G, H, av f
	var c, P, aw, y, ax, ay, az, t, aA, aB, Q, aC, aD, aE, R, j f
	var v, aF f
	var I, S, z, aG, T, n, aH, U, A, aI, V, o, aJ, W, B, aK i
	var X, q, aL i
	k = base.F32_abs(l0)
	I = base.I32_reinterpret_f32(k)
	if u(I) < 1057791829 {
		goto q
	}
	if u(I) < 1092616193 {
		goto r
	}
	v = base.F32_add(base.F32_div(f(0), k), f(1))
d:
	if base.I32_reinterpret_f32(l0) < 0 {
		goto s
	}
	aF = v
t:
	return aF
q:
	if u(I) < 1048757625 {
		goto u
	}
	e = base.F32_add(k, k)
	U = base.I32_reinterpret_f32(e)
	A = U & 2147483647
	if u(A) < 1100331076 {
		goto v
	}
	if 2139095040 < u(A) {
		O = e
		goto e
	}
	if 0 <= U {
		goto w
	}
	h = f(-1)
a:
	v = base.F32_div(h, base.F32_add(h, f(2)))
	goto d
r:
	d = base.F32_add(k, k)
	S = base.I32_reinterpret_f32(d)
	z = S & 2147483647
	if u(z) < 1100331076 {
		goto x
	}
	if 2139095040 < u(z) {
		L = d
		goto f
	}
	if 0 <= S {
		goto y
	}
	l = f(-1)
b:
	v = base.F32_sub(f(1), base.F32_div(f(2), base.F32_add(l, f(2))))
	goto d
f:
	l = L
	goto b
k:
	aa = base.F32_mul(a, f(0.5))
	w = base.F32_mul(a, aa)
	ab = base.F32_add(base.F32_mul(w, base.F32_add(base.F32_mul(w, f(0.001580717)), f(-0.033333212))), f(1))
	ac = base.F32_sub(f(3), base.F32_mul(ab, aa))
	ad = base.F32_mul(w, base.F32_div(base.F32_sub(ab, ac), base.F32_sub(f(6), base.F32_mul(a, ac))))
	if n != 0 {
		goto z
	}
	l = base.F32_sub(a, base.F32_sub(base.F32_mul(a, ad), w))
	goto b
A:
	if u(z) < 855638016 {
		L = d
		goto f
	}
	a = d
	n = 0
	J = f(0)
	goto k
g:
	Z = base.F32_sub(C, D)
	a = Z
	n = T
	J = base.F32_sub(base.F32_sub(C, Z), D)
	goto k
l:
	aG = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(d, f(1.442695)), base.F32_copysign(f(0.5), d)))
	Y = base.F32_convert_i32_s(aG)
	T = aG
	C = base.F32_add(d, base.F32_mul(Y, f(-0.6931381)))
	D = base.F32_mul(Y, f(9.058001e-06))
	goto g
x:
	if u(z) < 1051816473 {
		goto A
	}
	if 1065686417 < u(z) {
		goto l
	}
	if S < 0 {
		goto B
	}
	T = 1
	C = base.F32_add(d, f(-0.6931381))
	D = f(9.058001e-06)
	goto g
y:
	if base.F32_gt(d, f(88.72168)) == 0 {
		goto l
	}
	l = base.F32_mul(d, f(1.7014118e+38))
	goto b
B:
	T = -1
	C = base.F32_add(d, f(0.6931381))
	D = f(-9.058001e-06)
	goto g
z:
	r = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(ad, J)), J), w)
	switch n + 1 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
	aH = n << 23
	af = base.F32_reinterpret_i32(aH + 1065353216)
	if u(n) < 57 {
		goto E
	}
	K = base.F32_add(base.F32_sub(a, r), f(1))
	if n == 128 {
		goto F
	}
	ag = base.F32_mul(K, af)
G:
	l = base.F32_add(ag, f(-1))
	goto b
D:
	if base.F32_lt(a, f(-0.25)) == 0 {
		goto H
	}
	l = base.F32_mul(base.F32_sub(r, base.F32_add(a, f(0.5))), f(-2))
	goto b
C:
	l = base.F32_add(base.F32_mul(base.F32_sub(a, r), f(0.5)), f(-0.5))
	goto b
H:
	ae = base.F32_sub(a, r)
	l = base.F32_add(base.F32_add(ae, ae), f(1))
	goto b
E:
	ah = base.F32_reinterpret_i32(1065353216 - aH)
	if 22 < u(n) {
		goto I
	}
	ai = base.F32_add(base.F32_sub(f(1), ah), base.F32_sub(a, r))
J:
	L = base.F32_mul(ai, af)
	goto f
F:
	ag = base.F32_mul(base.F32_add(K, K), f(1.7014118e+38))
	goto G
I:
	ai = base.F32_add(base.F32_sub(a, base.F32_add(r, ah)), f(1))
	goto J
u:
	if u(I) < 8388608 {
		v = k
		goto d
	}
	g = base.F32_mul(k, f(-2))
	W = base.I32_reinterpret_f32(g)
	B = W & 2147483647
	if u(B) < 1100331076 {
		goto K
	}
	if 2139095040 < u(B) {
		R = g
		goto h
	}
	if 0 <= W {
		goto L
	}
	j = f(-1)
c:
	v = base.F32_div(base.F32_neg(j), base.F32_add(j, f(2)))
	goto d
e:
	h = O
	goto a
m:
	al = base.F32_mul(b, f(0.5))
	x = base.F32_mul(b, al)
	am = base.F32_add(base.F32_mul(x, base.F32_add(base.F32_mul(x, f(0.001580717)), f(-0.033333212))), f(1))
	an = base.F32_sub(f(3), base.F32_mul(am, al))
	ao = base.F32_mul(x, base.F32_div(base.F32_sub(am, an), base.F32_sub(f(6), base.F32_mul(b, an))))
	if o != 0 {
		goto M
	}
	h = base.F32_sub(b, base.F32_sub(base.F32_mul(b, ao), x))
	goto a
N:
	if u(A) < 855638016 {
		O = e
		goto e
	}
	b = e
	o = 0
	M = f(0)
	goto m
i:
	ak = base.F32_sub(E, F)
	b = ak
	o = V
	M = base.F32_sub(base.F32_sub(E, ak), F)
	goto m
n:
	aI = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(e, f(1.442695)), base.F32_copysign(f(0.5), e)))
	aj = base.F32_convert_i32_s(aI)
	V = aI
	E = base.F32_add(e, base.F32_mul(aj, f(-0.6931381)))
	F = base.F32_mul(aj, f(9.058001e-06))
	goto i
v:
	if u(A) < 1051816473 {
		goto N
	}
	if 1065686417 < u(A) {
		goto n
	}
	if U < 0 {
		goto O
	}
	V = 1
	E = base.F32_add(e, f(-0.6931381))
	F = f(9.058001e-06)
	goto i
w:
	if base.F32_gt(e, f(88.72168)) == 0 {
		goto n
	}
	h = base.F32_mul(e, f(1.7014118e+38))
	goto a
O:
	V = -1
	E = base.F32_add(e, f(0.6931381))
	F = f(-9.058001e-06)
	goto i
M:
	s = base.F32_sub(base.F32_sub(base.F32_mul(b, base.F32_sub(ao, M)), M), x)
	switch o + 1 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	aJ = o << 23
	aq = base.F32_reinterpret_i32(aJ + 1065353216)
	if u(o) < 57 {
		goto R
	}
	N = base.F32_add(base.F32_sub(b, s), f(1))
	if o == 128 {
		goto S
	}
	ar = base.F32_mul(N, aq)
T:
	h = base.F32_add(ar, f(-1))
	goto a
Q:
	if base.F32_lt(b, f(-0.25)) == 0 {
		goto U
	}
	h = base.F32_mul(base.F32_sub(s, base.F32_add(b, f(0.5))), f(-2))
	goto a
P:
	h = base.F32_add(base.F32_mul(base.F32_sub(b, s), f(0.5)), f(-0.5))
	goto a
U:
	ap = base.F32_sub(b, s)
	h = base.F32_add(base.F32_add(ap, ap), f(1))
	goto a
R:
	as = base.F32_reinterpret_i32(1065353216 - aJ)
	if 22 < u(o) {
		goto V
	}
	at = base.F32_add(base.F32_sub(f(1), as), base.F32_sub(b, s))
W:
	O = base.F32_mul(at, aq)
	goto e
S:
	ar = base.F32_mul(base.F32_add(N, N), f(1.7014118e+38))
	goto T
V:
	at = base.F32_add(base.F32_sub(b, base.F32_add(s, as)), f(1))
	goto W
h:
	j = R
	goto c
o:
	aw = base.F32_mul(c, f(0.5))
	y = base.F32_mul(c, aw)
	ax = base.F32_add(base.F32_mul(y, base.F32_add(base.F32_mul(y, f(0.001580717)), f(-0.033333212))), f(1))
	ay = base.F32_sub(f(3), base.F32_mul(ax, aw))
	az = base.F32_mul(y, base.F32_div(base.F32_sub(ax, ay), base.F32_sub(f(6), base.F32_mul(c, ay))))
	if q != 0 {
		goto X
	}
	j = base.F32_sub(c, base.F32_sub(base.F32_mul(c, az), y))
	goto c
Y:
	if u(B) < 855638016 {
		R = g
		goto h
	}
	c = g
	q = 0
	P = f(0)
	goto o
j:
	av = base.F32_sub(G, H)
	c = av
	q = X
	P = base.F32_sub(base.F32_sub(G, av), H)
	goto o
p:
	aK = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(g, f(1.442695)), base.F32_copysign(f(0.5), g)))
	au = base.F32_convert_i32_s(aK)
	X = aK
	G = base.F32_add(g, base.F32_mul(au, f(-0.6931381)))
	H = base.F32_mul(au, f(9.058001e-06))
	goto j
K:
	if u(B) < 1051816473 {
		goto Y
	}
	if 1065686417 < u(B) {
		goto p
	}
	if W < 0 {
		goto Z
	}
	X = 1
	G = base.F32_add(g, f(-0.6931381))
	H = f(9.058001e-06)
	goto j
L:
	if base.F32_gt(g, f(88.72168)) == 0 {
		goto p
	}
	j = base.F32_mul(g, f(1.7014118e+38))
	goto c
Z:
	X = -1
	G = base.F32_add(g, f(0.6931381))
	H = f(-9.058001e-06)
	goto j
X:
	t = base.F32_sub(base.F32_sub(base.F32_mul(c, base.F32_sub(az, P)), P), y)
	switch q + 1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	aL = q << 23
	aB = base.F32_reinterpret_i32(aL + 1065353216)
	if u(q) < 57 {
		goto ac
	}
	Q = base.F32_add(base.F32_sub(c, t), f(1))
	if q == 128 {
		goto ad
	}
	aC = base.F32_mul(Q, aB)
ae:
	j = base.F32_add(aC, f(-1))
	goto c
ab:
	if base.F32_lt(c, f(-0.25)) == 0 {
		goto af
	}
	j = base.F32_mul(base.F32_sub(t, base.F32_add(c, f(0.5))), f(-2))
	goto c
aa:
	j = base.F32_add(base.F32_mul(base.F32_sub(c, t), f(0.5)), f(-0.5))
	goto c
af:
	aA = base.F32_sub(c, t)
	j = base.F32_add(base.F32_add(aA, aA), f(1))
	goto c
ac:
	aD = base.F32_reinterpret_i32(1065353216 - aL)
	if 22 < u(q) {
		goto ag
	}
	aE = base.F32_add(base.F32_sub(f(1), aD), base.F32_sub(c, t))
ah:
	R = base.F32_mul(aE, aB)
	goto h
ad:
	aC = base.F32_mul(base.F32_add(Q, Q), f(1.7014118e+38))
	goto ae
ag:
	aE = base.F32_add(base.F32_sub(c, base.F32_add(t, aD)), f(1))
	goto ah
s:
	aF = base.F32_neg(v)
	goto t
}
func Fn59910(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 4876
			} else {
				f = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
				g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+f<<1)), 11355840, 2))))
				b = g<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11355840, 2))))
			b = e<<2 + l0&31
		}
	} else {
		d = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
		b = d<<2 + l0&31
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11355840, 2))))
	return h
}
func Fn59940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, c, n, o, q, r, d, e, f, g, s, t, j i
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = l - l1
	if 64511 < c {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	j = q
c:
	m.G0 = b + 16
	return j
a:
	d = i(u(c) >> 16)
	if 67043327 < u(c) {
		goto d
	}
	e = d | -1024
	f = b + 12
	g = 2
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(c)
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 2))) = h(e)
	s = Fn59933(m, l0, b+10, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = s
		goto c
	}
b:
	return 0
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(d)
	e = 65535
	f = b + 14
	g = 3
	goto e
}
func Fn60011(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, d, f, g, h, j, a, k, l, n, b i
	e = 65535
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d < f {
		b = e
		goto a
	}
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g <= d {
		b = e
		goto a
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = h + d<<1
	a = i(*H(p.Add(c, base.MemoryEA(m, v(u(j)), 0, 2))))
	if a&63488 != 55296 {
		b = a
		goto a
	}
	if a&1024 != 0 {
		goto b
	}
	k = d + 1
	if k == g {
		b = a
		goto a
	}
	l = i(*H(p.Add(c, base.MemoryEA(m, v(u(h+k<<1)), 0, 2))))
	if l&64512 != 56320 {
		b = a
		goto a
	}
	return a<<10 + l + -56613888
a:
	return b
b:
	if d <= f {
		b = a
		goto a
	}
	n = i(*H(p.Add(c, base.MemoryEA(m, v(u(j+-2)), 0, 2))))
	if n&64512 != 55296 {
		b = a
		goto a
	}
	b = a + n<<10 + -56613888
	goto a
}
func Fn60021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, e, r, f, g, c, h, j, s, d, k, l, t, n, w i
	var o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))))
	if q != 0 {
		e = 128
	} else {
		e = 2040
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+l1>>14<<1+e)), 0, 2))))
	f = i(*T(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l1)>>8)&62+r<<1)), 0, 2))))
	g = f & 65535
	c = i(u(l1) >> 4)
	h = c & 31
	if f < 0 {
		d = 1
		k = 2
		l = b + g&32767<<(uint(d)%32) + c&24<<(uint(d)%32) + i(u(h)>>(uint(k)%32))&6
		t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
		n = c & 7 << (uint(d) % 32)
		w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+n)), 2, 2))))
		o = t<<(uint(n+k)%32)&196608 | w
	} else {
		j = 1
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+h<<(uint(j)%32)+g<<(uint(j)%32))), 0, 2))))
		o = s
	}
	return o + l1&15
}
func Fn60330(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, j, f, c, g, k, e, l, n, o, q, r, s, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = j
b:
	c = f + 1
	if c < h {
		goto c
	}
	g = -1
d:
	k = 1
	e = g + k
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+g+k)), 0, 1))))
	if l == 0 {
		g = e
		goto d
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+12)) = e
	o = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = o + -1
	return h - j + e
a:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(r)
	s = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = c
	t = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = t + -1
	return c - s
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+f+1)), 0, 1))))
	if q == 0 {
		f = c
		goto b
	}
	goto a
	goto a
}
func Fn60376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, h, j, w, x, e, f, k, y, d, l, g, n, o, q, r i
	var s, t, a i
	c = -1
	if l3 == 0 {
		a = c
		goto a
	}
	if l2 < 0 {
		a = c
		goto a
	}
	if l1 == 0 {
		a = c
		goto a
	}
	h = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if h&1 != 0 {
		a = c
		goto a
	}
	j = -1
	if j < l3 {
		goto b
	}
	w = i(*H(p.Add(b, base.MemoryEA(m, v(u(l1+l2<<1)), 0, 2))))
	if w == 0 {
		a = j
		goto a
	}
b:
	x = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = base.I32_extend16_s(h)
	if e&2 != 0 {
		goto c
	}
	f = x
d:
	k = 0
	y = *I(p.Add(b, v(u(l0))+8))
	if e < k {
		goto e
	}
	d = e >> 5
f:
	if l4 < d {
		goto g
	}
	l = d
h:
	if l4 < 0 {
		goto i
	}
	g = l
j:
	n = d - g
	if l5 < n {
		goto k
	}
	o = n
l:
	if l5 < 0 {
		goto m
	}
	q = o
n:
	r = 1
	s = Fn60547(m, f+g<<1, q, l1+l2<<(uint(r)%32), l3)
	b = m.M
	if s != 0 {
		goto o
	}
	t = -1
p:
	a = t
a:
	return a
c:
	f = l0 + 6
	goto d
e:
	d = y
	goto f
g:
	l = l4
	goto h
i:
	g = k
	goto j
k:
	o = l5
	goto l
m:
	q = 0
	goto n
o:
	t = (s - f) >> (uint(r) % 32)
	goto p
}
func Fn60472(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, q, r, s, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 0 < c {
		goto b
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18527504), 4)))))
	if d == 2 {
		goto c
	}
	e = Fn60174(m, 18527504)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	g = 0
	h = Fn60051(m, 24963, 24964, g, 4, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18527512, 4))) = h
	Fn60173(m, 18526348)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*I(p.Add(a, k[47])) = 24965
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18526372), 4)))))
	Fn8040(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, k[48])) = r
	Fn60175(m, 18527504)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18527508, 4)))
	if b < 1 {
		goto b
	}
	*I(p.Add(a, u(l0))) = b
	goto b
a:
	return
}
func Fn60503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, h, f, n, o, j, q, r, s, k, t, g, c, d, e i
	b = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if b < l {
		c = b
		d = b
		e = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = h & 268435455
	switch i(u(h)>>28) + -8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*I(p.Add(a, u(l2))) = 17
d:
	g = 0
	c = g
	d = g
	e = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	return
c:
	r = *I(p.Add(a, v(u(l1))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	k = s + f<<1
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	c = k + 2
	d = 0
	e = t
	goto a
b:
	if f == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	j = o + f<<2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = 0
	d = j + 4
	e = q
	goto a
}
func Fn60621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, e, h, f, j, k, l, n, o, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l2
	*I(p.Add(a, v(u(l0))+16)) = l1
	d = 0
	*I(p.Add(a, v(u(l0))+12)) = d
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 11535540
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if d < g {
		goto a
	}
	if u(l3+-536870912) < 3758096385 {
		goto b
	}
	b = l3
c:
	e = b << 2
	h = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if f == h {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	k = m.T0[f].(func(*base.Module, i, i) i)(m, j, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	c = k
f:
	*I(p.Add(a, v(u(l0))+12)) = c
	if c != 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = 7
	return l0
a:
	return l0
b:
	b = 8
	goto c
d:
	n = Fn9055(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto f
	}
e:
	return 0
g:
	*I(p.Add(a, v(u(l0))+8)) = b
	goto a
}
func Fn61592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, j, k, l, n, o, q, d, r, s, t i
	var w, x i
	_, _, _, _, _, _, _, _, _ = e, f, g, h, l, n, q, s, t
	c = 0
	b = 1
	base.AtomicStore32_8(m, l0, c, b)
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(b)))
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(b)))
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(l1)))
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), base.Ui32(l1)))
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	if j == c {
		goto a
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4)))))
	if !(u(k) < u(l1)) {
		l = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), base.Ui32(i(1))))
		n = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), base.Ui32(l1)))
		return 0
	}
a:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	if o == 0 {
		d = b
		goto b
	}
	q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), base.Ui32(i(1))))
	d = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4)))))
	if !(u(r) < u(l1)) {
		s = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), base.Ui32(l1)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
		return l2
	}
	t = 32
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = l1 - w
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(x))
	return l2
}
func Fn61683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, q, g, f, r, s, t, w, h, j, c, k, x, y, l i
	var z, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(q) {
		o = -1
	} else {
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
		f = *I(p.Add(a, v(u(l0))+20))
		r = *I(p.Add(a, u(e)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
		if s == g {
			c = f
			k = d
		} else {
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if t == 0 {
			} else {
				w = 1
				*B(p.Add(a, u(l2))) = b(w)
			}
			h = d + -1
			*I(p.Add(a, v(u(l0))+24)) = h
			j = f + 1
			*I(p.Add(a, v(u(l0))+20)) = j
			c = j
			k = h
		}
		x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		l = k + -3
		*I(p.Add(a, v(u(l0))+24)) = l
		*I(p.Add(a, v(u(l0))+20)) = c + 3
		*I(p.Add(a, v(u(l0))+16)) = e + 24
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = z + 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = x | y<<16
		if l != 0 {
			n = 0
		} else {
			n = l1
		}
		o = n
	}
	return o
}
func Fn61815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, c, g, h, k, l, n, o, q, r, s i
	var t, e j
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn61816(m, 18547316, d+12, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l0
		t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		*J(p.Add(a, v(u(c))+16)) = t
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
		*J(p.Add(a, v(u(c))+48)) = -1
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
		*J(p.Add(a, v(u(c))+32)) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
		*B(p.Add(a, v(u(c))+8)) = b(k)
		l = 0
		n = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
		o = h & n
		*B(p.Add(a, u(c))) = b(o)
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		r = q&-4 + 6
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(r))
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if s&1 == l {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = c
		}
	}
	m.G0 = d + 16
	return c
}
func Fn61876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, N, d, e, f, k, ap, O, P, l, r, s, n, aq, ar, as i
	var at, au, av, Q, aw, ax, ay, R, az, aA, aB, aC, aD, aE, aF, y i
	var aG, S, aH, aI, aJ, z, A, T, aK, V, W, X, Y, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, Z, aU, aV, aW, aa, aX, aY, aZ, a0, a1 i
	var a2, a3, C, a4, ab, a5, a6, a7, D, E, ac, a8, ad, ae, af, ag i
	var a9, ba, bb, bc, t, ah, c, g, h, bd, ai, aj, ak, al, o, be i
	var bf, bg, bh, bi, bj, bk, bl, am, an, q, bm, bn, bo, bp, bq, br i
	var bs, bt, F, bu, bv, bw, G, bx, by, bz, H, bA, bB, bC, K, bD i
	var bE, bF, L, ao i
	var w j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aq, ar, as, at, au, av, aw, ax, ay, aA, aB, aC, aD, aE, aF, aG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, be, bf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bg, bh, bi, bj, bm, bn, bo, bp, bq, br, bu, bv, bw, bx, by, bz
	_, _, _, _, _, _ = bA, bB, bC, bD, bE, bF
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	N = l1 + x*36
	if l0 != 0 {
		if x == 0 {
		} else {
			c = l1
			g = l2
			h = l3
			for {
				bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				if bd != 1 {
				} else {
					ai = 1
					aj = 0
					base.AtomicStore32_8(m, g, aj, ai)
					base.AtomicStore32_8(m, h, aj, ai)
					ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
					al = *I(p.Add(a, v(u(c))+4))
					if u(ak) < u(al) {
						o = ak
					} else {
						o = al
					}
					if o == 0 {
					} else {
						be = 4
						bf = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(o)))
						bg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(o)))
						bh = 8
						bi = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4))), base.Ui32(o)))
						bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(8), 4))), base.Ui32(o)))
						bk = *I(p.Add(a, v(u(c))+4))
						*I(p.Add(a, v(u(c))+4)) = bk - o
						bl = *I(p.Add(a, v(u(c))+8))
						*I(p.Add(a, v(u(c))+8)) = bl - o
					}
					am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					an = *I(p.Add(a, v(u(c))+12))
					if u(am) < u(an) {
						q = am
					} else {
						q = an
					}
					if q == 0 {
					} else {
						bm = 12
						bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), base.Ui32(q)))
						bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(12), 4))), base.Ui32(q)))
						bp = 16
						bq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(16), 4))), base.Ui32(q)))
						br = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(16), 4))), base.Ui32(q)))
						bs = *I(p.Add(a, v(u(c))+12))
						*I(p.Add(a, v(u(c))+12)) = bs - q
						bt = *I(p.Add(a, v(u(c))+16))
						*I(p.Add(a, v(u(c))+16)) = bt - q
					}
					F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
					if F == 0 {
					} else {
						bu = 20
						bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(20), 4))), base.Ui32(F)))
						bw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(20), 4))), base.Ui32(F)))
						*I(p.Add(a, v(u(c))+20)) = 0
					}
					G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
					if G == 0 {
					} else {
						bx = 24
						by = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(24), 4))), base.Ui32(G)))
						bz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(24), 4))), base.Ui32(G)))
						*I(p.Add(a, v(u(c))+24)) = 0
					}
					H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
					if H == 0 {
					} else {
						bA = 28
						bB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(28), 4))), base.Ui32(H)))
						bC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(28), 4))), base.Ui32(H)))
						*I(p.Add(a, v(u(c))+28)) = 0
					}
					K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
					if K == 0 {
					} else {
						bD = 32
						bE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4))), base.Ui32(K)))
						bF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(32), 4))), base.Ui32(K)))
						*I(p.Add(a, v(u(c))+32)) = 0
					}
				}
				L = 36
				ao = c + L
				if u(ao) < u(N) {
					c = ao
					g = g + L
					h = h + L
					continue
				}
				break
				break
			}
		}
	} else {
		if x == 0 {
		} else {
			d = l1
			e = l2
			f = l3
			k = l4
			for {
				ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
				if ap != 1 {
				} else {
					O = 1
					P = 0
					base.AtomicStore32_8(m, e, P, O)
					base.AtomicStore32_8(m, f, P, O)
					l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
					r = *I(p.Add(a, v(u(d))+12))
					s = *I(p.Add(a, v(u(d))+4))
					n = *I(p.Add(a, v(u(d))+8))
					if u(n) < u(s) {
						az = 1
						base.AtomicStore32_8(m, k, i(0), az)
						aA = 4
						aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n)))
						aC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(n)))
						aD = 8
						aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(n)))
						aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(n)))
						y = s - n
						aG = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(y)))
						S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
						aH = 20
						aI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(S)))
						aJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), base.Ui32(S)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
						if u(y) < u(z) {
							A = y
						} else {
							A = z
						}
						T = z - A
						aK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), base.Ui32(T)))
						V = k
						W = f
						X = T
						Y = A
					} else {
						aq = 4
						ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(s)))
						as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(s)))
						at = 8
						au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(n)))
						av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(n)))
						Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
						aw = 20
						ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(Q)))
						ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), base.Ui32(Q)))
						R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
						V = f
						W = e
						X = R
						Y = R
					}
					aL = 24
					aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, W, i(24), 4))), base.Ui32(X)))
					aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, V, i(24), 4))), base.Ui32(Y)))
					if u(l) < u(r) {
						aX = 1
						base.AtomicStore32_8(m, k, i(0), aX)
						aY = 12
						aZ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(l)))
						a0 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), base.Ui32(l)))
						a1 = 16
						a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), base.Ui32(l)))
						a3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(16), 4))), base.Ui32(l)))
						C = r - l
						a4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(12), 4))), base.Ui32(C)))
						ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
						a5 = 28
						a6 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), base.Ui32(ab)))
						a7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4))), base.Ui32(ab)))
						D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
						if u(C) < u(D) {
							E = C
						} else {
							E = D
						}
						ac = D - E
						a8 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), base.Ui32(ac)))
						ad = ac
						ae = f
						af = k
						ag = E
					} else {
						aO = 12
						aP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(r)))
						aQ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), base.Ui32(r)))
						aR = 16
						aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), base.Ui32(l)))
						aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(16), 4))), base.Ui32(l)))
						Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
						aU = 28
						aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), base.Ui32(Z)))
						aW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4))), base.Ui32(Z)))
						aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
						ad = aa
						ae = e
						af = f
						ag = aa
					}
					a9 = 32
					ba = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ae, i(32), 4))), base.Ui32(ad)))
					bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, af, i(32), 4))), base.Ui32(ag)))
				}
				w = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 8))) = w
				bc = 0
				*B(p.Add(a, u(d))) = b(bc)
				*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = w
				*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = w
				*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = w
				t = 36
				ah = d + t
				if u(ah) < u(N) {
					d = ah
					e = e + t
					f = f + t
					k = k + t
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn62417(m *base.Module, l0 int32) {
	var o u
	a := m.M
	var y, C, c, q, d, D, E, F, G, r, s, t, H, K, L, h i
	var k, l, n, f, z, N, A, w, O, P, e, Q, R, S, T, x i
	var g i
	var V, W j
	_, _, _ = G, P, T
	y = 0
	C = m.G0
	c = C - 656
	m.G0 = c
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(18733396), 4)))))
	if q == y {
		s = q
		goto g
	}
	d = q
h:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	if D&1 == 0 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if E != 1 {
		t = d
		goto b
	}
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(1))))
	if -1 < F {
		t = d
		goto b
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(-1))))
i:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	if r != 0 {
		d = r
		goto h
	}
	s = r
g:
	if s == 0 {
		goto j
	}
	t = s
b:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = H
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = W
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = K
	L = i(*B(p.Add(a, v(u(l0))+540)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 1))) = b(L)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3824, 4)))
	*I(p.Add(a, v(u(c))+640)) = h
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, c+592, l0+3776, h)
c:
	k = *I(p.Add(a, v(u(l0))+1508))
	*I(p.Add(a, v(u(c))+124)) = k
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, c+28, l0+1412, k)
d:
	l = *I(p.Add(a, v(u(l0))+1768))
	*I(p.Add(a, v(u(c))+384)) = l
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+128, l0+1512, l)
e:
	n = *I(p.Add(a, v(u(l0))+2160))
	*I(p.Add(a, v(u(c))+580)) = n
	if n == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	base.MemoryCopy(m, c+388, l0+1968, n)
f:
	f = t
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if z == 0 {
		goto l
	}
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto m
	}
l:
	A = 1
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	O = i(*B(p.Add(a, v(u(f))+4)))
	if O != A {
		goto n
	}
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(i(-1))))
n:
	if w == 0 {
		g = w
		goto a
	}
	e = w
o:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4)))))
	if Q&A == 0 {
		goto p
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if R != 1 {
		g = e
		goto a
	}
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(1))))
	if -1 < S {
		g = e
		goto a
	}
	T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(-1))))
p:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	if x != 0 {
		e = x
		goto o
	}
	g = x
a:
	if g != 0 {
		f = g
		goto k
	}
j:
	m.G0 = c + 656
	return
m:
	return
}
func Fn62419(m *base.Module, l0 int32) {
	var o u
	a := m.M
	var y, A, c, q, d, C, D, E, F, r, s, t, G, H, K, h i
	var k, l, n, f, z, L, w, N, O, e, P, Q, R, S, x, g i
	var T, V j
	_, _, _ = F, O, S
	y = 0
	A = m.G0
	c = A - 656
	m.G0 = c
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(18733396), 4)))))
	if q == y {
		s = q
		goto g
	}
	d = q
h:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	if C&2 == 0 {
		goto i
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if D != 1 {
		t = d
		goto b
	}
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(1))))
	if -1 < E {
		t = d
		goto b
	}
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(-1))))
i:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	if r != 0 {
		d = r
		goto h
	}
	s = r
g:
	if s == 0 {
		goto j
	}
	t = s
b:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = T
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = G
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = V
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = H
	K = i(*B(p.Add(a, v(u(l0))+540)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 1))) = b(K)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3824, 4)))
	*I(p.Add(a, v(u(c))+640)) = h
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, c+592, l0+3776, h)
c:
	k = *I(p.Add(a, v(u(l0))+1508))
	*I(p.Add(a, v(u(c))+124)) = k
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, c+28, l0+1412, k)
d:
	l = *I(p.Add(a, v(u(l0))+1768))
	*I(p.Add(a, v(u(c))+384)) = l
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+128, l0+1512, l)
e:
	n = *I(p.Add(a, v(u(l0))+2160))
	*I(p.Add(a, v(u(c))+580)) = n
	if n == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	base.MemoryCopy(m, c+388, l0+1968, n)
f:
	f = t
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if z == 0 {
		goto l
	}
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto m
	}
l:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	N = i(*B(p.Add(a, v(u(f))+4)))
	if N != 1 {
		goto n
	}
	O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(i(-1))))
n:
	if w == 0 {
		g = w
		goto a
	}
	e = w
o:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4)))))
	if P&2 == 0 {
		goto p
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if Q != 1 {
		g = e
		goto a
	}
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(1))))
	if -1 < R {
		g = e
		goto a
	}
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(-1))))
p:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	if x != 0 {
		e = x
		goto o
	}
	g = x
a:
	if g != 0 {
		f = g
		goto k
	}
j:
	m.G0 = c + 656
	return
m:
	return
}
func Fn62420(m *base.Module, l0 int32) {
	var o u
	a := m.M
	var y, A, c, q, d, C, D, E, F, r, s, t, G, H, K, h i
	var k, l, n, f, z, L, w, N, O, e, P, Q, R, S, x, g i
	var T, V j
	_, _, _ = F, O, S
	y = 0
	A = m.G0
	c = A - 656
	m.G0 = c
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(18733396), 4)))))
	if q == y {
		s = q
		goto g
	}
	d = q
h:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	if C&4 == 0 {
		goto i
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if D != 1 {
		t = d
		goto b
	}
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(1))))
	if -1 < E {
		t = d
		goto b
	}
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(-1))))
i:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	if r != 0 {
		d = r
		goto h
	}
	s = r
g:
	if s == 0 {
		goto j
	}
	t = s
b:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = T
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = G
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = V
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = H
	K = i(*B(p.Add(a, v(u(l0))+540)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 1))) = b(K)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3824, 4)))
	*I(p.Add(a, v(u(c))+640)) = h
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, c+592, l0+3776, h)
c:
	k = *I(p.Add(a, v(u(l0))+1508))
	*I(p.Add(a, v(u(c))+124)) = k
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, c+28, l0+1412, k)
d:
	l = *I(p.Add(a, v(u(l0))+1768))
	*I(p.Add(a, v(u(c))+384)) = l
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+128, l0+1512, l)
e:
	n = *I(p.Add(a, v(u(l0))+2160))
	*I(p.Add(a, v(u(c))+580)) = n
	if n == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	base.MemoryCopy(m, c+388, l0+1968, n)
f:
	f = t
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if z == 0 {
		goto l
	}
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto m
	}
l:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	N = i(*B(p.Add(a, v(u(f))+4)))
	if N != 1 {
		goto n
	}
	O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(i(-1))))
n:
	if w == 0 {
		g = w
		goto a
	}
	e = w
o:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4)))))
	if P&4 == 0 {
		goto p
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if Q != 1 {
		g = e
		goto a
	}
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(1))))
	if -1 < R {
		g = e
		goto a
	}
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(-1))))
p:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	if x != 0 {
		e = x
		goto o
	}
	g = x
a:
	if g != 0 {
		f = g
		goto k
	}
j:
	m.G0 = c + 656
	return
m:
	return
}
func Fn62421(m *base.Module, l0 int32) {
	var o u
	a := m.M
	var y, A, c, q, d, C, D, E, F, r, s, t, G, H, K, h i
	var k, l, n, f, z, L, w, N, O, e, P, Q, R, S, x, g i
	var T, V j
	_, _, _ = F, O, S
	y = 0
	A = m.G0
	c = A - 656
	m.G0 = c
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(18733396), 4)))))
	if q == y {
		s = q
		goto g
	}
	d = q
h:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	if C&8 == 0 {
		goto i
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if D != 1 {
		t = d
		goto b
	}
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(1))))
	if -1 < E {
		t = d
		goto b
	}
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(-1))))
i:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	if r != 0 {
		d = r
		goto h
	}
	s = r
g:
	if s == 0 {
		goto j
	}
	t = s
b:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = T
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = G
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = V
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = H
	K = i(*B(p.Add(a, v(u(l0))+540)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 1))) = b(K)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3824, 4)))
	*I(p.Add(a, v(u(c))+640)) = h
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, c+592, l0+3776, h)
c:
	k = *I(p.Add(a, v(u(l0))+1508))
	*I(p.Add(a, v(u(c))+124)) = k
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, c+28, l0+1412, k)
d:
	l = *I(p.Add(a, v(u(l0))+1768))
	*I(p.Add(a, v(u(c))+384)) = l
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+128, l0+1512, l)
e:
	n = *I(p.Add(a, v(u(l0))+2160))
	*I(p.Add(a, v(u(c))+580)) = n
	if n == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	base.MemoryCopy(m, c+388, l0+1968, n)
f:
	f = t
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if z == 0 {
		goto l
	}
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto m
	}
l:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	N = i(*B(p.Add(a, v(u(f))+4)))
	if N != 1 {
		goto n
	}
	O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(i(-1))))
n:
	if w == 0 {
		g = w
		goto a
	}
	e = w
o:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4)))))
	if P&8 == 0 {
		goto p
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if Q != 1 {
		g = e
		goto a
	}
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(1))))
	if -1 < R {
		g = e
		goto a
	}
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(-1))))
p:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	if x != 0 {
		e = x
		goto o
	}
	g = x
a:
	if g != 0 {
		f = g
		goto k
	}
j:
	m.G0 = c + 656
	return
m:
	return
}
func Fn62422(m *base.Module, l0 int32) {
	var o u
	a := m.M
	var y, A, c, q, d, C, D, E, F, G, r, s, t, H, K, L i
	var h, k, l, n, f, z, N, w, O, P, e, Q, R, S, T, x i
	var g i
	var V, W j
	_, _, _ = G, P, T
	y = 0
	A = m.G0
	c = A - 656
	m.G0 = c
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(18733396), 4)))))
	if q == y {
		s = q
		goto g
	}
	d = q
h:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	C = 16
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	if D&C == 0 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if E != 1 {
		t = d
		goto b
	}
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(1))))
	if -1 < F {
		t = d
		goto b
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(-1))))
i:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	if r != 0 {
		d = r
		goto h
	}
	s = r
g:
	if s == 0 {
		goto j
	}
	t = s
b:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = H
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = W
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = K
	L = i(*B(p.Add(a, v(u(l0))+540)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 1))) = b(L)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3824, 4)))
	*I(p.Add(a, v(u(c))+640)) = h
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, c+592, l0+3776, h)
c:
	k = *I(p.Add(a, v(u(l0))+1508))
	*I(p.Add(a, v(u(c))+124)) = k
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, c+28, l0+1412, k)
d:
	l = *I(p.Add(a, v(u(l0))+1768))
	*I(p.Add(a, v(u(c))+384)) = l
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+128, l0+1512, l)
e:
	n = *I(p.Add(a, v(u(l0))+2160))
	*I(p.Add(a, v(u(c))+580)) = n
	if n == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	base.MemoryCopy(m, c+388, l0+1968, n)
f:
	f = t
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if z == 0 {
		goto l
	}
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto m
	}
l:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	O = i(*B(p.Add(a, v(u(f))+4)))
	if O != 1 {
		goto n
	}
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(i(-1))))
n:
	if w == 0 {
		g = w
		goto a
	}
	e = w
o:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4)))))
	if Q&16 == 0 {
		goto p
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if R != 1 {
		g = e
		goto a
	}
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(1))))
	if -1 < S {
		g = e
		goto a
	}
	T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(-1))))
p:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	if x != 0 {
		e = x
		goto o
	}
	g = x
a:
	if g != 0 {
		f = g
		goto k
	}
j:
	m.G0 = c + 656
	return
m:
	return
}
func Fn62828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, n, c, g, d, h, o, q, j, r, e, s, t, w, k i
	var x, y, b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if f == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, f)
b:
	c = 134
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	h = g & 127
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(o) <= u(h) {
		b = c
		goto a
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	j = q + h*896
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(436), 4)))))
	if r&3 != 2 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 4)))
	if e == 0 {
		b = c
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(s) < u(e) {
		b = c
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	k = w + e*192 + -192
	if k == t {
		b = c
		goto a
	}
	x = Fn62827(m, l0, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	b = x
a:
	return b
c:
	return 0
}
func Fn62835(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, f i
	var e j
	a = Fn9012(m, 632)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15043764
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 216, 4))) = d
	*I(p.Add(c, u(a))) = 11553964
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 624, 4))) = d
	e = 0
	*J(p.Add(c, v(u(a))+616)) = e
	*B(p.Add(c, v(u(a))+592)) = b(d)
	*I(p.Add(c, v(u(a))+588)) = d
	f = 15060140
	*I(p.Add(c, v(u(a))+584)) = f
	*J(p.Add(c, v(u(a))+576)) = e
	*B(p.Add(c, v(u(a))+308)) = b(d)
	*I(p.Add(c, v(u(a))+304)) = d
	*I(p.Add(c, v(u(a))+300)) = f
	*I(p.Add(c, v(u(a))+296)) = d
	*J(p.Add(c, v(u(a))+288)) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 616
	return a
}
func Fn62844(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, l, e, n, o, b, q, f, r, s, t, w, x, y i
	var z, d, A i
	var B j
	_ = n
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18666888, 4)))
	if h == g {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 4)))
	*I(p.Add(a, v(u(l0))+616)) = c
	l = *I(p.Add(a, k[49]))
	if u(l) <= u(c) {
		goto a
	}
	e = c
d:
	n = 0
	o = *I(p.Add(a, k[50]))
	b = o + e*4160
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if q&3 != 2 {
		goto b
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 544, 8)))
	if B == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, f, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t == 0 {
		goto b
	}
	Fn62841(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+616))
	*I(p.Add(a, v(u(l0))+620)) = y + 1
	return 0
a:
	return 137
b:
	z = *I(p.Add(a, v(u(l0))+616))
	d = z + 1
	*I(p.Add(a, v(u(l0))+616)) = d
	A = *I(p.Add(a, k[49]))
	if u(d) < u(A) {
		e = d
		goto d
	}
	goto a
c:
	return 0
}
func Fn62859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, n, c, g, d, h, o, q, j, r, e, s, t, w, k i
	var x, y, b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if f == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, f)
b:
	c = 134
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	h = g & 127
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(o) <= u(h) {
		b = c
		goto a
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	j = q + h*768
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(436), 4)))))
	if r&3 != 2 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	if e == 0 {
		b = c
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(s) < u(e) {
		b = c
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	k = w + e*192 + -192
	if k == t {
		b = c
		goto a
	}
	x = Fn62858(m, l0, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	b = x
a:
	return b
c:
	return 0
}
func Fn62887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, n, c, g, d, h, o, q, j, r, e, s, t, w, k i
	var x, b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if f == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, n, l1, f)
	}
	c = 134
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		b = c
	} else {
		h = g & 255
		o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
		if u(o) <= u(h) {
			b = c
		} else {
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			j = q + h*3904
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(464), 4)))))
			if r&3 != 2 {
				b = c
			} else {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
				if e == 0 {
					b = c
				} else {
					s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
					if u(s) < u(e) {
						b = c
					} else {
						t = 0
						w = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
						k = w + e*192 + -192
						if k == t {
							b = c
						} else {
							x = Fn62886(m, l0, j, k)
							a = m.M
							b = x
						}
					}
				}
			}
		}
	}
	return b
}
func Fn62903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, n, c, g, d, h, o, q, j, r, e, s, t, w, k i
	var x, y, b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if f == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, f)
b:
	c = 134
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	h = g & 127
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(o) <= u(h) {
		b = c
		goto a
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	j = q + h*576
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(436), 4)))))
	if r&3 != 2 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	if e == 0 {
		b = c
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(s) < u(e) {
		b = c
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	k = w + e*192 + -192
	if k == t {
		b = c
		goto a
	}
	x = Fn62902(m, l0, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	b = x
a:
	return b
c:
	return 0
}
func Fn62921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, j, k, l, d, n, f, g, o, q, r, s, t, w i
	var x, h i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto b
	}
	b = e
	c = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = j
e:
	g = f & 65535
	if g != 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, b, o, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = h
		c = c + 4
		goto c
	}
b:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(n)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto e
f:
	Fn63370(m, l0+32, g+-1, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
g:
	return 0
}
func Fn62998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, j, k, l, d, n, f, g, o, q, r, s, t, w i
	var x, h i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto b
	}
	b = e
	c = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = j
e:
	g = f & 65535
	if g != 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, b, o, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = h
		c = c + 4
		goto c
	}
b:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(n)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto e
f:
	Fn63371(m, l0+32, g+-1, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
g:
	return 0
}
func Fn63058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, n, c, g, e, h, o, q, d, r, j, s, t, w, k i
	var x, y, z, b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if f == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, f)
b:
	c = 134
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050360, 4)))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>6)&67108860, i(18574988), 4)))))
	if e == 0 {
		b = c
		goto a
	}
	h = g & 255
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(o) <= u(h) {
		b = c
		goto a
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	d = q + h*3904
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if r&3 != 2 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050364, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1384, 1))))
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1388, 4)))
	if u(t) <= u(j) {
		b = c
		goto a
	}
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1392, 4)))
	k = w + j*1456
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	if x == 0 {
		b = c
		goto a
	}
	y = Fn63057(m, l0, d, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	b = y
a:
	return b
d:
	return 0
}
func Fn63571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, j, k, l, d, n, f, g, o, q, r, s, t, w i
	var x, h i
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto b
	}
	b = e
	c = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = j
e:
	g = f & 65535
	if g != 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, b, o, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = h
		c = c + 4
		goto c
	}
b:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(n)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto e
f:
	Fn63377(m, l0+28, g+-1, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
g:
	return 0
}
func Fn63627(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 2840)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15049908
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 2308, 4))) = d
	*I(p.Add(c, v(u(a))+1064)) = d
	*I(p.Add(c, u(a))) = 11565032
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 2504, 4))) = d
	*B(p.Add(c, v(u(a))+2116)) = b(d)
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 2592, 1))) = b(d)
	*B(p.Add(c, v(u(a))+2312)) = b(d)
	e = 0
	*J(p.Add(c, v(u(a))+24)) = e
	*J(p.Add(c, v(u(a))+2092)) = e
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 2832, 4))) = d
	*J(p.Add(c, v(u(a))+2824)) = e
	*I(p.Add(c, v(u(a))+12)) = 18718720
	*I(p.Add(c, v(u(a))+8)) = a + 2824
	*J(p.Add(c, base.MemoryEA(m, v(u(a+32)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+2100)), 0, 8))) = e
	*I(p.Add(c, base.MemoryEA(m, v(u(a+2108)), 0, 4))) = d
	return a
}
func Fn64234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, q, c, h, d, j, r, s, e, t, k, f, l, n, w i
	var x, b i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if g == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, q, l1, g)
c:
	c = 134
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(h)>>10)&4194300, i(18576192), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	j = h & 4095
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(r) <= u(j) {
		b = c
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = s + j*704
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if t&3 != 2 {
		b = c
		goto a
	}
	k = 64
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 900, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 404, 4)))
	if u(k) < u(l) {
		goto b
	}
	if u(l) <= u(f) {
		goto b
	}
	n = f
d:
	w = Fn64232(m, l0, e, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	b = w
a:
	return b
b:
	if f != 64 {
		b = c
		goto a
	}
	n = k
	goto d
e:
	return 0
}
func Fn64466(m *base.Module, l0 int32) int32 {
	var d, g, b, h, k, a, l, n, o, q, r, s, e, t, u, v i
	var f, c i
	var w j
	_, _ = r, u
	d = 0
	g = m.G0
	b = g - 512
	m.G0 = b
	h = Fn52143(m, 17820760)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	a = Fn52145(m, b, h, 1284461, 335544320, 0, 16)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if a < 0 {
		c = d
		goto b
	}
	n = Fn64468(m, a, base.I64_extend_i32_u(l0), 10, 16)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	w = Fn52220(m, a, 0, 0, 16)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
c:
	r = Fn52215(m, a, 16)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 512
	return c
a:
	return 0
d:
	e = Fn7882(m, 0, l0, 3, 1, a, 0)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn52215(m, a, 16)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == -1 {
		goto e
	}
	f = e
f:
	c = f
	goto b
e:
	f = 0
	goto f
}
func Fn64570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, d, g, F, t, w, h, x, j, c, k, l, n, G, H i
	var y, z, A, e, f, J, K, L, o, C, q, r, D, N, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if s&1040187392 == 0 {
		goto f
	}
	if b == 0 {
		goto b
	}
	d = b<<5 + l0 + 32
	g = b + -1
g:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-5)), 0, 1))))
	if F&62 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if x == h {
		e = w
		f = h
		goto a
	}
	j = t + 1
	c = w
	k = x
h:
	l = k & 255
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if n != 0 {
		goto i
	}
	e = c
	f = l
a:
	J = Fn9245(m, f)
	a = m.M
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	L = Fn9245(m, K)
	a = m.M
	if J-L != 0 {
		goto c
	}
	return g
b:
	return -1
d:
	return E
f:
	q = b<<5 + l0 + 24
	r = b
j:
	if r == 0 {
		goto b
	}
	D = r + -1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if N != s {
		q = q + -32
		r = D
		goto j
	}
	E = D
	goto d
c:
	o = -1
	C = g + o
	if C != o {
		d = d + -32
		g = C
		goto g
	}
	E = o
	goto d
e:
	e = z
	f = h
	goto a
i:
	if k&255 == n {
		goto k
	}
	G = Fn9245(m, l)
	a = m.M
	H = Fn9245(m, n)
	a = m.M
	if G != H {
		e = c
		f = l
		goto a
	}
k:
	y = 1
	z = c + y
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if A != 0 {
		j = j + y
		c = z
		k = A
		goto h
	}
	goto e
	goto e
}
func Fn64963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, g, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, h, c i
	var B j
	_ = t
	e = m.G0
	f = 1
	if l0 == 0 {
		c = f
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		c = f
		goto b
	}
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if g == d {
		h = d
		goto c
	}
	k = *I(p.Add(a, v(u(b))+12))
	if k == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(b))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	o = *I(p.Add(a, v(u(b))+28))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	m.T0[q].(func(*base.Module, i, i, i))(m, l, g, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	A = *I(p.Add(a, v(u(b))+20))
	h = A
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	c = d
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	if s != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = e
	t = Fn9042(m, i(B))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn52473(m, 139258)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 1
	goto b
f:
	return 0
}
func Fn65105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var h, k, a, e, f, l, n, o, q, r, s, d i
	var g j
	_ = n
	h = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+28)), 0, 8))) = g
	*B(p.Add(c, base.MemoryEA(m, v(u(a+36)), 0, 1))) = b(h)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 8))) = g
	*I(p.Add(c, v(u(a))+16)) = l4
	*I(p.Add(c, v(u(a))+12)) = l3
	*J(p.Add(c, v(u(a))+20)) = g
	*I(p.Add(c, v(u(a))+8)) = l2
	e = 1
	if 9999 < u(l2) {
		d = e
		goto a
	}
	if 12 < u(l3) {
		d = e
		goto a
	}
	if 31 < u(l4) {
		d = e
		goto a
	}
	f = Fn9798(m, 256)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	n = Fn19393(m, f, a+8)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	q = Fn65102(m, l0, f, l1)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
a:
	m.G0 = a + 48
	return d
b:
	m.ExcPending = 0
	m.G0 = a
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
func Fn65258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, g, c, h, r, e, k i
	var s, t, w, f, d, x, l, n, y, z, o, q j
	b = l2
a:
	if b < 8 {
		goto b
	}
	g = b + -8
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g+l1)), 0, 8)))
	if s == 2314885530818453536 {
		b = g
		goto a
	}
b:
	c = l1 + b
c:
	if u(c) <= u(l1) {
		goto d
	}
	h = c + -1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r == 32 {
		c = h
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = l1
	f = t
	d = w
e:
	x = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	l = (f+d&63)*x + d<<8 ^ d
	n = f + 3
	k = e + 1
	if u(k) < u(c+0) {
		e = k
		f = n
		d = l
		goto e
	}
	o = n
	q = l
f:
	*J(p.Add(a, u(l3))) = q
	*J(p.Add(a, u(l4))) = o
	return
d:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	o = y
	q = z
	goto f
}
func Fn65310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var j, e, a, k, l, n, o, q, r, s, c, f, g, h, d, t i
	var w i
	j = m.G0
	e = 16
	a = j - e
	m.G0 = a
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 36, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, l5, a+12, a+e)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	switch n + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		d = 0
	case 3:
		goto e
	}
a:
	t = Fn65311(m, l0, l1, l2, l3, l4, d, l6, l7, 1)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.G0 = a + 16
	return t
e:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	f = 24
	g = 65280
	h = 8
	d = c<<(uint(f)%32) | c&g<<(uint(h)%32) | (i(u(c)>>(uint(h)%32))&g | i(u(c)>>(uint(f)%32)))
	goto a
d:
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	s = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 13, 1))))
	d = r<<8 | s
	goto a
c:
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	d = q
	goto a
b:
	return 0
}
func Fn65337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, k, c, l, n, f, o, g, q, r, h, s, j, t, w, x i
	var y, z, d i
	if l2 == 0 {
		goto c
	}
	e = l1 + l2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = l1
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	g = *I(p.Add(a, v(u(l0))+64))
	if g == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<2)), 0, 4)))
	if h == 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	j = h + s*12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = i(u(t) >> 8)
	*B(p.Add(a, u(c))) = b(w)
	x = *I(p.Add(a, u(j)))
	*B(p.Add(a, v(u(c))+1)) = b(x)
	d = c + 2
b:
	if u(d) < u(e) {
		c = d
		goto d
	}
c:
	return l2
f:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+y)), 0, 1))))
	*B(p.Add(a, u(c))) = b(z)
	d = c + 1
	goto b
e:
	return 0
a:
	d = c + f
	goto b
}
func Fn65338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, k, c, l, n, f, o, g, q, r, h, s, j, t, w, x i
	var y, z, d i
	if l2 == 0 {
		goto c
	}
	e = l1 + l2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = l1
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	g = *I(p.Add(a, v(u(l0))+64))
	if g == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<2)), 0, 4)))
	if h == 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	j = h + s*12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	w = i(u(t) >> 8)
	*B(p.Add(a, u(c))) = b(w)
	x = *I(p.Add(a, v(u(j))+4))
	*B(p.Add(a, v(u(c))+1)) = b(x)
	d = c + 2
b:
	if u(d) < u(e) {
		c = d
		goto d
	}
c:
	return l2
f:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+y)), 0, 1))))
	*B(p.Add(a, u(c))) = b(z)
	d = c + 1
	goto b
e:
	return 0
a:
	d = c + f
	goto b
}
func Fn65704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, k, l, r, n, o, s i
	var q, t, w, x, y, z j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = 24
	e = 65280
	f = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c<<(uint(d)%32) | c&e<<(uint(f)%32) | (i(u(c)>>(uint(f)%32))&e | i(u(c)>>(uint(d)%32)))
	if 6 < u(l2) {
		goto a
	}
	g = i(1) << (uint(l2) % 32)
	if g&6 != 0 {
		goto b
	}
	if g&24 != 0 {
		goto c
	}
	if i(1)<<(uint(l2)%32)&96 != 0 {
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		t = j(v(q) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(t)
		k = base.I32_wrap_i64(q)
		l = 8
		r = k<<(uint(l)%32) | i(u(k&65280)>>(uint(l)%32))
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 2))) = h(r)
		return
	}
a:
	return
c:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	z = base.I64_div_s(y, j(100))
	n = base.I32_wrap_i64(z)
	o = 8
	s = n<<(uint(o)%32) | i(u(n&65280)>>(uint(o)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(s)
	goto a
b:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	x = base.I64_div_s(w, j(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(x)
	return
}
func Fn65714(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var f, G, g, h, k, H, l, c, n, K, o, d j
	var e, q, r, s, t, w, x, y, z, A, C, D, E, F i
	switch l1 + -7 {
	case 0, 5:
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 1
		n = 63
		K = j(v(l2) >> (uint(n) % 64))
		*B(p.Add(a, v(u(l0))+28)) = b(K)
		o = l2 >> (uint(n) % 64)
		d = l2 ^ o - o
		*I(p.Add(a, v(u(l0))+24)) = base.I32_wrap_i64(d) & 16777215
		z = 31
		*I(p.Add(a, v(u(l0))+8)) = base.I32_wrap_i64(j(v(d)>>41)) & z
		A = base.I32_wrap_i64(j(v(d) >> 24))
		C = 63
		*I(p.Add(a, v(u(l0))+20)) = A & C
		D = base.I32_wrap_i64(j(v(d) >> 46))
		E = 13
		F = base.I32_div_u_s(D, E)
		*I(p.Add(a, u(l0))) = F
		*I(p.Add(a, v(u(l0))+12)) = base.I32_wrap_i64(j(v(d)>>36)) & z
		*I(p.Add(a, v(u(l0))+16)) = i(u(A)>>6) & C
		*I(p.Add(a, v(u(l0))+4)) = D - F*E
		return
	default:
		base.MemoryFill(m, l0, i(0), i(40))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = -1
		return
	case 3:
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 1
		k = 63
		H = j(v(l2) >> (uint(k) % 64))
		*B(p.Add(a, v(u(l0))+28)) = b(H)
		l = l2 >> (uint(k) % 64)
		c = l2 ^ l - l
		*I(p.Add(a, v(u(l0))+24)) = base.I32_wrap_i64(c) & 16777215
		r = 31
		*I(p.Add(a, v(u(l0))+8)) = base.I32_wrap_i64(j(v(c)>>41)) & r
		s = base.I32_wrap_i64(j(v(c) >> 24))
		t = 63
		*I(p.Add(a, v(u(l0))+20)) = s & t
		w = base.I32_wrap_i64(j(v(c) >> 46))
		x = 13
		y = base.I32_div_u_s(w, x)
		*I(p.Add(a, u(l0))) = y
		*I(p.Add(a, v(u(l0))+12)) = base.I32_wrap_i64(j(v(c)>>36)) & r
		*I(p.Add(a, v(u(l0))+16)) = i(u(s)>>6) & t
		*I(p.Add(a, v(u(l0))+4)) = w - y*x
		*I(p.Add(a, v(u(l0))+32)) = 0
		return
	case 4:
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 2
		*I(p.Add(a, v(u(l0))+8)) = 0
		*J(p.Add(a, u(l0))) = 0
		f = 63
		G = j(v(l2) >> (uint(f) % 64))
		*B(p.Add(a, v(u(l0))+28)) = b(G)
		g = l2 >> (uint(f) % 64)
		h = l2 ^ g - g
		*I(p.Add(a, v(u(l0))+24)) = base.I32_wrap_i64(h) & 16777215
		e = base.I32_wrap_i64(j(v(h) >> 24))
		q = 63
		*I(p.Add(a, v(u(l0))+20)) = e & q
		*I(p.Add(a, v(u(l0))+16)) = i(u(e)>>6) & q
		*I(p.Add(a, v(u(l0))+12)) = i(u(e)>>12) & 1023
		return
	}
}
func Fn66069(m *base.Module, l0 int32) {
	a := m.M
	var e, l, c, n, o, g, h, q, d, r, s, j, k, f, t, w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e&3 == 0 {
		goto a
	}
	if e&1 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = l & -4
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, u(c)))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(g)
	*I(p.Add(a, v(u(c))+4)) = g
b:
	if e&2 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = q & -4
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, u(d)))
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(j)
	*I(p.Add(a, v(u(d))+4)) = j
a:
	f = 0
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
	t = i(*B(p.Add(a, v(u(l0))+4)))
	if t&1 == f {
		goto e
	}
	Fn66280(m, l0+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
e:
	return
c:
	h = 0
	*B(p.Add(a, v(u(c))+11)) = b(h)
	*B(p.Add(a, u(c))) = b(h)
	goto b
d:
	k = 0
	*B(p.Add(a, v(u(d))+11)) = b(k)
	*B(p.Add(a, u(d))) = b(k)
	goto a
f:
	return
}
func Fn66209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, n, o, d, h, e, j, k, q, l, r i
	if u(l2) < 16 {
		goto a
	}
	f = 27 - base.I32_clz(l2)
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if u(f) < u(c) {
		goto c
	}
	if c != 0 {
		goto d
	}
	d = 0
e:
	h = i(u(l2) >> 2)
	e = l2&-4 - d
	if e < 1 {
		goto b
	}
	if e == 0 {
		goto b
	}
	base.MemoryFill(m, l1+d, i(0), e)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l1
	j = 64
	if u(h) < u(j) {
		goto f
	}
	k = j
g:
	*B(p.Add(a, v(u(l0))+32)) = b(k)
	return
a:
	return
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = q + f<<2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = r
	*I(p.Add(a, u(l))) = l1
	goto a
d:
	g = c << 2
	if g == 0 {
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	base.MemoryCopy(m, l1, n, g)
h:
	o = i(*B(p.Add(a, v(u(l0))+32)))
	d = o << 2
	goto e
f:
	k = h
	goto g
}
func Fn66226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, f, j, k, g, c, h, l, n, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(b) < 17 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = 16
	*I(p.Add(a, v(u(l0))+8)) = l0 + 24
	d = *I(p.Add(a, u(l1)))
	f = d + b + -16
	*I(p.Add(a, v(u(l0))+4)) = f
	*I(p.Add(a, u(l0))) = f
	j = *I(p.Add(a, v(u(l0))+56))
	if j != 1 {
		e = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = 2
	return d
a:
	return e
c:
	if b == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, l0+24, k, b)
b:
	g = 0
	*I(p.Add(a, v(u(l0))+16)) = g
	*I(p.Add(a, v(u(l0))+8)) = g
	c = l0 + 24
	h = c + b
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = h
	l = *I(p.Add(a, v(u(l0))+56))
	if l != 1 {
		e = c
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(l0))+56)) = n - c
	e = c
	goto a
}
func Fn66344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, c, g, ad, D, E, ae, d, af, ag, F, ah, h, G, H, n i
	var o, K, ai, aj, L, N, ak, e, al, am, O, an, k, P, Q, q i
	var r, R, ao, ap, aq, f, ar, as, S, at, l, T, U, s, t, V i
	var au, av i
	var aw, ax, W, w, x, X, ay, az, aA, aB, aC, Y, y, z, Z, aD j
	var aE, aF, aG, aa, A, C, ab, aH, aI j
	ac = m.G0
	c = ac - 32
	m.G0 = c
	g = Fn66334(m, l0, l1, l2, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 14
	*I(p.Add(a, v(u(c))+24)) = 1546769
	aw = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = aw
	D = 16
	E = c + D
	ae = m.G0
	d = ae - 32
	m.G0 = d
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ax
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = d + D
	Fn66351(m, d+8, 7, base.I64_extend_i32_u(ag+20), F)
	a = m.M
	W = *J(p.Add(a, u(E)))
	*J(p.Add(a, u(d))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = W
	ah = Fn66350(m, 6, d, F)
	a = m.M
	if ah == 0 {
		aj = *I(p.Add(a, v(u(g))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 15248, 4))) = 0
	} else {
		w = *J(p.Add(a, v(u(d))+8))
		h = base.I32_wrap_i64(w)
		if h == 0 {
		} else {
			G = *I(p.Add(a, v(u(d))+16))
			if u(G) < u(h) {
			} else {
				if v(w) < 4294967296 {
				} else {
					H = base.I32_wrap_i64(j(v(w) >> 32))
					n = h
					x = base.I64_extend_i32_s(G - (h + H))
					o = H
					for {
						if o == 1 {
							X = 0
						} else {
							X = 128
						}
						ay = X | x&127
						*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ay)
						K = o + -1
						if K != 0 {
							n = n + 1
							x = j(v(x) >> 7)
							o = K
							continue
						}
						break
						break
					}
				}
			}
		}
		ai = *I(p.Add(a, v(u(g))+4))
		az = *J(p.Add(a, v(u(d))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 15244, 8))) = az
	}
	m.G0 = d + 32
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = aA
	aB = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aB
	L = 8
	N = c + L
	ak = m.G0
	e = ak - 32
	m.G0 = e
	al = *I(p.Add(a, v(u(g))+4))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aC
	am = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = e + 16
	Fn66351(m, e+L, 7, base.I64_extend_i32_u(am+20), O)
	a = m.M
	Y = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(e))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = Y
	an = Fn66350(m, 1, e, O)
	a = m.M
	if an == 0 {
		ap = *I(p.Add(a, v(u(g))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 15248, 4))) = 0
	} else {
		y = *J(p.Add(a, v(u(e))+8))
		k = base.I32_wrap_i64(y)
		if k == 0 {
		} else {
			P = *I(p.Add(a, v(u(e))+16))
			if u(P) < u(k) {
			} else {
				if v(y) < 4294967296 {
				} else {
					Q = base.I32_wrap_i64(j(v(y) >> 32))
					q = k
					z = base.I64_extend_i32_s(P - (k + Q))
					r = Q
					for {
						if r == 1 {
							Z = 0
						} else {
							Z = 128
						}
						aD = Z | z&127
						*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aD)
						R = r + -1
						if R != 0 {
							q = q + 1
							z = j(v(z) >> 7)
							r = R
							continue
						}
						break
						break
					}
				}
			}
		}
		ao = *I(p.Add(a, v(u(g))+4))
		aE = *J(p.Add(a, v(u(e))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 15244, 8))) = aE
	}
	m.G0 = e + 32
	*I(p.Add(a, v(u(c))+28)) = 1
	*I(p.Add(a, v(u(c))+24)) = 1555618
	aF = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = aF
	aq = m.G0
	f = aq - 32
	m.G0 = f
	ar = *I(p.Add(a, v(u(g))+4))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aG
	as = *I(p.Add(a, v(u(c))+4))
	S = f + 16
	Fn66351(m, f+8, 7, base.I64_extend_i32_u(as+20), S)
	a = m.M
	aa = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(f))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = aa
	at = Fn66350(m, 6, f, S)
	a = m.M
	if at == 0 {
		av = *I(p.Add(a, v(u(g))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(av)), 15248, 4))) = 0
	} else {
		A = *J(p.Add(a, v(u(f))+8))
		l = base.I32_wrap_i64(A)
		if l == 0 {
		} else {
			T = *I(p.Add(a, v(u(f))+16))
			if u(T) < u(l) {
			} else {
				if v(A) < 4294967296 {
				} else {
					U = base.I32_wrap_i64(j(v(A) >> 32))
					s = l
					C = base.I64_extend_i32_s(T - (l + U))
					t = U
					for {
						if t == 1 {
							ab = 0
						} else {
							ab = 128
						}
						aH = ab | C&127
						*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aH)
						V = t + -1
						if V != 0 {
							s = s + 1
							C = j(v(C) >> 7)
							t = V
							continue
						}
						break
						break
					}
				}
			}
		}
		au = *I(p.Add(a, v(u(g))+4))
		aI = *J(p.Add(a, v(u(f))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(au)), 15244, 8))) = aI
	}
	m.G0 = f + 32
	m.G0 = c + 32
	return g
}
func Fn66471(m *base.Module, l0 int32) {
	a := m.M
	var c, g, b, d, e, h, j, f, l, n, o, q i
	_ = n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == 0 {
		goto b
	}
	Fn66476(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992612), 4)))))
	if b&1 != 0 {
		goto c
	}
	d = 0
	e = 1
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(23992612), 4))), base.Ui32(b), base.Ui32(b|e)))
	if h&e == d {
		goto d
	}
c:
	Fn66496(m, 23992612)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	f = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 23992608, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4))) = l
	*I(p.Add(a, k[51])) = l0
	n = 23992612
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(23992612), 4)))))
	q = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, f, i(23992612), 4))), base.Ui32(o&2)))
	if u(q) < 8 {
		goto e
	}
	Fn66506(m, 23992612, 0)
	a = m.M
e:
	return
a:
	return
}
func Fn66530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, r, s, h, t, w, b, d, j, k, l, e, n, x, y i
	var z, A, B, o, C, q, f i
	g = -2
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if r == 0 {
		b = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+28))
	if h == 0 {
		b = c
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t != l0 {
		b = c
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	b = base.B2i32(u(w+-16212) < 4294967264)
a:
	if b != 0 {
		f = g
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if -1 < l1 {
		goto d
	}
	if u(l1) < 4294967281 {
		f = g
		goto b
	}
	j = 0
	l = j
	e = j - l1
e:
	if u(e+-8) < 8 {
		goto f
	}
	if e != 0 {
		f = g
		goto b
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if n == 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(d))+40))
	if x == e {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	z = *I(p.Add(a, v(u(l0))+36))
	m.T0[z].(func(*base.Module, i, i))(m, y, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	*I(p.Add(a, v(u(d))+56)) = 0
c:
	*I(p.Add(a, v(u(d))+40)) = e
	*I(p.Add(a, v(u(d))+12)) = l
	B = Fn66528(m, l0)
	a = m.M
	if B != 0 {
		q = -2
		goto h
	}
	o = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4))) = 0
	*J(p.Add(a, v(u(o))+44)) = 0
	C = Fn66527(m, l0)
	a = m.M
	q = C
h:
	f = q
b:
	return f
d:
	if u(l1) < 48 {
		goto i
	}
	k = l1
j:
	l = i(u(l1)>>4) + 5
	e = k
	goto e
i:
	k = l1 & 15
	goto j
g:
	return 0
}
